// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "os"
    "path/filepath"
    "testing"
    "time"

    "github.com/melg8/swarm/internal/swarm/pathfind"
    "github.com/stretchr/testify/require"
)

// TestWaterReproGeometry pins the dry start, low waypoint and dry station.
func TestWaterReproGeometry(t *testing.T) {
    require.True(t, inElvenWaterZone(waterReproSpawnX, waterReproSpawnY,
        waterBreathLowZ))
    require.Greater(t, waterReproSpawnZ, elvenWaterMaxZ)
    require.True(t, inElvenWaterZone(waterReproMoveX, waterReproMoveY,
        waterReproLowZ))
    require.GreaterOrEqual(t,
        abs32(waterReproMoveX-waterReproSpawnX), int32(100))
    require.Greater(t, waterReproDryZ, elvenWaterMaxZ)
    require.LessOrEqual(t, waterReproLowZ, elvenWaterMaxZ)

    dir := filepath.Join("..", "..", "..", "data", "geodata")
    if _, err := os.Stat(dir); err != nil {
        t.Skip("geodata pack is not present")
    }
    engine := pathfind.NewEngine(dir)
    spawnHeight, known := waterTerrainAbove(engine, waterReproSpawnX,
        waterReproSpawnY)
    require.True(t, known)
    require.Greater(t, spawnHeight, elvenWaterMaxZ)
    moveHeight, known := waterTerrainAbove(engine, waterReproMoveX,
        waterReproMoveY)
    require.True(t, known)
    require.Greater(t, moveHeight, elvenWaterMaxZ)
}

// TestWaterReproContract pins the registered scenario and its timeout.
func TestWaterReproContract(t *testing.T) {
    var def *TestDef
    for i := range Definitions() {
        if Definitions()[i].ID == waterReproScenarioID {
            candidate := Definitions()[i]
            def = &candidate
        }
    }
    require.NotNil(t, def)
    require.Equal(t, waterReproAccount, def.Account)
    require.LessOrEqual(t, def.Timeout, 10*time.Minute)
    require.Greater(t, waterReproTimeout, waterReproWindow)
    checks := waterReproChecks()
    ids := map[string]bool{}
    for _, check := range checks {
        require.NotEmpty(t, check.Label)
        require.False(t, ids[check.ID], "duplicate check "+check.ID)
        ids[check.ID] = true
    }
    require.True(t, ids[checkOnline])
    require.True(t, ids[waterReproCheckDryStart])
    require.True(t, ids[waterReproCheckGauge])
    require.True(t, ids[waterReproCheckHeld])
    require.True(t, ids[waterReproCheckDryDamage])
    require.True(t, ids[waterReproCheckDryDeath])
    reset := waterReproReset()
    require.Equal(t, waterReproLevel, reset.Level)
    require.Positive(t, reset.MaxHP)
    require.Greater(t, reset.Z, elvenWaterMaxZ)
}
