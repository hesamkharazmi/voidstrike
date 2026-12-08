# Architecture

VoidStrike is a single Go module compiled either natively (Ebitengine) or to
WebAssembly (`GOOS=js GOARCH=wasm`). The design separates the simulation from
the platform so gameplay can be tested and benchmarked without a display, GPU
or audio device.

```
cmd/game            process entry point, window/run configuration
internal/app        scene graph, input mapping, settings & score flow
internal/render     Ebitengine drawing: world, HUD, menus, effects
internal/audio      runtime synthesis of music and sound effects
internal/storage    settings + high-score persistence (file / localStorage)
internal/core       deterministic simulation (no Ebitengine imports)
tests               cross-package gameplay & determinism tests
web                 static host page, boot loader, generated WASM artifacts
```

## Dependency rule

`internal/core` must never import Ebitengine. Everything that needs a graphics
context lives in `render`, `audio`, `app` or `cmd`. This rule is what makes the
core headlessly testable and keeps the simulation deterministic.

```
app ──▶ core
 │       ▲
 ├──▶ render ──▶ core (read-only view models)
 ├──▶ audio
 └──▶ storage
```

## Simulation core

The world is a fixed logical 1280×720 space. `World.Update(dt, Input)` advances
one step; callers pass `core.FixedStep` (1/60 s). The world never reads the
clock or platform input directly.

- **Entities** — plain structs (`Player`, `Enemy`, `Bullet`, `Particle`,
  `Powerup`) with an `Active` flag.
- **Pools** — `Pool[T]` stores live objects contiguously, recycles dead ones and
  exposes `Live()`, `Len()`, `Compact()`, `Reset()`. Enemies, bullets, particles
  and power-ups all use it, so steady-state play does not allocate per shot.
- **Spatial hash** — `Grid[T]` buckets enemies into 72 px cells. Player bullets
  query only overlapping cells instead of testing every enemy.
- **Enemy FSM** — `EnemyEntering → EnemyCombat → EnemyWindup → EnemyDashing →
  EnemyRecovering`, with per-type combat behaviour (drone drift, weaver sine
  path, charger telegraph, sentinel radial bursts).
- **Boss** — a single enemy with `BossPhase` 1–3; each phase changes movement,
  projectile patterns and cadence.
- **Wave director** — `WaveManager` composes deterministic spawn queues from a
  seed (`Seed + wave*7919`), using budgeted formations. Every fifth wave spawns
  the boss. Clearing a wave awards bonus score and energy.
- **Scoring** — kills within a 4 s window grow a combo; the multiplier is
  `1 + 0.25*combo`, capped at ×8. Stats track shots, hits, kills, damage and
  time for the game-over screen.
- **Effects** — screen shake trauma, hit flashes, slow-motion time scale,
  announcements, floating score text and pooled particles. The renderer reads
  these values; it does not own gameplay state.

`World.Events` is a per-frame list of gameplay events (`Shoot`, `Explosion`,
`Powerup`, `BossWarning`, …). `app` translates them into sounds, keeping audio
policy out of the simulation.

## Application shell

`app.App` implements `ebiten.Game` and owns the scene state machine:

```
menu ⇄ scores / settings / help
  │
  ▼
playing ⇄ paused ──▶ settings
  │
  ▼
game over (name entry) ──▶ retry / menu
```

Input mapping is centralised in `app`; `core.Input` only understands semantic
actions (`Move`, `Aim`, `Fire`, `Dash`, `Special`, `SwitchWeapon`). Rendering
resources are created lazily on the first `Update`, because `render.New` needs
Ebitengine's graphics context.

High-score entry uses a 3-letter callsign, accepts both upper- and lower-case
key names, and persists through `storage.Store`. Settings (music, SFX, shake,
auto-fire, fullscreen) are saved on change/exit.

## Rendering

All visuals are procedural; there are no image or font files to ship except the
embedded Go fonts from `golang.org/x/image`.

- A 1280×720 offscreen `scene` image is composed each frame: background,
  power-ups, enemy bullets, enemies, player, player bullets, particles.
- `PresentBlit` copies it to the screen with screen-shake offset, then applies
  vignette, low-health red pulse, hit flash and game-over tint.
- Glow is a premultiplied radial texture drawn with `BlendLighter`; nebulae are
  three tinted variants scaled up. The starfield is deterministic and scrolls by
  depth.
- HUD and menus draw in screen space with `vector` primitives and `text/v2`.
  `Renderer.Text` applies the requested color through `ColorScale`; glow text is
  a handful of offset passes at low alpha.
- The custom crosshair replaces the OS cursor during play; the cursor is hidden
  only while playing and restored in menus.

## Audio

`internal/audio` synthesises every clip into 16-bit stereo PCM at 44.1 kHz and
wraps it in `ebiten/audio` players. Effects use envelopes, pitch sweeps,
deterministic value noise and soft clipping. The music is a 16-second seamless
synthwave loop (four chords, bass, arpeggio, pad, kick/hat). Per-effect
cooldowns prevent machine-gun stacking; music and SFX volumes are independent
and mute is global.

## Persistence

`internal/storage` defines the save document (settings, top-10 scores, last
seed) and sanitises it on load: values clamped, scores sorted and capped, names
truncated. The platform backend is chosen at build time:

- native: JSON under `os.UserConfigDir()/voidstrike/save.json`;
- wasm: `localStorage["voidstrike.save.v1"]`, guarded with `recover` so private
  browsing or blocked storage degrades to in-memory defaults.

## Web build and deployment

`make wasm` builds `web/game.wasm` with `-trimpath -ldflags="-s -w"` and copies
`wasm_exec.js` from `GOROOT`. `web/boot.js` fetches and instantiates the module,
falling back to `arrayBuffer` when a host does not serve `application/wasm` with
the right MIME type. Ebitengine appends its own full-window canvas; the HTML
overlay only covers loading and failure states.

The WASM binary and `wasm_exec.js` are generated artifacts and are intentionally
git-ignored; CI rebuilds them for every deployment. The static site is published
with GitHub Pages from the workflow artifact.

## Maintenance automation

`.github/workflows/daily-agent.yml` runs `.github/scripts/daily-agent.mjs` once a
day (and on demand). The script reads the roadmap/TODO/progress and asks a free
model for one small change confined to tests or docs. It applies the change,
runs `gofmt`, `go vet` and the display-independent tests, retries once with the
error if validation fails, then pushes an `agent/daily-<date>` branch and opens a
pull request. It never pushes to `main` or merges its own PR. Providers are
keyless free tiers (llm7 then Pollinations) with optional OpenRouter/Groq/Gemini
keys; if none answer, the run exits successfully without touching the repo.

## Testing strategy

- `internal/core/*_test.go` — vectors, pools, spatial grid, scoring, weapons,
  damage, waves, boss phase transitions.
- `internal/storage/storage_test.go` — sorting, capping, clamping, rank.
- `internal/storage/fuzz_test.go` — fuzzes JSON decoding plus sanitisation
  bounds (contributed by the daily agent in PR #1).
- `tests/gameplay_test.go` — long autopilot runs, determinism across two worlds
  with the same seed, nova/dash behaviour and score sanity.
- `internal/core/bench_test.go` — update and collision benchmarks.

Display-independent packages are tested with `make test`; `make ci` adds
`gofmt -l`, `go vet`, and a WASM build. Native execution needs X11/OpenGL
headers, which is why the local workflow targets WASM.

## Extension points

- New enemy: add a `EnemyType`, a spawn cost in `wave.generate`, a combat case in
  `updateCombat`, and a renderer case.
- New weapon: extend `Player` fields, `fireWeapon`, HUD chips and the weapon
  power-up mapping.
- New power-up: add to `PowerupType`, `applyPowerup`, drop weights and the icon
  renderer.
- New scene: add to the `scene` enum, an `update*`/`draw*` pair, and route it in
  `App.Update`/`App.Draw`.
