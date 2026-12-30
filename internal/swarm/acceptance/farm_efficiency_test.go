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
    "github.com/melg8/swarm/internal/swarm/npcdata"
    "github.com/stretchr/testify/require"
)

// TestFarmEfficiencyDefinition pins the scenario registration: the matrix
// owns temp30, runs under the window plus startup and shutdown budget and
// carries the full matrix story.
func TestFarmEfficiencyDefinition(t *testing.T) {
    defs := Definitions()
    require.NotEmpty(t, defs)
    def := defs[2]
    require.Equal(t, farmEfficiencyScenarioID, def.ID)
    require.Equal(t, "temp30", def.Account)
    require.Equal(t, farmEfficiencyTimeout(), def.Timeout)
    require.NotNil(t, def.Scenario)
    for _, needle := range []string{
        "temp30", "temp53", "24", "melee", "elven fighters",
        "eight triples", "18, 15 and 12", "top and mid gear",
        "party and solo", "pinned and free", "disjoint cells",
        "SWARM_FARM_EFFICIENCY_MINUTES", "ranked JSON report",
        "30000 adena/hour",
    } {
        require.Contains(t, def.Description, needle)
    }
}

// TestFarmEfficiencyMatrixIntegrity pins the exact eight triple matrix:
// order, labels, levels, gear, party and pin flags, accounts and cells.
func TestFarmEfficiencyMatrixIntegrity(t *testing.T) {
    expected := []farmEfficiencyTriple{
        {
            Label: "solo-top-l18-high", Level: 18,
            Gear: "top", Party: false, Pinned: true,
            Accounts: [3]string{"temp30", "temp31", "temp32"},
            Cells: [3]string{
                "elven-hex-256", "elven-hex-277", "elven-hex-254",
            },
        },
        {
            Label: "party-top-l18-high", Level: 18,
            Gear: "top", Party: true, Pinned: true,
            Accounts: [3]string{"temp33", "temp34", "temp35"},
            Cells: [3]string{
                "elven-hex-252", "elven-hex-252", "elven-hex-252",
            },
        },
        {
            Label: "solo-top-l15-midhigh", Level: 15,
            Gear: "top", Party: false, Pinned: true,
            Accounts: [3]string{"temp36", "temp37", "temp38"},
            Cells: [3]string{
                "elven-hex-226", "elven-hex-209", "elven-hex-217",
            },
        },
        {
            Label: "party-top-l15-midhigh", Level: 15,
            Gear: "top", Party: true, Pinned: true,
            Accounts: [3]string{"temp39", "temp40", "temp41"},
            Cells: [3]string{
                "elven-hex-225", "elven-hex-225", "elven-hex-225",
            },
        },
        {
            Label: "solo-top-l12-mid", Level: 12,
            Gear: "top", Party: false, Pinned: true,
            Accounts: [3]string{"temp42", "temp43", "temp44"},
            Cells: [3]string{
                "elven-hex-168", "elven-hex-165", "elven-hex-164",
            },
        },
        {
            Label: "solo-mid-l18-high", Level: 18,
            Gear: "mid", Party: false, Pinned: true,
            Accounts: [3]string{"temp45", "temp46", "temp47"},
            Cells: [3]string{
                "elven-hex-238", "elven-hex-292", "elven-hex-288",
            },
        },
        {
            Label: "solo-top-l18-free", Level: 18,
            Gear: "top", Party: false, Pinned: false,
            Accounts: [3]string{"temp48", "temp49", "temp50"},
            Cells:    [3]string{"", "", ""},
        },
        {
            Label: "solo-top-l18-midband", Level: 18,
            Gear: "top", Party: false, Pinned: true,
            Accounts: [3]string{"temp51", "temp52", "temp53"},
            Cells: [3]string{
                "elven-hex-190", "elven-hex-193", "elven-hex-229",
            },
        },
    }
    require.Equal(t, expected, farmEfficiencyTriples)
    require.NoError(t, validateFarmEfficiencyTriples(
        farmEfficiencyTriples))
    seenAccounts := make(map[string]bool, 24)
    for _, triple := range farmEfficiencyTriples {
        for _, account := range triple.Accounts {
            require.False(t, seenAccounts[account],
                "account %s appears once", account)
            seenAccounts[account] = true
        }
    }
    require.Len(t, seenAccounts, 24)
    for suffix := 30; suffix <= 53; suffix++ {
        account := "temp" + itoa(suffix)
        require.True(t, seenAccounts[account],
            "account %s rides the matrix", account)
    }
}

// TestFarmEfficiencyCellsExistEligibleDisjoint pins the cell registry
// contract: every pinned cell exists, holds an eligible mob for its triple
// level and no two pinned triples share one cell; the free triple names none.
func TestFarmEfficiencyCellsExistEligibleDisjoint(t *testing.T) {
    cells := farmEfficiencyCellIndex()
    owners := make(map[string]string, 21)
    for _, triple := range farmEfficiencyTriples {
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
            require.True(t, ok, "cell %s exists in the registry", cellID)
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
    }
    require.Len(t, owners, 17)
}

// TestFarmEfficiencyValidationErrors pins the matrix validation failures:
// empty rows, duplicate labels and accounts, bad levels and gear, free
// cells, unknown cells, solo repeats, party cell splits and shared cells.
func TestFarmEfficiencyValidationErrors(t *testing.T) {
    base := farmEfficiencyTriples[0]
    alt := farmEfficiencyTriples[1]

    require.Error(t, validateFarmEfficiencyTriples(nil))

    emptyLabel := base
    emptyLabel.Label = ""
    require.ErrorContains(t, validateFarmEfficiencyTriples(
        []farmEfficiencyTriple{emptyLabel}), "empty label")

    badLevel := base
    badLevel.Level = 0
    require.ErrorContains(t, validateFarmEfficiencyTriples(
        []farmEfficiencyTriple{badLevel}), "invalid level")

    badGear := base
    badGear.Gear = "legendary"
    require.ErrorContains(t, validateFarmEfficiencyTriples(
        []farmEfficiencyTriple{badGear}), "unknown gear")

    freeCell := base
    freeCell.Pinned = false
    freeCell.Cells[0] = "elven-hex-256"
    require.ErrorContains(t, validateFarmEfficiencyTriples(
        []farmEfficiencyTriple{freeCell}), "is free but names cell")

    unknownCell := base
    unknownCell.Cells[0] = "elven-hex-000"
    require.ErrorContains(t, validateFarmEfficiencyTriples(
        []farmEfficiencyTriple{unknownCell}), "unknown cell")

    duplicateAccount := base
    duplicateAccount.Accounts[1] = duplicateAccount.Accounts[0]
    require.ErrorContains(t, validateFarmEfficiencyTriples(
        []farmEfficiencyTriple{duplicateAccount}), "duplicate")

    soloRepeat := base
    soloRepeat.Cells[1] = soloRepeat.Cells[0]
    require.ErrorContains(t, validateFarmEfficiencyTriples(
        []farmEfficiencyTriple{soloRepeat}), "repeats cell")

    partySplit := alt
    partySplit.Cells[1] = "elven-hex-254"
    require.ErrorContains(t, validateFarmEfficiencyTriples(
        []farmEfficiencyTriple{partySplit}), "names two cells")

    duplicateLabel := alt
    duplicateLabel.Label = base.Label
    require.ErrorContains(t, validateFarmEfficiencyTriples(
        []farmEfficiencyTriple{base, duplicateLabel}), "duplicate")

    shared := alt
    shared.Label = "other"
    shared.Party = false
    shared.Accounts = [3]string{"temp90", "temp91", "temp92"}
    shared.Cells = [3]string{
        "elven-hex-256", "elven-hex-277", "elven-hex-254",
    }
    require.ErrorContains(t, validateFarmEfficiencyTriples(
        []farmEfficiencyTriple{base, shared}), "shares pinned cell")
}

// TestFarmEfficiencyKits pins both gear kits: twelve wearables plus the
// potion stack, one right hand weapon, one left hand shield, no adena and
// the expected jewelry rows.
func TestFarmEfficiencyKits(t *testing.T) {
    for _, gear := range []string{
        farmEfficiencyGearTop, farmEfficiencyGearMid,
    } {
        kit := farmEfficiencyKit(gear)
        require.Len(t, kit, farmEfficiencyKitRows)
        require.NoError(t, validateFarmEfficiencyKit(gear, kit))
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
        require.Equal(t, farmEfficiencyPotionID, kit[12].ItemID)
        copied := farmEfficiencyKit(gear)
        copied[0].ItemID = 1
        require.NotEqual(t, int32(1), farmEfficiencyKit(gear)[0].ItemID,
            "the kit answers a fresh copy")
    }
    top := farmEfficiencyKit(farmEfficiencyGearTop)
    require.Equal(t, int32(82), top[0].ItemID)
    require.Equal(t, int32(634), top[1].ItemID)
    require.Equal(t, int32(889), top[9].ItemID)
    require.Equal(t, int32(889), top[10].ItemID)
    require.Equal(t, int32(920), top[11].ItemID)
    mid := farmEfficiencyKit(farmEfficiencyGearMid)
    require.Equal(t, int32(135), mid[0].ItemID)
    require.Equal(t, int32(630), mid[1].ItemID)
    require.Equal(t, int32(845), mid[7].ItemID)
    require.Equal(t, int32(845), mid[8].ItemID)
    require.Equal(t, int32(882), mid[9].ItemID)
    require.Equal(t, int32(882), mid[10].ItemID)
    require.Equal(t, int32(908), mid[11].ItemID)
}

// TestFarmEfficiencyKitValidationRejects pins the kit rejection paths:
// wrong length, non-positive counts, injected adena, missing hands and
// unknown gear items.
func TestFarmEfficiencyKitValidationRejects(t *testing.T) {
    top := farmEfficiencyGearTop
    kit := farmEfficiencyKit(top)
    require.ErrorContains(t, validateFarmEfficiencyKit(top, kit[:11]),
        "holds 11 rows")

    noWeapon := farmEfficiencyKit(top)
    noWeapon[0].ItemID = 504
    require.ErrorContains(t, validateFarmEfficiencyKit(top, noWeapon),
        "0 weapons")

    noShield := farmEfficiencyKit(top)
    noShield[1].ItemID = 2476
    require.ErrorContains(t, validateFarmEfficiencyKit(top, noShield),
        "0 shields")

    withAdena := farmEfficiencyKit(top)
    withAdena[0].ItemID = adenaItemID
    require.ErrorContains(t, validateFarmEfficiencyKit(top, withAdena),
        "must not inject adena")

    zeroCount := farmEfficiencyKit(top)
    zeroCount[0].Count = 0
    require.ErrorContains(t, validateFarmEfficiencyKit(top, zeroCount),
        "non-positive count")

    unknown := farmEfficiencyKit(top)
    unknown[0].ItemID = 999999
    require.ErrorContains(t, validateFarmEfficiencyKit(top, unknown),
        "no gear stats")

    noPotion := farmEfficiencyKit(top)
    noPotion[12].ItemID = 920
    require.ErrorContains(t, validateFarmEfficiencyKit(top, noPotion),
        "0 potion stacks")
}

// TestFarmEfficiencySlots pins the slot geometry: the free triple wakes at
// the neutral elven hunting-ground staging point, pinned solo slots wake on
// their cell focus and party followers shift +120 on X and Y around the same
// cell.
func TestFarmEfficiencySlots(t *testing.T) {
    free, err := farmMatrixSlots(
        farmEfficiencyTriples[6], nil)
    require.NoError(t, err)
    require.Len(t, free, 3)
    for i, slot := range free {
        require.Equal(t, farmEfficiencyTriples[6].Accounts[i],
            slot.Account)
        require.Empty(t, slot.Cell)
        require.Equal(t, farmEfficiencyFreeSpotX, slot.X)
        require.Equal(t, farmEfficiencyFreeSpotY, slot.Y)
        require.Equal(t, fleetSpawnZ(nil, slot.X, slot.Y), slot.Z)
    }

    cells := farmEfficiencyCellIndex()
    solo, err := farmMatrixSlots(
        farmEfficiencyTriples[0], nil)
    require.NoError(t, err)
    require.Len(t, solo, 3)
    for i, slot := range solo {
        cell := cells[farmEfficiencyTriples[0].Cells[i]]
        require.Equal(t, farmEfficiencyTriples[0].Cells[i], slot.Cell)
        require.Equal(t, cell.FocusX, slot.X)
        require.Equal(t, cell.FocusY, slot.Y)
        require.Equal(t, fleetSpawnZ(nil, slot.X, slot.Y), slot.Z)
    }

    partyTriple := farmEfficiencyTriples[1]
    party, err := farmMatrixSlots(partyTriple, nil)
    require.NoError(t, err)
    require.Len(t, party, 3)
    focus := cells[farmEfficiencyL18PartyCell]
    require.Equal(t, focus.FocusX, party[0].X)
    require.Equal(t, focus.FocusY, party[0].Y)
    require.Equal(t, focus.FocusX+farmEfficiencyCellOffset, party[1].X)
    require.Equal(t, focus.FocusY, party[1].Y)
    require.Equal(t, focus.FocusX, party[2].X)
    require.Equal(t, focus.FocusY+farmEfficiencyCellOffset, party[2].Y)
    for _, slot := range party {
        require.Equal(t, farmEfficiencyL18PartyCell, slot.Cell)
        require.Equal(t, fleetSpawnZ(nil, slot.X, slot.Y), slot.Z)
    }

    bad := partyTriple
    bad.Cells = [3]string{
        "elven-hex-000", "elven-hex-000", "elven-hex-000",
    }
    _, err = farmMatrixSlots(bad, nil)
    require.ErrorContains(t, err, "unknown cell")
}

// TestFarmEfficiencyFreeSpotOutsideCells pins the staging point: it lies
// outside every elven cell polygon so the free picker does not resume a cell
// as a ground standing hold would.
func TestFarmEfficiencyFreeSpotOutsideCells(t *testing.T) {
    cells := huntdata.ElvenHuntingCells()
    require.NotEmpty(t, cells)
    for _, cell := range cells {
        zone := cell.TargetZone()
        require.NotNil(t, zone)
        require.NotEmpty(t, zone.Vertices, "cell %s has no polygon",
            cell.ID)
        require.False(t, zone.Contains(farmEfficiencyFreeSpotX,
            farmEfficiencyFreeSpotY),
            "free spot lies inside cell %s", cell.ID)
    }
}

// TestFarmEfficiencyReset pins the injected start state: the triple level
// bottom experience, empty SP and wallet, the gear kit in the bag, the
// resolved spawn position and the gain-table vitals.
func TestFarmEfficiencyReset(t *testing.T) {
    triple := farmEfficiencyTriples[0]
    slots, err := farmMatrixSlots(triple, nil)
    require.NoError(t, err)
    reset := farmEfficiencyReset(slots[0], triple)
    gain := elvenFighterVitals[triple.Level-1]
    hp, mp, cp := farmEfficiencyVitals(triple.Level)
    require.Equal(t, slots[0].Account, reset.Account)
    require.Equal(t, slots[0].Account, reset.Char)
    require.Equal(t, triple.Level, reset.Level)
    require.Equal(t, reset.Exp, soakExperienceTable[triple.Level-1])
    require.Equal(t, int64(0), reset.SP)
    require.Equal(t, int64(0), reset.Adena)
    require.Equal(t, farmEfficiencyKit(triple.Gear), reset.Items)
    require.Equal(t, slots[0].X, reset.X)
    require.Equal(t, slots[0].Y, reset.Y)
    require.Equal(t, slots[0].Z, reset.Z)
    require.Equal(t, hp, reset.MaxHP)
    require.Equal(t, mp, reset.MaxMP)
    require.Equal(t, cp, reset.MaxCP)
    require.Greater(t, reset.MaxHP, gain.HP,
        "the server stat bonus scales the injected HP")
    require.Greater(t, reset.MaxMP, gain.MP,
        "the server stat bonus scales the injected MP")
    require.Greater(t, reset.MaxCP, gain.CP,
        "the server stat bonus scales the injected CP")

    mid := farmEfficiencyTriples[5]
    midSlots, err := farmMatrixSlots(mid, nil)
    require.NoError(t, err)
    midReset := farmEfficiencyReset(midSlots[2], mid)
    require.Equal(t, int32(18), midReset.Level)
    require.Equal(t, midReset.Exp, soakExperienceTable[17])
    require.Equal(t, farmEfficiencyMidKit, midReset.Items)
    require.Equal(t, int64(0), midReset.SP)
    require.Equal(t, int64(0), midReset.Adena)
}

// TestFarmEfficiencyPartyHub pins the party hub wiring: a party triple
// registers one group led by its first account with all three members, while
// solo triples carry no hub.
func TestFarmEfficiencyPartyHub(t *testing.T) {
    require.Nil(t, farmEfficiencyPartyHub(farmEfficiencyTriples[0]))
    require.Nil(t, farmEfficiencyPartyHub(farmEfficiencyTriples[6]))
    triple := farmEfficiencyTriples[1]
    hub := farmEfficiencyPartyHub(triple)
    require.NotNil(t, hub)
    for _, account := range triple.Accounts {
        leader, members, ok := hub.GroupOf(account)
        require.True(t, ok)
        require.Equal(t, triple.Accounts[0], leader)
        require.Equal(t, []string{
            triple.Accounts[0], triple.Accounts[1], triple.Accounts[2],
        }, members)
    }
    _, _, ok := hub.GroupOf("temp99")
    require.False(t, ok)
}

// manualFarmCeiling recomputes the expected adena ceiling from the registry:
// distinct cell spawn adena per respawn cycle at 3600 s per hour.
func manualFarmCeiling(triple farmEfficiencyTriple) float64 {
    cells := farmEfficiencyCellIndex()
    seen := make(map[string]bool, len(triple.Cells))
    total := 0.0
    for _, cellID := range triple.Cells {
        if cellID == "" || seen[cellID] {
            continue
        }
        seen[cellID] = true
        cell, ok := cells[cellID]
        if !ok {
            continue
        }
        spawn := 0.0
        for _, mob := range cell.Mobs {
            combat, ok := npcdata.NPCCombatProfile(mob.TemplateID)
            if !ok {
                continue
            }
            spawn += combat.Adena * float64(mob.Count)
        }
        total += spawn * 3600 / (float64(cell.RespawnMin+cell.RespawnMax) / 2)
    }

    return total
}

// TestFarmEfficiencyCeiling pins the theoretical ceiling: distinct pinned
// cells count once (the party ground once, not three times), the free
// triple answers zero and every pinned triple is positive.
func TestFarmEfficiencyCeiling(t *testing.T) {
    solo := farmEfficiencyTriples[0]
    expectedSolo := manualFarmCeiling(solo)
    require.Positive(t, expectedSolo)
    require.InDelta(t, expectedSolo,
        farmEfficiencyCeilingAdenaPerHour(solo), 1e-6)

    party := farmEfficiencyTriples[1]
    require.Equal(t, []string{farmEfficiencyL18PartyCell},
        farmEfficiencyTargetCells(party))
    expectedParty := manualFarmCeiling(party)
    require.Positive(t, expectedParty)
    require.InDelta(t, expectedParty,
        farmEfficiencyCeilingAdenaPerHour(party), 1e-6)

    require.Zero(t,
        farmEfficiencyCeilingAdenaPerHour(farmEfficiencyTriples[6]))
    require.Empty(t,
        farmEfficiencyTargetCells(farmEfficiencyTriples[6]))

    for _, triple := range farmEfficiencyTriples {
        if triple.Pinned {
            require.Positive(t,
                farmEfficiencyCeilingAdenaPerHour(triple),
                "pinned triple %s has a ceiling", triple.Label)
        }
    }
}

// TestFarmEfficiencySummarizeBot pins the pure sample fold: deltas from the
// first to the last sample, visited cells in first-seen order, health and
// mana extrema and the interval based walking, dead and offline seconds.
func TestFarmEfficiencySummarizeBot(t *testing.T) {
    t0 := time.Unix(1_000_000, 0)
    samples := []farmBotSample{
        {
            At: t0, Online: true, Dead: false, Walking: false,
            Adena: 100, Kills: 2, Deaths: 0, Level: 18, Exp: 100,
            HPPct: 80, ManaPct: 70, CellID: "elven-hex-256",
            WeaponWorn: true,
        },
        {
            At: t0.Add(2 * time.Second), Online: true, Dead: false,
            Walking: true, Adena: 150, Kills: 4, Deaths: 1, Level: 18,
            Exp: 250, HPPct: 40, ManaPct: 30, CellID: "elven-hex-277",
            WeaponWorn: true,
        },
        {
            At: t0.Add(5 * time.Second), Online: false, Dead: true,
            Walking: false, Adena: 160, Kills: 4, Deaths: 1, Level: 18,
            Exp: 250, HPPct: 55, ManaPct: 45, CellID: "elven-hex-256",
            WeaponWorn: false,
        },
        {
            At: t0.Add(9 * time.Second), Online: false, Dead: false,
            Walking: false, Adena: 200, Kills: 5, Deaths: 1, Level: 19,
            Exp: 400, HPPct: 60, ManaPct: 50, CellID: "elven-hex-277",
            WeaponWorn: true,
        },
    }
    stats := summarizeFarmBot("temp30", samples)
    require.Equal(t, "temp30", stats.Account)
    require.Equal(t, int64(100), stats.AdenaDelta)
    require.Equal(t, int64(200), stats.AdenaEnd)
    require.Equal(t, int64(3), stats.Kills)
    require.Equal(t, int64(1), stats.Deaths)
    require.Equal(t, int32(19), stats.Level)
    require.Equal(t, int64(300), stats.ExpDelta)
    require.InDelta(t, 40.0, stats.HPMinPct, 1e-9)
    require.InDelta(t, 60.0, stats.HPEndPct, 1e-9)
    require.InDelta(t, 30.0, stats.ManaMinPct, 1e-9)
    require.InDelta(t, 50.0, stats.ManaEndPct, 1e-9)
    require.True(t, stats.Dead)
    require.InDelta(t, 4.0, stats.DeadSeconds, 1e-9)
    require.InDelta(t, 3.0, stats.WalkingSeconds, 1e-9)
    require.InDelta(t, 4.0, stats.OfflineSeconds, 1e-9)
    require.Equal(t, []string{
        "elven-hex-256", "elven-hex-277",
    }, stats.CellsVisited)
    require.Equal(t, "elven-hex-277", stats.LastCell)
    require.True(t, stats.WeaponWorn)

    empty := summarizeFarmBot("temp31", nil)
    require.Equal(t, "temp31", empty.Account)
    require.Empty(t, empty.CellsVisited)
    require.Zero(t, empty.Kills)
    require.InDelta(t, 100.0, empty.HPMinPct, 1e-9)
    require.InDelta(t, 100.0, empty.ManaMinPct, 1e-9)
}

// TestFarmEfficiencySummarizeTriple pins the triple aggregation: summed
// deltas, hourly rates over the sampled window, per-bot and per-kill
// averages, ceiling capture and the preserved bot rows.
func TestFarmEfficiencySummarizeTriple(t *testing.T) {
    triple := farmEfficiencyTriples[0]
    bots := []farmBotStats{
        {
            Account: "temp30", AdenaDelta: 600, Kills: 4,
            Deaths: 0, ExpDelta: 1000,
        },
        {
            Account: "temp31", AdenaDelta: 900, Kills: 3,
            Deaths: 0, ExpDelta: 1200,
        },
        {
            Account: "temp32", AdenaDelta: 1500, Kills: 3,
            Deaths: 1, ExpDelta: 800,
        },
    }
    window := 30 * time.Minute
    report := summarizeFarmTriple(triple, bots, window)
    require.Equal(t, triple.Label, report.Label)
    require.Equal(t, triple.Level, report.Level)
    require.Equal(t, triple.Gear, report.Gear)
    require.False(t, report.Party)
    require.True(t, report.Pinned)
    require.Equal(t, []string{
        "temp30", "temp31", "temp32",
    }, report.Accounts)
    require.Equal(t, []string{
        "elven-hex-256", "elven-hex-277", "elven-hex-254",
    }, report.TargetCells)
    require.InDelta(t, manualFarmCeiling(triple),
        report.CeilingAdenaPerHour, 1e-6)
    require.Equal(t, int64(3000), report.TotalAdenaDelta)
    require.InDelta(t, 6000.0, report.AdenaPerHour, 1e-9)
    require.InDelta(t, 2000.0, report.AdenaPerHourPerBot, 1e-9)
    require.Equal(t, int64(10), report.Kills)
    require.InDelta(t, 20.0, report.KillsPerHour, 1e-9)
    require.InDelta(t, 300.0, report.AdenaPerKill, 1e-9)
    require.Equal(t, int64(3000), report.ExpDelta)
    require.InDelta(t, 6000.0, report.ExpPerHour, 1e-9)
    require.Equal(t, int64(1), report.Deaths)
    require.InDelta(t, 6000.0/report.CeilingAdenaPerHour,
        report.CeilingCapture, 1e-9)
    require.Equal(t, bots, report.Bots)

    empty := summarizeFarmTriple(farmEfficiencyTriples[6], nil, window)
    require.Zero(t, empty.AdenaPerHour)
    require.Zero(t, empty.KillsPerHour)
    require.Zero(t, empty.AdenaPerKill)
    require.Zero(t, empty.CeilingAdenaPerHour)
    require.Zero(t, empty.CeilingCapture)
}

// TestFarmEfficiencyRankTriples pins the ranking: descending joint adena
// per hour with the label ascending tiebreak, without mutating the input.
func TestFarmEfficiencyRankTriples(t *testing.T) {
    reports := []farmTripleReport{
        {Label: "b", AdenaPerHour: 100},
        {Label: "a", AdenaPerHour: 100},
        {Label: "c", AdenaPerHour: 250},
        {Label: "d", AdenaPerHour: 50},
    }
    ranked := rankFarmTriples(reports)
    require.Equal(t, []string{"c", "a", "b", "d"}, []string{
        ranked[0].Label, ranked[1].Label, ranked[2].Label,
        ranked[3].Label,
    })
    require.Equal(t, []string{"b", "a", "c", "d"}, []string{
        reports[0].Label, reports[1].Label, reports[2].Label,
        reports[3].Label,
    })
}

// TestFarmEfficiencyJSONReport pins the artifact round trip and the JSON
// field names: the ranked report writes and reads back unchanged and the
// per-bot stats use snake_case tags.
func TestFarmEfficiencyJSONReport(t *testing.T) {
    report := farmEfficiencyReport{
        GeneratedAt:      "2026-12-27T14:30:05Z",
        WindowSeconds:    180,
        RequestedMinutes: 3,
        Triples: []farmTripleReport{{
            Label: "solo-top-l18-high", Level: 18, Gear: "top",
            Party: false, Pinned: true,
            Accounts: []string{
                "temp30", "temp31", "temp32",
            },
            TargetCells: []string{
                "elven-hex-256", "elven-hex-277", "elven-hex-254",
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
                Account: "temp30", AdenaDelta: 600, AdenaEnd: 600,
                Kills: 4, Deaths: 0, Level: 18, ExpDelta: 1000,
                HPMinPct: 10, HPEndPct: 20, ManaMinPct: 15,
                ManaEndPct: 25, Dead: true, DeadSeconds: 2,
                WalkingSeconds: 3, OfflineSeconds: 4,
                CellsVisited: []string{"elven-hex-256"},
                LastCell:     "elven-hex-256", WeaponWorn: true,
            }},
        }},
        Best:   "solo-top-l18-high",
        Target: 30000,
    }
    path := filepath.Join(t.TempDir(), "nested", "report.json")
    require.NoError(t, writeFarmEfficiencyReport(report, path))
    payload, err := os.ReadFile(path)
    require.NoError(t, err)
    var decoded farmEfficiencyReport
    require.NoError(t, json.Unmarshal(payload, &decoded))
    require.Equal(t, report, decoded)
    for _, key := range []string{
        `"generatedAt"`, `"windowSeconds"`, `"requestedMinutes"`,
        `"ceilingAdenaPerHour"`, `"targetCells"`, `"adenaPerHour"`,
        `"ceilingCapture"`, `"adena_delta"`, `"hp_min_pct"`,
        `"mana_end_pct"`, `"walking_seconds"`, `"offline_seconds"`,
        `"cells_visited"`, `"weapon_worn"`,
    } {
        require.Contains(t, string(payload), key)
    }
}

// TestFarmEfficiencyReportPath pins the artifact naming: the timestamped
// file lands under the metrics directory with the scenario prefix.
func TestFarmEfficiencyReportPath(t *testing.T) {
    dir := t.TempDir()
    t.Setenv("SWARM_RUNS_DIR", dir)
    now := time.Date(2026, 12, 27, 14, 30, 5, 0, time.UTC)
    require.Equal(t,
        filepath.Join(dir, "farm-efficiency-20261227-143005.json"),
        farmEfficiencyReportPath(now))
}

// TestFarmEfficiencyChecksList pins the five check story: the online gate
// then the window, armed, kills and target verdicts, all still open.
func TestFarmEfficiencyChecksList(t *testing.T) {
    checks := farmEfficiencyChecks()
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

// TestFarmEfficiencyApplyChecksPass pins the passing verdict: the window
// holds, every bot is armed, every triple scored and the best triple reaches
// the target floor; a single idle bot stays visible but does not fail.
func TestFarmEfficiencyApplyChecksPass(t *testing.T) {
    test := &Test{}
    test.setChecks(farmEfficiencyChecks())
    ranked := []farmTripleReport{
        {
            Label:        "solo-top-l18-high",
            AdenaPerHour: farmEfficiencyTargetAdenaPerHour,
            Bots: []farmBotStats{
                {WeaponWorn: true, Kills: 1},
                {WeaponWorn: true, Kills: 1},
                {WeaponWorn: true, Kills: 1},
            },
        },
        {
            Label:        "solo-top-l12-mid",
            AdenaPerHour: 100,
            Bots: []farmBotStats{
                {WeaponWorn: true, Kills: 1},
                {WeaponWorn: true, Kills: 0, LastCell: "elven-hex-168"},
                {WeaponWorn: true, Kills: 1},
            },
        },
    }
    broken := applyFarmEfficiencyChecks(test, ranked,
        time.Minute, time.Minute)
    require.Empty(t, broken)
    require.NoError(t, farmEfficiencyVerdictError(broken))
    for i := 1; i < len(test.checks); i++ {
        require.True(t, test.checks[i].Done, test.checks[i].ID)
        require.NotEmpty(t, test.checks[i].Detail)
    }
    require.Contains(t, test.checks[3].Detail, "2 of 2 triples")
    require.Contains(t, test.checks[3].Detail, "5 of 6 bots")
    require.Contains(t, test.checks[4].Detail, "30000")
}

// TestFarmEfficiencyApplyChecksFail pins the failing verdict: a truncated
// window, missing weapon, no kills and a below-target rate each fail their
// check in order and the verdict error names every failed check.
func TestFarmEfficiencyApplyChecksFail(t *testing.T) {
    test := &Test{}
    test.setChecks(farmEfficiencyChecks())
    ranked := []farmTripleReport{{
        Label:        "weak",
        AdenaPerHour: 100,
        Bots: []farmBotStats{
            {WeaponWorn: false, Kills: 0},
            {WeaponWorn: true, Kills: 0},
        },
    }}
    broken := applyFarmEfficiencyChecks(test, ranked,
        time.Minute, time.Second)
    require.Len(t, broken, 4)
    require.Contains(t, broken[0], checkFarmWindow)
    require.Contains(t, broken[1], checkFarmArmed)
    require.Contains(t, broken[2], checkFarmKills)
    require.Contains(t, broken[3], checkFarmTarget)
    require.Contains(t, test.checks[2].Detail, "1 of 2")
    require.Contains(t, test.checks[3].Detail, "0 of 1 triples")
    require.Contains(t, test.checks[3].Detail, "0 of 2 bots")
    require.Contains(t, test.checks[4].Detail, "30000")
    for i := 1; i < len(test.checks); i++ {
        require.False(t, test.checks[i].Done, test.checks[i].ID)
    }
    err := farmEfficiencyVerdictError(broken)
    require.Error(t, err)
    for _, part := range broken {
        require.Contains(t, err.Error(), part)
    }
}

// TestFarmEfficiencyIdleBotLog pins the idle-bot log line: a bot with no kill
// is named with its triple and last cell while a scoring bot stays silent.
func TestFarmEfficiencyIdleBotLog(t *testing.T) {
    test := &Test{}
    logFarmEfficiencyIdleBots(test, farmTripleReport{
        Label: "solo-top-l12-mid",
        Bots: []farmBotStats{
            {
                Account: "temp42", Kills: 0,
                LastCell: "elven-hex-168",
            },
            {Account: "temp43", Kills: 2, LastCell: "elven-hex-165"},
        },
    })
    out := strings.Join(test.log, "\n")
    require.Contains(t, out,
        "temp42 (solo-top-l12-mid) scored no kill, last cell elven-hex-168")
    require.NotContains(t, out, "temp43")
}

// TestFarmEfficiencyDurationAndTimeout pins the env window parsing and the
// timeout budget: positive floats override the default, invalid or empty
// values fall back, and the timeout adds the startup, online and shutdown
// budgets.
func TestFarmEfficiencyDurationAndTimeout(t *testing.T) {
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
        t.Setenv("SWARM_FARM_EFFICIENCY_MINUTES", tc.raw)
        require.Equal(t, tc.expected, farmEfficiencyDuration(),
            "raw %q", tc.raw)
    }

    t.Setenv("SWARM_FARM_EFFICIENCY_MINUTES", "2")
    require.Equal(t, 2*time.Minute+farmEfficiencyStartupBudget+
        onlineWait+farmEfficiencyShutdownGrace,
        farmEfficiencyTimeout())
    require.Equal(t, 2*time.Minute, farmEfficiencyDuration())
    require.InDelta(t, 30000.0,
        farmEfficiencyTargetAdenaPerHour, 1e-9)
    require.Equal(t, 2*time.Second, farmEfficiencyStagger)
    require.Equal(t, time.Second, farmEfficiencySamplePeriod)
    require.Equal(t, 45*time.Second, farmEfficiencyShutdownGrace)
    require.Equal(t, 180*time.Second, farmEfficiencyStartupBudget)
}

// TestFarmEfficiencyCellIndex pins the registry lookup helper: every cell
// of ElvenHuntingCells resolves by its id.
func TestFarmEfficiencyCellIndex(t *testing.T) {
    cells := huntdata.ElvenHuntingCells()
    index := farmEfficiencyCellIndex()
    require.Len(t, index, len(cells))
    for _, cell := range cells {
        found, ok := index[cell.ID]
        require.True(t, ok, "cell %s indexed", cell.ID)
        require.Equal(t, cell.FocusX, found.FocusX)
        require.Equal(t, cell.FocusY, found.FocusY)
    }
}

// farmSyntheticTestBots builds one synthetic triple bot set: every bot
// starts online with no adena and ends after the window with the given
// adena and one kill, so finalize can rank the whole matrix.
func farmSyntheticTestBots(
    triples []farmEfficiencyTriple, start time.Time, window time.Duration,
    adena int32,
) []*farmEfficiencyBot {
    end := start.Add(window)
    bots := make([]*farmEfficiencyBot, 0, len(triples)*3)
    for _, triple := range triples {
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
                        At: end, Online: true, Adena: adena, Kills: 1,
                        Level: 20, HPPct: 100, ManaPct: 100,
                        WeaponWorn: true,
                    },
                },
            })
        }
    }

    return bots
}
