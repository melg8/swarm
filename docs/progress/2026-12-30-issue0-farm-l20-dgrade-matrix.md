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

Next: run the bounded live acceptance matrix against the existing
stack, inspect `runs/farm-level20-*.json`, compare the best triple to
the 47,709.7 adena/hour baseline and commit the results.

## Status
In progress: implementation verified by unit tests and lint; live
acceptance run pending.
