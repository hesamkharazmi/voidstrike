# TODO

Actionable, ordered work. The daily agent should pick the first unchecked item
that is small enough for one focused PR, unless a higher-priority bug is found.

## Release blockers

- [x] Browser QA: settings screen (adjust + persist + return).
- [x] Browser QA: high scores empty state and populated table.
- [x] Browser QA: game over, callsign entry, retry and main-menu flow.
- [x] Fix any visual/input defects found in the above (callsign typing now uses
  text input; HUD and glow fixes landed earlier).
- [x] Add CI workflow (gofmt, vet, display-independent tests, WASM build).
- [x] Add Pages deploy workflow.
- [x] Enable Pages and verify the live demo from the public URL
  (`https://hesamkharazmi.github.io/voidstrike/`, WASM served as
  `application/wasm`).
- [x] Capture screenshots (menu, combat, game over, scores) into `docs/`.
- [x] Add screenshots and live URL to `README.md`.

## Polish

- [ ] Listen to all SFX/music and rebalance levels; confirm mute and volumes
  persist across reloads.
- [ ] Boss fight balance pass (phase 2/3 pacing and numbers).
- [x] Boss encounter visual check: DREADNOUGHT bar, phase 1 art and bullet
  telegraphs are readable (`docs/screenshot-boss.png`).
- [ ] Add reduced-shake / reduced-flash accessibility settings.
- [x] Verify high-score name entry: typed lower-case letters register and
  display upper-case.
- [ ] Check 16:9, 16:10 and ultrawide letterboxing; HUD safe margins.
- [ ] Add a subtle wave-clear countdown in the HUD during intermission.

## Engineering

- [ ] Add a native CI job that installs X11/GL headers and builds `./cmd/game`.
- [ ] Add `go test -race` to CI for core/storage/tests.
- [ ] Add a benchmark regression threshold (or at least publish numbers).
- [x] Add fuzz test for save-file decoding (`storage`, merged via agent PR #1).
- [ ] Consider splitting `app/menus.go` drawing from update logic.
- [ ] Add `.nojekyll` or artifact config so Pages serves `.wasm` correctly
  (verify MIME type on the live site; boot.js already falls back).

## Autonomy

- [x] Add `AGENTS.md`-driven daily workflow (keyless Pollinations by default,
  optional OpenRouter/Groq/Gemini keys).
- [x] Guardrails: branch-only commits, tests must pass, max diff size, no
  secrets, skip when model unavailable, one PR per day.
- [x] Test the workflow with `workflow_dispatch` and confirm a real PR
  (PR #1, fuzz coverage for save-file decoding; CI passed and it was merged).
- [ ] (Optional) add an `AGENT_PAT` secret so agent PRs trigger CI without a
  maintainer approving the run.
- [x] Document how to pause the schedule and how to review agent PRs (see
  *Operating the schedule* in `AGENTS.md`).
- [x] Record a screenshot of a boss encounter in `docs/`.

## Backlog

- [ ] Gamepad support.
- [ ] Additional boss patterns.
- [ ] Elite enemy variants.
- [ ] Touch controls experiment.
- [ ] Automated screenshot diffing.
