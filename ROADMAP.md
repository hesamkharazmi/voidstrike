# Roadmap

VoidStrike is developed in small, playable increments. Dates are intentions, not
promises; the daily autonomous agent picks one scoped item at a time from
`TODO.md` and must keep the build green.

## v0.1 — Playable core (current)

- [x] Deterministic simulation: player, four enemy types, boss, waves.
- [x] Three weapons with levels, dash, nova, shields and power-ups.
- [x] Combo scoring, run stats, local top-10 table.
- [x] Procedural neon renderer, HUD, menus, pause, game over.
- [x] Runtime-synthesised SFX and music, mute and volume settings.
- [x] WASM build and static web shell.
- [x] Unit, integration and benchmark tests.

## v0.2 — Ship it

- [x] Visual QA of every screen (settings, scores, name entry, game over).
- [x] Fix any layout or input issues found in QA.
- [x] CI: gofmt, vet, tests and WASM build on every push/PR.
- [x] GitHub Pages deployment with a stable live URL.
- [x] README screenshots and demo link.
- [ ] Audio mix pass by ear; verify mute/volume persistence.

## v0.3 — Feel and content

- [ ] Boss encounter tuning and a second capital-ship pattern.
- [ ] More wave formations and elite variants.
- [ ] Weapon evolution feedback (level-up flourish, distinct shot audio).
- [ ] Accessibility: reduced shake/flash options, larger HUD scale.
- [ ] Gamepad support (Ebitengine input mapping).
- [ ] Mobile/touch experiment behind a flag (not a launch requirement).

## v0.4 — Automation and community

- [x] Daily autonomous agent workflow with guardrails and free keyless models.
- [x] Agent opens one reviewed PR per day; never pushes to `main` directly
  (first PR #1 merged).
- [ ] Issue templates and a short contributing guide.
- [ ] Automated screenshot capture in CI for visual diffs.

## v1.0 — Polished release

- [ ] Stable save format and migration.
- [ ] Full playthrough balance pass (waves 1–20).
- [ ] Performance budget verified on low-end hardware.
- [ ] Release build, changelog, and tagged version.

## Non-goals

- Paid assets, services or telemetry.
- Accounts, cloud saves or online multiplayer.
- A level editor or mod SDK in the 1.0 timeframe.
