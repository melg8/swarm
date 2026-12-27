# Farm efficiency acceptance matrix (status: in progress)

Started 2026-12-27, branch feature/farm-efficiency-acceptance, issue #0
(no GitHub issue claimed for this round).

## Goal

Measure the adena/hour farming efficiency of triples of melee elven
fighters and pick the best strategy: 8 concurrent triples (24 bots,
temp30..temp53) comparing solo vs party, high vs mid hunting cell bands,
levels 18/15/12, top vs mid melee gear, pinned cell vs free elven cell
economy. The whole live scenario stays under 10 minutes (default 3 minute
window via SWARM_FARM_EFFICIENCY_MINUTES) and ranks the triples in a JSON
report under runs/ plus the scenario log. The floor is 30000 adena/hour
joint per triple. Server behavior is never patched; no fast-movement
cheats; all changes live on the feature branch.

## Context

- Acceptance framework patterns: archer_fleet.go (parallel triples,
  hooks, online wait, checks/verdict), archer_kite.go (resets, kits,
  logging), runner.go (supervised session, loop hook order), manager.go
  (injectReset, Test log/check limits), setup.go (characterReset).
- The scenario matrix uses disjoint pinned cell sets; the free variant
  spawns in the elven village and lets the default cell economy pick.
- Cell eligibility window is [max(1, level-8), level+2]; adena drop
  penalty applies beyond an 8 level gap; pinned cells bypass occupancy.
- Melee gear profiles default to gear.MeleeFighter{} in hunt.NewLoop.
- Party roles use the internal party hub and the real C1 party packets.
- Windows stack is live on 127.0.0.3:2106, :7777, MariaDB :3306; use
  netstat for readiness, never socket-probe the login port.

## Progress

### 2026-12-27 - scenario implementation delegated

The farm_efficiency.go scenario, its unit tests, registry wiring and the
temp account whitelist update are in progress in a subagent session.
Next: review the diff, run build/tests/lint, run the live scenario on the
Windows stack and tune the matrix to justify the best strategy.

### 2026-12-27 - implementation and unit verification landed

- Implemented the 24 bot matrix, kits, reset builder, party hubs, sampling,
  aggregation, ceiling, ranking, JSON report and five-check verdict in
  `internal/swarm/acceptance/farm_efficiency.go`.
- Added deterministic unit tests in `farm_efficiency_test.go`: matrix
  integrity, cell eligibility and disjointness, kit validation, reset
  builder, slots, party hub, ceiling, aggregation, ranking, JSON roundtrip,
  checks, verdict and env timeout.
- Registered `farm-efficiency` at the head of `Definitions()` with the
  matrix description and timeout; updated ordering assertions in the
  full-dress, scroll-escape and village-escape tests and the temp30..temp53
  account whitelist.
- Verification: `go build ./...`, `go test ./internal/swarm/acceptance/...`,
  `go vet ./internal/swarm/acceptance/...`,
  `golangci-lint run ./internal/swarm/acceptance/...` (0 issues) and
  `gofmt-spaces` check on the package all pass. `task fmt:check` and
  `task lint:new` flag only the pre-existing untracked `runs/farmprobe/*.go`
  scratch files, which stay untouched.
- Next: review the diff, then run the live `farm-efficiency` scenario on the
  Windows stack and tune the matrix to justify the best strategy.

## Status

Implementation complete and unit-tested; live run pending.
