// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package hunt

import (
    "bytes"
    "log"
    "testing"
    "time"

    "github.com/melg8/swarm/internal/swarm/pathfind"
    "github.com/melg8/swarm/internal/swarm/state"
    "github.com/stretchr/testify/require"
)

func newBreathTestLoop(
    t *testing.T, navigator Navigator,
) (*Loop, *fakeGame, *state.Bot, *time.Time) {
    t.Helper()
    bot := newTestBot()
    bot.ApplyPlacement(state.Placement{
        ObjectID: 100, X: 44984, Y: 46944, Z: -3848, Heading: 0,
    })
    now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
    bot.SetClock(func() time.Time { return now })
    game := &fakeGame{}
    loop := NewLoop(game, bot)
    loop.SetClock(func() time.Time { return now })
    if navigator != nil {
        loop.SetNavigator(navigator)
    }

    return loop, game, bot, &now
}

func TestBreathRecoveryPushesDryThenTriggersAndClears(t *testing.T) {
    nav := &fakeNavigator{height: -2992}
    loop, game, bot, now := newBreathTestLoop(t, nav)
    var logs bytes.Buffer
    loop.SetLogger(log.New(&logs, "", 0))
    bot.ApplyBreathGauge(true, 90000*time.Millisecond)
    loop.moveAt = *now
    loop.moveStartAt = *now

    require.True(t, loop.tickBreathRecovery(),
        "the active dry gauge consumes the tick")
    require.Len(t, game.validations, 1)
    require.Equal(t, [3]int32{44984, 46944, -2992}, game.validations[0])
    require.Zero(t, game.stopMoves, "the trigger waits for the push settle")
    require.True(t, loop.moveAt.IsZero(), "the stale click is cleared")
    require.True(t, loop.moveStartAt.IsZero())

    // Inside the settle window the recovery only consumes the tick.
    *now = now.Add(250 * time.Millisecond)
    require.True(t, loop.tickBreathRecovery())
    require.Zero(t, game.stopMoves)

    // Past the settle window the stop move trigger goes out.
    *now = now.Add(250 * time.Millisecond)
    require.True(t, loop.tickBreathRecovery())
    require.Equal(t, 1, game.stopMoves)
    require.Len(t, game.validations, 1)

    // The server clears the gauge: the recovery resets and lets the tick
    // continue.
    bot.ApplyBreathGauge(false, 0)
    require.False(t, loop.tickBreathRecovery())
    require.True(t, loop.breath.since.IsZero())
    require.Contains(t, logs.String(), "water breath gauge cleared on dry")

    // A cleared gauge never drives packets again.
    *now = now.Add(3 * time.Second)
    require.False(t, loop.tickBreathRecovery())
    require.Len(t, game.validations, 1)
    require.Equal(t, 1, game.stopMoves)
}

// TestBreathRecoveryResolvesTheDryDeckAboveTheTrackedBed pins the multilayer
// cell of the stale waypoint: the tracked Z still names the low waypoint, so
// the closest layer is the underwater bed; the recovery falls back to the dry
// surface layer (closest to 0) instead of treating the gauge as genuine water.
func TestBreathRecoveryResolvesTheDryDeckAboveTheTrackedBed(t *testing.T) {
    nav := &fakeNavigator{heightForRef: func(refZ int16) int16 {
        if refZ < pathfind.WaterLevel {
            return -3912
        }

        return -2992
    }}
    loop, game, bot, _ := newBreathTestLoop(t, nav)
    bot.ApplyBreathGauge(true, 90000*time.Millisecond)

    require.True(t, loop.tickBreathRecovery(),
        "the dry surface above the tracked bed drives recovery")
    require.Equal(t, 2, nav.closestCalls,
        "the bed query is followed by the surface query")
    require.Equal(t, int16(0), nav.closestRefZ,
        "the fallback asks the surface layer nearest 0")
    require.Len(t, game.validations, 1)
    require.Equal(t, [3]int32{44984, 46944, -2992}, game.validations[0])
}

func TestBreathRecoveryRetriesUntilTheGaugeClears(t *testing.T) {
    nav := &fakeNavigator{height: -2992}
    loop, game, bot, now := newBreathTestLoop(t, nav)
    bot.ApplyBreathGauge(true, 90000*time.Millisecond)

    require.True(t, loop.tickBreathRecovery())
    *now = now.Add(breathTriggerDelay)
    require.True(t, loop.tickBreathRecovery())
    require.Equal(t, 1, game.stopMoves)
    require.Len(t, game.validations, 1)

    // Still active after the retry period: the next cycle repeats the dry
    // push and the trigger.
    *now = now.Add(breathRetryPeriod)
    require.True(t, loop.tickBreathRecovery())
    require.Len(t, game.validations, 2)
    require.Equal(t, 1, game.stopMoves)
    *now = now.Add(breathTriggerDelay)
    require.True(t, loop.tickBreathRecovery())
    require.Equal(t, 2, game.stopMoves)
    require.Equal(t, 2, loop.breath.attempts)
}

func TestBreathRecoveryLeavesGenuineWaterAlone(t *testing.T) {
    t.Run("under water level", func(t *testing.T) {
        nav := &fakeNavigator{height: -4000}
        loop, game, bot, _ := newBreathTestLoop(t, nav)
        bot.ApplyBreathGauge(true, 90000*time.Millisecond)

        require.False(t, loop.tickBreathRecovery(),
            "a genuine water breath is no stale state")
        require.Empty(t, game.validations)
        require.Zero(t, game.stopMoves)
        require.True(t, loop.breath.since.IsZero())
    })

    t.Run("height lookup fails", func(t *testing.T) {
        nav := &fakeNavigator{height: -2992, heightErr: true}
        loop, game, bot, _ := newBreathTestLoop(t, nav)
        bot.ApplyBreathGauge(true, 90000*time.Millisecond)

        require.False(t, loop.tickBreathRecovery())
        require.Empty(t, game.validations)
        require.Zero(t, game.stopMoves)
    })

    t.Run("no navigator", func(t *testing.T) {
        loop, game, bot, _ := newBreathTestLoop(t, nil)
        bot.ApplyBreathGauge(true, 90000*time.Millisecond)

        require.False(t, loop.tickBreathRecovery())
        require.Empty(t, game.validations)
        require.Zero(t, game.stopMoves)
    })
}

func TestBreathRecoveryDrivesTheTickContext(t *testing.T) {
    nav := &fakeNavigator{height: -2992}
    loop, game, bot, _ := newBreathTestLoop(t, nav)
    loop.SetAutonomy(false)
    bot.ApplyBreathGauge(true, 90000*time.Millisecond)

    loop.tick()
    require.Len(t, game.validations, 1,
        "the recovery runs ahead of the manual command and idle phases")
    require.Empty(t, game.walks)
    require.Zero(t, game.stopMoves)
}
