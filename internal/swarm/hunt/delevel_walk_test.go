// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package hunt

import (
    "bytes"
    "log"
    "testing"

    "github.com/melg8/swarm/internal/swarm/pathfind"
    "github.com/stretchr/testify/require"
)

// TestDelevelGuardWalkReplansAfterPartialSegment reproduces the stuck state
// after a partial corridor (a pocket escape) ends far from the guard post: the
// loop must re-plan the walk from the standing cell instead of raw-clicking
// across the map, and the fresh search must walk on to the guard.
func TestDelevelGuardWalkReplansAfterPartialSegment(t *testing.T) {
    loop, game, bot, nav := newDelevelLoop(11)
    spawnZoneMobs(bot)
    logBuf := &bytes.Buffer{}
    loop.SetLogger(log.New(logBuf, "", 0))

    start := pathfind.Vec3{X: 45000, Y: 50000, Z: -3500}
    exit := pathfind.Vec3{X: 45000, Y: 50500, Z: -3500}
    nav.partialRoute = []pathfind.Vec3{start, exit}

    loop.tick()
    require.Equal(t, phaseDelevel, loop.phase)
    require.Len(t, game.walks, 1, "the partial corridor starts its walk")
    require.Contains(t, logBuf.String(), "no npc route",
        "the partial plan logs the closest-reachable fallback")

    // The partial corridor ends far away from the guard: the guard npc is not
    // in the knownlist. The next search reaches the guard from there.
    moveSelfTo(bot, 45000, 50500, -3500)
    nav.partialRoute = nil

    loop.tick()
    require.Equal(t, phaseDelevel, loop.phase)
    require.Nil(t, loop.waypoints, "the finished partial segment is cleared")
    require.Equal(t, 1, loop.delevelWalkRetries)
    require.Equal(t, 1, nav.calls,
        "the re-path tick clears the segment without a new search")
    require.Len(t, game.walks, 1,
        "no raw far click toward the guard spawn")
    require.Contains(t, logBuf.String(), "re-pathing (1 of 3)")

    loop.tick()
    require.Equal(t, phaseDelevel, loop.phase)
    require.Equal(t, 2, nav.calls, "the fresh guard walk was planned")
    require.NotEmpty(t, loop.waypoints)
    require.Len(t, game.walks, 2, "the fresh plan walks toward the guard")
    require.Equal(t, segmentWalkTarget(
        [3]int32{45000, 50500, -3500},
        pathfind.Vec3{X: 42971, Y: 51372, Z: -2992}), game.walks[1])
}

// TestDelevelGuardWalkAbortsWhenPartialCannotProgress pins the guard of the
// re-plan: a partial corridor that ends on the standing cell cannot progress,
// so the deleveling aborts with its backoff instead of looping forever.
func TestDelevelGuardWalkAbortsWhenPartialCannotProgress(t *testing.T) {
    loop, game, bot, nav := newDelevelLoop(11)
    spawnZoneMobs(bot)
    logBuf := &bytes.Buffer{}
    loop.SetLogger(log.New(logBuf, "", 0))

    start := pathfind.Vec3{X: 45000, Y: 50000, Z: -3500}
    exit := pathfind.Vec3{X: 45000, Y: 50500, Z: -3500}
    nav.partialRoute = []pathfind.Vec3{start, exit}

    loop.tick()
    require.Equal(t, phaseDelevel, loop.phase)
    moveSelfTo(bot, 45000, 50500, -3500)
    nav.partialRoute = []pathfind.Vec3{exit, exit}

    loop.tick()
    require.Equal(t, phaseDelevel, loop.phase)
    require.Nil(t, loop.waypoints, "the finished partial segment is cleared")

    loop.tick()
    require.Equal(t, phaseTownReturn, loop.phase,
        "the non-progressing guard walk aborts the deleveling")
    require.Equal(t, 1, loop.delevelAborts)
    require.False(t, loop.delevelWait.IsZero(),
        "the abort arms the escalating cooldown")
    require.Contains(t, logBuf.String(),
        "the guard walk cannot reach the guard")
    require.Len(t, game.walks, 1, "no raw far clicks were sent")
}
