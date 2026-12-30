// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "context"
    "fmt"
    "os"
    "path/filepath"
    "strconv"
    "time"

    "github.com/melg8/swarm/internal/swarm/huntdata"
)

// The level 20 fleet acceptance scenario: 300 elven fighters as 100 party
// triples (accounts temp234 through temp533) on 100 distinct existing
// level-20 eligible elven cells chosen evenly across the eligible set, all in
// the Giran-buyable D-grade shield kit over one shared window (default ten
// minutes). The ranked JSON report lands under runs/.

const (
    // farmLevel20FleetScenarioID is the scenario registry id.
    farmLevel20FleetScenarioID = "farm-level20-fleet"
    // farmLevel20FleetTriplesCount is the number of party triples and
    // distinct cells of the sweep.
    farmLevel20FleetTriplesCount = 100
    // farmLevel20FleetFirstAccount is the first temp account number.
    farmLevel20FleetFirstAccount = 234
    // farmLevel20FleetDefaultMinutes is the default measurement window.
    farmLevel20FleetDefaultMinutes = 10.0
    // farmLevel20FleetStagger spaces the 300 session launches: 500 ms keeps
    // the login accept stream under the FloodProtectorListener fast rules.
    farmLevel20FleetStagger = 500 * time.Millisecond
    // farmLevel20FleetEnsurePause spaces the 300 character ensures: above
    // the 350 ms fast connection window of the login flood protector.
    farmLevel20FleetEnsurePause = 450 * time.Millisecond
    // farmLevel20FleetOnlineWait bounds the world entry wait after the last
    // launch of the 300 bot fleet.
    farmLevel20FleetOnlineWait = 180 * time.Second
    // farmLevel20FleetSamplePeriod is the per-bot telemetry cadence.
    farmLevel20FleetSamplePeriod = time.Second
    // farmLevel20FleetShutdownGrace bounds the cancel and join teardown of
    // the 300 sessions.
    farmLevel20FleetShutdownGrace = 120 * time.Second
    // farmLevel20FleetStartupBudget bounds the 300 character ensures, the
    // reset injection and the staggered session launch.
    farmLevel20FleetStartupBudget = 900 * time.Second
    // farmLevel20FleetFirstCell and farmLevel20FleetLastCell pin the ends of
    // the evenly picked eligible cell sweep.
    farmLevel20FleetFirstCell = "elven-hex-164"
    farmLevel20FleetLastCell  = "elven-hex-302"
)

// farmLevel20FleetEligibleCells filters the elven registry to the cells that
// hold at least one mob inside the level 20 eligible band [12, 22].
func farmLevel20FleetEligibleCells() []huntdata.Cell {
    cells := huntdata.ElvenHuntingCells()
    low := farmLevel20Level - 8
    eligible := make([]huntdata.Cell, 0, len(cells))
    for _, cell := range cells {
        if len(cell.Mobs) == 0 {
            continue
        }
        for _, mob := range cell.Mobs {
            if mob.Level >= low && mob.Level <= farmLevel20Level+2 {
                eligible = append(eligible, cell)

                break
            }
        }
    }

    return eligible
}

// buildFarmLevel20FleetMatrix derives the 100 triple matrix: every triple is
// a level 20 party of three accounts in the shield kit on one distinct
// eligible cell picked evenly across the eligible cell list.
func buildFarmLevel20FleetMatrix() []farmEfficiencyTriple {
    eligible := farmLevel20FleetEligibleCells()
    triples := make([]farmEfficiencyTriple,
        0, farmLevel20FleetTriplesCount)
    if len(eligible) < farmLevel20FleetTriplesCount {
        return triples
    }
    for i := range farmLevel20FleetTriplesCount {
        cell := eligible[i*len(eligible)/farmLevel20FleetTriplesCount].ID
        base := farmLevel20FleetFirstAccount + i*3
        triples = append(triples, farmEfficiencyTriple{
            Label:  "fleet-" + fmt.Sprintf("%03d", i+1),
            Level:  farmLevel20Level,
            Gear:   farmLevel20GearShield,
            Party:  true,
            Pinned: true,
            Accounts: [3]string{
                "temp" + strconv.Itoa(base),
                "temp" + strconv.Itoa(base+1),
                "temp" + strconv.Itoa(base+2),
            },
            Cells: farmLevel20PartyCells(cell),
        })
    }

    return triples
}

// farmLevel20FleetMatrix is the derived 100 triple fleet matrix.
var farmLevel20FleetMatrix = buildFarmLevel20FleetMatrix()

// validateFarmLevel20FleetTriples checks the derived fleet matrix through the
// shared level 20 matrix contract.
func validateFarmLevel20FleetTriples(
    triples []farmEfficiencyTriple,
) error {
    return validateFarmLevel20Triples(triples)
}

// farmLevel20FleetDuration reads SWARM_FARM_LEVEL20_FLEET_MINUTES: a positive
// float overrides the default ten minute window.
func farmLevel20FleetDuration() time.Duration {
    minutes := farmLevel20FleetDefaultMinutes
    if raw := os.Getenv("SWARM_FARM_LEVEL20_FLEET_MINUTES"); raw != "" {
        if parsed, err := strconv.ParseFloat(raw, 64); err == nil &&
            parsed > 0 {
            minutes = parsed
        }
    }

    return time.Duration(minutes * float64(time.Minute))
}

// farmLevel20FleetTimeout computes the scenario bound: the window plus the
// fleet startup budget, the world entry wait and the shutdown grace.
func farmLevel20FleetTimeout() time.Duration {
    return farmLevel20FleetDuration() +
        farmLevel20FleetStartupBudget +
        farmLevel20FleetOnlineWait +
        farmLevel20FleetShutdownGrace
}

// farmLevel20FleetChecks is the check list of the fleet scenario.
func farmLevel20FleetChecks() []Check {
    return farmLevel20Checks()
}

// farmLevel20FleetReportPath is the JSON artifact path of one run.
func farmLevel20FleetReportPath(now time.Time) string {
    return filepath.Join(metricsDir(),
        fmt.Sprintf("farm-level20-fleet-%s.json",
            now.Format("20060102-150405")))
}

// finalizeFarmLevel20Fleet builds the ranked fleet report, updates the checks,
// writes the JSON artifact, logs the summaries and answers the verdict.
func finalizeFarmLevel20Fleet(
    test *Test, bots []*farmEfficiencyBot, window, ran time.Duration,
) error {
    return finalizeFarmLevel20Report(test, bots, window, ran,
        farmLevel20FleetMatrix, "farm-level20-fleet",
        farmLevel20FleetReportPath, "level20 fleet")
}

// farmLevel20FleetPlan returns the level 20 fleet scenario plan with the
// fleet pacing that keeps the 300 login dials inside the login flood rules.
func farmLevel20FleetPlan() farmMatrixPlan {
    return farmMatrixPlan{
        Prefix:        "farm-level20-fleet",
        Triples:       farmLevel20FleetMatrix,
        Kit:           farmLevel20Kit,
        Stagger:       farmLevel20FleetStagger,
        EnsurePause:   farmLevel20FleetEnsurePause,
        OnlineWait:    farmLevel20FleetOnlineWait,
        FarmLevel:     farmLevel20Level,
        SamplePeriod:  farmLevel20FleetSamplePeriod,
        ShutdownGrace: farmLevel20FleetShutdownGrace,
    }
}

// farmLevel20FleetScenario runs the 300 bot fleet sweep: resets every temp
// character, launches the paced sessions, waits for all 300 entries, samples
// the shared window, writes the ranked JSON report and answers the verdict.
func farmLevel20FleetScenario(
    ctx context.Context, m *Manager, t *Test,
) error {
    return runFarmMatrixScenario(ctx, m, t, farmMatrixScenarioSpec{
        Plan:   farmLevel20FleetPlan(),
        Checks: farmLevel20FleetChecks,
        Validate: func() error {
            return validateFarmLevel20FleetTriples(
                farmLevel20FleetMatrix)
        },
        Duration: farmLevel20FleetDuration,
        Finalize: finalizeFarmLevel20Fleet,
    })
}
