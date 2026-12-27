# Pinned default farm strategy and delevel walk recovery (2026-12-27)

- Scope: root default launcher, pinned cell deleveling, guard walk recovery.
- Issue: #0 (no GitHub issue claimed).
- Branch: `feature/farm-efficiency-acceptance`.

## Problem

Make the best farm-efficiency matrix strategy the default launch of the
repository (three solo elven fighters on cells 190, 193 and 229 at farm
level 18) and make the high-level live accounts (`test1` level 24,
`test2` level 24, `test3` level 27) hold their pins and delevel toward
18. On the live stack `test3` appeared stuck in `phase=delevel` near
`(21095, 49968)` after logging `no npc route to 42971 51372`.

## Root cause

Three separate defects combined:

1. The pinned trigger only read the anchored median, while the picker
   cleared outleveled cells and `delevelHasHigherGround` preferred a
   higher ground; a pinned high-level bot either left the pin or never
   deleveled to the configured level.
2. `tickDelevel` re-planned only when `waypoints == nil`. A pocket
   escape or partial corridor finished its short corridor (`wpIndex`
   past the end), `walkTownWaypoints` returned true, and the guard
   fight branch found no npc in the knownlist. The fallback then sent
   an uncapped raw `WalkTo` toward the guard spawn every second with no
   re-plan or stuck gate, leaving the character frozen for up to the
   60 minute delevel timeout.
3. The pinned trigger fired off the cell (login at a guard post) but
   `startDelevel` returned early on the empty live median and
   `tickErrands` still called `tickDelevel`: the zero `tripStart` made
   `now.Sub(tripStart) > delevelTimeout` true immediately, logging
   `delevel aborted: delevel timed out` and arming the 5 minute abort
   wait right after login.

Offline reproduction from the live cell `(21100, 50272)` shows a
one-waypoint pocket route ending at `(21100, 49968)`; from that exit
`RouteApproach` to Starden returns the full 51 waypoint route.

## Fix

- Launch config: `solo`, per-bot `cell` and `farmLevel` validation,
  plan propagation, session wiring, `configs/farm.json` and the root
  `run_default_swarm.bat` pointing at it.
- Hunt: `cellPinnedEligible`, pin hold on death, `SetFarmLevel` target
  override, pinned trigger from any position, and pinned loops skip
  higher-ground relocation.
- Guard walk: a finished segment without a visible guard clears the
  segment and re-plans from the standing cell (`replanDelevelWalk`),
  with the same cell and `maxRePaths` budget aborting to the escalating
  return; the raw far-click fallback is removed. Deaths reset the
  re-path counters.
- `startDelevel` reports whether it started and `tickErrands` consumes
  the tick without calling `tickDelevel` on an early return.

## Verification

- Unit tests: `internal/swarm/hunt/delevel_pin_test.go`,
  `delevel_walk_test.go`, existing delevel/town suites;
  `go build ./...`, `go test ./cmd/swarm ./internal/swarm/hunt
  -count=1`, `go vet`, `task fmt:check`, `task lint:new` (0 issues).
- Live run (3 bots from `configs/farm.json`, 230 s bounded, current
  tree): all three start deleveling immediately at login; `test3`
  starts at `(21100, 50272)`, logs `no npc route`, re-paths once
  (`re-pathing (1 of 3)`), walks continuously and reaches Starden
  (`42971 51376`), provokes the guard and dies; experience drops from
  `2983160` to `2950582` after the first death. No further timeout
  abort or frozen position appears in the session journal
  `logs/session-20261227-061928-24088.jsonl`.
- Limitation recorded: the acceptance top S-grade kit is injectable,
  not purchasable by the live accounts; the default live run maintains
  the top no-grade kit and restocks healing potions through the city
  shopping and potion planner.

## Follow ups

- The live `test1` and `test2` accounts already delevel through the
  same guard loop; no server-side changes were made.
