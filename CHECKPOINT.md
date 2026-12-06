# VoidStrike — Checkpoint

**Saved:** 2026-12-06 (power-outage stop)
**Branch:** `main`
**Status:** Playable in browser; core simulation complete and tested. Packaging/CI/docs/publishing still to finish.

## What this is

VoidStrike is a neon 2D space shooter written in Go with Ebitengine, compiled to
WebAssembly and served as a static site. The simulation (`internal/core`) has no
Ebitengine dependency and is fully testable headlessly. Rendering, audio and the
application shell are separate packages.

## Completed

### Simulation (`internal/core`)
- Deterministic world with seeded RNG, fixed 1280x720 logical space.
- Player movement, aiming, dash (i-frames), hull/shield/energy, three weapons
  (Pulse, Spread, Lance) with three levels each, weapon switching, nova blast.
- Enemy types with state machines: Drone, Weaver, Charger, Sentinel; three-phase
  boss (Dreadnought) with patterns; procedural waves every 5th wave is a boss.
- Bullets, pooled particles/explosions/screen shake, power-ups (repair, shield,
  weapon, energy, overdrive), combo multiplier up to x8, stats/accuracy.
- Spatial hash for bullet-enemy broad phase; object pools for enemies, bullets,
  particles and power-ups.
- Tests: `internal/core/core_test.go`, `internal/core/gameplay_test.go`,
  `internal/core/bench_test.go`, `tests/gameplay_test.go` (long-run autopilot,
  determinism). `go test ./internal/core ./internal/storage ./tests` passes;
  `go test -race` was verified earlier.

### Rendering (`internal/render`)
- `render.go`: palette, embedded Go fonts, procedural glow/nebula/vignette,
  animated starfield + shooting stars, text helpers with real color support.
- `entities.go`: player, enemies, boss, bullets, particles, power-ups, screen
  shake/blit, low-health and hit-flash overlays.
- `hud.go`: score/best, wave/hostile count, combo meter, hull/shield/nova gauges,
  weapon chips, dash/nova panel, boss health bar, announcements, crosshair.
- `ui.go`: panels, menu rows, logo/emblem, stat rows, overlays.
- **Fixed during visual QA:** `Text` never applied its color (all text drew
  opaque white, so multi-pass glow turned large text into blobs). ColorScale is
  now applied; HUD layout was reworked to stop label/bar/value overlap.

### Audio (`internal/audio`)
- Runtime synthesis (no external assets): 11 SFX + looping 16s synthwave track,
  cooldowns, music/SFX volumes, mute.

### Storage (`internal/storage`)
- Settings + top-10 scores. Native JSON save under the user config dir; WASM
  uses `localStorage` key `voidstrike.save.v1`. Unit tests included.

### Application (`internal/app`, `cmd/game`)
- Scenes: menu, playing, paused, game over, settings, high scores, help.
- Keyboard + mouse: WASD/arrows, mouse aim, LMB/Space fire, Shift/RMB dash,
  E nova, 1/2/3 + Q/Tab/wheel weapon select, Esc/P pause, M mute, F fullscreen.
- High-score name entry (3 letters), retry/menu flow, settings persisted.
- Native and WASM entry point with window sizing and fixed 60 TPS.

### Web + build
- `web/index.html`, `web/style.css`, `web/boot.js`, `web/favicon.svg` — polished
  boot overlay; Ebitengine appends its own canvas.
- `Makefile`: `build`, `run`, `test`, `bench`, `fmt-check`, `vet`, `wasm`,
  `serve`, `ci`.
- `GOOS=js GOARCH=wasm go build` succeeds; `make wasm` produces ~20 MB
  `web/game.wasm` (not committed — excluded by `.gitignore`, CI rebuilds it).

## Verified in a real browser

Ran Chromium (Playwright) against `python3 -m http.server` serving `web/`:
- WASM boots, canvas receives WebGL context, boot overlay hides.
- Menu renders correctly (after the text-color fix).
- Run starts, waves spawn, player fires, kills award score, enemy bullets damage
  the player, low-health vignette appears, pause overlay works.
- FPS in headless SwiftShader is low; synthetic Playwright clicks shorter than a
  frame can be dropped (use `keyboard.press("Enter")` or held mouse for tests).

## Unfinished / known issues

1. **Finish visual QA of remaining screens:** settings, high-scores (empty and
   filled), game-over name entry, retry flow. A Playwright script for this was
   running when the machine shut down; screenshots were going to
   `/tmp/voidstrike-tools/`. Re-run it after resuming.
2. **Docs not written yet:** `README.md` (needs screenshots + live demo URL),
   `ARCHITECTURE.md`, `ROADMAP.md`, `TODO.md`, `AGENTS.md`, `PROGRESS.md`.
   `CHECKPOINT.md` (this file) and `LICENSE` are the only docs committed.
3. **CI / GitHub Actions not created:** test+vet+build workflow, Pages deploy
   workflow.
4. **Autonomous daily agent not created:** scheduled workflow + guardrailed Node
   agent using GitHub Models (`https://models.github.ai/inference/chat/completions`,
   `GITHUB_TOKEN` with `models: read`), with graceful degradation.
5. **Repository not yet published at checkpoint time** (created/pushed as part of
   this save; verify with `gh repo view hesamkharazmi/voidstrike`).
6. **GitHub Pages not enabled / URL not recorded.**
7. **README screenshots not captured into the repo** (no `docs/` images yet).
8. **Sound not auditioned by ear** — synthesis compiles and runs; needs a manual
   listen and mix-balance pass.
9. Native build cannot be run on this machine (no X11/GL headers). Validate
   natively in CI or another machine; WASM build is the supported local target.
10. Optional polish: high-score date column, wave-0 HUD (now clamped to `01`),
    boss encounter visual QA, mobile/touch controls (not planned).

## Exact resume instructions

```bash
cd "/home/lenovo/Documents/Default Project/VoidStrike"

# 1. Sanity check
gofmt -l .                 # must print nothing
go vet ./internal/core/... ./internal/storage/... ./tests/...
go test ./internal/core/ ./internal/storage/ ./tests/
make wasm                  # builds web/game.wasm + web/wasm_exec.js

# 2. Serve and inspect
make serve                 # http://localhost:8080

# 3. Browser QA (Playwright is installed in /tmp/voidstrike-tools)
#    Start with Enter rather than a synthetic click; hold the mouse to fire.

# 4. Finish docs + CI + Pages, then:
git add -A && git commit -m "..." && git push
gh repo view hesamkharazmi/voidstrike --web
```

### Key APIs / gotchas

- `core.NewWorld(seed)`, `w.Update(core.FixedStep, core.Input{Aim, Move, Fire,
  Dash, Special, SwitchWeapon})`; read `w.Events`, `w.Score`, `w.Player`,
  `w.Waves`.
- `render.New()` must run after the Ebitengine graphics context exists (it is
  created lazily on the first `Update`).
- Text color is applied via `DrawOptions.ColorScale` inside `Renderer.Text`.
- `web/game.wasm` and `web/wasm_exec.js` are generated; never commit them.
- GitHub account: `hesamkharazmi`; `gh` is authenticated with `repo` and
  `workflow` scopes. Never commit tokens or `.env` files.

## Resume priority order

1. Re-run browser QA for settings / high scores / game over; fix anything broken.
2. Write README (with live URL + screenshots), ARCHITECTURE, ROADMAP, TODO,
   AGENTS, PROGRESS.
3. Add CI (gofmt/vet/test/WASM build) and Pages deploy workflows.
4. Enable Pages, verify the live URL, capture screenshots into `docs/`.
5. Add the daily autonomous workflow + agent, test it manually, then document it.
