// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package hunt

import (
    "bytes"
    "log"
    "testing"
    "time"

    "github.com/stretchr/testify/require"
)

// pinMedianCell builds a single-species cell at the test spot whose static
// median mob level is the given level.
func pinMedianCell(id string, level int32) Cell {
    const count = int32(3)
    cell := quadCell(id, "Pinned Ground", 46112, 41500, 800,
        []int32{}, []CellMob{
            {TemplateID: 20336, Name: "Pinned Mob", Level: level,
                Count: count, RespawnMin: 15, RespawnMax: 20},
        })
    cell.Mass = float64(count)

    return cell
}

// newPinnedCellLoop prepares a cell-mode loop of the given character level
// with the registry installed, the pin and configured farm level applied and
// the town trips held back so the pinned pick and the deleveling own the tick.
func newPinnedCellLoop(
    t *testing.T, level int32, cells []Cell, pin string, farmLevel int32,
) (*Loop, *fakeGame) {
    t.Helper()
    bot := newTestBot()
    setZoneTestLevel(bot, level)
    moveSelfTo(bot, 46112, 41500, -3500)
    giveTestWeapon(bot)
    game := &fakeGame{}
    loop := NewLoop(game, bot)
    loop.SetHuntingCells(cells)
    if pin != "" {
        loop.SetCellPin(pin)
    }
    loop.SetFarmLevel(farmLevel)
    loop.SetNavigator(&fakeNavigator{found: true})
    loop.tripEndedAt = time.Now()
    loop.lastActionAt = time.Now().Add(-time.Minute)
    t.Cleanup(func() {
        if loop.cell != nil && loop.cell.leave != nil {
            loop.cell.leave()
        }
    })

    return loop, game
}

// TestPinnedCellOutleveledHoldsAndDelevelsToFarmLevel verifies the pinned
// ground hold at high level: a level 24 character pinned to a median 8 cell
// picks the pin and delevels to the configured farm level 18 instead of the
// median-derived target.
func TestPinnedCellOutleveledHoldsAndDelevelsToFarmLevel(t *testing.T) {
    pinned := pinMedianCell("pin-low", 8)
    loop, game := newPinnedCellLoop(t, 24, []Cell{pinned}, pinned.ID, 18)
    logBuf := &bytes.Buffer{}
    loop.SetLogger(log.New(logBuf, "", 0))

    loop.tick()
    require.Equal(t, pinned.ID, loop.zonePickedID,
        "the pinned cell is held, not the free economy pick")
    require.Zero(t, loop.cell.picked)
    require.Equal(t, phaseDelevel, loop.phase)
    require.Equal(t, int32(18), loop.delevelTarget,
        "the configured farm level overrides the median-derived target")
    require.Equal(t, [][3]int32{delevelGuardWalkTarget()}, game.walks,
        "the first walk is the guard segment")
    require.Contains(t, logBuf.String(),
        "Hunt: level 24 held on the pinned ground (farm level 18), "+
            "deleveling to 18 at the town guards")
}

// TestPinnedDelevelStartsOffTheCell pins the login-at-the-guard case: the
// pinned character far from the cell has no live or anchored median, yet the
// deleveling starts at once instead of returning early and timing out on the
// uninitialized trip clock.
func TestPinnedDelevelStartsOffTheCell(t *testing.T) {
    pinned := pinMedianCell("pin-low", 8)
    loop, game := newPinnedCellLoop(t, 27, []Cell{pinned}, pinned.ID, 18)
    moveSelfTo(loop.tracker, 21095, 49968, -3713)
    logBuf := &bytes.Buffer{}
    loop.SetLogger(log.New(logBuf, "", 0))

    loop.tick()
    require.Equal(t, phaseDelevel, loop.phase)
    require.Equal(t, int32(18), loop.delevelTarget)
    require.NotContains(t, logBuf.String(), "delevel timed out",
        "the off-cell trigger must not abort on the zero trip clock")
    require.NotContains(t, logBuf.String(), "delevel aborted")
    require.Len(t, game.walks, 1, "the guard walk starts at once")
}

// TestPinnedDelevelBypassesMedianGapAtHighLevel verifies the pinned trigger:
// level 20 over a median 14 cell triggers the delevel to farm level 18 even
// though level-median (6) sits below delevelTriggerDiff.
func TestPinnedDelevelBypassesMedianGapAtHighLevel(t *testing.T) {
    pinned := pinMedianCell("pin-mid", 14)
    loop, _ := newPinnedCellLoop(t, 20, []Cell{pinned}, pinned.ID, 18)

    require.Less(t, int32(20)-int32(14), delevelTriggerDiff)
    loop.tick()
    require.Equal(t, phaseDelevel, loop.phase,
        "the pinned cell bypasses the median-gap trigger")
    require.Equal(t, int32(18), loop.delevelTarget)
}

// TestPinnedDelevelSkipsSingleLevelDrop verifies the drop floor on a pin:
// level 19 pinned with farm level 18 drops only one level and stays hunting.
func TestPinnedDelevelSkipsSingleLevelDrop(t *testing.T) {
    pinned := pinMedianCell("pin-mid", 12)
    loop, _ := newPinnedCellLoop(t, 19, []Cell{pinned}, pinned.ID, 18)

    loop.tick()
    require.NotEqual(t, phaseDelevel, loop.phase,
        "a one-level drop does not buy the guard walk")
    require.Zero(t, loop.delevelTarget, "no target was announced")
    require.Equal(t, pinned.ID, loop.zonePickedID)
}

// TestPinnedDelevelIgnoresHigherGround verifies the pin against a higher
// eligible cell: the pinned character never relocates upwards, it holds the
// pin and delevels to the farm level.
func TestPinnedDelevelIgnoresHigherGround(t *testing.T) {
    low := delevelCell(46112, 41500)
    high := quadCell("delevel-high", "Lirein Ground", 52000, 62000, 800,
        []int32{}, []CellMob{
            {TemplateID: 20336, Name: "Lirein", Level: 18, Count: 3,
                RespawnMin: 15, RespawnMax: 20},
        })
    high.Mass = 3
    loop, _ := newPinnedCellLoop(t, 18, []Cell{low, high}, low.ID, 16)

    require.False(t, loop.delevelHasHigherGround(18),
        "a pinned character never relocates to a higher ground")
    loop.tick()
    require.Equal(t, low.ID, loop.zonePickedID, "the pinned ground is held")
    require.Equal(t, phaseDelevel, loop.phase)
    require.Equal(t, int32(16), loop.delevelTarget)
}

// TestCellPinnedEligibleWindow verifies the pinned eligibility gate: the
// normal window admits a cell, an outleveled pin whose median sits below the
// engage ceiling is admitted, and a median above the ceiling stays refused.
func TestCellPinnedEligibleWindow(t *testing.T) {
    low := pinMedianCell("low", 5)
    normal := pinMedianCell("normal", 10)
    tooHigh := pinMedianCell("too-high", 40)

    require.False(t, cellEligible(low, 30), "the low cell is outleveled")
    require.True(t, cellPinnedEligible(low, 30),
        "an outleveled pin inside the ceiling holds and delevels")
    require.True(t, cellEligible(normal, 10))
    require.True(t, cellPinnedEligible(normal, 10),
        "the normal window stays eligible")
    require.False(t, cellEligible(tooHigh, 10))
    require.False(t, cellPinnedEligible(tooHigh, 10),
        "a median above level+cellMaxLevelSlack stays ineligible")
}

// TestCellNoteDeathKeepsPinnedCell verifies the pinned death path: the death
// metrics still count, but the pinned cell is never swapped for a higher
// scoring alternative.
func TestCellNoteDeathKeepsPinnedCell(t *testing.T) {
    loop, _, hunter := pickedCellLoop(t)
    loop.SetCellPin("test-home")

    loop.cellNoteDeath(loop.now(), "death")
    require.Equal(t, "test-home", loop.zonePickedID,
        "the pinned ground survives the death regression")
    require.Zero(t, hunter.picked)
    require.Equal(t, "test-home", hunter.pin)
    require.GreaterOrEqual(t, hunter.metrics[0].deaths, 1.0,
        "the death still counts")
}

// TestPinnedCellIneligibleDegradesToFreeEconomy verifies the pin clearing of
// applyPinnedCell: an unknown or level-ineligible pin is dropped so the free
// economy actually picks a ground.
func TestPinnedCellIneligibleDegradesToFreeEconomy(t *testing.T) {
    t.Run("unknown", func(t *testing.T) {
        normal := pinMedianCell("normal", 8)
        loop, _ := newPinnedCellLoop(t, 10, []Cell{normal}, "missing", 0)

        loop.tick()
        require.Empty(t, loop.cell.pin, "the unknown pin is cleared")
        require.Equal(t, normal.ID, loop.zonePickedID,
            "the free economy picks a ground")
    })
    t.Run("too high", func(t *testing.T) {
        normal := pinMedianCell("normal", 8)
        deadly := quadCell("deadly", "Deadly Ground", 60000, 70000, 800,
            []int32{}, []CellMob{
                {TemplateID: 20336, Name: "Deadly Mob", Level: 40,
                    Count: 3, RespawnMin: 15, RespawnMax: 20},
            })
        deadly.Mass = 3
        loop, _ := newPinnedCellLoop(t, 10, []Cell{normal, deadly},
            deadly.ID, 0)

        loop.tick()
        require.Empty(t, loop.cell.pin, "the ineligible pin is cleared")
        require.Equal(t, normal.ID, loop.zonePickedID,
            "the free economy picks the eligible ground")
    })
}
