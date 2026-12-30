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

## Status
In progress: implementing the 100-triple (300-bot) scenario and the
gather-first party mode plus launcher/config variants.
