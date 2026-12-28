// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "os"
    "path/filepath"
    "testing"
    "time"

    fromgameserver "github.com/melg8/swarm/internal/swarm/packets/from_game_server"
    "github.com/melg8/swarm/internal/swarm/packets/packet"
    togameserver "github.com/melg8/swarm/internal/swarm/packets/to_game_server"
    "github.com/melg8/swarm/internal/swarm/pathfind"
    "github.com/melg8/swarm/internal/swarm/state"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

// waterObserveStart is the fixed timeline anchor of the observer tests.
var waterObserveStart = time.Date(
    2026, 12, 28, 12, 0, 0, 0, time.UTC)

// buildWaterSetupGauge serializes a real SetupGauge packet payload.
func buildWaterSetupGauge(
    t *testing.T, color, current, maxMS int32,
) []byte {
    t.Helper()
    writer := packet.NewWriter()
    require.NoError(t, writer.WriteBytes(
        []byte{byte(fromgameserver.SetupGaugePacketID)}))
    require.NoError(t, writer.WriteInt32(color))
    require.NoError(t, writer.WriteInt32(current))
    require.NoError(t, writer.WriteInt32(maxMS))

    return writer.Bytes()
}

// buildWaterBreathMessage serializes a real SystemMessage 297 packet payload
// with one integer damage parameter.
func buildWaterBreathMessage(t *testing.T, damage int32) []byte {
    t.Helper()
    writer := packet.NewWriter()
    require.NoError(t, writer.WriteInt8(
        int8(fromgameserver.SystemMessagePacketID)))
    require.NoError(t, writer.WriteInt32(waterBreathMessageID))
    require.NoError(t, writer.WriteInt32(1))
    // Type 1 is sysParamIntNumber of SystemMessage.java.
    require.NoError(t, writer.WriteInt32(1))
    require.NoError(t, writer.WriteInt32(damage))

    return writer.Bytes()
}

// buildWaterMoveBytes serializes a real MoveToLocation request payload.
func buildWaterMoveBytes(
    t *testing.T, target, origin [3]int32, mode int32,
) []byte {
    t.Helper()
    request := togameserver.NewMoveToLocationRequestPacket()
    request.TargetX = target[0]
    request.TargetY = target[1]
    request.TargetZ = target[2]
    request.OriginX = origin[0]
    request.OriginY = origin[1]
    request.OriginZ = origin[2]
    request.Mode = mode
    writer := packet.NewWriter()
    require.NoError(t, request.ToBytes(writer))

    return writer.Bytes()
}

// buildWaterValidateBytes serializes a real ValidatePosition payload.
func buildWaterValidateBytes(
    t *testing.T, x, y, z, heading int32,
) []byte {
    t.Helper()
    request := togameserver.NewValidatePositionPacket()
    request.X = x
    request.Y = y
    request.Z = z
    request.Heading = heading
    writer := packet.NewWriter()
    require.NoError(t, request.ToBytes(writer))

    return writer.Bytes()
}

// placeWaterBot positions one tracker through the public state API.
func placeWaterBot(
    t *testing.T, id string, x, y, z int32,
) *state.Bot {
    t.Helper()
    bot := state.NewBot(id)
    bot.SetCharacter("WaterBot", 100, 18, x, y, z, 500, 100)
    bot.SetOnline("WaterBot")
    bot.ApplyUserInfo(state.UserInfo{
        Name:    "WaterBot",
        X:       x,
        Y:       y,
        Z:       z,
        MaxHP:   500,
        CurHP:   500,
        MaxMP:   100,
        CurMP:   100,
        Level:   1,
        Race:    1,
        ClassID: 18,
    })

    return bot
}

func TestWaterZoneBoundaries(t *testing.T) {
    require.True(t, inElvenWaterZone(
        elvenWaterMinX, elvenWaterMinY, elvenWaterMinZ))
    require.True(t, inElvenWaterZone(
        elvenWaterMaxX-1, elvenWaterMaxY-1, elvenWaterMaxZ))
    require.True(t, inElvenWaterZone(
        47136, 46564, -3848))

    require.False(t, inElvenWaterZone(
        elvenWaterMinX-1, 46564, -4000), "X below min")
    require.False(t, inElvenWaterZone(
        elvenWaterMaxX, 46564, -4000), "X upper is exclusive")
    require.False(t, inElvenWaterZone(
        47136, elvenWaterMinY-1, -4000), "Y below min")
    require.False(t, inElvenWaterZone(
        47136, elvenWaterMaxY, -4000), "Y upper is exclusive")
    require.False(t, inElvenWaterZone(
        47136, 46564, elvenWaterMinZ-1), "Z below min")
    require.False(t, inElvenWaterZone(
        47136, 46564, elvenWaterMaxZ+1), "Z above max")
}

func TestWaterTerrainAboveNilEngine(t *testing.T) {
    height, known := waterTerrainAbove(nil, 47136, 46564)
    require.False(t, known)
    require.Zero(t, height)

    emptyEngine := pathfind.NewEngine("")
    height, known = waterTerrainAbove(emptyEngine, 47136, 46564)
    require.False(t, known)
    require.Zero(t, height)
}

func TestWaterTerrainAboveEngine(t *testing.T) {
    dir := filepath.Join("..", "..", "..", "data", "geodata")
    if _, err := os.Stat(dir); err != nil {
        t.Skip("geodata pack is not present")
    }
    engine := pathfind.NewEngine(dir)

    // The low bed inside the cuboid reads below the water surface.
    bed, known := waterTerrainAbove(engine, 47136, 46564)
    require.True(t, known)
    require.LessOrEqual(t, bed, elvenWaterMaxZ)

    // The village street above the cuboid reads dry.
    street, known := waterTerrainAbove(engine, 44584, 46944)
    require.True(t, known)
    require.Greater(t, street, elvenWaterMaxZ)

    // A low packet Z on dry terrain still counts as a dry breath hit.
    bot := placeWaterBot(t, "water-engine-dry", 44584, 46944, -3848)
    obs := newWaterBotObservation("water-engine-dry", bot, engine,
        waterObserveStart)
    obs.onRecv(buildWaterBreathMessage(t, 15))
    snap := obs.snapshot()
    require.Equal(t, 1, snap.breathHits)
    require.Equal(t, 1, snap.dryBreathHits)
    require.Zero(t, snap.zoneBreathHits)
}

func TestWaterParseMoveAndValidate(t *testing.T) {
    moveBytes := buildWaterMoveBytes(t,
        [3]int32{47136, 46564, -3848},
        [3]int32{44584, 46944, -2984},
        togameserver.MoveModeMouse)
    move, ok := parseWaterMove(moveBytes)
    require.True(t, ok)
    require.Equal(t, waterMove{
        TargetX: 47136, TargetY: 46564, TargetZ: -3848,
        OriginX: 44584, OriginY: 46944, OriginZ: -2984,
        Mode: togameserver.MoveModeMouse,
    }, move)

    _, ok = parseWaterMove(moveBytes[:len(moveBytes)-1])
    require.False(t, ok, "a short move payload is rejected")
    _, ok = parseWaterMove(nil)
    require.False(t, ok)

    validateBytes := buildWaterValidateBytes(t,
        47136, 46564, -3848, 1234)
    validation, ok := parseWaterValidate(validateBytes)
    require.True(t, ok)
    require.Equal(t, waterValidate{
        X: 47136, Y: 46564, Z: -3848, Heading: 1234,
    }, validation)

    _, ok = parseWaterValidate(validateBytes[:len(validateBytes)-1])
    require.False(t, ok, "a short validate payload is rejected")
    _, ok = parseWaterValidate(nil)
    require.False(t, ok)
}

func TestWaterSetupGaugeStartClear(t *testing.T) {
    obs := newWaterBotObservation("gauge-bot", nil, nil,
        waterObserveStart)
    require.Equal(t, "gauge-bot", obs.account)

    // A non cyan gauge is not the water breath.
    obs.onRecv(buildWaterSetupGauge(t, 1, 2965, 2965))
    snap := obs.snapshot()
    require.Zero(t, snap.gaugeStarts)
    require.Zero(t, snap.gaugeClears)
    require.False(t, snap.gaugeActive)

    obs.onRecv(buildWaterSetupGauge(t, 2, 60000, 60000))
    snap = obs.snapshot()
    assert.Equal(t, 1, snap.gaugeStarts)
    assert.Zero(t, snap.gaugeClears)
    assert.True(t, snap.gaugeActive)
    assert.Equal(t, int32(60000), snap.gaugeMax)
    assert.False(t, snap.gaugeStartAt.IsZero())
    assert.True(t, snap.gaugeClearAt.IsZero())
    require.Len(t, snap.events, 1)
    require.Equal(t, "gauge-start", snap.events[0].Kind)
    require.Equal(t, "60000/60000", snap.events[0].Detail)

    obs.onRecv(buildWaterSetupGauge(t, 2, 0, 0))
    snap = obs.snapshot()
    assert.Equal(t, 1, snap.gaugeStarts)
    assert.Equal(t, 1, snap.gaugeClears)
    assert.False(t, snap.gaugeActive)
    assert.False(t, snap.gaugeClearAt.IsZero())
    require.Len(t, snap.events, 2)
    require.Equal(t, "gauge-clear", snap.events[1].Kind)
    require.Equal(t, "0/0", snap.events[1].Detail)
}

// buildWaterServerMove serializes a server MoveToLocation broadcast.
func buildWaterServerMove(
    t *testing.T, objectID int32, dest, origin [3]int32,
) []byte {
    t.Helper()
    writer := packet.NewWriter()
    require.NoError(t, writer.WriteInt8(
        int8(fromgameserver.MoveToLocationPacketID)))
    for _, value := range []int32{
        objectID, dest[0], dest[1], dest[2],
        origin[0], origin[1], origin[2],
    } {
        require.NoError(t, writer.WriteInt32(value))
    }

    return writer.Bytes()
}

func TestWaterSelfArrivalCountsOnlySamePointSelfBroadcast(t *testing.T) {
    bot := placeWaterBot(t, "arrival-bot", 44584, 46944, -2984)
    obs := newWaterBotObservation("arrival-bot", bot, nil,
        waterObserveStart)

    obs.onRecv(buildWaterServerMove(t, 100,
        [3]int32{44984, 46944, -3848},
        [3]int32{44584, 46944, -2984}))
    obs.onRecv(buildWaterServerMove(t, 55,
        [3]int32{44984, 46944, -3848},
        [3]int32{44984, 46944, -3848}))
    snap := obs.snapshot()
    require.Zero(t, snap.selfArrivals,
        "the in flight move and foreign objects are not self arrivals")

    obs.onRecv(buildWaterServerMove(t, 100,
        [3]int32{44984, 46944, -3848},
        [3]int32{44984, 46944, -3848}))
    snap = obs.snapshot()
    require.Equal(t, 1, snap.selfArrivals)
    require.Len(t, snap.events, 1)
    require.Equal(t, "self-arrival", snap.events[0].Kind)
    require.Equal(t, "pos=(44984,46944,-3848)", snap.events[0].Detail)
}

func TestWaterSystemMessageClassifiesDryAndZone(t *testing.T) {
    dryBot := placeWaterBot(t, "water-dry", 44584, 46944, -2984)
    x, y, z, known := dryBot.SelfPosition()
    require.True(t, known)
    require.Equal(t, [3]int32{44584, 46944, -2984},
        [3]int32{x, y, z})

    // An engine without geodata answers unknown, so the packet Z
    // classifies the dry placement.
    dryObs := newWaterBotObservation("water-dry", dryBot,
        pathfind.NewEngine(""), waterObserveStart)
    dryObs.onRecv(buildWaterBreathMessage(t, 25))
    dryObs.onRecv(buildWaterBreathMessage(t, 10))
    snap := dryObs.snapshot()
    require.Equal(t, 2, snap.breathHits)
    require.Equal(t, 2, snap.dryBreathHits)
    require.Zero(t, snap.zoneBreathHits)
    require.Equal(t, int64(35), snap.breathDamage)
    require.True(t, snap.lastBreathKnown)
    require.Equal(t, int32(44584), snap.lastBreathX)
    require.Equal(t, int32(46944), snap.lastBreathY)
    require.Equal(t, int32(-2984), snap.lastBreathZ)
    require.Equal(t, "(44584,46944,-2984)", snap.lastBreathPos)
    require.False(t, snap.firstBreathAt.IsZero())
    require.False(t, snap.lastBreathAt.IsZero())
    require.False(t, snap.lastBreathAt.Before(snap.firstBreathAt),
        "the last hit never predates the first")
    require.Len(t, snap.events, 1,
        "only the first breath hit is a key transition")
    require.Equal(t, "breath-hit", snap.events[0].Kind)
    require.Contains(t, snap.events[0].Detail,
        "damage=25 pos=(44584,46944,-2984) dry=true")

    zoneBot := placeWaterBot(t, "water-zone", 47136, 46564, -3848)
    zoneObs := newWaterBotObservation("water-zone", zoneBot, nil,
        waterObserveStart)
    zoneObs.onRecv(buildWaterBreathMessage(t, 40))
    snap = zoneObs.snapshot()
    require.Equal(t, 1, snap.breathHits)
    require.Zero(t, snap.dryBreathHits)
    require.Equal(t, 1, snap.zoneBreathHits)
    require.Equal(t, int64(40), snap.breathDamage)
    require.True(t, snap.lastBreathKnown)
    require.Equal(t, int32(47136), snap.lastBreathX)
    require.Equal(t, int32(46564), snap.lastBreathY)
    require.Equal(t, int32(-3848), snap.lastBreathZ)
    require.Equal(t, "(47136,46564,-3848)", snap.lastBreathPos)
    require.Equal(t, "breath-hit", snap.events[0].Kind)
    require.Contains(t, snap.events[0].Detail, "dry=false")

    // A different system message id is ignored.
    writer := packet.NewWriter()
    require.NoError(t, writer.WriteInt8(
        int8(fromgameserver.SystemMessagePacketID)))
    require.NoError(t, writer.WriteInt32(28))
    require.NoError(t, writer.WriteInt32(0))
    zoneObs.onRecv(writer.Bytes())
    require.Equal(t, 1, zoneObs.snapshot().breathHits)
}

func TestWaterMoveAndValidateCounters(t *testing.T) {
    obs := newWaterBotObservation("move-bot", nil, nil,
        waterObserveStart)
    obs.onSend(buildWaterMoveBytes(t,
        [3]int32{47136, 46564, -3848},
        [3]int32{44584, 46944, -2984},
        togameserver.MoveModeMouse))
    firstMoveAt := obs.lastMoveAt
    require.False(t, firstMoveAt.IsZero())
    require.Equal(t, firstMoveAt, obs.firstLowMoveAt)

    obs.onSend(buildWaterMoveBytes(t,
        [3]int32{47000, 46500, elvenWaterMaxZ},
        [3]int32{47136, 46564, -3848},
        togameserver.MoveModeCursorKeys))
    obs.onSend(buildWaterMoveBytes(t,
        [3]int32{47000, 46500, -2000},
        [3]int32{47136, 46564, -3848},
        togameserver.MoveModeMouse))

    obs.onSend(buildWaterValidateBytes(t, 47136, 46564, -3848, 100))
    obs.onSend(buildWaterValidateBytes(t, 1000, 1000, -4000, 200))
    obs.onSend(buildWaterValidateBytes(t, 47000, 46500, -1000, 300))

    snap := obs.snapshot()
    require.Equal(t, 3, snap.moveSends)
    require.Equal(t, 2, snap.zoneMoveSends)
    require.Equal(t, 2, snap.lowMoveSends)
    require.Equal(t, 3, snap.validateSends)
    require.Equal(t, 2, snap.lowValidates)
    require.Equal(t, 1, snap.dryValidates)
    require.Equal(t, 1, snap.zoneValidates)
    require.Equal(t, waterMove{
        TargetX: 47136, TargetY: 46564, TargetZ: -3848,
        OriginX: 44584, OriginY: 46944, OriginZ: -2984,
        Mode: togameserver.MoveModeMouse,
    }, *snap.firstLowMove)
    require.Equal(t, waterMove{
        TargetX: 47000, TargetY: 46500, TargetZ: -2000,
        OriginX: 47136, OriginY: 46564, OriginZ: -3848,
        Mode: togameserver.MoveModeMouse,
    }, *snap.lastMove)
    require.Equal(t, waterValidate{
        X: 47136, Y: 46564, Z: -3848, Heading: 100,
    }, *snap.firstLowValid)
    require.Equal(t, waterValidate{
        X: 47000, Y: 46500, Z: -1000, Heading: 300,
    }, *snap.firstDryValid)
    require.Equal(t, waterValidate{
        X: 47000, Y: 46500, Z: -1000, Heading: 300,
    }, *snap.lastValidate)

    kinds := make([]string, 0, len(snap.events))
    for _, event := range snap.events {
        kinds = append(kinds, event.Kind)
    }
    require.Equal(t, []string{
        "low-move", "low-validate", "dry-validate",
    }, kinds)
    require.Contains(t, snap.events[0].Detail,
        "target=(47136,46564,-3848) origin=(44584,46944,-2984) mode=1")
    require.Equal(t, "pos=(47136,46564,-3848)", snap.events[1].Detail)
    require.Equal(t, "pos=(47000,46500,-1000)", snap.events[2].Detail)
}

func TestWaterSnapshotCopies(t *testing.T) {
    obs := newWaterBotObservation("snap-bot", nil, nil,
        waterObserveStart)
    empty := obs.snapshot()
    require.Nil(t, empty.lastMove)
    require.Nil(t, empty.lastValidate)
    require.Nil(t, empty.firstLowMove)
    require.Nil(t, empty.firstLowValid)
    require.Nil(t, empty.firstDryValid)
    require.Empty(t, empty.events)

    obs.onMove(waterMove{
        TargetX: 47136, TargetY: 46564, TargetZ: -3848,
        OriginX: 44584, OriginY: 46944, OriginZ: -2984,
        Mode: togameserver.MoveModeMouse,
    })
    obs.onValidate(waterValidate{
        X: 47136, Y: 46564, Z: -3848, Heading: 100,
    })
    obs.notifyEvent(waterObserveStart.Add(1500*time.Millisecond),
        "click", "target=47136,46564,-3848")

    first := obs.snapshot()
    require.NotNil(t, first.lastMove)
    require.NotNil(t, first.firstLowMove)
    require.NotNil(t, first.lastValidate)
    require.NotNil(t, first.firstLowValid)
    require.Len(t, first.events, 3)
    require.Equal(t, "click", first.events[2].Kind)
    require.Equal(t, int64(1500), first.events[2].OffsetMS)
    require.Equal(t, "12:00:01.500", first.events[2].At)

    first.lastMove.TargetX = 1
    first.firstLowMove.OriginX = 2
    first.lastValidate.X = 3
    first.firstLowValid.Y = 4
    first.events[0].Detail = "mutated"

    second := obs.snapshot()
    require.Equal(t, int32(47136), second.lastMove.TargetX)
    require.Equal(t, int32(44584), second.firstLowMove.OriginX)
    require.Equal(t, int32(47136), second.lastValidate.X)
    require.Equal(t, int32(46564), second.firstLowValid.Y)
    require.NotEqual(t, "mutated", second.events[0].Detail)
    require.NotSame(t, first.lastMove, second.lastMove)
    require.NotSame(t, first.lastValidate, second.lastValidate)
}

func TestWaterSampleVitals(t *testing.T) {
    obs := newWaterBotObservation("sample-bot", nil, nil,
        waterObserveStart)
    obs.sample(waterObserveStart, nil)
    require.Zero(t, obs.snapshot().samples, "a nil tracker is ignored")

    bot := state.NewBot("sample-bot")
    obs.sample(waterObserveStart, bot)
    snap := obs.snapshot()
    require.Equal(t, 1, snap.samples)
    require.False(t, snap.onlineSeen)
    require.False(t, snap.deadSeen)
    require.InDelta(t, 100.0, snap.hpMinPct, 0.001)

    bot.SetCharacter("WaterBot", 100, 18, 44584, 46944, -2984, 200, 100)
    bot.SetOnline("WaterBot")
    bot.ApplyUserInfo(state.UserInfo{
        Name: "WaterBot", MaxHP: 200, CurHP: 100, MaxMP: 100, CurMP: 100,
    })
    obs.sample(waterObserveStart.Add(time.Second), bot)
    snap = obs.snapshot()
    require.Equal(t, 2, snap.samples)
    require.True(t, snap.onlineSeen)
    require.False(t, snap.deadSeen)
    require.InDelta(t, 50.0, snap.hpMinPct, 0.001)

    deadAt := waterObserveStart.Add(2 * time.Second)
    bot.ApplyUserInfo(state.UserInfo{
        Name: "WaterBot", MaxHP: 200, CurHP: 0, MaxMP: 100, CurMP: 100,
    })
    obs.sample(deadAt, bot)
    snap = obs.snapshot()
    require.Equal(t, 3, snap.samples)
    require.True(t, snap.deadSeen)
    require.Equal(t, deadAt, snap.firstDeadAt)
    require.InDelta(t, 0.0, snap.hpMinPct, 0.001)
    require.Equal(t, "dead", snap.events[len(snap.events)-1].Kind)
    require.Equal(t, "hp_pct=0.0", snap.events[len(snap.events)-1].Detail)

    bot.ApplyUserInfo(state.UserInfo{
        Name: "WaterBot", MaxHP: 200, CurHP: 150, MaxMP: 100, CurMP: 100,
    })
    obs.sample(waterObserveStart.Add(3*time.Second), bot)
    snap = obs.snapshot()
    require.Equal(t, 4, snap.samples)
    require.True(t, snap.deadSeen)
    require.Equal(t, deadAt, snap.firstDeadAt)
    require.InDelta(t, 0.0, snap.hpMinPct, 0.001)
}
