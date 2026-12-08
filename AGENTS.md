# AGENTS.md

Instructions for AI agents (including the scheduled daily agent) working on
VoidStrike. Read this file, `ROADMAP.md`, `TODO.md`, `PROGRESS.md` and
`CHECKPOINT.md` before changing anything.

## Mission

Keep VoidStrike a polished, playable, open-source neon space shooter. Prefer
small, verifiable improvements over large speculative rewrites.

## Hard rules

1. **Never commit secrets.** No tokens, `.env` files, credentials or personal
   data. The scheduled agent uses keyless free tiers by default (llm7, then
   Pollinations); optional free provider keys (`OPENROUTER_API_KEY`,
   `GROQ_API_KEY`, `GEMINI_API_KEY`) live only in repository secrets.
2. **`internal/core` must not import Ebitengine.** The simulation stays
   deterministic and headlessly testable.
3. **No paid or third-party assets.** All art, fonts and audio must be
   procedural, embedded Go fonts, or original code.
4. **Keep the build green.** Before proposing a change run:
   ```bash
   gofmt -w .
   go vet ./internal/core/... ./internal/storage/... ./tests/...
   go test ./internal/core/ ./internal/storage/ ./tests/
   make wasm
   ```
5. **Do not push to `main` directly.** Work on a branch and open a pull request.
   The scheduled agent must never merge its own PR.
6. **One focused change per PR.** No drive-by refactors, dependency upgrades or
   formatting sweeps unrelated to the task.
7. **Do not delete or rewrite user work** unless the task explicitly requires
   it. Investigate unfamiliar files first.
8. **Preserve the save format** (`voidstrike.save.v1`) or add a migration.
9. **Respect the input contract:** gameplay logic reads `core.Input`, never
   Ebitengine input directly.
10. **Document behaviour changes** in `PROGRESS.md` and, when relevant,
    `ROADMAP.md`/`TODO.md`.

## Repository map

- `internal/core` — simulation; tests and benchmarks live beside it.
- `internal/render` — drawing only; may read the world but not mutate gameplay.
- `internal/audio` — procedural synthesis; event-to-sound mapping is in `app`.
- `internal/storage` — persistence with platform-specific backends.
- `internal/app` — scenes, input mapping, menus, settings, score flow.
- `cmd/game` — process entry point.
- `web` — static host page; `game.wasm` and `wasm_exec.js` are generated and
  git-ignored.
- `tests` — cross-package gameplay/determinism tests.

## Validation

- Display-independent: `make test`, `make vet`, `make fmt-check`, `make bench`.
- WASM: `make wasm` (requires Go's `wasm_exec.js` in `GOROOT`).
- Browser smoke test (when Playwright is available): serve `web/` and confirm
  the canvas boots, a run starts, and pause works. Use keyboard `Enter` rather
  than synthetic mouse clicks in slow headless environments.
- Native builds need X11/OpenGL headers and are validated in CI, not on machines
  without them.

## Style

- Idiomatic Go, `gofmt`, tabs, doc comments on exported identifiers.
- Keep simulation code allocation-light: reuse pools, avoid per-frame maps.
- Delta-time logic only; never assume a fixed frame rate in gameplay maths.
- Neon palette lives in `internal/render/render.go`; use existing helpers
  (`Fade`, `DrawGlow`, `Panel`, `Text`) instead of ad-hoc colors.
- Menu/HUD coordinates target the 1280×720 logical space.

## Daily agent contract

The scheduled workflow (`.github/workflows/daily-agent.yml`) runs
`.github/scripts/daily-agent.mjs` once per day:

1. Reads `ROADMAP.md`, `TODO.md`, `PROGRESS.md`, `AGENTS.md` and the repo tree.
2. Calls a free model. Default: keyless free tiers tried in order — llm7
   (`gemma4:31b`) then Pollinations (compact prompt on HTTP 413, one backoff on
   402/429). Optional keyed providers take precedence when configured:
   OpenRouter, Groq or Gemini free tiers. GitHub Models is opt-in
   (`GITHUB_MODELS=1`) because the public endpoint currently returns a
   placeholder response.
3. The model must return strict JSON describing one small task.
4. The script applies only guardrailed changes (a new Go test, or a short design
   note under `docs/`), runs `gofmt`, vet and tests. Only new paths are accepted;
   an existing file is rejected so user work cannot be overwritten.
5. If validation fails, it feeds the error back to the model once and retries.
   If the retry still fails, it discards the change and exits successfully with a
   log — never opens a broken PR.
6. The anonymous tier can reject large prompts (HTTP 413) or burst requests
   (HTTP 402/429); the script falls back to a compact prompt and waits once
   before retrying. If every provider is unavailable, it exits 0 with a notice;
   it must not fail the schedule or spam issues.
7. On success it appends a dated entry to `PROGRESS.md`, pushes an
   `agent/daily-*` branch and opens one PR with the model summary, test results
   and a link to the task in `TODO.md`.

Humans review and merge. The agent never force-pushes, never touches `main`,
and never modifies workflows, secrets or this file without explicit human
instruction.

### Operating the schedule

- **Pause:** disable the workflow from the Actions tab (select *Daily maintenance
  agent* → *…* → *Disable workflow*) or comment out the `schedule` trigger. The
  manual `workflow_dispatch` trigger stays available for one-off runs.
- **Dry run:** Actions → *Daily maintenance agent* → *Run workflow*, enable
  `dry_run`. It validates the generated change, prints the diff and restores the
  tree; nothing is pushed. For offline validation without a provider, run the
  script with `AGENT_FIXTURE='<json response>'`; it exercises the same
  validation and progress logging, then restores the tree.
- **Review a PR:** read the summary and file list, confirm the diff only touches
  `tests/`, `internal/core/*_test.go` or `docs/`, then let CI pass. Merge only if
  the change is genuinely useful; close it otherwise.
- **Stuck PR:** a leftover `agent/daily-<date>` branch makes the next run skip,
  so close the PR and delete its branch to resume. The script also removes a
  stale branch automatically when no open PR exists.
- **PR CI:** a PR opened with the workflow's `GITHUB_TOKEN` is held at
  `action_required`; a maintainer approves the first run. To let CI run
  automatically, add a fine-grained `AGENT_PAT` secret with contents and
  pull-requests write access; the workflow uses it for checkout, push and PR
  creation.
- **Change model:** set a repository variable `AGENT_MODEL` or add a free
  provider key (`OPENROUTER_API_KEY`, `GROQ_API_KEY`, `GEMINI_API_KEY`) as a
  secret. No key is required for the default keyless provider.
