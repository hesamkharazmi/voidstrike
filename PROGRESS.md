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

## Next

1. Reinstall Playwright tooling (temporary `/tmp` was cleared by the restart).
2. Finish visual QA and fix defects.
3. Add CI + Pages and verify the live URL.
4. Capture screenshots into `docs/` and finish README.
5. Add the guarded daily agent workflow and test it via `workflow_dispatch`.
