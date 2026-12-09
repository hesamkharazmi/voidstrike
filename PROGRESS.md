# Progress log

## 2026-12-09 — agent: Add a deterministic wave-clear intermission countdown test

- Add external-API coverage for the wave intermission state and its timer, advancing simulation only with fixed steps. This checks the wave-clear countdown behavior without touching gameplay code or claiming the HUD countdown TODO is complete.
- Files: `tests/intermission_test.go`
- Validation: gofmt, go vet and display-independent tests passed; CI builds WASM.

## 2026-12-08 — Graceful WebGL2 failure screen

- A visitor reported `opengl: getContext for webgl2 failed` followed by endless
  `Go program has already exited` errors: Ebitengine needs WebGL2 and the page
  previously had no preflight.
- `web/boot.js` now probes WebGL2 before loading the WASM. If the context is
  unavailable it keeps the boot screen up and shows a neon-styled checklist
  (hardware acceleration, current browser, in-app browser, `chrome://gpu` /
  `about:support`) with a reload button.
- If the engine still exits non-zero after the probe passes, the boot code
  records the exit code, silences the runtime's post-exit `_resume` callbacks
  and shows a renderer-failure message instead of console spam.
- Verified in headless Chromium both ways: normal boot mounts one canvas with no
  console errors, and a forced WebGL2 failure shows the checklist with zero
  `Go program has already exited` messages.

## 2026-12-08 — Callsign fix verified, boss shot, agent hardening

- Verified the high-score callsign fix in headless Chromium: typing `xyz` shows
  `X Y Z` in the entry slots and saving works. The old physical-key-name lookup
  was the bug; text input is reliable.
- Captured the wave-5 DREADNOUGHT encounter (boss bar, phase 1, telegraphs) with
  a temporary QA build that jumped straight to wave 5, then reverted the patch
  and rebuilt the clean WASM. Saved as `docs/screenshot-boss.png` and linked it
  from the README.
- Hardened the daily agent after real runs:
  - compact prompt on HTTP 413, one feedback retry when a generated test fails;
  - 25 s backoff on anonymous-tier 402/429;
  - keyless fallbacks: llm7 `gemma4:31b` then Pollinations;
  - storage tests allowed (`internal/storage/*_test.go`, `Test`/`Fuzz`);
  - JSON mode with a plain-mode retry;
  - stale branches without a PR are removed, and a failed PR deletes its branch;
  - enabled "Allow GitHub Actions to create and approve pull requests" for the
    repository, which was the only reason the first validated PR attempt failed.
- The agent then opened its first real PR (#1, storage fuzz coverage). The diff
  only added `internal/storage/fuzz_test.go`; the test passed, CI passed after
  approving the gated run, and it was squash-merged.
- PR workflows triggered by `GITHUB_TOKEN` are held at `action_required`; the
  workflow now accepts an optional fine-grained `AGENT_PAT` secret so future
  agent PRs run CI without manual approval.
- Added *Operating the schedule* to `AGENTS.md` (pause, dry run, review,
  unblock, CI approval, change model).

## 2026-12-06 — Checkpoint after power outage

**State:** playable browser build, core tested, repository published at
`github.com/hesamkharazmi/voidstrike`.

Completed before the outage:

- Full deterministic core: player, weapons, dash, nova, shields, four enemy
  FSMs, three-phase boss, procedural waves, power-ups, combos, stats.
- Spatial hash, object pools, event stream, screen shake and slow motion.
- Procedural renderer: starfield/nebulae, glow, particles, player/enemy/boss
  art, HUD, boss bar, announcements, crosshair.
- Menus: title, pause, settings, high scores, flight manual, game over with
  callsign entry and retry.
- Runtime audio synthesis (11 SFX + 16 s synthwave loop), mute/volume.
- Native file and WASM `localStorage` persistence with sanitisation.
- WASM build (`make wasm`), boot overlay, static web shell, Makefile.
- Unit/integration/benchmark tests; `go test` and race runs pass.

Visual QA performed in headless Chromium (software WebGL):

- Boot → menu → run → combat → pause verified.
- Found and fixed a renderer bug: text color was never applied, so glow passes
  drew opaque white and large glyphs became blobs.
- Reworked HUD gauges (label/value header above bars) and moved BEST under the
  score; softened glow text.
- Improved enemy-bullet visibility.
- Fixed callsign entry to accept lower-case key names.

Open at checkpoint: settings/scores/game-over QA, CI, Pages, screenshots, docs
and the daily agent. See `CHECKPOINT.md` for exact resume steps.

## 2026-12-06 — Post-checkpoint: QA, CI, Pages, daily agent

- Reinstalled Playwright/Chromium (temporary tooling was cleared by the restart)
  and completed browser QA: settings adjust/save/return, empty high scores,
  combat, pause, death, callsign screen, retry/menu, and reload persistence
  (entry `ACE / 000250 / wave 01` survives a reload).
- Fixed callsign typing: browser physical key names were unreliable, so name
  entry now consumes `ebiten.AppendInputChars` (letters are uppercased).
- Added `ARCHITECTURE.md`, `ROADMAP.md`, `TODO.md`, `PROGRESS.md`, `AGENTS.md`.
- Added CI (gofmt, vet, tests, race, WASM build) and a GitHub Pages workflow.
- Added the guarded daily agent (`.github/scripts/daily-agent.mjs` +
  `daily-agent.yml`). It validates generated tests/docs with gofmt/vet/test and
  only opens a branch/PR; it never pushes to `main`.
- Verified free model access: GitHub Models' public endpoint now returns a
  placeholder `OK`, so it is opt-in only. The keyless Pollinations anonymous
  tier returns real completions and is the default; OpenRouter/Groq/Gemini free
  keys are optional overrides.
- Next: confirm callsign typing in-browser, enable Pages and verify the live
  URL, capture screenshots into `docs/`, and update the README.

## 2026-12-06 — Published demo and docs

- Enabled GitHub Pages with `build_type=workflow`; the deploy workflow publishes
  `web/` and the site answers at `https://hesamkharazmi.github.io/voidstrike/`.
  Verified in headless Chromium: boot overlay hides, canvas mounts, a run starts,
  and `game.wasm` is served with `content-type: application/wasm`.
- CI (gofmt, vet, tests, race, WASM build) and the Pages deploy both pass on
  `main`.
- Captured menu, combat, game-over and high-score screenshots into `docs/` and
  added them plus the live demo link and controls table to `README.md`.
- Confirmed the keyless daily agent in dry-run: it picked the first unchecked
  TODO item and produced a valid docs change without touching gameplay code.

## Next

1. Optional: add `AGENT_PAT` so agent PRs run CI without approval.
2. Manual audio balance pass (levels, mute/volume persistence).
3. Add reduced-shake/reduced-flash accessibility settings.
