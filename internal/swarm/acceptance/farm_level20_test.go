// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "testing"
    "time"

    "github.com/melg8/swarm/internal/swarm/huntdata"
    "github.com/melg8/swarm/internal/swarm/npcdata"
    "github.com/stretchr/testify/require"
)

// TestFarmLevel20Definition pins the scenario registration: the matrix owns
// temp144, runs under the window plus startup, online and shutdown budgets
// and carries the full 90 bot story.
func TestFarmLevel20Definition(t *testing.T) {
    defs := Definitions()
    require.NotEmpty(t, defs)
    def := defs[0]
    require.Equal(t, farmLevel20ScenarioID, def.ID)
    require.Equal(t, "temp144", def.Account)
    require.Equal(t, farmLevel20Timeout(), def.Timeout)
    require.NotNil(t, def.Scenario)
    for _, needle := range []string{
        "temp144", "temp233", "90 melee elven fighters",
        "30 triples", "level 20", "Giran-buyable D-grade shield and",
        "disjoint cells", "SWARM_FARM_LEVEL20_MINUTES",
        "ranked JSON report", "47710 adena/hour baseline",
    } {
        require.Contains(t, def.Description, needle)
    }
}

// TestFarmLevel20MatrixIntegrity pins the 30 triple matrix order, the
// contiguous temp144..temp233 account block, the level and gear flags and
// the category counts.
func TestFarmLevel20MatrixIntegrity(t *testing.T) {
    expectedLabels := []string{
        "solo-shield-high-a", "solo-shield-high-b",
        "solo-shield-high-c", "solo-shield-high-d",
        "solo-shield-mid-a", "solo-shield-mid-b",
        "solo-shield-mid-c", "solo-shield-mid-d",
        "solo-shield-low-a", "solo-shield-low-b",
        "solo-shield-low-c", "solo-shield-low-d",
        "solo-2h-high-a", "solo-2h-high-b",
        "solo-2h-mid-a", "solo-2h-mid-b",
        "party-shield-high-a", "party-shield-high-b",
        "party-shield-high-c", "party-shield-high-d",
        "party-shield-high-e", "party-shield-high-f",
        "party-shield-mid-a", "party-shield-mid-b",
        "party-2h-mid-a", "party-2h-mid-b",
        "party-2h-low-a", "party-2h-low-b",
        "free-shield", "free-2h",
    }
    require.Len(t, farmLevel20Triples, 30)
    require.NoError(t, validateFarmLevel20Triples(farmLevel20Triples))
    seenAccounts := make(map[string]bool, 90)
    counts := map[string]int{}
    for i, triple := range farmLevel20Triples {
        require.Equal(t, expectedLabels[i], triple.Label)
        require.Equal(t, farmLevel20Level, triple.Level)
        for j, account := range triple.Accounts {
            want := "temp" + itoa(144+i*3+j)
            require.Equal(t, want, account)
            require.False(t, seenAccounts[account])
            require.NotEqual(t, waterReproAccount, account)
            require.NotEqual(t, waterFixAccount, account)
            seenAccounts[account] = true
        }
        if triple.Pinned {
            require.True(t, triple.Party || triple.Cells[0] !=
                triple.Cells[1])
            if triple.Party {
                require.Equal(t, triple.Cells[0], triple.Cells[1])
                require.Equal(t, triple.Cells[0], triple.Cells[2])
            }
        } else {
            require.Equal(t, [3]string{"", "", ""}, triple.Cells)
        }
        key := fmt.Sprintf("party=%t/pinned=%t/%s",
            triple.Party, triple.Pinned, triple.Gear)
        counts[key]++
    }
    require.Len(t, seenAccounts, 90)
    require.Equal(t, map[string]int{
        "party=false/pinned=true/shield":     12,
        "party=false/pinned=true/twohander":  4,
        "party=true/pinned=true/shield":      8,
        "party=true/pinned=true/twohander":   4,
        "party=false/pinned=false/shield":    1,
        "party=false/pinned=false/twohander": 1,
    }, counts)
}

// TestFarmLevel20CellsExistEligibleDisjoint pins the cell registry contract:
// every pinned cell exists, holds an eligible level 20 mob and no two pinned
// triples share one cell; the two free triples name none.
func TestFarmLevel20CellsExistEligibleDisjoint(t *testing.T) {
    cells := farmEfficiencyCellIndex()
    owners := make(map[string]string, 60)
    for _, triple := range farmLevel20Triples {
        if !triple.Pinned {
            require.Equal(t, [3]string{"", "", ""}, triple.Cells)

            continue
        }
        local := make(map[string]bool, 3)
        low := triple.Level - 8
        if low < 1 {
            low = 1
        }
        for _, cellID := range triple.Cells {
            cell, ok := cells[cellID]
            require.True(t, ok, "cell %s exists", cellID)
            require.NotEmpty(t, cell.Mobs)
            eligible := false
            for _, mob := range cell.Mobs {
                if mob.Level >= low && mob.Level <= triple.Level+2 {
                    eligible = true

                    break
                }
            }
            require.True(t, eligible,
                "cell %s is eligible at level %d", cellID, triple.Level)
            if local[cellID] {
                require.True(t, triple.Party,
                    "only a party triple repeats cell %s", cellID)
            }
            local[cellID] = true
        }
        for cellID := range local {
            owner, shared := owners[cellID]
            require.False(t, shared,
                "cell %s is shared by %s and %s", cellID, owner,
                triple.Label)
            owners[cellID] = triple.Label
        }
        targets := farmEfficiencyTargetCells(triple)
        if triple.Party {
            require.Len(t, targets, 1)
        } else {
            require.Len(t, targets, 3)
        }
    }
    require.Len(t, owners, 60)
}

// TestFarmLevel20ValidationErrors pins the matrix validation failures: empty
// rows, duplicate labels and accounts, wrong level, unknown gear, free cells,
// unknown cells, solo repeats, party cell splits and shared cells.
func TestFarmLevel20ValidationErrors(t *testing.T) {
    base := farmLevel20Triples[0]
    party := farmLevel20Triples[16]
    free := farmLevel20Triples[28]

    require.ErrorContains(t, validateFarmLevel20Triples(nil),
        "matrix is empty")

    emptyLabel := base
    emptyLabel.Label = ""
    require.ErrorContains(t, validateFarmLevel20Triples(
        []farmEfficiencyTriple{emptyLabel}), "empty label")

    badLevel := base
    badLevel.Level = 19
    require.ErrorContains(t, validateFarmLevel20Triples(
        []farmEfficiencyTriple{badLevel}), "want 20")

    badGear := base
    badGear.Gear = "legendary"
    require.ErrorContains(t, validateFarmLevel20Triples(
        []farmEfficiencyTriple{badGear}), "unknown gear")

    freeCell := free
    freeCell.Cells[0] = "elven-hex-256"
    require.ErrorContains(t, validateFarmLevel20Triples(
        []farmEfficiencyTriple{freeCell}), "is free but names cell")

    emptyCell := base
    emptyCell.Cells[0] = ""
    require.ErrorContains(t, validateFarmLevel20Triples(
        []farmEfficiencyTriple{emptyCell}), "has an empty cell")

    unknownCell := base
    unknownCell.Cells[0] = "elven-hex-000"
    require.ErrorContains(t, validateFarmLevel20Triples(
        []farmEfficiencyTriple{unknownCell}), "unknown cell")

    duplicateAccount := base
    duplicateAccount.Accounts[1] = duplicateAccount.Accounts[0]
    require.ErrorContains(t, validateFarmLevel20Triples(
        []farmEfficiencyTriple{duplicateAccount}), "duplicate")

    soloRepeat := base
    soloRepeat.Cells[1] = soloRepeat.Cells[0]
    require.ErrorContains(t, validateFarmLevel20Triples(
        []farmEfficiencyTriple{soloRepeat}), "repeats cell")

    partySplit := party
    partySplit.Cells[1] = "elven-hex-254"
    require.ErrorContains(t, validateFarmLevel20Triples(
        []farmEfficiencyTriple{partySplit}), "names two cells")

    duplicateLabel := party
    duplicateLabel.Label = base.Label
    require.ErrorContains(t, validateFarmLevel20Triples(
        []farmEfficiencyTriple{base, duplicateLabel}), "duplicate")

    shared := base
    shared.Label = "shared"
    shared.Accounts = [3]string{"temp900", "temp901", "temp902"}
    require.ErrorContains(t, validateFarmLevel20Triples(
        []farmEfficiencyTriple{base, shared}), "shares pinned cell")
}

// TestFarmLevel20Kits pins both D-grade kits: the row counts, the weapon
// hands, the shared armor and jewelry rows, the potion stack and the fresh
// copy contract.
func TestFarmLevel20Kits(t *testing.T) {
    shield := farmLevel20Kit(farmLevel20GearShield)
    require.Len(t, shield, farmLevel20ShieldKitRows)
    require.NoError(t, validateFarmLevel20Kit(
        farmLevel20GearShield, shield))
    require.Equal(t, int32(129), shield[0].ItemID)
    require.Equal(t, int32(629), shield[1].ItemID)
    require.Equal(t, int32(851), shield[7].ItemID)
    require.Equal(t, int32(851), shield[8].ItemID)
    require.Equal(t, int32(882), shield[9].ItemID)
    require.Equal(t, int32(882), shield[10].ItemID)
    require.Equal(t, int32(914), shield[11].ItemID)

    twohander := farmLevel20Kit(farmLevel20GearTwohander)
    require.Len(t, twohander, farmLevel20TwohanderKitRows)
    require.NoError(t, validateFarmLevel20Kit(
        farmLevel20GearTwohander, twohander))
    require.Equal(t, int32(124), twohander[0].ItemID)
    for _, item := range twohander {
        require.NotEqual(t, int32(129), item.ItemID)
        require.NotEqual(t, int32(629), item.ItemID)
    }
    for _, kit := range [][]ResetItem{shield, twohander} {
        for _, item := range kit {
            require.Positive(t, item.Count)
            require.NotEqual(t, adenaItemID, item.ItemID)
            if item.ItemID == farmEfficiencyPotionID {
                require.Equal(t, farmEfficiencyPotionCount, item.Count)

                continue
            }
            require.Equal(t, int32(1), item.Count)
            _, ok := npcdata.ItemGearStats(item.ItemID)
            require.True(t, ok)
        }
        last := kit[len(kit)-1]
        require.Equal(t, farmEfficiencyPotionID, last.ItemID)
    }
    copied := farmLevel20Kit(farmLevel20GearShield)
    copied[0].ItemID = 1
    require.NotEqual(t, int32(1),
        farmLevel20Kit(farmLevel20GearShield)[0].ItemID,
        "the kit answers a fresh copy")
    require.Nil(t, farmLevel20Kit("plate"))
}

// TestFarmLevel20KitValidationRejects pins the kit rejection paths: unknown
// gear, wrong row count, missing hands, shield and two-hander swaps, injected
// adena, non-positive counts, unknown items and potion stack errors.
func TestFarmLevel20KitValidationRejects(t *testing.T) {
    gear := farmLevel20GearShield
    twoh := farmLevel20GearTwohander
    require.ErrorContains(t, validateFarmLevel20Kit("plate",
        farmLevel20Kit(gear)), "unknown kit")
    require.ErrorContains(t, validateFarmLevel20Kit(gear,
        farmLevel20Kit(gear)[:12]), "holds 12 rows, want 13")
    require.ErrorContains(t, validateFarmLevel20Kit(twoh,
        farmLevel20Kit(twoh)[:11]), "holds 11 rows, want 12")

    noWeapon := farmLevel20Kit(gear)
    noWeapon[0].ItemID = 352
    require.ErrorContains(t, validateFarmLevel20Kit(gear, noWeapon),
        "want 1/0/1")

    noShield := farmLevel20Kit(gear)
    noShield[1].ItemID = 352
    require.ErrorContains(t, validateFarmLevel20Kit(gear, noShield),
        "want 1/0/1")

    shieldSwap := farmLevel20Kit(gear)
    shieldSwap[0].ItemID = 124
    require.ErrorContains(t, validateFarmLevel20Kit(gear, shieldSwap),
        "want 1/0/1")

    twohHandSwap := farmLevel20Kit(twoh)
    twohHandSwap[0].ItemID = 129
    require.ErrorContains(t, validateFarmLevel20Kit(twoh,
        twohHandSwap), "want 0/1/0")

    twohShield := farmLevel20Kit(twoh)
    twohShield[1].ItemID = 629
    require.ErrorContains(t, validateFarmLevel20Kit(twoh, twohShield),
        "want 0/1/0")

    withAdena := farmLevel20Kit(gear)
    withAdena[0].ItemID = adenaItemID
    require.ErrorContains(t, validateFarmLevel20Kit(gear, withAdena),
        "must not inject adena")

    zeroCount := farmLevel20Kit(gear)
    zeroCount[0].Count = 0
    require.ErrorContains(t, validateFarmLevel20Kit(gear, zeroCount),
        "non-positive count")

    unknown := farmLevel20Kit(gear)
    unknown[0].ItemID = 999999
    require.ErrorContains(t, validateFarmLevel20Kit(gear, unknown),
        "no gear stats")

    noPotion := farmLevel20Kit(gear)
    noPotion[12].ItemID = 352
    require.ErrorContains(t, validateFarmLevel20Kit(gear, noPotion),
        "0 potion stacks, want 1")

    twoPotions := farmLevel20Kit(twoh)
    twoPotions[10].ItemID = farmEfficiencyPotionID
    require.ErrorContains(t, validateFarmLevel20Kit(twoh, twoPotions),
        "2 potion stacks, want 1")
}

// TestFarmLevel20Slots pins the slot geometry: the free triples wake at the
// neutral elven hunting-ground staging point, solo slots wake on their cell
// focus and party followers shift +120 on X and Y around the shared cell.
func TestFarmLevel20Slots(t *testing.T) {
    free, err := farmMatrixSlots(farmLevel20Triples[28], nil)
    require.NoError(t, err)
    require.Len(t, free, 3)
    for i, slot := range free {
        require.Equal(t, farmLevel20Triples[28].Accounts[i],
            slot.Account)
        require.Empty(t, slot.Cell)
        require.Equal(t, farmEfficiencyFreeSpotX, slot.X)
        require.Equal(t, farmEfficiencyFreeSpotY, slot.Y)
        require.Equal(t, fleetSpawnZ(nil, slot.X, slot.Y), slot.Z)
    }

    cells := farmEfficiencyCellIndex()
    solo, err := farmMatrixSlots(farmLevel20Triples[0], nil)
    require.NoError(t, err)
    require.Len(t, solo, 3)
    for i, slot := range solo {
        cell := cells[farmLevel20Triples[0].Cells[i]]
        require.Equal(t, farmLevel20Triples[0].Cells[i], slot.Cell)
        require.Equal(t, farmLevel20Triples[0].Accounts[i],
            slot.Account)
        require.Equal(t, cell.FocusX, slot.X)
        require.Equal(t, cell.FocusY, slot.Y)
        require.Equal(t, fleetSpawnZ(nil, cell.FocusX, cell.FocusY),
            slot.Z)
    }

    partyTriple := farmLevel20Triples[16]
    party, err := farmMatrixSlots(partyTriple, nil)
    require.NoError(t, err)
    require.Len(t, party, 3)
    focus := cells[partyTriple.Cells[0]]
    require.Equal(t, focus.FocusX, party[0].X)
    require.Equal(t, focus.FocusY, party[0].Y)
    require.Equal(t, focus.FocusX+farmEfficiencyCellOffset,
        party[1].X)
    require.Equal(t, focus.FocusY, party[1].Y)
    require.Equal(t, focus.FocusX, party[2].X)
    require.Equal(t, focus.FocusY+farmEfficiencyCellOffset,
        party[2].Y)
    for _, slot := range party {
        require.Equal(t, partyTriple.Cells[0], slot.Cell)
    }

    bad := farmLevel20Triples[0]
    bad.Cells[0] = "elven-hex-000"
    _, err = farmMatrixSlots(bad, nil)
    require.ErrorContains(t, err, "unknown cell")
}

// TestFarmLevel20Reset pins the injected start state of both kits at level
// 20: bottom experience, empty wallet and SP, the exact kit in the bag and
// the stat-scaled vitals.
func TestFarmLevel20Reset(t *testing.T) {
    triple := farmLevel20Triples[0]
    slots, err := farmMatrixSlots(triple, nil)
    require.NoError(t, err)
    reset := farmLevel20Reset(slots[0], triple)
    require.Equal(t, triple.Accounts[0], reset.Account)
    require.Equal(t, triple.Accounts[0], reset.Char)
    require.Equal(t, farmLevel20Level, reset.Level)
    require.Equal(t, reset.Exp, soakExperienceTable[19])
    require.Equal(t, int64(0), reset.SP)
    require.Equal(t, int64(0), reset.Adena)
    require.Equal(t, farmLevel20ShieldKit, reset.Items)
    require.Equal(t, slots[0].X, reset.X)
    require.Equal(t, slots[0].Y, reset.Y)
    require.Equal(t, slots[0].Z, reset.Z)
    hp, mp, cp := farmEfficiencyVitals(20)
    require.Equal(t, hp, reset.MaxHP)
    require.Equal(t, mp, reset.MaxMP)
    require.Equal(t, cp, reset.MaxCP)

    twohander := farmLevel20Triples[12]
    twohSlots, err := farmMatrixSlots(twohander, nil)
    require.NoError(t, err)
    twohReset := farmLevel20Reset(twohSlots[2], twohander)
    require.Equal(t, farmLevel20Level, twohReset.Level)
    require.Equal(t, farmLevel20TwohanderKit, twohReset.Items)
}

// TestFarmLevel20PartyHub pins the party hub wiring: a party triple
// registers one group led by its first account with all three members, while
// solo and free triples carry no hub.
func TestFarmLevel20PartyHub(t *testing.T) {
    require.Nil(t, farmLevel20PartyHub(farmLevel20Triples[0]))
    require.Nil(t, farmLevel20PartyHub(farmLevel20Triples[28]))
    triple := farmLevel20Triples[16]
    hub := farmLevel20PartyHub(triple)
    require.NotNil(t, hub)
    for _, account := range triple.Accounts {
        leader, members, ok := hub.GroupOf(account)
        require.True(t, ok)
        require.Equal(t, triple.Accounts[0], leader)
        require.Equal(t, []string{
            triple.Accounts[0], triple.Accounts[1], triple.Accounts[2],
        }, members)
    }
    _, _, ok := hub.GroupOf("temp1")
    require.False(t, ok)
}

// TestFarmLevel20Ceilings pins the ceiling model on the level 20 matrix: the
// pinned triples match the manual cell respawn sum and the free triples
// carry no ceiling.
func TestFarmLevel20Ceilings(t *testing.T) {
    for _, triple := range farmLevel20Triples {
        if !triple.Pinned {
            require.InDelta(t, 0.0,
                farmEfficiencyCeilingAdenaPerHour(triple), 1e-9)
            require.Empty(t, farmEfficiencyTargetCells(triple))

            continue
        }
        require.InDelta(t, manualFarmCeiling(triple),
            farmEfficiencyCeilingAdenaPerHour(triple), 1e-6,
            triple.Label)
    }
    require.Greater(t,
        farmEfficiencyCeilingAdenaPerHour(farmLevel20Triples[0]), 0.0)
}

// TestFarmLevel20ReportPath pins the timestamped artifact path under the
// metrics directory.
func TestFarmLevel20ReportPath(t *testing.T) {
    dir := t.TempDir()
    t.Setenv("SWARM_RUNS_DIR", dir)
    now := time.Date(2026, 12, 30, 14, 30, 5, 0, time.UTC)
    require.Equal(t,
        filepath.Join(dir, "farm-level20-20261230-143005.json"),
        farmLevel20ReportPath(now))
}

// TestFarmLevel20JSONReport pins the JSON artifact round trip and the
// baseline comparison fields.
func TestFarmLevel20JSONReport(t *testing.T) {
    report := farmLevel20Report{
        GeneratedAt:          "2026-12-30T14:30:05Z",
        WindowSeconds:        180,
        RequestedMinutes:     3,
        BaselineAdenaPerHour: farmLevel20BaselineAdenaPerHour,
        Triples: []farmTripleReport{{
            Label: "solo-shield-high-a", Level: 20,
            Gear: farmLevel20GearShield, Party: false, Pinned: true,
            Accounts: []string{
                "temp144", "temp145", "temp146",
            },
            TargetCells: []string{
                "elven-hex-225", "elven-hex-164", "elven-hex-165",
            },
            CeilingAdenaPerHour: 50000.5,
            TotalAdenaDelta:     3000,
            AdenaPerHour:        60000,
            AdenaPerHourPerBot:  20000,
            Kills:               10,
            KillsPerHour:        200,
            AdenaPerKill:        300,
            ExpDelta:            3000,
            ExpPerHour:          60000,
            Deaths:              1,
            CeilingCapture:      1.2,
            Bots: []farmBotStats{{
                Account: "temp144", AdenaDelta: 600, AdenaEnd: 600,
                Kills: 4, Deaths: 0, Level: 20, ExpDelta: 1000,
                HPMinPct: 10, HPEndPct: 20, ManaMinPct: 15,
                ManaEndPct: 25, Dead: true, DeadSeconds: 2,
                WalkingSeconds: 3, OfflineSeconds: 4,
                CellsVisited: []string{"elven-hex-225"},
                LastCell:     "elven-hex-225", WeaponWorn: true,
            }},
        }},
        Best:              "solo-shield-high-a",
        BestAdenaPerHour:  60000,
        BestVsBaselinePct: 25.76,
        Target:            farmLevel20BaselineAdenaPerHour,
    }
    path := filepath.Join(t.TempDir(), "nested", "report.json")
    require.NoError(t, writeFarmLevel20Report(report, path))
    payload, err := os.ReadFile(path)
    require.NoError(t, err)
    var decoded farmLevel20Report
    require.NoError(t, json.Unmarshal(payload, &decoded))
    require.Equal(t, report, decoded)
    for _, key := range []string{
        `"baselineAdenaPerHour"`, `"bestAdenaPerHour"`,
        `"bestVsBaselinePct"`, `"generatedAt"`, `"triples"`,
    } {
        require.Contains(t, string(payload), key)
    }
}

// TestFarmLevel20ChecksList pins the five check story: the online gate then
// the window, armed, kills and baseline target verdicts, all still open.
func TestFarmLevel20ChecksList(t *testing.T) {
    checks := farmLevel20Checks()
    require.Len(t, checks, 5)
    expected := []string{
        checkOnline, checkFarmWindow, checkFarmArmed, checkFarmKills,
        checkFarmTarget,
    }
    for i, check := range checks {
        require.Equal(t, expected[i], check.ID)
        require.NotEmpty(t, check.Label)
        require.False(t, check.Done)
        require.Empty(t, check.Detail)
    }
}

// TestFarmLevel20ApplyChecksPass pins the passing verdict: the window holds,
// every bot is armed, every triple scored and the best triple beats the live
// baseline; a single idle bot stays visible but does not fail.
func TestFarmLevel20ApplyChecksPass(t *testing.T) {
    test := &Test{}
    test.setChecks(farmLevel20Checks())
    ranked := []farmTripleReport{
        {
            Label:        "solo-shield-high-a",
            AdenaPerHour: farmLevel20BaselineAdenaPerHour + 1,
            Bots: []farmBotStats{
                {WeaponWorn: true, Kills: 1},
                {WeaponWorn: true, Kills: 1},
                {WeaponWorn: true, Kills: 1},
            },
        },
        {
            Label:        "free-2h",
            AdenaPerHour: 100,
            Bots: []farmBotStats{
                {WeaponWorn: true, Kills: 1},
                {WeaponWorn: true, Kills: 0, LastCell: "elven-hex-130"},
                {WeaponWorn: true, Kills: 1},
            },
        },
    }
    broken := applyFarmLevel20Checks(test, ranked,
        3*time.Minute, 3*time.Minute)
    require.Empty(t, broken)
    require.NoError(t, farmLevel20VerdictError(broken))
    for i := 1; i < len(test.checks); i++ {
        require.True(t, test.checks[i].Done, test.checks[i].ID)
        require.NotEmpty(t, test.checks[i].Detail)
    }
    require.Contains(t, test.checks[3].Detail, "2 of 2 triples")
    require.Contains(t, test.checks[3].Detail, "5 of 6 bots")
    require.Contains(t, test.checks[4].Detail, "47710")
}

// TestFarmLevel20ApplyChecksKillQuorum pins the two thirds kill quorum: two
// scoring triples of three pass, one of three fails the kills check.
func TestFarmLevel20ApplyChecksKillQuorum(t *testing.T) {
    scored := func(scoring int) []farmTripleReport {
        reports := make([]farmTripleReport, 0, 3)
        for i := range 3 {
            kills := int64(0)
            if i < scoring {
                kills = 1
            }
            reports = append(reports, farmTripleReport{
                Label:        fmt.Sprintf("t%d", i),
                AdenaPerHour: farmLevel20BaselineAdenaPerHour + 1,
                Bots: []farmBotStats{{
                    WeaponWorn: true, Kills: kills,
                }},
            })
        }

        return reports
    }
    test := &Test{}
    test.setChecks(farmLevel20Checks())
    broken := applyFarmLevel20Checks(test, scored(2),
        3*time.Minute, 3*time.Minute)
    require.Empty(t, broken)
    require.True(t, test.checks[3].Done)
    test = &Test{}
    test.setChecks(farmLevel20Checks())
    broken = applyFarmLevel20Checks(test, scored(1),
        3*time.Minute, 3*time.Minute)
    require.Len(t, broken, 1)
    require.Contains(t, broken[0], checkFarmKills)
    require.Contains(t, test.checks[3].Detail, "1 of 3 triples")
}

// TestFarmLevel20ApplyChecksFail pins the failing verdict: a truncated
// window, missing weapon, no kills and a below-baseline rate each fail their
// check in order and the verdict error names every failed check.
func TestFarmLevel20ApplyChecksFail(t *testing.T) {
    test := &Test{}
    test.setChecks(farmLevel20Checks())
    ranked := []farmTripleReport{{
        Label:        "weak",
        AdenaPerHour: 100,
        Bots: []farmBotStats{
            {WeaponWorn: false, Kills: 0},
            {WeaponWorn: true, Kills: 0},
        },
    }}
    broken := applyFarmLevel20Checks(test, ranked,
        3*time.Minute, time.Second)
    require.Len(t, broken, 4)
    require.Contains(t, broken[0], checkFarmWindow)
    require.Contains(t, broken[1], checkFarmArmed)
    require.Contains(t, broken[2], checkFarmKills)
    require.Contains(t, broken[3], checkFarmTarget)
    require.Contains(t, test.checks[2].Detail, "1 of 2")
    require.Contains(t, test.checks[3].Detail, "0 of 1 triples")
    require.Contains(t, test.checks[3].Detail, "0 of 2 bots")
    require.Contains(t, test.checks[4].Detail, "47710")
    for i := 1; i < len(test.checks); i++ {
        require.False(t, test.checks[i].Done, test.checks[i].ID)
    }
    err := farmLevel20VerdictError(broken)
    require.Error(t, err)
    require.Contains(t, err.Error(), "farm level20 failed")
    for _, part := range broken {
        require.Contains(t, err.Error(), part)
    }
}

// TestFarmLevel20IdleBotAndTripleLine pins the level 20 log helpers: the
// idle bot line names the account, label and last cell, and the triple line
// carries the scenario prefix and the triple metrics.
func TestFarmLevel20IdleBotAndTripleLine(t *testing.T) {
    test := &Test{}
    report := farmTripleReport{
        Label: "free-shield", Level: 20, Gear: farmLevel20GearShield,
        Pinned: false, AdenaPerHour: 50000, AdenaPerHourPerBot: 16667,
        Kills: 12, Deaths: 1, ExpPerHour: 4000,
        Bots: []farmBotStats{
            {
                Account: "temp144", Kills: 0,
                LastCell: "elven-hex-130",
            },
            {Account: "temp145", Kills: 2, LastCell: "elven-hex-131"},
        },
    }
    logFarmLevel20IdleBots(test, report)
    out := strings.Join(test.log, "\n")
    require.Contains(t, out,
        "farm-level20: temp144 (free-shield) scored no kill,"+
            " last cell elven-hex-130")
    require.NotContains(t, out, "temp145")

    line := farmLevel20TripleLine(report)
    require.Contains(t, line, "farm-level20: free-shield l20 shield")
    require.Contains(t, line, "party=false pinned=false")
    require.Contains(t, line, "50000 adena/h")
    require.Contains(t, line, "16667")
    require.Contains(t, line, "12 kills")
    require.Contains(t, line, "1 deaths")
    require.Contains(t, line, "4000 exp/h")
}

// farmLevel20TestBots builds the 90 synthetic bots with two samples each so
// finalize can rank every triple: every bot earns 2000 adena and one kill
// over the three minute window.
func farmLevel20TestBots() []*farmEfficiencyBot {
    start := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
    end := start.Add(3 * time.Minute)
    bots := make([]*farmEfficiencyBot, 0, 90)
    for _, triple := range farmLevel20Triples {
        for _, account := range triple.Accounts {
            bots = append(bots, &farmEfficiencyBot{
                triple: triple,
                slot: farmEfficiencySlot{
                    Account: account,
                    Cell:    triple.Cells[0],
                    X:       0,
                    Y:       0,
                    Z:       0,
                },
                manager: nil,
                samples: []farmBotSample{
                    {
                        At: start, Online: true, Adena: 0, Kills: 0,
                        Level: 20, HPPct: 100, ManaPct: 100,
                        WeaponWorn: true,
                    },
                    {
                        At: end, Online: true, Adena: 2000, Kills: 1,
                        Level: 20, HPPct: 100, ManaPct: 100,
                        WeaponWorn: true,
                    },
                },
            })
        }
    }

    return bots
}

// TestFarmLevel20Finalize pins the ranked report, the JSON artifact and the
// log lines of a passing finalize over the full 30 triple matrix.
func TestFarmLevel20Finalize(t *testing.T) {
    dir := t.TempDir()
    t.Setenv("SWARM_RUNS_DIR", dir)
    test := &Test{}
    test.setChecks(farmLevel20Checks())
    bots := farmLevel20TestBots()
    require.NoError(t, finalizeFarmLevel20(test, bots,
        3*time.Minute, 3*time.Minute))
    paths, err := filepath.Glob(
        filepath.Join(dir, "farm-level20-*.json"))
    require.NoError(t, err)
    require.Len(t, paths, 1)
    payload, err := os.ReadFile(paths[0])
    require.NoError(t, err)
    var report farmLevel20Report
    require.NoError(t, json.Unmarshal(payload, &report))
    require.Len(t, report.Triples, 30)
    require.InDelta(t, farmLevel20BaselineAdenaPerHour,
        report.BaselineAdenaPerHour, 1e-9)
    require.InDelta(t, farmLevel20BaselineAdenaPerHour,
        report.Target, 1e-9)
    require.InDelta(t, 120000.0, report.BestAdenaPerHour, 1e-6)
    require.Greater(t, report.BestVsBaselinePct, 0.0)
    require.NotEmpty(t, report.Best)
    out := strings.Join(test.log, "\n")
    require.Contains(t, out, "farm-level20: JSON report")
    require.Contains(t, out, "farm-level20: best")
    require.Contains(t, out, "farm-level20: #1 ")
}

// TestFarmLevel20FinalizeReportFailure pins the write failure path: the
// verdict names the report error when the metrics directory cannot be
// created.
func TestFarmLevel20FinalizeReportFailure(t *testing.T) {
    dir := t.TempDir()
    blocker := filepath.Join(dir, "blocker")
    require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o600))
    t.Setenv("SWARM_RUNS_DIR", blocker)
    test := &Test{}
    test.setChecks(farmLevel20Checks())
    err := finalizeFarmLevel20(test, farmLevel20TestBots(),
        3*time.Minute, 3*time.Minute)
    require.Error(t, err)
    require.Contains(t, err.Error(), "report (")
    require.Contains(t, strings.Join(test.log, "\n"),
        "farm-level20: the JSON report failed")
}

// TestFarmLevel20DurationAndTimeout pins the env window parsing and the
// timeout budget: positive floats override the default, invalid or empty
// values fall back, and the timeout adds the startup, online and shutdown
// budgets.
func TestFarmLevel20DurationAndTimeout(t *testing.T) {
    cases := []struct {
        raw      string
        expected time.Duration
    }{
        {"", 3 * time.Minute},
        {"1.5", 90 * time.Second},
        {"0.25", 15 * time.Second},
        {"0", 3 * time.Minute},
        {"-2", 3 * time.Minute},
        {"abc", 3 * time.Minute},
    }
    for _, tc := range cases {
        t.Setenv("SWARM_FARM_LEVEL20_MINUTES", tc.raw)
        require.Equal(t, tc.expected, farmLevel20Duration(),
            "raw %q", tc.raw)
    }

    t.Setenv("SWARM_FARM_LEVEL20_MINUTES", "2")
    require.Equal(t, 2*time.Minute+farmLevel20StartupBudget+
        onlineWait+farmLevel20ShutdownGrace,
        farmLevel20Timeout())
    require.Equal(t, 2*time.Minute, farmLevel20Duration())
    require.InDelta(t, 47709.7,
        farmLevel20BaselineAdenaPerHour, 1e-9)
    require.Equal(t, time.Second, farmLevel20SamplePeriod)
    require.Equal(t, 60*time.Second, farmLevel20ShutdownGrace)
    require.Equal(t, 720*time.Second, farmLevel20StartupBudget)
    require.Equal(t, int32(20), farmLevel20Level)
    require.Equal(t, 13, farmLevel20ShieldKitRows)
    require.Equal(t, 12, farmLevel20TwohanderKitRows)
}

// TestFarmLevel20CellsArePopulated pins the matrix cell subset of the elven
// registry: every pinned cell id exists in huntdata.ElvenHuntingCells.
func TestFarmLevel20CellsArePopulated(t *testing.T) {
    registry := map[string]bool{}
    for _, cell := range huntdata.ElvenHuntingCells() {
        registry[cell.ID] = true
    }
    for _, triple := range farmLevel20Triples {
        for _, cellID := range triple.Cells {
            if cellID == "" {
                continue
            }
            require.True(t, registry[cellID], cellID)
        }
    }
}
