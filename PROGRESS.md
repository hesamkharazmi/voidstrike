# Progress log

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

1. Confirm the callsign fix in the browser and record the result here.
2. Trigger the daily agent with `workflow_dispatch` and review its first PR.
3. Manual audio balance pass and boss encounter QA.
4. Add reduced-shake/reduced-flash accessibility settings.
