# VoidStrike — Neon Dogfight Protocol

**[▶ Play in your browser](https://hesamkharazmi.github.io/voidstrike/)**

[![CI](https://github.com/hesamkharazmi/voidstrike/actions/workflows/ci.yml/badge.svg)](https://github.com/hesamkharazmi/voidstrike/actions/workflows/ci.yml)
[![Deploy](https://github.com/hesamkharazmi/voidstrike/actions/workflows/pages.yml/badge.svg)](https://github.com/hesamkharazmi/voidstrike/actions/workflows/pages.yml)
[![Daily agent](https://github.com/hesamkharazmi/voidstrike/actions/workflows/daily-agent.yml/badge.svg)](https://github.com/hesamkharazmi/voidstrike/actions/workflows/daily-agent.yml)

A polished 2D neon space shooter written in Go with [Ebitengine](https://ebitengine.org/)
and compiled to WebAssembly. Everything — ships, glow, particles, explosions,
music and sound effects — is generated at runtime or drawn procedurally, so the
project has no paid or third-party assets.

![VoidStrike title screen](docs/screenshot-menu.png)

## Play

Open the **[live demo](https://hesamkharazmi.github.io/voidstrike/)**. Mouse and
keyboard are required; headphones recommended. Browsers only allow audio after
the first key press or click.

The game needs a browser with **WebGL2** and hardware acceleration enabled. If
WebGL2 is blocked, the page shows a short checklist instead of a blank screen
(enable hardware acceleration, use a current Chrome/Edge/Firefox/Safari, or open
the link in a full browser rather than an in-app one).

| Action | Input |
| --- | --- |
| Move | WASD / arrow keys |
| Aim | Mouse |
| Fire | Left mouse / Space |
| Dash (invulnerable) | Shift / right mouse |
| Nova blast | E (at full energy) |
| Switch weapon | 1 / 2 / 3, Q / Tab, mouse wheel |
| Pause | Esc / P |
| Mute | M |
| Fullscreen | F |

Chain kills within four seconds to raise the score multiplier up to ×8.
Survive escalating procedural waves; every fifth wave is a capital-ship boss.
High scores and settings are stored locally in your browser.

## Screenshots

| Combat | Boss encounter |
| --- | --- |
| ![Combat](docs/screenshot-combat.png) | ![Boss](docs/screenshot-boss.png) |

| High scores | Game over |
| --- | --- |
| ![High scores](docs/screenshot-scores.png) | ![Game over](docs/screenshot-gameover.png) |

## Features

- Deterministic, Ebitengine-free simulation: four enemy types with state
  machines, a three-phase boss, procedural wave director and boss every fifth
  wave.
- Three weapons with three levels each, dash with i-frames, shields, nova
  blast, five power-up types, combo scoring and run stats.
- Procedural neon renderer: starfield, nebulae, additive glow, particles,
  screen shake, slow motion, hit flashes, low-health warning and a custom HUD.
- Fully synthesised audio: 11 effects plus a looping synthwave track, with
  independent music/SFX volumes and mute.
- Menus, settings, pause, flight manual, local top-10 leaderboard with callsign
  entry, and game-over/retry flow.
- Object pools, spatial-hash broad phase and benchmarks; unit, integration and
  determinism tests.

## Development

```bash
make wasm     # builds web/game.wasm and copies wasm_exec.js
make serve    # http://localhost:8080
make test     # display-independent unit + integration tests
make bench    # simulation benchmarks
make ci       # gofmt check + vet + tests + WASM build
```

Native builds (`make run`) require X11/OpenGL development headers. The
simulation in `internal/core` has no Ebitengine dependency, so it runs and tests
headlessly; rendering, audio and persistence are separate packages.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the design, [ROADMAP.md](ROADMAP.md)
for direction, and [AGENTS.md](AGENTS.md) for the autonomous maintenance rules.

A scheduled agent proposes one small, validated change per day as a pull request
(never directly to `main`); it runs gofmt, vet and tests before pushing, and a
human reviews the result. See `.github/scripts/daily-agent.mjs`.

## Deployment

Pushes to `main` run CI (format, vet, tests, race, WASM build) and deploy the
static site to GitHub Pages from the generated `web/` directory. The WASM binary
is built in CI and is not committed.

## License

MIT — see [LICENSE](LICENSE).
