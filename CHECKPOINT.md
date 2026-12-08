# VoidStrike — Checkpoint

**Saved:** 2026-12-08
**Branch:** `main` (clean, pushed)
**Live demo:** https://hesamkharazmi.github.io/voidstrike/
**Repo:** https://github.com/hesamkharazmi/voidstrike

## Status

v0.2 "Ship it" is complete: the game is playable, tested, published on GitHub
Pages, documented, and the daily maintenance agent has opened and merged its
first PR. Remaining work is polish (audio mix by ear, accessibility) rather than
release blockers.

## What exists

### Simulation (`internal/core`, no Ebitengine imports)
- Deterministic 1280×720 world, fixed 1/60 s step, seeded RNG.
- Player: move, aim, dash with i-frames, hull/shield/energy, three weapons ×
  three levels, weapon switching, nova blast.
- Enemies: Drone, Weaver, Charger, Sentinel state machines; three-phase
  Dreadnought boss; procedural waves, boss every fifth wave.
- Bullets, pooled particles/explosions, screen shake, slow motion, five power-up
  types, combo scoring (×8 cap), run stats.
- Spatial hash broad phase; object pools for enemies, bullets, particles and
  power-ups.
- Tests and benchmarks across core, storage and cross-package gameplay.

### Renderer, audio, app, storage
- Procedural neon visuals: starfield, nebulae, additive glow, player/enemy/boss
  art, particles, HUD, boss bar, announcements, crosshair.
- Runtime-synthesised 11 SFX + 16 s synthwave loop; independent music/SFX
  volumes and mute.
- Scenes: menu, playing, paused, game over with callsign entry, settings, high
  scores, flight manual. Settings and top-10 scores persist (JSON file natively,
  `localStorage` in WASM).
- Callsign entry consumes Ebitengine text input (physical key names were
  unreliable in browsers); letters are uppercased.

### Build, CI and deployment
- `make wasm` builds `web/game.wasm` (≈20 MB) and copies `wasm_exec.js`; both are
  generated and git-ignored.
- CI: `gofmt`, `go vet`, unit/integration tests, `-race`, WASM build.
- Pages workflow deploys `web/`; the site serves `game.wasm` as
  `application/wasm`.
- Daily agent (`.github/workflows/daily-agent.yml` +
  `.github/scripts/daily-agent.mjs`) picks one small task, validates it, pushes a
  branch and opens a PR; it never pushes to `main`.

## Verified in a browser (headless Chromium)

- Boot → menu → run → combat → pause → settings → high scores → game over →
  callsign entry → retry/menu.
- Lower-case typed letters appear uppercase in the callsign slots and persist.
- Empty and populated high-score tables survive a reload.
- Boss wave 5 (DREADNOUGHT bar, phase 1, bullet telegraphs) captured into
  `docs/screenshot-boss.png`.
- Live Pages build boots, mounts the canvas, starts a run and pauses.
- Headless SwiftShader is slow: use `keyboard.press("Enter")` for menus and hold
  the mouse to fire; synthetic clicks shorter than a frame can be dropped.

## Daily agent state

- First real PR: #1 "Add fuzz coverage for save-file decoding" — CI passed,
  squash-merged, branch deleted.
- Guardrails: only `tests/`, `internal/core/*_test.go`,
  `internal/storage/*_test.go` and `docs/*.md`; gofmt/vet/test must pass; one
  feedback retry; 413 compact-prompt fallback; 402/429 backoff; skips cleanly
  when providers are unavailable.
- Providers: keyless llm7 (`gemma4:31b`) then Pollinations, with optional
  OpenRouter/Groq/Gemini secrets. GitHub Models is opt-in because the public
  endpoint currently returns a placeholder.
- PRs opened with `GITHUB_TOKEN` are gated at `action_required`; approve the run
  or add a fine-grained `AGENT_PAT` secret so CI runs automatically.

## Known gaps

1. Audio has not been auditioned by ear; rebalance levels and confirm mute and
   volume persistence manually.
2. No reduced-shake / reduced-flash accessibility options yet.
3. Native CI build (installing X11/GL headers) is not in the workflow; native
   execution is unsupported on this machine.
4. No gamepad or touch controls.
5. Screenshot diffing and a benchmark regression threshold are future work.
6. Boss balance beyond phase 1 has not been tuned by playtesting.

## Exact resume instructions

```bash
cd "/home/lenovo/Documents/Default Project/VoidStrike"

gofmt -l .                 # must print nothing
go vet ./internal/core/... ./internal/storage/... ./tests/...
go test -count=1 ./internal/core/ ./internal/storage/ ./tests/
make wasm
make serve                 # http://localhost:8080

git status                 # expect clean
gh run list --limit 5      # CI + Pages should be green
gh pr list --state open    # review any open agent PR
```

## Key APIs / gotchas

- `core.NewWorld(seed)`; `w.Update(core.FixedStep, core.Input{Move, Aim, Fire,
  Dash, Special, SwitchWeapon})`; read `w.Events`, `w.Score`, `w.Player`,
  `w.Waves`.
- `render.New()` must run after Ebitengine's graphics context exists (lazy on the
  first `Update`).
- Text color is applied through `DrawOptions.ColorScale` in `Renderer.Text`.
- `web/game.wasm` and `web/wasm_exec.js` are generated; never commit them.
- Save format key: `voidstrike.save.v1`; preserve it or add a migration.
- Never commit tokens; optional provider keys live only in repository secrets.

## Next priority

1. Audio balance pass (listen to every SFX and the loop; verify persistence).
2. Reduced-shake / reduced-flash accessibility settings.
3. Playtest and tune boss phases 2–3.
4. Optional: add `AGENT_PAT`, then review the next daily PR.
