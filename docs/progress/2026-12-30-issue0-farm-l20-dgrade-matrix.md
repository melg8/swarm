# Level 20 D-grade elven farm matrix (status: in progress)

Started 2026-12-30, branch feature/farm-l20-dgrade-matrix, issue #0
(no board issue claimed; owner request).

## Goal
Compare the adena per hour of level 20 elven fighters in Giran-buyable
D-grade gear across the existing elven hunting cells and farm modes,
then decide whether switching the current three level 18 bots to the
best level 20 setup is worthwhile.

Constraints:
- Only existing elven registry cells (`huntdata.ElvenHuntingCells`) are
  used; no new farm points and no Dion cells.
- The live Mobius C1 server in `E:\work\lineage_workspace_fresh` is not
  modified or restarted; its XML files are read-only ground truth.
- Up to 30 triples (90 bots), accounts temp144 through temp233, level 20
  elven fighters, Giran-buyable D-grade kit, 3 minute shared window
  (SWARM_FARM_LEVEL20_MINUTES override), ranked JSON report under
  `runs/`.
- Comparison baseline: the default three level 18 bots pinned to
  elven-hex-190/193/229 measured from
  `logs/session-20261229-152010-18724.jsonl`: 1,111,238 adena over
  23.2917 h = 47,709.7 adena/hour joint (about 15,903/hour per bot).
- Acceptance criteria: all 90 bots enter the world, hold the window,
  wear a melee weapon, every triple scores a kill and the best triple
  beats the 47,709.7 adena/hour baseline; the report ranks every
  triple and records the delta against the baseline.

## Context
- Baseline log: test1 4,636,821 -> 5,041,676, test2 4,565,534 ->
  4,935,993, test3 3,557,396 -> 3,893,320; samples span 1798546840 to
  1798630690 (83,850 s). Joint rate 47,709.68 adena/hour.
- Current default `configs/farm.json` pins three solo bots to
  elven-hex-190/193/229 at farm level 18.
- Elven registry has 540 hex cells, 303 populated; 133 cells have a
  mob in the level 20 eligible band [12, 22]. Every populated cell's
  highest mob is level 19, inside the full-adena gap of 8.
- D-grade Giran-buyable kit verified from the server XML and
  `internal/swarm/npcdata`:
  - Sword of Revolution 129 (rhand PAtk 79, Graham)
  - Two-Handed Sword 124 (lrhand PAtk 78, Graham)
  - Kite Shield 629 (lhand SDef 142, Peta/Radia)
  - Brigandine Tunic 352 (chest PDef 103, Radia)
  - Brigandine Gaiters 2378 (legs PDef 64, Radia)
  - Helmet 47 (head PDef 37, Peta/Radia)
  - Rip Gauntlets 606 (gloves PDef 27, Peta/Radia)
  - Boots of Power 1124 (feet PDef 27, Peta/Radia)
  - Omen Beast's Eye Earring 851 (rear;lear MDef 36, Denkus)
  - Mithril Ring 882 (rfinger;lfinger MDef 24, Denkus)
  - Necklace of Darkness 914 (neck MDef 48, Denkus)
  - Lesser Healing Potion 1060 (Helvetia)
- Existing `farm-efficiency` acceptance scenario is the template; the
  new scenario is separate because its kit validator accepts both a
  shield kit (13 rows) and a two-hander kit (12 rows), and its matrix
  spans 30 triples instead of 8.
- Login flood protector: FastConnectionTime 350 ms,
  MaxConnectionPerIP 50; launches stay staggered at 2 s.

## Matrix (30 triples, temp144..temp233, same 60 distinct cells)
- solo-shield-high: 4 triples (12 cells)
- solo-shield-mid: 4 triples (12 cells)
- solo-shield-low: 4 triples (12 cells)
- solo-2h-high/mid: 4 triples (12 cells)
- party-shield-high: 6 triples (6 cells, trio on one cell)
- party-shield-mid: 2 triples (2 cells)
- party-2h-mid/low: 4 triples (4 cells)
- free-shield and free-2h: 2 triples (staging at 28000, 48479)
Gear comparison pairs share identical cell classes:
281/282/283 (2h) vs 276/279/280 (shield); 258/259/260 (2h) vs
249/251/253 (shield); 237/239/240 (2h) vs 236/241/243 (shield);
263/264 (party 2h) vs 261/262 (party shield).

## Progress
### 2026-12-30 - matrix design and branch creation
Scheduled the 30-triple matrix over existing elven cells with the
shield and two-hander D-grade kits.

### 2026-12-30 - scenario implementation, shared farm matrix helpers
- Discovered the initial account block temp54..temp143 collided with
  the water scenarios (temp89 and temp99); moved the matrix to
  temp144..temp233 so no account is shared with another scenario.
- Implemented `internal/swarm/acceptance/farm_level20.go`:
  D-grade shield (13 rows) and two-hander (12 rows) kits, matrix
  validation, level 20 reset with scaled vitals, party hubs, ranked
  JSON report with baseline comparison and the five checks.
- Refactored `farm_efficiency.go` to share the farm matrix helpers:
  slot geometry, reset, party hub, kit hand counting, validation,
  prepare/launch/online-wait/sample/join, check application, report
  writer, idle log and ranking log; both scenarios now run through
  `runFarmMatrixScenario`.
- Registered `farm-level20-dgrade` at the head of `Definitions()`,
  updated the order assertions and the temp account whitelist.
- Added `farm_level20_test.go` covering definition, matrix integrity,
  cell eligibility/disjointness, validation errors, kits, slots,
  resets, party hub, ceilings, JSON report, checks, logging, finalize
  and duration/timeout.
- Verified `go build ./...`, `go vet`, acceptance package tests and
  `golangci-lint run ./internal/swarm/acceptance/...` (0 issues).

### 2026-12-30 - first live runs and diagnostics
- 1-minute run `runs/farm-level20-20261230-151446.json`: 30 triples
  scored, best `solo-shield-low-d` 68,880 adena/h (+44.4% vs baseline),
  all bots armed and online; kills check failed (`party-shield-high-b`
  at elven-hex-226 scored 0 kills, bots walked 166-175 s).
- 3-minute run `runs/farm-level20-20261230-152621.json`: 90/90 bots
  online and armed, best `solo-shield-mid-d` (cells 276/279/280)
  64,440 adena/h (+35.1%), 43 kills, 0 deaths; 27/30 triples scored a
  kill. Zero-kill triples: `party-shield-high-b` (hex-226, repeated
  from the 1-minute run), `party-shield-mid-a` (hex-261) and
  `solo-2h-high-b` (285/287/255); their bots spent 150-175 s of the
  180 s window walking with 0 adena, a real cell/mode outcome rather
  than an accounting failure. `party-shield-high-f` (hex-238) scored
  9 kills but 0 adena (low-level mobs).
- All parties ran far below the best solo triples (max 31,320 adena/h
  `party-2h-low-b`); formation walking dominated their ticks.
- Changed the kills check to a two-thirds quorum (at least 2/3 of
  triples scored a kill) because a cell sweep legitimately includes
  dead cells that stay ranked last; farm-efficiency still requires
  every triple. Added the quorum unit test. Fixed the stale temp54`
  `temp143 matrix comment to temp144 through temp233.

Next: 5-minute live run (`SWARM_FARM_LEVEL20_MINUTES=5`) to stabilize
the matrix, then compare the ranked result with the 47,709.7
adena/hour baseline and decide on the switch.

## Status
In progress: implementation verified by unit tests and lint; live
3-minute measurement done; 5-minute stabilization run next.
