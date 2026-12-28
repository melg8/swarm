// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "fmt"
    "strconv"
    "sync"
    "time"

    fromgameserver "github.com/melg8/swarm/internal/swarm/packets/from_game_server"
    "github.com/melg8/swarm/internal/swarm/pathfind"
    "github.com/melg8/swarm/internal/swarm/state"
)

// The elven water zone 21_19_water1 of water.xml: the server treats every
// character inside this cuboid as underwater. The X and Y upper bounds are
// exclusive (Rectangle.contains), the Z bounds are inclusive.
const (
    elvenWaterMinX = int32(32768)
    elvenWaterMaxX = int32(60672)
    elvenWaterMinY = int32(32767)
    elvenWaterMaxY = int32(65535)
    elvenWaterMinZ = int32(-4780)
    elvenWaterMaxZ = int32(-3780)
)

// The wire constants of the water observation: SetupGauge color CYAN is the
// water breath, SystemMessage 297 is the drowning damage notice.
const (
    waterBreathGaugeColor = int32(2)
    waterBreathMessageID  = int32(297)
    waterEventsCap        = 64
)

// inElvenWaterZone reports whether the server would place the position in the
// elven water zone cuboid (ZoneCuboid.isInsideZone).
func inElvenWaterZone(x, y, z int32) bool {
    return x >= elvenWaterMinX && x < elvenWaterMaxX &&
        y >= elvenWaterMinY && y < elvenWaterMaxY &&
        z >= elvenWaterMinZ && z <= elvenWaterMaxZ
}

// waterTerrainAbove resolves the walkable terrain height at the XY position:
// a height above the water surface is visually dry even when the packet Z
// lies inside the cuboid. A missing engine answers unknown.
func waterTerrainAbove(
    engine *pathfind.Engine, x, y int32,
) (int32, bool) {
    if engine == nil {
        return 0, false
    }
    height, err := engine.ClosestHeight(float64(x), float64(y), 0)
    if err != nil {
        return 0, false
    }

    return int32(height), true
}

// waterMove is one outgoing MoveToLocation walk click read back from the wire.
type waterMove struct {
    TargetX int32 `json:"targetX"`
    TargetY int32 `json:"targetY"`
    TargetZ int32 `json:"targetZ"`
    OriginX int32 `json:"originX"`
    OriginY int32 `json:"originY"`
    OriginZ int32 `json:"originZ"`
    Mode    int32 `json:"mode"`
}

// waterValidate is one outgoing ValidatePosition report read back from the
// wire.
type waterValidate struct {
    X       int32 `json:"x"`
    Y       int32 `json:"y"`
    Z       int32 `json:"z"`
    Heading int32 `json:"heading"`
}

// waterBotEvent is one timestamped observation of a bot (the key transitions
// only, so the JSON trace stays readable).
type waterBotEvent struct {
    At       string `json:"at"`
    OffsetMS int64  `json:"offsetMs"`
    Kind     string `json:"kind"`
    Detail   string `json:"detail"`
}

// waterBotSnapshot is the lock protected copy of one bot observation at the
// end of the window.
type waterBotSnapshot struct {
    gaugeStarts     int
    gaugeClears     int
    gaugeActive     bool
    gaugeMax        int32
    gaugeStartAt    time.Time
    gaugeClearAt    time.Time
    breathHits      int
    dryBreathHits   int
    zoneBreathHits  int
    breathDamage    int64
    firstBreathAt   time.Time
    lastBreathAt    time.Time
    lastBreathX     int32
    lastBreathY     int32
    lastBreathZ     int32
    lastBreathKnown bool
    lastBreathPos   string

    moveSends     int
    zoneMoveSends int
    lowMoveSends  int
    triggerSends  int
    validateSends int
    lowValidates  int
    dryValidates  int
    zoneValidates int
    lastMove      *waterMove
    lastValidate  *waterValidate
    firstLowMove  *waterMove
    firstLowValid *waterValidate
    firstDryValid *waterValidate
    samples       int
    onlineSeen    bool
    selfArrivals  int
    hpMinPct      float64
    deadSeen      bool
    firstDeadAt   time.Time
    events        []waterBotEvent
}

// waterBotObservation is the lock protected live observation of one bot: the
// raw packets the session sent and received, folded into the water story.
type waterBotObservation struct {
    mu      sync.Mutex
    account string
    tracker *state.Bot
    engine  *pathfind.Engine
    started time.Time

    gaugeStarts     int
    gaugeClears     int
    gaugeActive     bool
    gaugeMax        int32
    gaugeStartAt    time.Time
    gaugeClearAt    time.Time
    breathHits      int
    dryBreathHits   int
    zoneBreathHits  int
    breathDamage    int64
    firstBreathAt   time.Time
    lastBreathAt    time.Time
    lastBreathX     int32
    lastBreathY     int32
    lastBreathZ     int32
    lastBreathKnown bool
    lastBreathPos   string

    moveSends      int
    zoneMoveSends  int
    lowMoveSends   int
    triggerSends   int
    validateSends  int
    lowValidates   int
    dryValidates   int
    zoneValidates  int
    lastMove       *waterMove
    lastValidate   *waterValidate
    lastMoveAt     time.Time
    firstLowMoveAt time.Time
    firstLowMove   *waterMove
    firstLowValid  *waterValidate
    firstDryValid  *waterValidate

    samples      int
    onlineSeen   bool
    selfArrivals int
    hpMinPct     float64
    deadSeen     bool
    firstDeadAt  time.Time
    events       []waterBotEvent
}

// newWaterBotObservation builds the observer of one account.
func newWaterBotObservation(
    account string, tracker *state.Bot, engine *pathfind.Engine,
    started time.Time,
) *waterBotObservation {
    return &waterBotObservation{
        mu:              sync.Mutex{},
        account:         account,
        tracker:         tracker,
        engine:          engine,
        started:         started,
        gaugeStarts:     0,
        gaugeClears:     0,
        gaugeActive:     false,
        gaugeMax:        0,
        gaugeStartAt:    time.Time{},
        gaugeClearAt:    time.Time{},
        breathHits:      0,
        dryBreathHits:   0,
        zoneBreathHits:  0,
        breathDamage:    0,
        firstBreathAt:   time.Time{},
        lastBreathAt:    time.Time{},
        lastBreathX:     0,
        lastBreathY:     0,
        lastBreathZ:     0,
        lastBreathKnown: false,
        lastBreathPos:   "",
        moveSends:       0,
        zoneMoveSends:   0,
        lowMoveSends:    0,
        triggerSends:    0,
        validateSends:   0,
        lowValidates:    0,
        dryValidates:    0,
        zoneValidates:   0,
        lastMove:        nil,
        lastValidate:    nil,
        lastMoveAt:      time.Time{},
        firstLowMoveAt:  time.Time{},
        firstLowMove:    nil,
        firstLowValid:   nil,
        firstDryValid:   nil,
        samples:         0,
        onlineSeen:      false,
        selfArrivals:    0,
        hpMinPct:        100,
        deadSeen:        false,
        firstDeadAt:     time.Time{},
        events:          make([]waterBotEvent, 0, 16),
    }
}

// recordEventLocked appends one key transition with its run offset.
func (o *waterBotObservation) recordEventLocked(
    at time.Time, kind string, detail string,
) {
    if len(o.events) >= waterEventsCap {
        return
    }
    o.events = append(o.events, waterBotEvent{
        At:       at.Format("15:04:05.000"),
        OffsetMS: at.Sub(o.started).Milliseconds(),
        Kind:     kind,
        Detail:   detail,
    })
}

// notifyEvent records one scenario driven step (a controller click or the
// end of a wait) in the bot timeline.
func (o *waterBotObservation) notifyEvent(
    at time.Time, kind string, detail string,
) {
    o.mu.Lock()
    defer o.mu.Unlock()
    o.recordEventLocked(at, kind, detail)
}

// onRecv folds one raw server packet into the observation.
func (o *waterBotObservation) onRecv(payload []byte) {
    if len(payload) == 0 {
        return
    }
    switch payload[0] {
    case fromgameserver.SetupGaugePacketID:
        o.onSetupGauge(payload)
    case fromgameserver.SystemMessagePacketID:
        o.onSystemMessage(payload)
    case fromgameserver.MoveToLocationPacketID:
        o.onSelfArrival(payload)
    }
}

// onSelfArrival records server broadcasts where the played character reached
// its destination: an arrival still in flight can race the dry validation
// and transiently restart the gauge.
func (o *waterBotObservation) onSelfArrival(payload []byte) {
    packet := fromgameserver.NewMoveToLocationPacket()
    if err := fromgameserver.ParseMoveToLocationPacket(
        packet, payload); err != nil {
        return
    }
    if o.tracker == nil || packet.ObjectID != o.tracker.SelfObjectID() ||
        packet.DestX != packet.X || packet.DestY != packet.Y ||
        packet.DestZ != packet.Z {
        return
    }
    now := time.Now()
    o.mu.Lock()
    defer o.mu.Unlock()
    o.selfArrivals++
    o.recordEventLocked(now, "self-arrival", fmt.Sprintf(
        "pos=(%d,%d,%d)", packet.X, packet.Y, packet.Z))
}

// onSetupGauge records the cyan breath gauge start (a positive current value)
// and clear (a zero current value).
func (o *waterBotObservation) onSetupGauge(payload []byte) {
    packet := fromgameserver.NewSetupGaugePacket()
    if err := fromgameserver.ParseSetupGaugePacket(
        packet, payload); err != nil ||
        packet.Color != waterBreathGaugeColor {
        return
    }
    now := time.Now()
    o.mu.Lock()
    defer o.mu.Unlock()
    if packet.Current > 0 {
        o.gaugeStarts++
        o.gaugeActive = true
        o.gaugeMax = packet.Max
        o.gaugeStartAt = now
        o.recordEventLocked(now, "gauge-start",
            strconv.Itoa(int(packet.Current))+"/"+
                strconv.Itoa(int(packet.Max)))

        return
    }
    o.gaugeClears++
    o.gaugeActive = false
    o.gaugeClearAt = now
    o.recordEventLocked(now, "gauge-clear", "0/0")
}

// onSystemMessage records the drowning damage notice and classifies the
// terrain under the tracked position: damage on a dry deck is the reported
// dry coordinate symptom.
func (o *waterBotObservation) onSystemMessage(payload []byte) {
    packet := fromgameserver.NewSystemMessagePacket()
    if err := fromgameserver.ParseSystemMessagePacket(
        packet, payload); err != nil ||
        packet.MessageID != waterBreathMessageID {
        return
    }
    now := time.Now()
    damage := int32(0)
    if len(packet.Params) > 0 {
        damage = packet.Params[0].Int
    }
    x, y, z, known := int32(0), int32(0), int32(0), false
    if o.tracker != nil {
        x, y, z, known = o.tracker.SelfPosition()
    }
    var terrain int32
    terrainKnown := false
    if known {
        terrain, terrainKnown = waterTerrainAbove(o.engine, x, y)
    }
    dry := terrainKnown && terrain > elvenWaterMaxZ
    if !terrainKnown {
        dry = known && !inElvenWaterZone(x, y, z)
    }
    o.mu.Lock()
    defer o.mu.Unlock()
    o.breathHits++
    o.breathDamage += int64(damage)
    if o.firstBreathAt.IsZero() {
        o.firstBreathAt = now
    }
    o.lastBreathAt = now
    if known {
        o.lastBreathX = x
        o.lastBreathY = y
        o.lastBreathZ = z
        o.lastBreathKnown = true
        o.lastBreathPos = fmt.Sprintf("(%d,%d,%d)", x, y, z)
    }
    if dry {
        o.dryBreathHits++
    } else {
        o.zoneBreathHits++
    }
    if o.breathHits == 1 {
        pos := "unknown"
        if known {
            pos = o.lastBreathPos
        }
        o.recordEventLocked(now, "breath-hit",
            fmt.Sprintf("damage=%d pos=%s dry=%t", damage, pos, dry))
    }
}

// onSend folds one raw client packet into the observation: the outgoing walk
// clicks and position validations expose the Z the bot feeds the server.
func (o *waterBotObservation) onSend(payload []byte) {
    if len(payload) == 0 {
        return
    }
    switch payload[0] {
    case 0x01:
        move, ok := parseWaterMove(payload)
        if !ok {
            return
        }
        o.onMove(move)
    case 0x48:
        validation, ok := parseWaterValidate(payload)
        if !ok {
            return
        }
        o.onValidate(validation)
    }
}

// onMove records one outgoing walk click and its destination zone membership.
func (o *waterBotObservation) onMove(move waterMove) {
    now := time.Now()
    inZone := inElvenWaterZone(move.TargetX, move.TargetY, move.TargetZ)
    low := move.TargetZ <= elvenWaterMaxZ
    o.mu.Lock()
    defer o.mu.Unlock()
    o.moveSends++
    if inZone {
        o.zoneMoveSends++
    }
    if low {
        o.lowMoveSends++
        if o.firstLowMove == nil {
            first := move
            o.firstLowMove = &first
            o.firstLowMoveAt = now
            o.recordEventLocked(now, "low-move", fmt.Sprintf(
                "target=(%d,%d,%d) origin=(%d,%d,%d) mode=%d",
                move.TargetX, move.TargetY, move.TargetZ,
                move.OriginX, move.OriginY, move.OriginZ, move.Mode))
        }
    }
    if isWaterStopMoveTrigger(move) {
        o.triggerSends++
        o.recordEventLocked(now, "stop-move-trigger", fmt.Sprintf(
            "target=(%d,%d,%d) mode=%d",
            move.TargetX, move.TargetY, move.TargetZ, move.Mode))
    }
    last := move
    o.lastMove = &last
    o.lastMoveAt = now
}

// isWaterStopMoveTrigger reports whether the outgoing move request names the
// same target and origin: the same-point move makes the server run the
// stopMove zone revalidation path (docs/hunting.md).
func isWaterStopMoveTrigger(move waterMove) bool {
    return move.Mode == 1 &&
        move.TargetX == move.OriginX &&
        move.TargetY == move.OriginY &&
        move.TargetZ == move.OriginZ
}

// onValidate records one outgoing position validation.
func (o *waterBotObservation) onValidate(validation waterValidate) {
    now := time.Now()
    inZone := inElvenWaterZone(validation.X, validation.Y, validation.Z)
    low := validation.Z <= elvenWaterMaxZ
    o.mu.Lock()
    defer o.mu.Unlock()
    o.validateSends++
    if inZone {
        o.zoneValidates++
    }
    if low {
        o.lowValidates++
        if o.firstLowValid == nil {
            first := validation
            o.firstLowValid = &first
            o.recordEventLocked(now, "low-validate", fmt.Sprintf(
                "pos=(%d,%d,%d)", validation.X, validation.Y,
                validation.Z))
        }
    } else {
        o.dryValidates++
        if o.firstDryValid == nil {
            first := validation
            o.firstDryValid = &first
            o.recordEventLocked(now, "dry-validate", fmt.Sprintf(
                "pos=(%d,%d,%d)", validation.X, validation.Y,
                validation.Z))
        }
    }
    last := validation
    o.lastValidate = &last
}

// sample folds one periodic tracker reading into the vitals history.
func (o *waterBotObservation) sample(at time.Time, tracker *state.Bot) {
    if tracker == nil {
        return
    }
    hp := tracker.SelfHealthPercent()
    dead := tracker.SelfDead()
    online := tracker.Status() == state.StatusOnline
    o.mu.Lock()
    defer o.mu.Unlock()
    o.samples++
    if online {
        o.onlineSeen = true
    }
    if hp < o.hpMinPct {
        o.hpMinPct = hp
    }
    if dead && !o.deadSeen {
        o.deadSeen = true
        o.firstDeadAt = at
        o.recordEventLocked(at, "dead",
            fmt.Sprintf("hp_pct=%.1f", hp))
    }
}

// snapshot copies the observation under the lock for the final report.
func (o *waterBotObservation) snapshot() waterBotSnapshot {
    o.mu.Lock()
    defer o.mu.Unlock()
    snap := waterBotSnapshot{
        gaugeStarts:     o.gaugeStarts,
        gaugeClears:     o.gaugeClears,
        gaugeActive:     o.gaugeActive,
        gaugeMax:        o.gaugeMax,
        gaugeStartAt:    o.gaugeStartAt,
        gaugeClearAt:    o.gaugeClearAt,
        breathHits:      o.breathHits,
        dryBreathHits:   o.dryBreathHits,
        zoneBreathHits:  o.zoneBreathHits,
        breathDamage:    o.breathDamage,
        firstBreathAt:   o.firstBreathAt,
        lastBreathAt:    o.lastBreathAt,
        lastBreathX:     o.lastBreathX,
        lastBreathY:     o.lastBreathY,
        lastBreathZ:     o.lastBreathZ,
        lastBreathKnown: o.lastBreathKnown,
        lastBreathPos:   o.lastBreathPos,
        moveSends:       o.moveSends,
        zoneMoveSends:   o.zoneMoveSends,
        lowMoveSends:    o.lowMoveSends,
        triggerSends:    o.triggerSends,
        validateSends:   o.validateSends,
        lowValidates:    o.lowValidates,
        dryValidates:    o.dryValidates,
        zoneValidates:   o.zoneValidates,
        lastMove:        copyWaterMove(o.lastMove),
        lastValidate:    copyWaterValidate(o.lastValidate),
        firstLowMove:    copyWaterMove(o.firstLowMove),
        firstLowValid:   copyWaterValidate(o.firstLowValid),
        firstDryValid:   copyWaterValidate(o.firstDryValid),
        samples:         o.samples,
        onlineSeen:      o.onlineSeen,
        selfArrivals:    o.selfArrivals,
        hpMinPct:        o.hpMinPct,
        deadSeen:        o.deadSeen,
        firstDeadAt:     o.firstDeadAt,
        events:          append([]waterBotEvent(nil), o.events...),
    }

    return snap
}

// copyWaterMove clones one move observation (nil stays nil).
func copyWaterMove(move *waterMove) *waterMove {
    if move == nil {
        return nil
    }
    cloned := *move

    return &cloned
}

// copyWaterValidate clones one validation observation (nil stays nil).
func copyWaterValidate(
    validation *waterValidate,
) *waterValidate {
    if validation == nil {
        return nil
    }
    cloned := *validation

    return &cloned
}

// parseWaterMove reads the outgoing MoveToLocation layout:
// [opcode 0x01][target xyz: 3][origin xyz: 3][mode: 1].
func parseWaterMove(payload []byte) (waterMove, bool) {
    var move waterMove
    if len(payload) < 29 {
        return move, false
    }
    values := make([]int32, 7)
    for i := range values {
        values[i] = littleEndianInt32(payload[1+i*4:])
    }

    return waterMove{
        TargetX: values[0], TargetY: values[1], TargetZ: values[2],
        OriginX: values[3], OriginY: values[4], OriginZ: values[5],
        Mode: values[6],
    }, true
}

// parseWaterValidate reads the outgoing ValidatePosition layout:
// [opcode 0x48][x][y][z][heading][vehicle].
func parseWaterValidate(payload []byte) (waterValidate, bool) {
    var validation waterValidate
    if len(payload) < 21 {
        return validation, false
    }
    values := make([]int32, 4)
    for i := range values {
        values[i] = littleEndianInt32(payload[1+i*4:])
    }

    return waterValidate{
        X: values[0], Y: values[1], Z: values[2], Heading: values[3],
    }, true
}

// littleEndianInt32 decodes one signed little endian int32.
func littleEndianInt32(data []byte) int32 {
    return int32(uint32(data[0]) | uint32(data[1])<<8 |
        uint32(data[2])<<16 | uint32(data[3])<<24)
}
