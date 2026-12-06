# VoidStrike — Neon Dogfight Protocol

A polished 2D neon space shooter written in Go with [Ebitengine](https://ebitengine.org/)
and compiled to WebAssembly. Everything — graphics, glow, particles, music and
sound effects — is generated at runtime or drawn procedurally, so the project has
no paid or third-party assets.

> **Status:** playable. The full simulation, renderer, audio, menus and persisted
> high scores are implemented and tested. Web deployment, CI and documentation are
> being finished — see [CHECKPOINT.md](CHECKPOINT.md) for the exact state and
> resume instructions.

## Play locally

```bash
make wasm     # builds web/game.wasm and copies wasm_exec.js
make serve    # http://localhost:8080
```

Native builds (`make run`) require X11/OpenGL development headers.

## Controls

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

Chain kills within four seconds to raise the multiplier up to x8. Every fifth
wave is a capital-ship boss.

## Development

```bash
make test       # display-independent unit + integration tests
make bench      # simulation benchmarks
make ci         # gofmt check + vet + tests + WASM build
```

The simulation lives in `internal/core` and has no Ebitengine dependency, which
keeps it deterministic and headlessly testable. Rendering (`internal/render`),
audio synthesis (`internal/audio`) and persistence (`internal/storage`) are
separate packages; `internal/app` wires scenes and input together.

## License

MIT — see [LICENSE](LICENSE).
