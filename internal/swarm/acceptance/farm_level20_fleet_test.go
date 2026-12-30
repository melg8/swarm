// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
    "time"

    "github.com/melg8/swarm/internal/swarm/huntdata"
    "github.com/stretchr/testify/require"
)

// TestFarmLevel20FleetDefinition pins the fleet scenario registration: it
// owns temp234, runs under the ten minute window plus the fleet startup,
// online and shutdown budgets and carries the 300 bot story.
func TestFarmLevel20FleetDefinition(t *testing.T) {
    defs := Definitions()
    require.NotEmpty(t, defs)
    def := defs[0]
    require.Equal(t, farmLevel20FleetScenarioID, def.ID)
    require.Equal(t, "temp234", def.Account)
    require.Equal(t, farmLevel20FleetTimeout(), def.Timeout)
    require.NotNil(t, def.Scenario)
    for _, needle := range []string{
        "temp234", "temp533", "300 melee elven fighters",
        "100 party triples", "level 20", "Giran-buyable D-grade",
        "shield kit", "distinct existing level-20 eligible",
        "evenly across the 133 eligible", "no new farm points",
        "SWARM_FARM_LEVEL20_FLEET_MINUTES", "default 10.0",
        "ranked JSON report", "47710 adena/hour baseline",
    } {
        require.Contains(t, def.Description, needle)
    }
}

// TestFarmLevel20FleetMatrixIntegrity pins the derived 100 triple sweep:
// contiguous temp234..temp533 accounts, one party triple per distinct
// eligible cell picked evenly across the registry, shield kit at level 20.
func TestFarmLevel20FleetMatrixIntegrity(t *testing.T) {
    require.Len(t, farmLevel20FleetMatrix, 100)
    require.NoError(t, validateFarmLevel20FleetTriples(
        farmLevel20FleetMatrix))

    eligible := farmLevel20FleetEligibleCells()
    require.Len(t, eligible, 133)
    require.Equal(t, "elven-hex-164", eligible[0].ID)
    require.Equal(t, "elven-hex-303",
        eligible[len(eligible)-1].ID)

    seenCells := make(map[string]bool, 100)
    for i, triple := range farmLevel20FleetMatrix {
        require.Equal(t, "fleet-"+leftPad3(i+1), triple.Label)
        require.Equal(t, farmLevel20Level, triple.Level)
        require.Equal(t, farmLevel20GearShield, triple.Gear)
        require.True(t, triple.Party)
        require.True(t, triple.Pinned)
        for j, account := range triple.Accounts {
            require.Equal(t,
                "temp"+itoa(farmLevel20FleetFirstAccount+i*3+j),
                account)
        }
        wantCell := eligible[i*len(eligible)/100].ID
        require.Equal(t, wantCell, triple.Cells[0])
        require.Equal(t, triple.Cells[0], triple.Cells[1])
        require.Equal(t, triple.Cells[0], triple.Cells[2])
        require.False(t, seenCells[triple.Cells[0]],
            "cell %s repeats", triple.Cells[0])
        seenCells[triple.Cells[0]] = true
    }
    require.Len(t, seenCells, 100)
    require.Equal(t, farmLevel20FleetFirstCell,
        farmLevel20FleetMatrix[0].Cells[0])
    require.Equal(t, farmLevel20FleetLastCell,
        farmLevel20FleetMatrix[99].Cells[0])
}

// TestFarmLevel20FleetEligibleCells pins the eligibility filter: every
// selected cell exists in the elven registry and holds a mob inside the
// level 20 band [12, 22].
func TestFarmLevel20FleetEligibleCells(t *testing.T) {
    registry := farmEfficiencyCellIndex()
    for _, triple := range farmLevel20FleetMatrix {
        cellID := triple.Cells[0]
        cell, ok := registry[cellID]
        require.True(t, ok, "cell %s exists", cellID)
        eligible := false
        for _, mob := range cell.Mobs {
            if mob.Level >= 12 && mob.Level <= 22 {
                eligible = true

                break
            }
        }
        require.True(t, eligible, "cell %s is eligible", cellID)
    }
    cells := huntdata.ElvenHuntingCells()
    count := 0
    for _, cell := range cells {
        for _, mob := range cell.Mobs {
            if mob.Level >= 12 && mob.Level <= 22 {
                count++

                break
            }
        }
    }
    require.Equal(t, len(farmLevel20FleetEligibleCells()), count)
}

// TestFarmLevel20FleetValidation pins the shared level 20 matrix contract on
// the fleet matrix: an empty table fails and a split party cell fails.
func TestFarmLevel20FleetValidation(t *testing.T) {
    require.ErrorContains(t, validateFarmLevel20FleetTriples(nil),
        "matrix is empty")
    broken := farmLevel20FleetMatrix[0]
    broken.Cells[1] = farmLevel20FleetMatrix[1].Cells[0]
    require.ErrorContains(t, validateFarmLevel20FleetTriples(
        []farmEfficiencyTriple{broken}), "names two cells")
}

// TestFarmLevel20FleetPacing pins the fleet pacing: the ensure gap exceeds
// the 350 ms login fast connection window, the launch stagger spaces the 300
// sessions and the plan carries the fleet online deadline.
func TestFarmLevel20FleetPacing(t *testing.T) {
    plan := farmLevel20FleetPlan()
    require.Equal(t, "farm-level20-fleet", plan.Prefix)
    require.Len(t, plan.Triples, 100)
    require.Equal(t, farmLevel20FleetStagger, plan.Stagger)
    require.Equal(t, farmLevel20FleetEnsurePause, plan.EnsurePause)
    require.Equal(t, farmLevel20FleetOnlineWait, plan.OnlineWait)
    require.Equal(t, farmLevel20FleetSamplePeriod, plan.SamplePeriod)
    require.Equal(t, farmLevel20FleetShutdownGrace, plan.ShutdownGrace)
    require.Equal(t, farmLevel20Level, plan.FarmLevel)
    require.Greater(t, plan.EnsurePause, 350*time.Millisecond)
    require.Equal(t, farmLevel20FleetEnsurePause, plan.ensureGap())
    require.Equal(t, farmLevel20FleetOnlineWait,
        plan.onlineDeadline())
    require.Equal(t, time.Second, farmLevel20FleetSamplePeriod)
    require.Equal(t, 500*time.Millisecond,
        farmLevel20FleetStagger)
    require.Equal(t, 450*time.Millisecond,
        farmLevel20FleetEnsurePause)
}

// TestFarmLevel20FleetPartyHubAndSlots pins the fleet party wiring: every
// triple builds a standard three member hub led by its first account and its
// slots sit on its one shared cell with the follower offsets.
func TestFarmLevel20FleetPartyHubAndSlots(t *testing.T) {
    triple := farmLevel20FleetMatrix[0]
    hub := farmMatrixPartyHub(triple)
    require.NotNil(t, hub)
    require.False(t, hub.GatherFirst(triple.Accounts[1]))
    leader, members, ok := hub.GroupOf(triple.Accounts[2])
    require.True(t, ok)
    require.Equal(t, triple.Accounts[0], leader)
    require.Equal(t, []string{
        triple.Accounts[0], triple.Accounts[1], triple.Accounts[2],
    }, members)

    cells := farmEfficiencyCellIndex()
    focus := cells[triple.Cells[0]]
    slots, err := farmMatrixSlots(triple, nil)
    require.NoError(t, err)
    require.Len(t, slots, 3)
    require.Equal(t, focus.FocusX, slots[0].X)
    require.Equal(t, focus.FocusY, slots[0].Y)
    require.Equal(t, focus.FocusX+farmEfficiencyCellOffset,
        slots[1].X)
    require.Equal(t, focus.FocusX, slots[2].X)
    require.Equal(t, focus.FocusY+farmEfficiencyCellOffset,
        slots[2].Y)
    for _, slot := range slots {
        require.Equal(t, triple.Cells[0], slot.Cell)
    }
}

// TestFarmLevel20FleetDurationAndTimeout pins the env window parsing and the
// timeout budget: default ten minutes, positive floats override, invalid or
// empty values fall back to the default.
func TestFarmLevel20FleetDurationAndTimeout(t *testing.T) {
    cases := []struct {
        raw      string
        expected time.Duration
    }{
        {"", 10 * time.Minute},
        {"2.5", 150 * time.Second},
        {"0.5", 30 * time.Second},
        {"0", 10 * time.Minute},
        {"-1", 10 * time.Minute},
        {"abc", 10 * time.Minute},
    }
    for _, tc := range cases {
        t.Setenv("SWARM_FARM_LEVEL20_FLEET_MINUTES", tc.raw)
        require.Equal(t, tc.expected, farmLevel20FleetDuration(),
            "raw %q", tc.raw)
    }

    t.Setenv("SWARM_FARM_LEVEL20_FLEET_MINUTES", "2")
    require.Equal(t,
        2*time.Minute+farmLevel20FleetStartupBudget+
            farmLevel20FleetOnlineWait+
            farmLevel20FleetShutdownGrace,
        farmLevel20FleetTimeout())
    require.Equal(t, 900*time.Second,
        farmLevel20FleetStartupBudget)
    require.Equal(t, 120*time.Second,
        farmLevel20FleetShutdownGrace)
}

// TestFarmLevel20FleetReportPath pins the timestamped artifact path under
// the metrics directory.
func TestFarmLevel20FleetReportPath(t *testing.T) {
    dir := t.TempDir()
    t.Setenv("SWARM_RUNS_DIR", dir)
    now := time.Date(2026, 12, 30, 20, 15, 5, 0, time.UTC)
    require.Equal(t,
        filepath.Join(dir, "farm-level20-fleet-20261230-201505.json"),
        farmLevel20FleetReportPath(now))
}

// farmLevel20FleetTestBots builds the 300 synthetic fleet bots with two
// samples each so finalize can rank every triple: every bot earns 3000 adena
// and one kill over the ten minute window.
func farmLevel20FleetTestBots() []*farmEfficiencyBot {
    return farmSyntheticTestBots(farmLevel20FleetMatrix,
        time.Date(2026, 12, 30, 20, 0, 0, 0, time.UTC),
        10*time.Minute, 3000)
}

// TestFarmLevel20FleetFinalize pins the ranked report, the JSON artifact and
// the log lines of a passing fleet finalize over the 100 triple matrix.
func TestFarmLevel20FleetFinalize(t *testing.T) {
    dir := t.TempDir()
    t.Setenv("SWARM_RUNS_DIR", dir)
    test := &Test{}
    test.setChecks(farmLevel20FleetChecks())
    require.NoError(t, finalizeFarmLevel20Fleet(test,
        farmLevel20FleetTestBots(), 10*time.Minute, 10*time.Minute))
    paths, err := filepath.Glob(
        filepath.Join(dir, "farm-level20-fleet-*.json"))
    require.NoError(t, err)
    require.Len(t, paths, 1)
    payload, err := os.ReadFile(paths[0])
    require.NoError(t, err)
    var report farmLevel20Report
    require.NoError(t, json.Unmarshal(payload, &report))
    require.Len(t, report.Triples, 100)
    require.InDelta(t, farmLevel20BaselineAdenaPerHour,
        report.BaselineAdenaPerHour, 1e-9)
    require.InDelta(t, 54000.0, report.BestAdenaPerHour, 1e-6)
    require.NotEmpty(t, report.Best)
    out := strings.Join(test.log, "\n")
    require.Contains(t, out, "farm-level20-fleet: JSON report")
    require.Contains(t, out, "farm-level20-fleet: best")
    require.Contains(t, out, "#63 farm-level20-fleet: fleet-063")
}

// leftPad3 renders a small positive integer in three digits.
func leftPad3(value int) string {
    text := itoa(value)
    for len(text) < 3 {
        text = "0" + text
    }

    return text
}
