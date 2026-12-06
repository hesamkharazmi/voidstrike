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

// One PR per day is enough. A leftover branch means the previous PR is still
// under review, so skip instead of stacking changes.
const existing = tryRun("git", ["ls-remote", "--heads", "origin", branch]);
if (existing.ok && existing.out.trim() !== "") {
  log(`branch ${branch} already exists; skipping today's run`);
  process.exit(0);
}

const todo = read("TODO.md").slice(0, 12000);
const roadmap = read("ROADMAP.md").slice(0, 8000);
const agents = read("AGENTS.md").slice(0, 12000);
const progress = read("PROGRESS.md").slice(0, 6000);
const tree = tryRun("git", ["ls-files"]).out
  .split("\n")
  .filter((p) => p.startsWith("internal/") || p.startsWith("tests/"))
  .join("\n");

const apiCheatSheet = `
Public simulation API (package github.com/hesamkharazmi/voidstrike/internal/core):

  w := core.NewWorld(seed)          // deterministic world
  w.Waves.StartNext(w)              // begin wave 1 immediately
  w.Update(core.FixedStep, core.Input{
      Move: core.V(1, 0), Aim: core.V(640, 200),
      Fire: true, Dash: true, Special: true, SwitchWeapon: 1,
  })
  w.Player.Pos, .Health, .MaxHealth, .Energy, .MaxEnergy, .Shield, .MaxShield,
  w.Player.DashTimer, .Invuln, .Unlocked [3]bool, .Weapon, .WeaponLevel [3]int
  w.Score.Total, .Combo, .Multiplier(), .Kills
  w.Stats.Kills, .Shots, .Hits, .Accuracy(), .Time
  w.Enemies.Len(), w.Bullets.Live(), w.Particles.Live(), w.Powerups.Live()
  core.SpawnEnemy(w, core.EnemyDrone, core.V(400,200), core.V(400,200), 1)
  w.DamageEnemy(e, 999)
  w.BossActive(), w.BossHealthFraction()
  core.V(x,y), core.Vec2, core.FixedStep

Tests must be deterministic: no time.Sleep, no real clock, no goroutines, no
network. Prefer a test in package tests (external API) over package core.
`;

const systemPrompt = `You are the scheduled maintainer for VoidStrike, a Go + Ebitengine
neon space shooter. You work in small, safe increments.

Hard rules:
- Never modify gameplay source code. You may only add one Go test file under
  tests/ (preferred) or internal/core/, or one short Markdown file under docs/.
- Never mark TODO items as complete unless the change actually implements them.
- Tests must compile against the public API, be deterministic and finish fast.
- No secrets, no network, no os/exec, no build tags, no cgo.
- If there is no small, genuinely useful change, return {"skip": true, ...}.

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

Pick the first unchecked TODO item that can be advanced by one self-contained
Go test, and write that test. If no test is feasible, write a short, concrete
design note in docs/ for the highest-priority unchecked item. Do not claim work
is done. Keep the response under 6000 tokens.`;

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
  // Keyless, free anonymous tier. Verified working; used as the default so the
  // schedule runs without any repository secret.
  list.push({
    name: "pollinations",
    url: "https://text.pollinations.ai/openai",
    model: modelOverride || "openai",
  });
  return list;
}

async function callModel() {
  for (const provider of providerCandidates()) {
    try {
      const headers = {
        "Content-Type": "application/json",
        Accept: "application/json",
        ...(provider.headers || {}),
      };
      if (provider.key) headers.Authorization = `Bearer ${provider.key}`;

      const res = await fetch(provider.url, {
        method: "POST",
        headers,
        body: JSON.stringify({
          model: provider.model,
          temperature: 0.2,
          max_tokens: 3000,
          stream: false,
          messages: [
            { role: "system", content: systemPrompt },
            { role: "user", content: userPrompt },
          ],
        }),
        signal: AbortSignal.timeout(120000),
      });

      const type = res.headers.get("content-type") || "";
      if (!res.ok) {
        log(`${provider.name} unavailable (HTTP ${res.status}); trying next`);
        continue;
      }
      if (!type.includes("json")) {
        const text = await res.text();
        log(`${provider.name} returned ${type || "unknown"}: ${text.slice(0, 120)}; trying next`);
        continue;
      }
      const payload = await res.json();
      const content = payload?.choices?.[0]?.message?.content;
      if (typeof content !== "string" || content.trim() === "") {
        log(`${provider.name} returned no content; trying next`);
        continue;
      }
      usedProvider = `${provider.name}/${provider.model}`;
      log(`using ${usedProvider}`);
      return content;
    } catch (err) {
      log(`${provider.name} request failed: ${err.message}; trying next`);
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
    if (typeof file.content !== "string" || file.content.length < 120) {
      return `content too short: ${file.path}`;
    }
    total += file.content.length;
    if (total > 80000) return "generated files too large";
    if (banned.test(file.content)) return `banned content in ${file.path}`;
    if (file.path.endsWith("_test.go")) {
      const wantPkg = file.path.startsWith("internal/core/") ? "package core" : "package tests";
      if (!file.content.includes(wantPkg)) return `${file.path} must use ${wantPkg}`;
      if (!/func Test[A-Z][A-Za-z0-9_]*\(/.test(file.content)) {
        return `${file.path} has no Test function`;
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

let raw;
try {
  raw = await callModel();
} catch (err) {
  log(`model request failed: ${err.message}; skipping`);
  process.exit(0);
}
if (raw === null) process.exit(0);

const obj = parseJSON(raw);
const problem = validate(obj);
if (problem) {
  log(`discarding model output: ${problem}`);
  if (obj?.skip) log(`model skipped: ${obj.reason || "no reason given"}`);
  process.exit(0);
}

log(`task: ${obj.task}`);
log(`summary: ${obj.summary}`);

const changed = [];
for (const file of obj.files) {
  fs.mkdirSync(path.dirname(file.path), { recursive: true });
  const content = file.content.replace(/\r\n/g, "\n");
  fs.writeFileSync(file.path, content);
  changed.push(file.path);
  log(`wrote ${file.path} (${content.length} bytes)`);
}

const goFiles = changed.filter((p) => p.endsWith(".go"));
let valid = true;

if (goFiles.length > 0) {
  const fmt = tryRun("gofmt", ["-w", ...goFiles]);
  if (!fmt.ok) {
    log(`gofmt failed: ${fmt.out}`);
    valid = false;
  }
  if (valid) {
    const vet = tryRun("go", ["vet", "./internal/core/...", "./internal/storage/...", "./tests/..."]);
    if (!vet.ok) {
      log(`go vet failed:\n${vet.out}`);
      valid = false;
    }
  }
  if (valid) {
    const test = tryRun("go", [
      "test", "-count=1", "./internal/core/", "./internal/storage/", "./tests/",
    ]);
    if (!test.ok) {
      log(`go test failed:\n${test.out}`);
      valid = false;
    } else {
      log("go test passed");
    }
  }
}

if (!valid) {
  restore(changed);
  log("validation failed; change discarded, no PR created");
  process.exit(0);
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
    process.exit(1);
  }
  log(`opened PR: ${pr.out.trim()}`);
} catch (err) {
  log(`PR step failed: ${err.message}`);
  process.exit(1);
}

log("done");
