// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "testing"
    "time"

    "github.com/stretchr/testify/require"
)

// TestWaterFixContract pins the registered fix scenario and its checks.
func TestWaterFixContract(t *testing.T) {
    var def *TestDef
    for i := range Definitions() {
        if Definitions()[i].ID == waterFixScenarioID {
            candidate := Definitions()[i]
            def = &candidate
        }
    }
    require.NotNil(t, def)
    require.Equal(t, waterFixAccount, def.Account)
    require.LessOrEqual(t, def.Timeout, 10*time.Minute)
    checks := waterFixChecks()
    ids := map[string]bool{}
    for _, check := range checks {
        require.NotEmpty(t, check.Label)
        require.False(t, ids[check.ID], "duplicate check "+check.ID)
        ids[check.ID] = true
    }
    require.True(t, ids[checkOnline])
    require.True(t, ids[waterFixCheckDryStart])
    require.True(t, ids[waterFixCheckGauge])
    require.True(t, ids[waterFixCheckTrigger])
    require.True(t, ids[waterFixCheckCleared])
    require.True(t, ids[waterFixCheckNoDamage])
    require.True(t, ids[waterFixCheckAlive])
    reset := waterFixReset()
    require.Equal(t, waterReproLevel, reset.Level)
    require.Greater(t, reset.Z, elvenWaterMaxZ)
    require.True(t, inElvenWaterZone(waterReproMoveX, waterReproMoveY,
        waterReproLowZ))
    require.Greater(t, waterReproDryZ, elvenWaterMaxZ)
}

// TestWaterStopMoveTriggerClassification pins the trigger classifier and the
// observer counter of the same-point move request.
func TestWaterStopMoveTriggerClassification(t *testing.T) {
    trigger := waterMove{
        TargetX: 44984, TargetY: 46944, TargetZ: -3848,
        OriginX: 44984, OriginY: 46944, OriginZ: -3848,
        Mode: 1,
    }
    require.True(t, isWaterStopMoveTrigger(trigger))

    lowMove := waterMove{
        TargetX: 44984, TargetY: 46944, TargetZ: -3848,
        OriginX: 44584, OriginY: 46944, OriginZ: -2984,
        Mode: 1,
    }
    require.False(t, isWaterStopMoveTrigger(lowMove))

    keyboardTrigger := trigger
    keyboardTrigger.Mode = 0
    require.False(t, isWaterStopMoveTrigger(keyboardTrigger))

    obs := newWaterBotObservation("temp99", nil, nil, time.Now())
    obs.onMove(lowMove)
    obs.onMove(trigger)
    snap := obs.snapshot()
    require.Equal(t, 2, snap.moveSends)
    require.Equal(t, 1, snap.triggerSends)
}
