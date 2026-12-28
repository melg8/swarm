# The water breath gauge fix (status: complete)

Started 2026-12-28, branch feature/water-breath-repro, issue #0 (no board
issue yet).

## Goal

Fix the bot side of the stale cyan water breath gauge: when a solo elven
fighter leaves the water zone with a stale cached WATER membership, the
server keeps the 90000 ms cyan SetupGauge and the one percent breath
damage active on dry terrain until death. The bot must notice the active
cyan gauge on dry geodata coordinates and force the server to revalidate
the zone, while leaving a genuinely wet character alone.

Acceptance: a live acceptance scenario under 10 minutes reproduces the
stale entry path (low Z move, then a dry ValidatePosition at the dry
station) with the real hunt loop running, sees the cyan gauge clear
without dry breath damage or death, and the existing reproduction/scenario
contracts stay green. The stack is already running and must not be
restarted or modified; the server stays the reference.

## Context

- Reproduction round (completed, archived in
  `docs/progress/archive/2026-12-28-issue0-water-breath-repro.md` and
  `docs/devlog/2026-12-28-issue0-water-breath-repro.md`):
  - `water-breath-repro` (temp89, raw session without the hunt loop)
    passed: low move `(44984,46944,-3848)` started the cyan gauge, a
    dry `ValidatePosition` at `(44984,46944,-2992)` kept it active,
    164 dry breath hits killed the character 253 s after the gauge.
  - Root cause: the C1 water cuboid caches WATER membership;
    `ValidatePosition` inside cached water adopts client Z but never
    revalidates zones; only movement >= 100 3D units from the last
    zone validation, teleport, spawn or `stopMove(loc)` calls
    `revalidateZone`.
  - `MoveToLocation.runImpl` compares target and origin and calls
    `player.stopMove(player.getLocation())` (which calls
    `revalidateZone(true)` and `checkWaterState` -> `stopWaterTask` ->
    `SetupGauge(color 2, 0)`) plus `ActionFailed` when both points are
    identical.
- Server packet handling (`ReadHandler`/`PacketExecutor`) runs packets on
  a worker pool, so the dry `ValidatePosition` and the `MoveToLocation`
  trigger must be separated in time and retried until the cyan gauge
  clears.
- Bot seams inspected:
  - `packets/from_game_server/setup_gauge.go`: 0x85 `[color][current]
    [max]`; currently only `IsBowCycle` (red color 1, max > 0).
  - `connection/game_apply.go` `applySetupGauge` drops cyan gauges.
  - `state` has no breath gauge field or accessor (bow cycle pattern is
    `ApplyShotGauge`/`SelfBowCycle`).
  - `connection/game_move.go` `validatePosition` echo ticker is gated by
    `claimsOwnStream`; explicit recovery needs its own dry
    ValidatePosition send and a same-target move trigger without the
    impossible same-point rejection.
  - `hunt/loop_phase.go` `tickContext` runs death/safety, logout,
    command phase (manual/idle), party, errands, hunt. Recovery belongs
    after logout and before the command phase so manual and idle
    sessions recover too.
  - A recovery trigger MoveToLocation records `move=True` in
    `ApplyRequestSent` and answers `ActionFailed`; the loop must keep
    its own `moveAt` clear so `refusalEvidence()` never latches a false
    refused walk click.
- Prior broad live runs and scratch files under `runs/` stay untouched.

## Progress

### 2026-12-28 03:31 UTC - observe the cyan water breath gauge

Added the cyan (color 2) breath gauge helpers to the SetupGauge parser,
the `BreathGaugeActive`/`BreathGaugeAt`/`BreathGaugeMax` character state,
`ApplyBreathGauge`/`ApplyBreathGaugeAt`, `SelfBreathGauge` and the
connection dispatch in `applySetupGauge`; red bow gauge dispatch stays
unchanged. Unit tests cover the parser, state accessor and 0x85 dispatch
(start 90000 ms, clear 0/0, red gauge untouched).

### 2026-12-28 03:32 UTC - recover the stale dry water breath gauge

Added `GameClient.ValidatePositionAt` (explicit 0x48 without touching
the echo ticker or the claims gate) and `GameClient.StopMoveTrigger`
(same-point mouse MoveToLocation that lands in the server stopMove
zone revalidation; the send is recorded as a non-walk request so the
refusal attribution never pairs its ActionFailed with a walk click).
Added the `hunt.Loop.tickBreathRecovery` hook after death/safety and
logout, ahead of the manual/idle command phase: an active cyan gauge
over dry geodata (navigator `ClosestHeight` >= `pathfind.WaterLevel`)
pushes the dry height and then triggers stopMove on spaced 500 ms /
2 s retry cycles until the gauge clears, consuming the tick and
clearing the stale `moveAt`/`moveStartAt`. Genuine water and a nil
navigator are left alone. Unit tests cover the staged push/trigger,
retry, clear reset, water/nil/error no-ops, tick consumption and the
connection wire packets.

### 2026-12-28 03:33 UTC - add the live fix acceptance scenario

Added `water-breath-fix` (temp99): it repeats the deterministic stale
entry (low move, cyan gauge start, dry ValidatePosition and 1 s hold),
then starts the real `hunt.Loop` in manual idle with the geodata
navigator and observes the clear. The observer now counts same-point
mouse-mode MoveToLocation packets as revalidation triggers. The shared
stale entry script was extracted from `water-breath-repro` so both
scenarios drive the same path. Pass requires the cyan gauge start, at
least one revalidation trigger, a clear on dry ground held through a
4 s stability window, zero breath hits and a live online character.
Unit tests pin the scenario contract, trigger classification and the
observer counter; the whole acceptance package test passes.

### 2026-12-28 06:45 UTC - resolve the dry deck above the tracked bed

The first live `water-breath-fix` run sent no recovery trigger: the
tracker held the low waypoint Z (-3848) after the dry ValidatePosition,
so `ClosestHeight(x, y, -3848)` resolved the underwater bed (-3912,
below `WaterLevel = -3780`) and the recovery treated the stale gauge as
genuine water. The recovery now tries the tracked Z first and falls
back to the surface layer nearest 0 (-2992 at the waypoint station),
still requiring a height at or above `WaterLevel`. A unit test pins the
multilayer cell fallback.

### 2026-12-28 06:45 UTC - wait for the server arrival before the dry push

The second live run cleared the gauge through the recovery trigger
(`triggers=1`, `StopMove` dry at -2992, no damage, alive), but the
acceptance reported `fix-cleared` failed with `reactivated=true`: the
script pushed the dry ValidatePosition while the server movement tick
to the low waypoint was still in flight, so the server transiently
cleared the gauge and then restarted it on the arrival tick. The
observer now records the server self arrival broadcast (same-point
MoveToLocation) and the shared stale entry script waits for it before
sending the dry ValidatePosition. Unit test pins the arrival
classification. The live `water-breath-fix` run then passed all seven
checks in 17.485 s (exit 0, acceptance log
`logs/acceptance/water-breath-fix-20261228-064115-17164-1.log`): dry
start clean, cyan gauge 90000 ms started, one recovery trigger, one
gauge clear on dry ground with no reactivation, zero breath hits and
the character alive online with the tracked gauge cleared.

### 2026-12-28 06:47 UTC - record the water breath fix

Updated `docs/hunting.md` with the bot side recovery rules, the dry
deck fallback, the trigger and retry timing and the three acceptance
scenarios, and added the round record
`docs/devlog/2026-12-28-issue0-water-breath-fix.md`. The live
`water-breath-fix` run passed in 17.485 s on the existing stack and
the progress fragment is archived.

## Status

Complete. Live acceptance `water-breath-fix` passed all seven checks
in 17.485 s on the unmodified stack; the fix is documented and
archived.
