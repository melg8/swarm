# Default farm strategy launch and pinned deleveling (status: in progress)

Started 2026-12-27, branch feature/farm-efficiency-acceptance, issue #0.

## Goal

Make the best farm-efficiency strategy the default behavior of the
root `run_default_swarm.bat`: three solo elven fighters with the
top attainable kit and healing potions, each pinned to its own
mid-band cell (elven-hex-190, elven-hex-193, elven-hex-229) at farm
level 18. High-level live accounts (`test1`=24, `test2`=25,
`test3`=27) must hold their pinned cell and delevel toward 18 instead
of degrading to the free economy.

## Context

- Acceptance matrix result: three solo fighters, level 15 to 18,
  pinned mid-band cells, 52k to 77k adena/hour joint per triple, well
  above the 30000 floor. Devlog:
  `docs/devlog/2026-12-27-issue0-farm-efficiency-matrix.md`.
- The acceptance top kit is injectable S-grade gear, not purchasable
  by the live accounts (wallet 2.8M to 3.7M adena). The live accounts
  carry the top no-grade kit that `city_shopping.go` buys and
  maintains; the potion planner restocks 40 healing potions at the
  floor of 8.
- Existing delevel rules conflict with pinned low-band farming at
  high level: `applyPinnedCell` rejects an outleveled cell,
  `delevelHasHigherGround` prefers moving to a higher cell, and
  `delevelTargetFor` targets median + 7 (19 to 21 for medians 12 to
  14).
- This follow-up adds launch config `solo`, per-bot `cell` and
  `farmLevel`, and pin-aware hunt eligibility and deleveling.

## Progress

### 2026-12-27 default strategy wiring

- Launch config: added `solo`, bot `cell` and `farmLevel` with
  validation (single-bot pin, known elven cell, unique pins, farm level
  requires a pin and is at least 10), solo party folding, plan
  propagation into the single-bot and fleet paths, and session wiring
  of `SetCellPin` and `SetFarmLevel`.
- Added `configs/farm.json` (three solo fighters pinned to
  `elven-hex-190`, `elven-hex-193`, `elven-hex-229`, farm level 18) and
  pointed the root `run_default_swarm.bat` at it.
- Hunt: added `cellPinnedEligible`, pin hold on death, pinned delevel
  target override (`SetFarmLevel`), pinned trigger on
  `level - farmLevel >= 2` and disabled higher-ground relocation while
  pinned; unknown or ineligible pins fall back to the free economy.
- Extracted `configureHuntLoop` in `cmd/swarm/session.go` to keep
  `runBot` under the cyclop limit.
- Tests: new `internal/swarm/hunt/delevel_pin_test.go` and new
  `cmd/swarm/launch_config_test.go` cases; `go build ./...`,
  `go test ./cmd/swarm ./internal/swarm/hunt -count=1`,
  `go vet ./cmd/swarm ./internal/swarm/hunt`, `task fmt:check` and
  `task prepush` pass. `task lint:new` reports 0 issues; the remaining
  10 `golangci-lint` findings in the two touched packages are in
  untouched pre-existing code.
- Launcher smoke: `cmd /c run_default_swarm.bat -h` prints usage and
  exits 0.

### 2026-12-27 test3 delevel freeze fix and live check

- Root cause: after a partial pocket-escape corridor ended far from the
  guard post, the delevel walk returned to the guard-fight branch with
  no visible guard and raw-clicked toward the guard spawn every second
  without re-plan or stuck gating. A second defect: the pinned trigger
  fired off the cell while `startDelevel` returned early on the empty
  live median, then `tickDelevel` ran on the zero `tripStart` and
  aborted with `delevel timed out` immediately after login.
- Fix: `tickDelevel` clears a finished segment without a visible guard
  and re-plans from the standing cell (`replanDelevelWalk`), aborting
  on a same-cell re-path or the `maxRePaths` budget; the raw far-click
  fallback is removed. `startDelevel` returns whether it started,
  `tickErrands` skips `tickDelevel` on an early return, and the pinned
  trigger no longer needs a median. `delevel_walk_test.go` and
  `TestPinnedDelevelStartsOffTheCell` cover both cases.
- Docs: `docs/hunting.md` records the guard walk recovery and off-cell
  trigger; devlog `docs/devlog/2026-12-27-issue0-pinned-delevel-stuck.md`.
- Live bounded check (230 s): all three bots start deleveling at once
  (no timeout abort); `test3` starting in the pocket `(21100, 50272)`
  logs `no npc route`, re-paths once, walks to Starden, provokes the
  guard, dies and loses experience (`2983160` to `2950582`). Journal:
  `logs/session-20261227-061928-24088.jsonl`.
- Verification: `task prepush` (0 lint issues), `go build ./...`, hunt
  and cmd tests, `go vet`, `task fmt:check` all pass.

