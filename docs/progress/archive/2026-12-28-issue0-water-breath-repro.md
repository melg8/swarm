# The water breath bar repro (status: in progress)

Started 2026-12-28, branch feature/water-breath-repro, issue #0 (no board
issue yet).

## Goal

Build an acceptance scenario for the reported default farm run
(`run_default_swarm.bat`): a solo fighter leaving the elven village
sometimes gets the cyan water breath gauge, the gauge never clears even on
dry coordinates, and the character dies from the periodic breath damage.
First run a broad scenario with up to 100 characters in varied states and
paths around the elven village to catch the cause; after the cause is
confirmed leave a minimal deterministic reproducing scenario.

Acceptance: the broad scenario runs in at most 10 minutes on the live
stack, captures the breath gauge (SetupGauge color 2), the breath damage
SystemMessage and the death at dry coordinates, and identifies the exact
trigger; the minimal scenario reproduces the same failure without the
matrix. The stack is already running and must not be restarted or
modified. The server stays the reference; any fix is on the bot side.

## Context

- Reported launcher: `run_default_swarm.bat` runs `configs/farm.json`,
  three solo fighters pinned to `elven-hex-190`, `elven-hex-193`,
  `elven-hex-229` at farmLevel 18 (temp accounts test1..test3 in the
  swarm; the acceptance scenarios use temp accounts).
- Server-side water facts (read from the C1 Mobius sources):
  - `water.xml` `21_19_water1` is a huge cuboid over the elven village XY
    area: x `[32768,60672)`, y `[32767,65535)`, z `[-4780,-3780]`.
    The elven ground sits above -3780; the water surface is -3780.
  - `Player.checkWaterState` starts the `WaterTask` and sends
    `SetupGauge(objectId, 2, timeInWater)` when `isInsideZone(WATER)`;
    otherwise `stopWaterTask()` cancels and sends `SetupGauge(objectId, 2,
    0)`.
  - `WaterTask` damages `max(1, maxHp/100)` every second and sends
    `YOU_RECEIVED_S1_DAMAGE_BECAUSE_YOU_WERE_UNABLE_TO_BREATHE`; it never
    checks zone or alive state, so a missed stop keeps damaging.
  - `ZoneRegion.revalidateZones` skips while `isTeleporting()`;
    `Creature.setXYZ` revalidates the new zone region before updating the
    position; `Player.revalidateZone(false)` gates the zone check on 100
    units from `_lastZoneValidateLocation`; `ValidatePosition` adopts the
    client Z unconditionally while the player is in water.
- Bot-side facts:
  - `connection/game_apply.go` `applySetupGauge` only forwards the RED
    bow gauge (color 1) to the tracker; color 2 is parsed and dropped.
  - `connection/game_move.go` `validatePosition` echoes the tracker
    `SelfPosition()` every second when changed (15 s idle); `WalkTo` uses
    mouse mode, `CursorKeyWalkTo`/`ClaimValidatePosition` drive the cursor
    key escape and gate the echo ticker.
  - `acceptance/botlog/decode_recv.go` does not decode 0x85 SetupGauge or
    the breath SystemMessage text today; the broad scenario will need a
    tap/decoder to observe them.
- Branch `feature/farm-efficiency-acceptance` at `f11e43c8`; prior
  farm-efficiency round is in `docs/progress/archive/`. Untracked `runs/`
  scratch files are pre-existing and stay untouched.

## Progress

### 2026-12-28 - start the water breath repro round

Created branch `feature/water-breath-repro`, recorded the server and bot
water facts above, and opened the task fragment.

Next: inspect the remaining bot movement and acceptance plumbing, then add
scenario-only SetupGauge/SystemMessage observation and the broad
multi-bot scenario starting from the elven village in varied states.

### 2026-12-28 - observation seam: gauge decode and per-account session taps

- `acceptance/botlog` decodes SetupGauge (0x85) into color/current/max
  lines (cyan breath start/clear visible in every run log).
- `Manager` gained a scenario-only per-account session tap seam
  (`setSessionTap`/`clearSessionTaps`) wrapped into `wireSessionTaps`, so
  a multi-bot scenario can observe raw packets of every account (the run
  log only covers the scenario's own `Account`).
- Unit tests: gauge decoder colors/truncation and the tap registry.
- `acceptance/water_breath_observe.go` folds per-bot raw packets
  (cyan SetupGauge start/clear, SystemMessage 297 hits, outgoing
  MoveToLocation/ValidatePosition with zone and low Z counters, terrain
  dry classification via the geodata engine, tracker vitals samples) into
  a JSON-ready snapshot; unit tests cover boundaries, real packet bytes,
  dry vs zone classification, counters, copies and samples.
- Next: build the broad multi-bot water breath observation scenario.

### 2026-12-28 - broad live matrix scenario

- Added the `water-breath` scenario (water_breath.go): up to 100 bots
  (SWARM_WATER_BREATH_BOTS, default 34) on accounts temp27..temp29,
  temp54..temp88, temp93..temp98, temp100..temp155 in varied elven
  village states: database low-Z dry spawns, low-Z lake spawns, dry
  controls, raw vertical low moves followed by a dry ValidatePosition,
  and pinned grid/navmesh farm route bots (cells 190/193/229, 315/327/
  337/343/367/384/334/335). Each bot gets a per-account raw packet tap
  feeding the water observation; the window samples vitals at 500 ms
  and writes runs/water-breath-*.json with per-bot events and variant
  summary. Scenario timeout stays under 10 minutes by default.
- Unit tests pin accounts, variant coverage, reset shapes, timeout and
  report checks; registered in the scenario table and temp allowlist.
- Next: run the live broad matrix against the running stack (no server
  restart) and inspect the JSON report.

### 2026-12-28 - broad live run 1 and scenario fixes

- Run 1 (34 bots, 3.6 min window, report
  `runs/water-breath-20261228-055213.json`):
  - `db-low-dry-idle` (4/4): cyan gauge starts at EnterWorld, stays
    active, 90 s later breath damage arrives at dry terrain coordinates
    (`dry=true`, 141 hits, hp fell to 13.4%) - the report failed only on
    `dry-death` because the window closed ~30 s before the death (natural
    HP regeneration offsets ~0.8 hp/s of the 1%/s damage).
  - `db-low-lake-idle` (2/2): gauge starts, 138 breath hits in water
    (`dry=false`).
  - `db-dry-control-idle`: no gauge, no damage.
  - `raw-vertical-dry-validate`: the same-XY low-Z MoveToLocation is
    cancelled by the server (`distance < 1` in 2D), so the script needs
    a horizontal target offset and a dry-Z ValidatePosition hold.
  - `farm-grid-pin` and `farm-navmesh-pin`: no gauge and no low target
    moves in this configuration (paper controls).
- Scenario fixes: default window 5.0 min (startup budget 150 s keeps the
  timeout at 585 s), raw vertical rows move to a dry terrain point 400
  units horizontally away inside the cuboid at Z -3848, then validate
  and hold the dry terrain Z; observation now counts dry validates and
  records the first dry validation.

### 2026-12-28 - raw vertical trigger confirmed and minimal repro scenario

- Quick 8-bot run (1 min window, report
  `runs/water-breath-20261228-055729.json`): the horizontal-offset low move
  works - all four `raw-vertical-dry-validate` bots started the cyan gauge
  ~4 s after the low move, then validated and held the dry terrain Z at
  the reached waypoint (`dry-validate` counted each second).
- Added the minimal deterministic scenario `water-breath-repro` on
  `temp89`: dry spawn on the elven village street (44584,46944,-2984),
  horizontal low move to (44984,46944,-3848), dry station hold at
  (44984,46944,-2992), then wait for the gauge, the dry breath damage and
  the dry death (5 min window, 6 min timeout). Checks: dry start, gauge
  started, gauge held on dry ground, dry breath damage, dry death.
  Registered in the scenario table, allowlisted in the temp account test,
  with geometry/contract unit tests.

### 2026-12-28 - broad live run 2 passed (exit 0)

- Run 2 (34 bots, 5.0 min window, report
  `runs/water-breath-20261228-060314.json`, 5m34s total, exit 0):
  - 34/34 online; 10 gauge bots; 8 dry breath bots; 8 dry deaths.
  - `db-low-dry-idle` (4/4): gauge from EnterWorld, 163-165 dry
    breath hits, all four died at ~4.5 min after the gauge started
    (`gauge-clear` at death).
  - `db-low-lake-idle` (2/2): gauge from EnterWorld, 165-166 zone
    breath hits, one dead, the other at 0.8% HP at the window end.
  - `db-dry-control-idle` (2/2): no gauge, no damage.
  - `raw-vertical-dry-validate` (4/4): the 400-unit low move started
    the gauge ~5 s after the click, the dry validate hold kept 308-311
    dry validations per bot, 162-165 dry breath hits, all four died
    ~252-258 s after the gauge started.
  - `farm-grid-pin` and `farm-navmesh-pin` (11+11): zero gauge, zero
    low moves, zero low validates - the pinned routes stayed dry.
- Hypotheses: H-001 closed with the verified gauge/damage facts;
  `docs/hunting.md` gained the water breath and stale water state
  facts; devlog fragment `docs/devlog/2026-12-28-issue0-water-breath-repro.md`
  written.
- Minimal repro `water-breath-repro` built and launched live against
  the running stack; waiting for the dry death result.

### 2026-12-28 - minimal repro live run passed (exit 0)

- `water-breath-repro` live run (acceptance log
  `logs/acceptance/water-breath-repro-20261228-060334-28400-1.log`):
  passed all 6 checks in 4m24.854s, exit 0:
  - dry start: `gaugeStarts=0`, terrain -2648, dry.
  - low move started the cyan gauge 90000 ms at +11.8 s.
  - dry `ValidatePosition` held `(44984,46944,-2992)` (geodata terrain
    -2992) every second.
  - gauge active (`clears=0`) through 164 dry breath hits, 492 damage.
  - death 253085 ms after the gauge started, hp 0.0%.
- Docs: devlog fragment
  `docs/devlog/2026-12-28-issue0-water-breath-repro.md`,
  `docs/hunting.md` water breath and stale water facts, H-001 verified;
  scenario description wording aligned with the pass contract.

## Status

Completed: broad matrix confirmed the cause; the minimal deterministic
`water-breath-repro` passes with the bug reproduced; docs committed and
the progress fragment archived.
