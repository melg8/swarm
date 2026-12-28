// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package hunt

import (
    "time"

    "github.com/melg8/swarm/internal/swarm/pathfind"
)

// The stale water breath gauge recovery pacing.
const (
    // breathStageDry pushes the dry geodata height of the current position.
    breathStageDry = 0
    // breathStageTrigger forces the server zone revalidation once the dry
    // position had a tick to settle: the server packet pool may run the
    // trigger before the push otherwise.
    breathStageTrigger = 1
    // breathTriggerDelay spaces the trigger from the dry position push.
    breathTriggerDelay = 500 * time.Millisecond
    // breathRetryPeriod paces the full push and trigger cycle while the stale
    // gauge stays active.
    breathRetryPeriod = 2 * time.Second
    // breathLogEvery paces the still-active diagnostic.
    breathLogEvery = 10
)

// resetBreath clears the recovery state back to its zero start.
func (l *Loop) resetBreath() {
    l.breath = breathState{
        since: time.Time{}, nextAt: time.Time{},
        stage: breathStageDry, attempts: 0,
    }
}

// breathDryHeight resolves the dry deck at the tracked XY. The tracked Z can
// still hold the low water waypoint after the server adopted the dry client Z
// without a broadcast, and the layer closest to that low Z is the underwater
// bed (below WaterLevel). Try the tracked deck first, then the surface layer
// nearest 0 where the dry ground of the cell sits.
func (l *Loop) breathDryHeight(x, y, z int32) (int16, bool) {
    height, err := l.navigator.ClosestHeight(
        float64(x), float64(y), int16(z))
    if err == nil && height >= pathfind.WaterLevel {
        return height, true
    }
    height, err = l.navigator.ClosestHeight(float64(x), float64(y), 0)
    if err != nil || height < pathfind.WaterLevel {
        return 0, false
    }

    return height, true
}

// tickBreathRecovery answers a cyan water breath gauge that stays active over
// dry geodata: the server cached WATER membership after the character left the
// cuboid (docs/hunting.md). It pushes the dry geodata height of the current XY
// through ValidatePosition and then forces stopMove zone revalidation, in
// repeated spaced cycles until the server clears the gauge. It consumes the
// tick while the recovery runs. A character genuinely over water and a loop
// without geodata leave the gauge alone.
func (l *Loop) tickBreathRecovery() bool {
    active, _ := l.tracker.SelfBreathGauge()
    if !active {
        if !l.breath.since.IsZero() {
            l.logf("Hunt: water breath gauge cleared on dry ground after "+
                "%d attempts (%s)", l.breath.attempts,
                l.now().Sub(l.breath.since).Round(time.Second))
            l.resetBreath()
        }

        return false
    }
    if l.navigator == nil {
        return false
    }
    x, y, z, ok := l.tracker.SelfPosition()
    if !ok {
        return false
    }
    height, ok := l.breathDryHeight(x, y, z)
    if !ok {
        l.resetBreath()

        return false
    }
    now := l.now()
    if l.breath.since.IsZero() {
        l.breath.since = now
        l.breath.stage = breathStageDry
        l.breath.nextAt = now
        // The stale walk click must not be paired with the ActionFailed the
        // recovery trigger answers.
        l.moveAt = time.Time{}
        l.moveStartAt = time.Time{}
        l.logf("Hunt: water breath gauge active over dry ground at "+
            "%d %d %d, forcing a zone revalidation", x, y, z)
    }
    if now.Before(l.breath.nextAt) {
        return true
    }
    if l.breath.stage == breathStageDry {
        if err := l.game.ValidatePositionAt(x, y, int32(height)); err != nil {
            l.logf("Hunt: dry position push failed: %v", err)
            l.breath.nextAt = now.Add(breathRetryPeriod)

            return true
        }
        l.breath.stage = breathStageTrigger
        l.breath.nextAt = now.Add(breathTriggerDelay)

        return true
    }
    if err := l.game.StopMoveTrigger(); err != nil {
        l.logf("Hunt: zone revalidation trigger failed: %v", err)
    }
    l.breath.attempts++
    if l.breath.attempts == 1 || l.breath.attempts%breathLogEvery == 0 {
        l.logf("Hunt: zone revalidation triggered on dry ground "+
            "(%d attempts)", l.breath.attempts)
    }
    l.breath.stage = breathStageDry
    l.breath.nextAt = now.Add(breathRetryPeriod)

    return true
}
