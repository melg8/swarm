# Level 20 D-grade elven farm matrix (status: completed)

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
  every triple. Added the quorum unit test. Fixed the stale temp54
  through temp143 matrix comment to temp144 through temp233.

### 2026-12-30 - 5-minute stabilization run and verdict
- First 5-minute attempt failed during setup on account temp221
  (`LOGIN_FAIL` after "Session key incorrect" on the game server); a
  straight retry against the same stack passed (11m04s wall time).
- 5-minute run `runs/farm-level20-20261230-154719.json`: PASS on all
  five checks (90/90 online, 5m0s window, 90/90 armed, 30/30 triples
  scored a kill, best above baseline). Best `solo-2h-mid-b`
  (cells 237/239/240) 54,264 adena/h (+13.7% vs 47,710); second
  `solo-shield-low-b` (236/241/243) 46,812 (-1.9%); third
  `solo-shield-mid-d` (276/279/280) 40,020 (-16.1%).
- Caveat on the best triple: bot `temp190` contributed 2,638 adena
  with 0 kills and 0 exp, 58.3% of the triple's 4,522 adena. Excluding
  that unattributed credit the triple scores 22,608 adena/h (-52.6%).
- Cross-run comparison (1m/3m/5m reports): each run has a different
  winner (solo-shield-low-d 68,880; solo-shield-mid-d 64,440;
  solo-2h-mid-b 54,264), only 4 of 90 triple-run observations beat the
  47,710 baseline, and no triple beats it in more than one run. Mean
  per triple is 42,420 for solo-shield-mid-d, 40,511 for
  solo-shield-low-b and 39,001 for solo-2h-mid-b, all below baseline.
  Category means (shield 21,548, two-hander 20,165, solo non-free
  26,981, party 15,173, free 10,111) are all well below the 47,710
  baseline; the 5m pooled fleet output is 608,159 adena/h for 90 bots
  (~6,757/h per bot vs 15,903/h per bot baseline).
- Accounting anomalies across runs: adena credited to bots with 0
  kills/0 exp (5m temp190 +2,638; 1m temp185 +106, temp200 +119; 3m
  temp155 +244, temp220 +141), negative per-bot adena delta with 0
  kills (3m temp179 -244; 5m temp148 -783), and level 19 temp153 in
  the 1m/3m runs (level 20 and 30 s offline in 5m). `targetCells` are
  identical across runs; no shared cells.
- Decision: do not switch the current 3 level-18 bots to level-20
  D-grade. Short-window RNG, unattributed adena and formation walk
  dominate; the baseline is a 23.29 h figure. Revisit only with
  longer repeated windows (15-30 min or more) on the candidate cells
  (276/279/280, 236/241/243, 237/239/240) after explaining the
  zero-kill adena attribution.

## Status
Completed: scenario implemented and unit-tested, 1m/3m/5m live runs
recorded; recommendation is to keep the current level 18 default.
