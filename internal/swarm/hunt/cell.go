// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package hunt

import (
    "math"
    "slices"

    "github.com/melg8/swarm/internal/swarm/huntdata"
    "github.com/melg8/swarm/internal/swarm/npcdata"
    "github.com/melg8/swarm/internal/swarm/state"
)

// CellVertex is one vertex of the convex cell polygon (huntdata).
type CellVertex = huntdata.CellVertex

// CellMob is one mob species of a hunting cell (huntdata).
type CellMob = huntdata.CellMob

// Cell is one hunting ground of the Voronoi partition registry (huntdata).
type Cell = huntdata.Cell

// CellLeash returns the convex polygon leash of the cell (the exact
// Voronoi ground): the audit tool and the tests reuse the same
// containment the hunt scans run.
func CellLeash(cell Cell) *state.CellZone {
    return cell.TargetZone()
}

func ElvenHuntingCells() []Cell {
    return huntdata.ElvenHuntingCells()
}

// cellDistance measures the focus distance between a cell and a world position.
func cellDistance(cell Cell, x int32, y int32) float64 {
    return math.Hypot(float64(cell.FocusX-x), float64(cell.FocusY-y))
}

// cellWindowBounds returns the income window of a ground at the given level:
// the mobs that pay the full adena drop below (adenaFullLevelGap) and that the
// engage accepts above (cellMaxLevelSlack). The server penalizes neither the
// adena nor the experience of a mob above the character level, so a ground
// that holds the next band up is not a worse ground.
func cellWindowBounds(level int32) (int32, int32) {
    low := level - adenaFullLevelGap
    if low < 1 {
        low = 1
    }

    return low, level + cellMaxLevelSlack
}

// cellWindowMass returns the expected population of the cell inside the income
// window: the mobs a few levels below the character drop full loot and die in
// a few swings, and the ones up to the engage ceiling pay the full adena too -
// the gold optimum the picker scores.
func cellWindowMass(cell Cell, level int32) float64 {
    low, high := cellWindowBounds(level)
    mass := 0.0
    for index := range cell.Mobs {
        mob := &cell.Mobs[index]
        if mob.Level >= low && mob.Level <= high {
            mass += float64(mob.Count)
        }
    }

    return mass
}

// cellWindowLevel returns the count weighted mob level of the income window:
// the price input of the value prior (zero when the window is empty).
func cellWindowLevel(cell Cell, level int32) float64 {
    low, high := cellWindowBounds(level)
    levelMass := 0.0
    levelWeight := 0.0
    for index := range cell.Mobs {
        mob := &cell.Mobs[index]
        if mob.Level >= low && mob.Level <= high {
            levelMass += float64(mob.Level) * float64(mob.Count)
            levelWeight += float64(mob.Count)
        }
    }
    if levelWeight <= 0 {
        return 0
    }

    return levelMass / levelWeight
}

// adenaFullLevelGap is the largest character-level gap over a mob that still
// pays the whole adena drop: the Mobius DropAdenaMinLevelDifference starts the
// scale down at 8 and the DropAdenaMaxLevelDifference reaches 10 percent at 15
// (Rates.ini, NpcTemplate.dropItems). The item chance collapses earlier
// (DropItemMinLevelDifference, 5) but pays junk only, and the experience has
// no gap scale at all (Attackable.calculateExpAndSp cuts off at
// MonsterExpMaxLevelDifference, 11).
const adenaFullLevelGap = int32(8)

// cellEligible reports whether the character can productively hunt the cell at
// the given level: the ground holds at least one species inside the wide window
// [max(1, level-adenaFullLevelGap), level+2] (the full adena edge below, the
// hard engage ceiling above). A cell outside the window wastes the character's
// time - too low pays no adena, too high kills it.
func cellEligible(cell Cell, level int32) bool {
    low := level - adenaFullLevelGap
    if low < 1 {
        low = 1
    }
    high := level + cellMaxLevelSlack
    for index := range cell.Mobs {
        mob := &cell.Mobs[index]
        if mob.Level >= low && mob.Level <= high {
            return true
        }
    }

    return false
}

// cellPinnedEligible reports whether a pinned cell may hold the character at
// the given level: the normal window plus an outleveled pin whose median sits
// at or below level+cellMaxLevelSlack. The held pin lets the character farm
// and delevel; a pin whose median sits above the engage ceiling stays
// ineligible.
func cellPinnedEligible(cell Cell, level int32) bool {
    if cellEligible(cell, level) {
        return true
    }
    median := cellMedianLevel(cell)
    if median <= 0 {
        return false
    }

    return median <= level+cellMaxLevelSlack
}

// cellMedianLevel returns the count weighted median mob level of the
// cell: the delevel trigger measures the character level against
// exactly this gap (MedianZoneMobLevel observes the live spawns of
// the polygon ground, the static median is what the picker can
// judge BEFORE committing the character to the ground).
func cellMedianLevel(cell Cell) int32 {
    type census struct {
        level int32
        mass  int32
    }
    censusRows := make([]census, 0, len(cell.Mobs))
    total := int32(0)
    for index := range cell.Mobs {
        if cell.Mobs[index].Count <= 0 {
            continue
        }
        censusRows = append(censusRows, census{
            level: cell.Mobs[index].Level,
            mass:  cell.Mobs[index].Count,
        })
        total += cell.Mobs[index].Count
    }
    if total <= 0 {
        return 0
    }
    slices.SortFunc(censusRows, func(a, b census) int {
        return int(a.level - b.level)
    })
    seen := int32(0)
    for _, row := range censusRows {
        seen += row.mass
        if seen*2 > total {
            return row.level
        }
    }

    return censusRows[len(censusRows)-1].level
}

// cellDelevelSafe reports whether holding the cell at the given level keeps the
// character inside the full adena gap: the cell window admits grounds whose
// median sits adenaFullLevelGap levels below the character, and the deleveling
// answers a wider ground with the guard deaths - the picker must not commit the
// character to ground it immediately delevels it for. A cell without a
// computable median keeps the plain window judgement.
func cellDelevelSafe(cell Cell, level int32) bool {
    median := cellMedianLevel(cell)
    if median <= 0 {
        return true
    }

    return level-median < delevelTriggerDiff
}

// cellLevelDistance returns the smallest mob level distance between the cell
// ground and the character level: the fallback ranking of the picker when no
// cell passes the window (a character above or below every window still hunts
// the closest ground instead of standing idle).
func cellLevelDistance(cell Cell, level int32) int32 {
    best := int32(1 << 30)
    for index := range cell.Mobs {
        gap := cell.Mobs[index].Level - level
        if gap < 0 {
            gap = -gap
        }
        if gap < best {
            best = gap
        }
    }

    return best
}

// cellAggroMass returns the expected aggressive population of the
// cell ground: the static danger input of the safety score (an
// aggressive-heavy ground attacks on sight, the measured death rate
// dominates it once the experience accumulates).
func cellAggroMass(cell Cell) float64 {
    mass := 0.0
    for index := range cell.Mobs {
        mob := &cell.Mobs[index]
        // The spawn data carries the xml id; the aggression table
        // keys on the raw NpcInfo template id - the same translation
        // the sibling lookups apply (a raw xml id fails the
        // >1000000 guard and zeroed the whole danger input).
        if npcdata.NPCIsAggressive(
            npcdata.NPCWireTemplateID(mob.TemplateID)) {
            mass += float64(mob.Count)
        }
    }

    return mass
}

// cellMobPriorities builds the window biased engage priority map of a cell: the
// white-green preference subrange [level-4, level-1] reads as the strongest
// bias (those mobs die in a few swings and pay full loot), the rest of the
// window [level-5, level] a weaker one, the wide window tail [level-8, level+2]
// the weakest. The priorities translate the template ids onto their wire keys
// (the NpcInfo packets identify the same npc by the display id plus offset), so
// the bias actually matches the scan template ids.
func cellMobPriorities(cell Cell, level int32) map[int32]int32 {
    var priorities map[int32]int32
    for index := range cell.Mobs {
        mob := &cell.Mobs[index]
        var priority int32
        switch {
        case mob.Level >= level-4 && mob.Level <= level-1:
            priority = 3
        case mob.Level >= level-5 && mob.Level <= level:
            priority = 2
        case mob.Level >= level-8 && mob.Level <= level+cellMaxLevelSlack:
            priority = 1
        }
        if priority <= 0 {
            continue
        }
        if priorities == nil {
            priorities = make(map[int32]int32, len(cell.Mobs))
        }
        priorities[npcdata.NPCWireTemplateID(mob.TemplateID)] = priority
    }

    return priorities
}

// cellMobRespawn resolves the respawn window of the cell species a
// kill record belongs to (the wire template id of the NpcInfo packet
// keyed back onto the spawn data id of the mob list). The first
// match wins: the species windows of one ground are near identical
// in practice and the lookup only feeds the respawn prediction.
func cellMobRespawn(cells []Cell, wireTemplateID int32) (int32, int32, bool) {
    for index := range cells {
        for mobIndex := range cells[index].Mobs {
            mob := &cells[index].Mobs[mobIndex]
            if npcdata.NPCWireTemplateID(mob.TemplateID) == wireTemplateID {
                return mob.RespawnMin, mob.RespawnMax, true
            }
        }
    }

    return 0, 0, false
}
