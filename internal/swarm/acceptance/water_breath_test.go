// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "sync"
    "testing"
    "time"

    "github.com/stretchr/testify/require"
)

// TestWaterBreathAccountsUnique pins the fresh account pool.
func TestWaterBreathAccountsUnique(t *testing.T) {
    accounts := waterBreathAccounts()
    require.Len(t, accounts, waterBreathMaxBots)
    seen := map[string]bool{}
    for _, account := range accounts {
        require.NotEmpty(t, account)
        require.False(t, seen[account], "duplicate "+account)
        seen[account] = true
    }
    require.Equal(t, waterBreathPrimaryAccount, accounts[0])
}

// TestWaterBreathSlotsCoreCoverage pins the default matrix coverage.
func TestWaterBreathSlotsCoreCoverage(t *testing.T) {
    slots := buildWaterBreathSlots(nil, waterBreathDefaultBots)
    require.Len(t, slots, waterBreathDefaultBots)
    require.NoError(t, validateWaterBreathSlots(slots))
    variants := map[string]int{}
    for _, slot := range slots {
        variants[slot.Variant]++
    }
    require.Equal(t, 4, variants[waterVariantDBLowDry])
    require.Equal(t, 4, variants[waterVariantRawVertical])
    require.Equal(t, 2, variants[waterVariantDBLowLake])
    require.Equal(t, 2, variants[waterVariantDBDryControl])
    require.Equal(t, 11, variants[waterVariantFarmGrid])
    require.Equal(t, 11, variants[waterVariantFarmNavmesh])
}

// TestWaterBreathSlotsCap pins the 100 bot ceiling and unique accounts.
func TestWaterBreathSlotsCap(t *testing.T) {
    slots := buildWaterBreathSlots(nil, waterBreathMaxBots+50)
    require.Len(t, slots, waterBreathMaxBots)
    require.NoError(t, validateWaterBreathSlots(slots))
    small := buildWaterBreathSlots(nil, 0)
    require.Len(t, small, 1)
}

// TestWaterBreathVerticalTargets pins the raw vertical low move targets.
func TestWaterBreathVerticalTargets(t *testing.T) {
    slots := buildWaterBreathSlots(nil, waterBreathDefaultBots)
    count := 0
    for _, slot := range slots {
        if slot.Script != waterScriptVerticalDry {
            continue
        }
        count++
        require.NotEqual(t, slot.X, slot.MoveX)
        require.True(t, inElvenWaterZone(slot.MoveX, slot.MoveY,
            waterBreathLowZ))
        require.Greater(t, slot.DryZ, elvenWaterMaxZ)
    }
    require.Equal(t, 4, count)
}

// TestWaterBreathResetShapes pins the injected start state shapes.
func TestWaterBreathResetShapes(t *testing.T) {
    slots := buildWaterBreathSlots(nil, waterBreathDefaultBots)
    raw := slots[0]
    reset := waterBreathReset(raw)
    require.Equal(t, waterBreathDryLevel, reset.Level)
    require.Empty(t, reset.Items)
    require.Equal(t, raw.X, reset.X)
    require.Equal(t, raw.Y, reset.Y)
    require.Equal(t, raw.Z, reset.Z)
    farm := slots[len(slots)-1]
    farmReset := waterBreathReset(farm)
    require.Equal(t, waterBreathFarmLevel, farmReset.Level)
    require.Len(t, farmReset.Items, farmEfficiencyKitRows)
}

// TestWaterBreathTimeout pins the default under ten minutes.
func TestWaterBreathTimeout(t *testing.T) {
    t.Setenv("SWARM_WATER_BREATH_MINUTES", "")
    t.Setenv("SWARM_WATER_BREATH_BOTS", "")
    require.LessOrEqual(t, waterBreathTimeout(), 10*time.Minute)
    require.Equal(t, waterBreathDefaultBots, waterBreathBotCount())
    t.Setenv("SWARM_WATER_BREATH_BOTS", "500")
    require.Equal(t, waterBreathMaxBots, waterBreathBotCount())
    t.Setenv("SWARM_WATER_BREATH_MINUTES", "2.5")
    require.Equal(t, 150*time.Second, waterBreathDuration())
}

// TestWaterBreathSummaryAndChecks pins the report fold and verdict.
func TestWaterBreathSummaryAndChecks(t *testing.T) {
    rows := []waterBreathBotReport{
        {
            Account: "a", Variant: waterVariantDBLowDry,
            OnlineSeen: true, GaugeStarts: 1, GaugeActive: true,
            DryBreathHits: 3, BreathHits: 3, DeadSeen: true,
        },
        {
            Account: "b", Variant: waterVariantDBDryControl,
            OnlineSeen: true,
        },
    }
    summary := summarizeWaterBreath(rows)
    require.Equal(t, 2, summary.Bots)
    require.Equal(t, 2, summary.Online)
    require.Equal(t, 1, summary.GaugeBots)
    require.Equal(t, 1, summary.ActiveAtEnd)
    require.Equal(t, 1, summary.DryBreathBots)
    require.Equal(t, 1, summary.DryDeathBots)
    require.Equal(t, 1,
        summary.ByVariant[waterVariantDBLowDry].DryBreathBots)
    test := &Test{mu: sync.Mutex{}}
    test.setChecks(waterBreathChecks())
    broken := applyWaterBreathChecks(test, summary,
        3*time.Minute, 3*time.Minute)
    require.Empty(t, broken)
    empty := summarizeWaterBreath(nil)
    broken = applyWaterBreathChecks(test, empty,
        3*time.Minute, 3*time.Minute)
    require.Contains(t, broken, waterBreathCheckDryBreath)
    require.Contains(t, broken, waterBreathCheckDryDeath)
}

// TestWaterBreathDrySpots pins the fallback spot table.
func TestWaterBreathDrySpots(t *testing.T) {
    spots := waterBreathDrySpots(nil)
    require.Len(t, spots, 5)
    for _, spot := range spots {
        require.True(t, inElvenWaterZone(spot.X, spot.Y, waterBreathLowZ))
        require.Greater(t, spot.Z, elvenWaterMaxZ)
    }
}
