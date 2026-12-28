# Water breath gauge reproduction (2026-12-28)

- Scope: water breath observation acceptance, broad live matrix and the
  minimal deterministic reproduction.
- Issue: #0 (no GitHub issue claimed).
- Branch: `feature/water-breath-repro`.

## Problem

The default launcher (`run_default_swarm.bat` with
`configs/farm.json`) showed solo elven fighters leaving the elven
village with a cyan water breath gauge: the gauge never cleared at dry
coordinates and the periodic one percent breath damage killed them.
The round delivers a broad live scenario (up to 100 characters in
varied states and paths around the elven village, bounded under ten
minutes) confirming the cause, and a minimal deterministic reproducing
scenario with an explicit pass/fail contract. The server is the
reference and stays untouched.

## Root cause

The bytes and the server source agree: the weather is dry, but the
server keeps the character inside the cached water zone.

- The C1 water zone `21_19_water1` (`water.xml:784`) covers the elven
  region box x `[32768, 60672)`, y `[32767, 65535)`, z
  `[-4780, -3780]`; the upper x and y bounds are exclusive
  (`Rectangle.contains`), the z bounds inclusive. `General.ini`
  enables `AllowWater`.
- `Player.revalidateZone(force)` revalidates the zones only when
  forced (spawn, teleport, `stopMove` at a location, `EnterWorld`,
  `onTeleported`, movement arrival) or when the 3D distance from the
  last validation reached 100 units. It calls `checkWaterState()`:
  inside the cached water zone `startWaterTask()` sends
  `SetupGauge(objectId, 2, 60000 * BREATH / 100)` - 90000 ms for the
  elven fighter base breath 150 - and schedules `WaterTask` at the
  gauge time stepping every second. `WaterTask` deals
  `max(1, maxHp / 100)` damage with SystemMessage 297; outside water
  `stopWaterTask()` cancels the task and sends `SetupGauge(2, 0)`.
- The stale state has three server doors that keep the cached zone:
  `ValidatePosition.runImpl` never calls `revalidateZone` or
  `checkWaterState`, and inside water it keeps the server x/y while
  adopting the client z (`setXYZ(realX, realY, _z)`); the movement
  tick uses `super.setXYZ` and bypasses the region zone update;
  `MoveToLocation` to the same two dimensional point cancels with
  `ActionFailed` (`distance < 1`).
- Consequently a character that enters the water zone by a low z
  spawn (dry x/y in the cuboid box, z `-3848`) or by a low z move
  into the cuboid (at least 100 units horizontally so the click is
  accepted) latches the water state. Reporting the dry terrain z
  through `ValidatePosition` at the same x/y changes the server z
  without revalidating the zone: the cyan gauge stays active, the one
  percent damage ticks land at dry geodata coordinates and kill the
  level 15 character about 4.5 minutes after entering (natural HP
  regeneration offsets part of the damage). The gauge clears only at
  death (`doDie` calls `stopWaterTask`).

## Reproduction

The broad acceptance scenario `water-breath`
(`internal/swarm/acceptance/water_breath.go`) launches up to 100
fresh elven fighters (`SWARM_WATER_BREATH_BOTS`, default 34, cap 100)
over a shared window (`SWARM_WATER_BREATH_MINUTES`, default 5
minutes; default timeout 9m45s). A per-account raw packet tap
(`water_breath_observe.go`) folds the cyan `SetupGauge` start/clear,
SystemMessage 297 hits with their damage and terrain classification,
the outgoing `MoveToLocation`/`ValidatePosition` packets and the
tracker vitals into `runs/water-breath-*.json`. The matrix covers:
database low z spawns on dry x/y in the cuboid, database low z lake
spawns, dry controls, raw low z moves followed by a dry
`ValidatePosition` hold, and pinned grid/navmesh farm route bots on
twelve elven cells.

Live runs on the Windows stack (login `127.0.0.3:2106`, game `:7777`,
MariaDB `:3306`), no server restart:

- Run 1 (`runs/water-breath-20261228-055213.json`, 34 bots, 3.6 min
  window): the dry low z spawns started the gauge from `EnterWorld`,
  stayed active through the window and took 140-142 dry breath hits
  (HP down to 13.4-14.5%); the window closed about 40 s before the
  death. The raw low move of run 1 used the same x/y as the origin
  and was cancelled by the server; the farm rows never sent low z
  moves.
- Run 2 (`runs/water-breath-20261228-060314.json`, 34 bots, 5.0 min
  window, 5m34s total, exit 0): 34/34 online, 10 gauge bots, 8 dry
  breath bots, 8 dry deaths.

| Variant | Bots | Gauge | Dry breath | Death | Measurement |
| --- | ---: | ---: | ---: | ---: | --- |
| `db-low-dry-idle` | 4 | 4 | 4 | 4 | gauge from `EnterWorld`, 163-165 dry hits, death at ~269-272 s |
| `db-low-lake-idle` | 2 | 2 | 0 | 1 | gauge from `EnterWorld`, 165-166 zone hits, the survivor at 0.8% HP |
| `db-dry-control-idle` | 2 | 0 | 0 | 0 | no gauge, no damage |
| `raw-vertical-dry-validate` | 4 | 4 | 4 | 4 | gauge ~5 s after the 400 unit low move, 162-165 dry hits, death ~252-258 s after the gauge, 308-311 dry validates |
| `farm-grid-pin` | 11 | 0 | 0 | 0 | no low move sent, route stayed above z -3780 |
| `farm-navmesh-pin` | 11 | 0 | 0 | 0 | no low move sent, route stayed above z -3780 |

The minimal deterministic scenario `water-breath-repro`
(`internal/swarm/acceptance/water_breath_repro.go`, account `temp89`,
6 minute timeout) reproduces the bug with one bot and no database low
z placement: level 15 dry spawn at `(44584, 46944, -2984)`, a
horizontal low move to `(44984, 46944, -3848)`, a dry
`ValidatePosition` at `(44984, 46944, -2992)` held every second, then
a 5 minute observation window. The pass contract is the bug
reproduced: the dry start is clean, the cyan gauge starts on the low
move, the gauge stays active at the dry station through the dry
breath hits, the breath damage lands on dry terrain, and the character
dies. A passing run exits 0; any broken check fails the scenario.

The live run of `water-breath-repro` passed all six checks in 4m24.854s
and exited 0 (acceptance log
`logs/acceptance/water-breath-repro-20261228-060334-28400-1.log`): the
dry start read terrain -2648 with no gauge; the low move started the
90000 ms cyan gauge at +11.8 s; the dry hold reported
`(44984, 46944, -2992)` (geodata terrain -2992) every second; the gauge
stayed active at the dry station (`clears=0`) through 164 dry breath
hits for 492 damage; the character died 253085 ms (4m13s) after the
gauge started at 0.0% HP.

## Fix

No server changes (forbidden by the repository rules); the round
delivers the observation seam (`botlog` SetupGauge decode and the
per-account session taps), the broad matrix scenario and the minimal
reproduction. The bot side mitigation follows in a later round: the
hunt routes already stay above the water surface in the tested farm
configuration, and a bot noticing an active cyan breath gauge on dry
terrain can force a zone revalidating event (for example a walk of at
least 100 units whose arrival `stopMove` forces `revalidateZone`).

## Verification

- Unit tests: `internal/swarm/acceptance` water breath observation,
  broad matrix shape/report checks, minimal reproduction geometry and
  contract, temp account allowlist.
- Broader gate: `go build ./...`, `go test ./internal/swarm/acceptance/...`,
  `go vet`, `task fmt`, `task lint:new` (0 issues), `task prepush`.
- Live: broad run 2 exit 0 in 5m34s; minimal reproduction live run exit
  0 in 4m24.854s with 6 of 6 checks (see the acceptance log above).

## Follow ups

- Bot side recovery for the stale water gauge (detect the cyan gauge
  on dry terrain or a low z move path and force a zone revalidation).
- The farm grid/navmesh pinned bots never sent a low z move in the
  tested configuration; the production trigger among solo hunters is
  the rare low z movement packet inside the cuboid.
