# Water breath gauge fix (2026-12-28)

- Scope: bot side recovery of the stale cached water state and the live
  recovery acceptance scenario.
- Issue: #0 (no GitHub issue claimed).
- Branch: `feature/water-breath-repro`.
- Previous round:
  `docs/devlog/2026-12-28-issue0-water-breath-repro.md`.

## Problem

The reproduction round proved that a solo elven fighter entering the
elven water cuboid through a low Z move keeps the 90000 ms cyan water
breath gauge and the one percent dry breath damage on dry terrain until
death, because the server caches WATER membership and
`ValidatePosition` does not revalidate zones. The bot must recover on
its own side without any server changes, leaving a genuinely wet
character alone.

## Root cause

The server revalidates zones only on forced events (spawn, teleport,
`stopMove(loc)`, movement arrival) or after 100 units of 3D movement;
`MoveToLocation.runImpl` calls `player.stopMove(player.getLocation())`
on a same-point mouse request, which forces `revalidateZone(true)` and
`checkWaterState()` -> `stopWaterTask()` ->
`SetupGauge(color 2, 0)`. The bot did not observe the cyan gauge, so
nothing triggered that revalidation after the stale entry. The first
live fix run also exposed a tracker Z issue: after the dry
`ValidatePosition`, the tracker still held the low waypoint Z, so
`ClosestHeight(x, y, -3848)` resolved the underwater bed (-3912) and
the recovery treated the gauge as genuine water; the acceptance
script also raced the still in flight movement arrival, producing a
transient clear/reactivation.

## Fix

- `packets/from_game_server/setup_gauge.go`: cyan color 2
  (`IsBreathGauge`, `IsBreathActive`); state records
  `BreathGaugeActive`/`BreathGaugeAt`/`BreathGaugeMax` and exposes
  `SelfBreathGauge()`; `connection.applySetupGauge` dispatches the cyan
  gauge while keeping the red bow cycle.
- `connection/game_move.go`: `ValidatePositionAt` sends an explicit
  dry height without the claims or echo ticker gates; `StopMoveTrigger`
  sends the same-point mouse `MoveToLocation` and records it as a
  non-walk request so its `ActionFailed` is not attributed to a walk
  click.
- `hunt/breath_recovery.go`: on an active cyan gauge the loop resolves
  the dry deck through the tracked Z with a surface layer nearest 0
  fallback, requires height >= `pathfind.WaterLevel`, pushes the dry
  `ValidatePosition`, then sends the trigger 500 ms later, retrying
  every 2 s until the gauge clears. It clears stale
  `moveAt`/`moveStartAt`, consumes the tick, and no-ops on a nil
  navigator, a failed height lookup or genuinely wet ground. It runs
  after the death/safety/logout stages and before the manual/idle
  command phase, so manual sessions recover too.
- `acceptance`: the `water-breath-fix` scenario (`temp99`) drives the
  deterministic stale entry, starts the real hunt loop in manual idle
  with the geodata navigator and requires a cyan gauge start, a
  revalidation trigger, a dry clear held 4 s, zero breath damage and a
  live online character. The observer counts same-point mouse triggers
  and records the server self arrival broadcast; the shared stale
  script waits for that arrival before the dry `ValidatePosition`.

## Reproduction

`water-breath-fix` starts temp99 dry at `(44584, 46944, -2984)`,
moves to the low waypoint `(44984, 46944, -3848)` to start the cyan
gauge, validates the dry station `(44984, 46944, -2992)` once the
server broadcasts the arrival, holds it every second while the real
hunt loop runs in manual idle with the geodata navigator, and observes
up to 30 s for the clear plus a 4 s stability window. Expected: all
seven checks pass, the recovery logs one trigger and the gauge clears.

## Verification

- Unit tests: `internal/swarm/packets/from_game_server`,
  `internal/swarm/state`, `internal/swarm/connection`,
  `internal/swarm/hunt` (breath recovery including the multilayer dry
  deck fallback), `internal/swarm/acceptance` (scenario contract,
  observer arrival and trigger counters).
- Gate: `go build ./...`, `task fmt`, `golangci-lint run --new`
  (0 issues), affected package tests, `task prepush`.
- Live on the existing Windows stack (no restart, login
  `127.0.0.3:2106`, game `:7777`): the first run failed `fix-trigger`
  on the low tracked Z, the second cleared the gauge but failed
  `fix-cleared` on the arrival race (`reactivated=true`), the third
  passed all seven checks in 17.485 s, exit 0
  (`logs/acceptance/water-breath-fix-20261228-064115-17164-1.log`):
  cyan gauge 90000 ms, `triggers=1`, `clears=1`, no breath hits,
  `StopMove` at `(44984, 46944, -2992)`, character alive online.

## Follow ups

- None required for the stale gauge recovery. A genuine water fight
  still uses the normal breath task and movement; the recovery is
  limited to the cyan gauge over geodata above `pathfind.WaterLevel`.
