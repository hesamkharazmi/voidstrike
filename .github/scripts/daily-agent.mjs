#!/usr/bin/env node
// Daily, guard-railed maintenance agent for VoidStrike.
//
// It asks a free GitHub Models endpoint to pick one small task from TODO.md and
// produce a self-contained Go test (preferred) or a short design note. All
// changes are validated locally before a branch and pull request are created.
// The agent never pushes to main and never merges its own PR.
//
// Required env:
//   GITHUB_TOKEN       token with models:read and contents:write
//   GITHUB_REPOSITORY  owner/repo (provided by Actions)
// Optional env:
//   MODEL              model id (default openai/gpt-4o-mini)
//   DRY_RUN=1          validate and print the diff, then restore the tree

import { execFileSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";

const token = process.env.GITHUB_TOKEN || "";
const repo = process.env.GITHUB_REPOSITORY || "";
const modelOverride = process.env.MODEL || "";
const dryRun = process.env.DRY_RUN === "1";
const fixture = process.env.AGENT_FIXTURE || "";
const today = new Date().toISOString().slice(0, 10);
const branch = `agent/daily-${today}`;

const log = (...args) => console.log("[agent]", ...args);
const fail = (message) => {
  console.error("[agent] " + message);
  process.exit(1);
};

function read(file) {
  try {
    return fs.readFileSync(file, "utf8");
  } catch {
    return "";
  }
}

function run(cmd, args, options = {}) {
  return execFileSync(cmd, args, {
    encoding: "utf8",
    stdio: ["ignore", "pipe", "pipe"],
    ...options,
  });
}

function tryRun(cmd, args) {
  try {
    return { ok: true, out: run(cmd, args) };
  } catch (err) {
    return {
      ok: false,
      out: `${err.stdout || ""}${err.stderr || ""}`.trim(),
    };
  }
}

if (!repo) {
  log("missing GITHUB_REPOSITORY; nothing to do");
  process.exit(0);
}
if (!dryRun && !token) {
  log("missing GITHUB_TOKEN; cannot open a pull request, skipping");
  process.exit(0);
}

// One PR per day is enough. Skip only when today's branch already has an open
// PR; a leftover branch without one (for example after a failed gh call) is
// removed so the run can repair itself.
const existing = tryRun("git", ["ls-remote", "--heads", "origin", branch]);
if (existing.ok && existing.out.trim() !== "") {
  const listed = tryRun("gh", [
    "pr", "list", "--repo", repo, "--head", branch, "--state", "open", "--json", "number",
  ]);
  let open = false;
  try {
    open = listed.ok && JSON.parse(listed.out).length > 0;
  } catch {
    open = false;
  }
  if (open) {
    log(`branch ${branch} already has an open PR; skipping today's run`);
    process.exit(0);
  }
  log(`stale branch ${branch} without a PR; removing`);
  tryRun("git", ["push", "origin", "--delete", branch]);
}

const todo = read("TODO.md").slice(0, 4000);
const roadmap = read("ROADMAP.md").slice(0, 1500);
const agents = read("AGENTS.md").slice(0, 3000);
const progress = read("PROGRESS.md").slice(0, 1200);
const tree = tryRun("git", ["ls-files"]).out
  .split("\n")
  .filter((p) => p.startsWith("internal/") || p.startsWith("tests/"))
  .slice(0, 80)
  .join("\n");

const apiCheatSheet = `
Public simulation API (package github.com/hesamkharazmi/voidstrike/internal/core):

  w := core.NewWorld(seed)          // deterministic world
  w.Reset()                         // fresh run, same seed
  w.Waves.StartNext(w)              // begin the next wave immediately
  w.Update(core.FixedStep, core.Input{
      Move: core.V(1, 0), Aim: core.V(640, 200),
      Fire: true, Dash: true, Special: true, SwitchWeapon: 1,
  })
  w.Player.Pos, .Health, .MaxHealth, .Energy, .MaxEnergy, .Shield, .MaxShield,
  w.Player.DashTimer, .Invuln, .Unlocked [3]bool, .Weapon, .WeaponLevel [3]int
  w.Score.Total, .Combo, .ComboTimer, .Best, .Kills, .Multiplier()
  w.Stats.Kills, .Shots, .Hits, .Accuracy(), .Time
  w.Enemies.Live() []*core.Enemy, .Len()   // there is NO .All()
  w.Bullets.Live(), .Len(); w.Particles.Live(); w.Powerups.Live()
  w.Waves.Wave int, .Phase core.WavePhase, .Timer float64,
  w.Waves.SpawnQueue []core.SpawnOrder, .BossActive bool
  core.WaveIntermission, core.WaveSpawning, core.WaveFighting
  core.SpawnEnemy(w, core.EnemyDrone, core.V(400,200), core.V(400,200), 1)
  w.DamageEnemy(e, 999)
  w.BossActive(), w.BossHealthFraction()
  core.V(x,y) Vec2, core.FixedStep (1.0/60), core.ScreenWidth/Height

Storage API (package github.com/hesamkharazmi/voidstrike/internal/storage):
  type Data struct { Settings Settings; Scores []ScoreEntry; LastRun int64 }
  type Settings struct { Music, SFX float64; Shake, AutoFire bool }
  type ScoreEntry struct { Name string; Score int64; Wave int; Date string }
  DefaultSettings() Settings; sanitize(Data) Data (unexported, same package)
  Store.Qualifies(int64) bool; Store.AddScore(ScoreEntry) int; Store.Best() int64

Tests must be deterministic: no time.Sleep, no real clock, no goroutines, no
network. Prefer a test in package tests (external API) over package core.
Only use methods listed above; if unsure, keep the test to World.Update plus
fields that are definitely public.
`;

const systemPrompt = `You are the scheduled maintainer for VoidStrike, a Go + Ebitengine
neon space shooter. You work in small, safe increments.

Hard rules:
- Never modify gameplay source code. You may only add one Go test file under
  tests/ (preferred) or internal/core/ or internal/storage/, or one short
  Markdown file under docs/.
- Never mark TODO items as complete unless the change actually implements them.
- Tests must compile against the public API, be deterministic and finish fast.
- No secrets, no network, no os/exec, no build tags, no cgo.
- Do not return {"skip": true} just because the top TODO item is manual; look
  for a testable item lower in the list and advance that instead.
- Only skip when no allowed, genuinely useful change exists.

Return ONLY a JSON object with this shape:
{
  "skip": false,
  "task": "short imperative task title",
  "summary": "2-3 sentences explaining the change",
  "files": [
    {"path": "tests/example_test.go", "content": "package tests\\n..."}
  ]
}
Use at most two files. Paths must match one of:
  tests/<name>_test.go
  internal/core/<name>_test.go
  internal/storage/<name>_test.go
  docs/<name>.md
File content must be complete (no ellipses, no placeholders).`;

const userPrompt = `Repository: ${repo}
Date: ${today}

Current TODO.md:
${todo}

Current ROADMAP.md:
${roadmap}

AGENTS.md rules:
${agents}

Latest PROGRESS.md:
${progress}

Go files:
${tree}

${apiCheatSheet}

Good self-contained candidates (pick one that matches an unchecked TODO):
- internal/storage/fuzz_test.go (package storage): func FuzzX(f *testing.F) that
  json.Unmarshal's arbitrary bytes into Data, returns on error, otherwise calls
  sanitize and asserts Music/SFX stay in [0,1], scores <= maxScores and names
  <= 3 bytes. Add seeds with valid, truncated and unknown-field JSON.
- core: combo decay, multiplier cap, pool reuse, grid query bounds, dash
  i-frames, boss phase transitions, power-up effects.
- tests/: wave determinism, score sanity, autopilot survival.

Prefer a compiling test over skipping. Only return {"skip": true} if no allowed
change is genuinely useful.`;

// Anonymous tiers reject large requests (HTTP 413), so keep a much smaller
// fallback prompt that still carries the rules, the task list and the API.
const userPromptCompact = `Repository: ${repo}
Date: ${today}

TODO.md:
${todo.slice(0, 2200)}

Rules: never edit gameplay code. Add at most one deterministic Go test under
tests/ (package tests), internal/core/ (package core) or internal/storage/
(package storage), or one short docs/*.md note. No secrets, network, os/exec,
cgo or build tags. Do not tick TODO boxes.

A strong option is internal/storage/fuzz_test.go with
func FuzzJSON(f *testing.F): unmarshal arbitrary bytes into Data, return on
error, else call sanitize and assert clamped settings, <= maxScores entries and
<= 3-byte names. Otherwise pick a testable core/tests idea.

${apiCheatSheet}

Return the JSON object described in the system message. Prefer a compiling test
over skipping.`;

let usedProvider = "unknown";

function providerCandidates() {
  const list = [];
  if (process.env.OPENROUTER_API_KEY) {
    list.push({
      name: "openrouter",
      url: "https://openrouter.ai/api/v1/chat/completions",
      key: process.env.OPENROUTER_API_KEY,
      model: modelOverride || "meta-llama/llama-3.3-70b-instruct:free",
      headers: { "HTTP-Referer": `https://github.com/${repo}`, "X-Title": "VoidStrike agent" },
    });
  }
  if (process.env.GROQ_API_KEY) {
    list.push({
      name: "groq",
      url: "https://api.groq.com/openai/v1/chat/completions",
      key: process.env.GROQ_API_KEY,
      model: modelOverride || "llama-3.3-70b-versatile",
    });
  }
  if (process.env.GEMINI_API_KEY) {
    list.push({
      name: "gemini",
      url: "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions",
      key: process.env.GEMINI_API_KEY,
      model: modelOverride || "gemini-2.0-flash",
    });
  }
  if (process.env.GITHUB_MODELS === "1" && token) {
    list.push({
      name: "github-models",
      url: "https://models.github.ai/inference/chat/completions",
      key: token,
      model: modelOverride || "openai/gpt-4o-mini",
    });
  }
  // Keyless, free anonymous tiers. The schedule runs without any repository
  // secret; each provider has its own quota, so try more than one.
  list.push({
    name: "llm7",
    url: "https://api.llm7.io/v1/chat/completions",
    model: modelOverride || "gemma4:31b",
  });
  list.push({
    name: "pollinations",
    url: "https://text.pollinations.ai/openai",
    model: modelOverride || "openai",
  });
  return list;
}

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

async function postModel(provider, prompt, jsonMode = true) {
  const headers = {
    "Content-Type": "application/json",
    Accept: "application/json",
    ...(provider.headers || {}),
  };
  if (provider.key) headers.Authorization = `Bearer ${provider.key}`;
  const body = JSON.stringify({
    model: provider.model,
    temperature: 0.2,
    max_tokens: 2500,
    stream: false,
    referrer: "voidstrike",
    ...(jsonMode ? { response_format: { type: "json_object" } } : {}),
    messages: [
      { role: "system", content: systemPrompt },
      { role: "user", content: prompt },
    ],
  });
  const send = () =>
    fetch(provider.url, {
      method: "POST",
      headers,
      body,
      signal: AbortSignal.timeout(120000),
    });

  let res = await send();
  // The anonymous tier rate-limits bursts; wait once and retry.
  if ((res.status === 402 || res.status === 429) && provider.name === "pollinations") {
    log(`${provider.name} rate limited (HTTP ${res.status}); waiting 25s`);
    await sleep(25000);
    res = await send();
  }
  return res;
}

async function callModel(feedback = "") {
  if (fixture) {
    log("using AGENT_FIXTURE (offline validation; no network)");
    return fixture;
  }
  const suffix = feedback ? `\n\nPrevious attempt feedback:\n${feedback}` : "";
  for (const provider of providerCandidates()) {
    for (const prompt of [userPrompt, userPromptCompact]) {
      try {
        let res = await postModel(provider, prompt + suffix);
        if ((res.status === 400 || res.status === 422) && provider.name !== "pollinations") {
          log(`${provider.name} rejected JSON mode (HTTP ${res.status}); retrying plain`);
          res = await postModel(provider, prompt + suffix, false);
        }

        const type = res.headers.get("content-type") || "";
        if (res.status === 413 && prompt === userPrompt) {
          log(`${provider.name} rejected the full prompt (HTTP 413); retrying compact`);
          continue;
        }
        if (!res.ok) {
          log(`${provider.name} unavailable (HTTP ${res.status}); trying next`);
          break;
        }
        if (!type.includes("json")) {
          const text = await res.text();
          log(`${provider.name} returned ${type || "unknown"}: ${text.slice(0, 120)}; trying next`);
          break;
        }
        const payload = await res.json();
        const content = payload?.choices?.[0]?.message?.content;
        if (typeof content !== "string" || content.trim() === "") {
          log(`${provider.name} returned no content; trying next`);
          break;
        }
        usedProvider = `${provider.name}/${provider.model}`;
        log(`using ${usedProvider}`);
        return content;
      } catch (err) {
        log(`${provider.name} request failed: ${err.message}; trying next`);
        break;
      }
    }
  }
  return null;
}

function parseJSON(text) {
  const trimmed = text.trim().replace(/^```(?:json)?/i, "").replace(/```$/, "").trim();
  const start = trimmed.indexOf("{");
  const end = trimmed.lastIndexOf("}");
  if (start === -1 || end <= start) return null;
  try {
    return JSON.parse(trimmed.slice(start, end + 1));
  } catch {
    return null;
  }
}

const allowedPath = (p) =>
  /^tests\/[a-z0-9_]+_test\.go$/.test(p) ||
  /^internal\/core\/[a-z0-9_]+_test\.go$/.test(p) ||
  /^internal\/storage\/[a-z0-9_]+_test\.go$/.test(p) ||
  /^docs\/[a-z0-9_-]+\.md$/.test(p);

const banned = /(ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|AKIA[0-9A-Z]{16}|BEGIN (RSA|OPENSSH|EC) PRIVATE KEY|os\/exec|net\/http|syscall)/;

function validate(obj) {
  if (!obj || typeof obj !== "object") return "response is not a JSON object";
  if (obj.skip) return null;
  if (typeof obj.task !== "string" || obj.task.trim().length < 4) return "missing task";
  if (typeof obj.summary !== "string" || obj.summary.trim().length < 10) return "missing summary";
  if (!Array.isArray(obj.files) || obj.files.length < 1 || obj.files.length > 2) {
    return "files must contain 1-2 entries";
  }
  let total = 0;
  for (const file of obj.files) {
    if (!file || typeof file.path !== "string" || !allowedPath(file.path)) {
      return `path not allowed: ${file?.path}`;
    }
    const tracked = tryRun("git", ["ls-files", "--error-unmatch", file.path]);
    if (tracked.ok) return `${file.path} already exists; choose a new filename`;
    if (typeof file.content !== "string" || file.content.length < 120) {
      return `content too short: ${file.path}`;
    }
    total += file.content.length;
    if (total > 80000) return "generated files too large";
    if (banned.test(file.content)) return `banned content in ${file.path}`;
    if (file.path.endsWith("_test.go")) {
      const wantPkg = file.path.startsWith("internal/core/")
        ? "package core"
        : file.path.startsWith("internal/storage/")
          ? "package storage"
          : "package tests";
      if (!file.content.includes(wantPkg)) return `${file.path} must use ${wantPkg}`;
      if (!/func (Test|Fuzz)[A-Z][A-Za-z0-9_]*\(/.test(file.content)) {
        return `${file.path} has no Test or Fuzz function`;
      }
    }
  }
  return null;
}

function restore(paths) {
  for (const p of paths) {
    const tracked = tryRun("git", ["ls-files", "--error-unmatch", p]);
    if (tracked.ok) {
      tryRun("git", ["checkout", "--", p]);
    } else {
      fs.rmSync(p, { force: true });
    }
  }
}

function applyAndValidate(obj) {
  const changed = [];
  for (const file of obj.files) {
    fs.mkdirSync(path.dirname(file.path), { recursive: true });
    const content = file.content.replace(/\r\n/g, "\n");
    fs.writeFileSync(file.path, content);
    changed.push(file.path);
    log(`wrote ${file.path} (${content.length} bytes)`);
  }

  const goFiles = changed.filter((p) => p.endsWith(".go"));
  if (goFiles.length === 0) return { changed, error: "" };

  const fmt = tryRun("gofmt", ["-w", ...goFiles]);
  if (!fmt.ok) return { changed, error: `gofmt failed:\n${fmt.out}` };

  const vet = tryRun("go", ["vet", "./internal/core/...", "./internal/storage/...", "./tests/..."]);
  if (!vet.ok) return { changed, error: `go vet failed:\n${vet.out}` };

  const test = tryRun("go", [
    "test", "-count=1", "./internal/core/", "./internal/storage/", "./tests/",
  ]);
  if (!test.ok) return { changed, error: `go test failed:\n${test.out}` };

  log("go test passed");
  return { changed, error: "" };
}

let accepted = null;
let feedback = "";
for (let attempt = 0; attempt < 2 && !accepted; attempt++) {
  if (attempt > 0) log("retrying with validation feedback");
  let raw;
  try {
    raw = await callModel(feedback);
  } catch (err) {
    log(`model request failed: ${err.message}; skipping`);
    process.exit(0);
  }
  if (raw === null) process.exit(0);

  const obj = parseJSON(raw);
  const problem = validate(obj);
  if (problem) {
    log(`discarding model output: ${problem}`);
    if (obj?.skip) {
      log(`model skipped: ${obj.reason || "no reason given"}`);
      process.exit(0);
    }
    feedback = `The response was rejected: ${problem}. Return the full JSON object again.`;
    continue;
  }

  log(`task: ${obj.task}`);
  log(`summary: ${obj.summary}`);

  const result = applyAndValidate(obj);
  if (result.error) {
    log(result.error);
    restore(result.changed);
    feedback = `The change failed validation:\n${result.error}\nFix it and return the complete JSON again. Only assert public fields; prefer a docs note if a test cannot be made to pass.`;
    continue;
  }
  accepted = { obj, changed: result.changed };
}

if (!accepted) {
  log("no valid change after retries; skipping");
  process.exit(0);
}

const { obj, changed } = accepted;

// The agent also records its work in the progress log, as required by AGENTS.md.
{
  const progressPath = "PROGRESS.md";
  const marker = "# Progress log\n";
  const current = read(progressPath);
  const entry =
    `\n## ${today} — agent: ${obj.task}\n\n` +
    `- ${obj.summary}\n` +
    `- Files: ${changed.map((p) => "`" + p + "`").join(", ")}\n` +
    "- Validation: gofmt, go vet and display-independent tests passed; CI builds WASM.\n";
  const updated = current.startsWith(marker)
    ? marker + entry + current.slice(marker.length)
    : current + entry;
  fs.writeFileSync(progressPath, updated);
  changed.push(progressPath);
  log(`updated ${progressPath}`);
}

const status = tryRun("git", ["status", "--porcelain"]);
if (!status.ok || status.out.trim() === "") {
  log("no diff produced; skipping");
  restore(changed);
  process.exit(0);
}

if (dryRun) {
  log("dry run: diff follows");
  console.log(tryRun("git", ["diff", "--stat"]).out);
  console.log(tryRun("git", ["diff"]).out);
  restore(changed);
  log("dry run complete; tree restored");
  process.exit(0);
}

try {
  run("git", ["config", "user.name", "voidstrike-agent"]);
  run("git", ["config", "user.email", "41898282+github-actions[bot]@users.noreply.github.com"]);
  run("git", ["checkout", "-b", branch]);
  run("git", ["add", ...changed]);
  const title = `agent: ${obj.task}`.slice(0, 72);
  run("git", ["commit", "-m", title]);
  run("git", ["push", "origin", branch]);
} catch (err) {
  log(`git step failed: ${err.message}`);
  process.exit(1);
}

const bodyFile = path.join(os.tmpdir(), `voidstrike-agent-${today}.md`);
fs.writeFileSync(
  bodyFile,
  `## ${obj.task}

${obj.summary}

### Files
${changed.map((p) => `- \`${p}\``).join("\n")}

### Validation
- \`gofmt\`
- \`go vet ./internal/core/... ./internal/storage/... ./tests/...\`
- \`go test -count=1 ./internal/core/ ./internal/storage/ ./tests/\`

Generated by the scheduled VoidStrike agent using \`${usedProvider}\`.
This PR is never auto-merged; a human must review it.
`
);

try {
  const pr = tryRun("gh", [
    "pr", "create",
    "--repo", repo,
    "--base", "main",
    "--head", branch,
    "--title", `agent: ${obj.task}`,
    "--body-file", bodyFile,
  ]);
  if (!pr.ok) {
    log(`gh pr create failed:\n${pr.out}`);
    // Do not leave a branch behind that would block tomorrow's run.
    tryRun("git", ["push", "origin", "--delete", branch]);
    process.exit(1);
  }
  log(`opened PR: ${pr.out.trim()}`);
} catch (err) {
  log(`PR step failed: ${err.message}`);
  process.exit(1);
}

log("done");
