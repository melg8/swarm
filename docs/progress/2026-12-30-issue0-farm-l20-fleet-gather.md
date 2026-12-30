# Level 20 300-bot party fleet and gather-first launchers (status: in progress)

Started 2026-12-30, branch feature/farm-l20-dgrade-matrix, issue #0
(no board issue claimed; owner request follow-up to the level 20
matrix round).

## Goal
1. Measure a new 10-minute live run of 300 level 20 elven fighters
   organised as 100 party triples, one party triple per existing
   level-20 eligible elven cell (100 distinct cells chosen evenly
   across the 133 eligible cells), all in Giran-buyable D-grade gear.
2. Add launcher/config variants where a party triple first gathers
   together and only then attacks a mob, analogous to
   `run_default_swarm`, watchable through the web UI.

Constraints:
- Only existing cells from `internal/swarm/huntdata/cells_elven.go`;
  no new farm points and no Dion.
- The live Mobius C1 server in
  `E:\work\lineage_workspace_fresh` stays read-only (no edits, no
  restarts).
- Each triple is a party of three bots sharing one cell (owner
  clarification: 300 bots = 100 triples).
- Follow the repository rules: atomic commits as melg8, spaces-only
  formatting, English code/comments/docs, verification loop.

## Context
- Previous matrix round archived at
  `docs/progress/archive/2026-12-30-issue0-farm-l20-dgrade-matrix.md`.
- Elven registry: 540 cells; 303 populated; 133 cells have a mob in
  the level-20 eligible band [12, 22].
- Existing level 20 matrix accounts: temp144..temp233; new 300-bot
  fleet uses temp234..temp533 (300 accounts).
- Party coordination lives in `internal/swarm/party` (config/hub) and
  `internal/swarm/hunt/party.go` (leader/follower behavior).
- Launch config cell pins currently reject duplicate cells; a party
  triple shares one cell, so the launcher config path needs to allow
  that for the gather-first variants.
- Baseline: 47,709.7 adena/hour for the three default level 18 bots
  (15,903.2/hour per bot).

## Progress
### 2026-12-30 - task fragment opened
Recorded the goal, constraints and verified registry/account facts.

### 2026-12-30 - gather-first party mode
- `party.Group.GatherFirst` and `party.Hub.GatherFirst(account)` carry
  the per-group flag.
- `hunt.SetParty` stores the group; `engage` holds the leader's next
  pick while any fresh living member stands outside its formation
  slot. Dead, stale and unpublished members never block; a running
  fight, flight, loot and town trips are untouched. Transition logs:
  `Hunt: party gathers before the next fight` and `Hunt: party
  gathered, resuming the hunt`.
- Tests in `party_test.go` and `hunt/party_test.go` cover the config
  flag, the hold/release gate and the skip list.
- Committed as `51ea8be8 add gather first party mode`.

### 2026-12-30 - farm-level20-fleet scenario
- New `internal/swarm/acceptance/farm_level20_fleet.go`: 100 party
  triples on accounts temp234..temp533, one distinct eligible elven
  cell per triple picked evenly across the 133 eligible cells
  (elven-hex-164..elven-hex-302), shield kit at level 20, default ten
  minute window via `SWARM_FARM_LEVEL20_FLEET_MINUTES`, JSON report
  `runs/farm-level20-fleet-<ts>.json`.
- Shared `farmMatrixPlan` gained `EnsurePause` and `OnlineWait`; the
  fleet plan uses 450 ms ensure gaps (above the 350 ms login flood
  fast window), 500 ms launch stagger and a 180 s world entry deadline.
- Registered `farm-level20-fleet` at index 0 of `Definitions()`,
  updated order pins and the temp account allowlist through temp533.
- Tests in `farm_level20_fleet_test.go` pin the definition, derived
  matrix, eligibility, validation, pacing, party hub and slots,
  duration, report path and finalize.

### 2026-12-30 - gather-first launcher variant
- `configs/farm-party-gather.json` (three test1..test3 fighters on
  elven-hex-190 at farm level 18, proxy and web UI on 8081, group play
  on), `configs/parties-gather.json` (gatherFirst true) and root
  `run_party_gather_swarm.bat`.
- Launch validation allows up to three specs to pin one cell (one
  party triple); a fourth refuses as duplicate.
- Documented in `docs/launch_config.md`.

## Status
In progress: code and tests complete; pending live 10-minute 300-bot
measurement.
