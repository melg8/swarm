// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package state

import (
    "testing"
    "time"

    "github.com/stretchr/testify/require"
)

func TestSelfAccessorsTrackTheCharacter(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)

    // The CharSelected placement answers before the first UserInfo.
    require.Equal(t, int32(100), bot.SelfObjectID())
    x, y, z, ok := bot.SelfPosition()
    require.True(t, ok)
    require.Equal(t, int32(45000), x)
    require.Equal(t, int32(50000), y)
    require.Equal(t, int32(-3500), z)
    require.False(t, bot.SelfSitting())
    require.False(t, bot.SelfWalking())
    require.False(t, bot.SelfUnderAttack())
    require.False(t, bot.SelfDead())

    paperdoll := [PaperdollSlots]int32{}
    paperdoll[0] = 555
    bot.ApplyUserInfo(UserInfo{
        Name: "unittest1", Level: 7, Exp: 4242,
        X: 45100, Y: 50100, Z: -3400,
        MaxHP: 122, CurHP: 90, MaxMP: 40, CurMP: 35,
        CurrentLoad: 640, MaxLoad: 64000,
        RunSpeed: 165, WalkSpeed: 80, MoveSpeedMult: 1.1,
        PaperdollObjectIDs: paperdoll,
    })
    require.Equal(t, int32(7), bot.SelfLevel())
    require.Equal(t, int32(4242), bot.SelfExp())
    // The run speed arrives with the UserInfo: the effective speed
    // of 165 base with the 1.1 multiplier is 181.5.
    require.InDelta(t, 181.5, bot.SelfRunSpeed(), 0.001)

    // The self movement broadcast starts the walk, the placement stops it.
    bot.ApplyMovement(Movement{
        ObjectID: 100, X: 45100, Y: 50100, Z: -3400,
        DestX: 45600, DestY: 50600, DestZ: -3400,
    })
    require.True(t, bot.SelfWalking())
    bot.ApplyPlacement(Placement{
        ObjectID: 100, X: 45500, Y: 50500, Z: -3400, Heading: 8192,
    })
    require.False(t, bot.SelfWalking())

    // A hit on the character arms the under attack window.
    bot.ApplyNpcInfo(NpcInfo{ObjectID: 7, Attackable: true, X: 45200, Y: 50200, Name: "Gremlin"})
    bot.ApplyAttack(Attack{
        AttackerID: 7, X: 45200, Y: 50200, Z: -3400,
        TargetCount: 1, TargetIDs: [AttackTargets]int32{100},
        TargetX: 45100, TargetY: 50100, TargetZ: -3400,
    })
    require.True(t, bot.SelfUnderAttack())

    // Zero current HP with a known maximum marks the death.
    bot.ApplyStatusUpdate(100, []Attribute{{ID: AttrCurHP, Value: 0}})
    require.True(t, bot.SelfDead())
}

func TestSelfPositionUnknownWithoutCharacter(t *testing.T) {
    bot := NewBot("acc1")

    _, _, _, ok := bot.SelfPosition()
    require.False(t, ok)
}

func TestApplyWaitTypeTracksTheSitState(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)
    bot.ApplyNpcInfo(NpcInfo{ObjectID: 7, X: 45200, Y: 50200, Name: "Gremlin"})

    bot.ApplyWaitType(WaitType{ObjectID: 100, Sitting: true})
    require.True(t, bot.SelfSitting())

    bot.ApplyWaitType(WaitType{ObjectID: 100, Sitting: false})
    require.False(t, bot.SelfSitting())

    // The transitions of other objects never touch the character.
    bot.ApplyWaitType(WaitType{ObjectID: 7, Sitting: true})
    require.False(t, bot.SelfSitting())
}

func TestStatusUpdateAppliesLevelAndLoad(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)

    bot.ApplyStatusUpdate(100, []Attribute{
        {ID: AttrLevel, Value: 9},
        {ID: AttrCurLoad, Value: 700},
        {ID: AttrMaxLoad, Value: 64000},
        {ID: AttrMaxMP, Value: 42},
        {ID: AttrCurMP, Value: 12},
        {ID: AttrMaxHP, Value: 130},
    })

    snap := bot.Snapshot()
    require.Equal(t, int32(9), snap.Character.Level)
    require.Equal(t, int32(700), snap.Character.CurrentLoad)
    require.Equal(t, int32(64000), snap.Character.MaxLoad)
    require.InDelta(t, 42, snap.Character.MaxMP, 0.001)
    require.InDelta(t, 12, snap.Character.CurMP, 0.001)
    require.InDelta(t, 130, snap.Character.MaxHP, 0.001)

    // Updates of other objects never touch the character vitals.
    bot.ApplyStatusUpdate(7, []Attribute{{ID: AttrCurHP, Value: 1}})
    require.InDelta(t, 130, snap.Character.MaxHP, 0.001)
}

func TestObjectAccessorsServeKnownObjects(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)
    bot.ApplyNpcInfo(NpcInfo{
        ObjectID: 7, Attackable: true, X: 45200, Y: 50200, Z: -3400,
        Name: "Gremlin",
    })

    x, y, z, ok := bot.ObjectPosition(7)
    require.True(t, ok)
    require.Equal(t, int32(45200), x)
    require.Equal(t, int32(50200), y)
    require.Equal(t, int32(-3400), z)
    require.Equal(t, "Gremlin", bot.ObjectName(7))
    require.True(t, bot.ObjectAlive(7))

    _, _, _, ok = bot.ObjectPosition(8)
    require.False(t, ok)
    require.Empty(t, bot.ObjectName(8))
    require.False(t, bot.ObjectAlive(8))

    // Without vitals the health percent stays unknown.
    require.InDelta(t, -1.0, bot.ObjectHealthPercent(7), 0.0001)
    _, _, ok = bot.ObjectVitals(7)
    require.False(t, ok)
    bot.ApplyStatusUpdate(7, []Attribute{
        {ID: AttrCurHP, Value: 25},
        {ID: AttrMaxHP, Value: 50},
    })
    require.InDelta(t, 50.0, bot.ObjectHealthPercent(7), 0.001)
    curHp, maxHp, ok := bot.ObjectVitals(7)
    require.True(t, ok)
    require.InDelta(t, 25.0, curHp, 0.001)
    require.InDelta(t, 50.0, maxHp, 0.001)
}

func TestObjectUsesBowTracksTheNpcEquipment(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)
    // Kendell carries the Elven Bow (item 276) and the Kaboo Orc
    // Archer the plain Bow (item 14); the Short Sword (item 1) and
    // the natural weapon (0) are melee.
    bot.ApplyNpcInfo(NpcInfo{
        ObjectID: 7, Attackable: true, X: 45200, Y: 50200,
        RightHandItem: 276, Name: "Kendell",
    })
    bot.ApplyNpcInfo(NpcInfo{
        ObjectID: 8, Attackable: true, X: 45400, Y: 50200,
        RightHandItem: 14, Name: "Kaboo Orc Archer",
    })
    bot.ApplyNpcInfo(NpcInfo{
        ObjectID: 9, Attackable: true, X: 45600, Y: 50200,
        RightHandItem: 1, Name: "Keltir",
    })
    bot.ApplyNpcInfo(NpcInfo{
        ObjectID: 10, Attackable: true, X: 45800, Y: 50200,
        Name: "Gremlin",
    })

    require.True(t, bot.ObjectUsesBow(7), "the elven bow sentinel")
    require.True(t, bot.ObjectUsesBow(8), "the orc archer bow")
    require.False(t, bot.ObjectUsesBow(9), "the short sword is melee")
    require.False(t, bot.ObjectUsesBow(10), "the natural weapon")
    require.False(t, bot.ObjectUsesBow(11), "an unknown object")
}

// TestObjectTrackOfServesTheChaseView pins the conservative closure
// data of the kite layer: the raw placement, the start of the
// movement segment and the FASTEST movement speed the object can use.
// The server broadcasts a chasing mob's movement at a one to two
// second cadence, so the raw gap can lag a whole close-in; the floor
// decisions of the kite must bound the closure from it instead of
// trusting the raw placement.
func TestObjectTrackOfServesTheChaseView(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)
    bot.ApplyNpcInfo(NpcInfo{
        ObjectID: 7, Attackable: true, X: 45200, Y: 50200, Z: -3400,
        RunSpeed: 110, WalkSpeed: 80, MoveSpeedMult: 1.5,
        Name: "Gremlin",
    })

    track, ok := bot.ObjectTrackOf(7)
    require.True(t, ok)
    require.Equal(t, int32(45200), track.X)
    require.Equal(t, int32(50200), track.Y)
    require.Equal(t, int32(-3400), track.Z)
    require.False(t, track.Moving, "the spawn leaves the npc standing")
    require.True(t, track.MovedAt.IsZero(),
        "a standing object carries no movement segment")
    require.InDelta(t, 165.0, track.Speed, 0.001,
        "the run speed with the multiplier is the chase speed")

    // The chasing movement packet starts the segment: the stamp moves
    // with it and the moving flag arms the closure bound.
    bot.ApplyPawnMovement(PawnMovement{
        ObjectID: 7, TargetID: 100, Distance: 40,
        X: 45200, Y: 50200, TargetX: 45000, TargetY: 50000,
        TargetZ: -3500,
    })
    track, ok = bot.ObjectTrackOf(7)
    require.True(t, ok)
    require.True(t, track.Moving)
    require.False(t, track.MovedAt.IsZero())
    require.WithinDuration(t, time.Now(), track.MovedAt, time.Second,
        "the movement stamp lands with the chase packet")

    // The walk speed wins when the packet carries it as the faster
    // one, and a speedless spawn falls back to the default run speed.
    bot.ApplyNpcInfo(NpcInfo{
        ObjectID: 8, Attackable: true, X: 45400, Y: 50200,
        RunSpeed: 40, WalkSpeed: 90, Name: "Keltir",
    })
    track, ok = bot.ObjectTrackOf(8)
    require.True(t, ok)
    require.InDelta(t, 90.0, track.Speed, 0.001,
        "the faster of the two carried speeds is the chase speed")

    bot.ApplyNpcInfo(NpcInfo{
        ObjectID: 9, Attackable: true, X: 45600, Y: 50200,
        Name: "Kaboo Orc",
    })
    track, ok = bot.ObjectTrackOf(9)
    require.True(t, ok)
    require.InDelta(t, float64(defaultRunSpeed), track.Speed, 0.001,
        "a speedless spawn falls back to the default run speed")

    _, ok = bot.ObjectTrackOf(404)
    require.False(t, ok, "an unknown object carries no track")
}

func TestApplyItemInfoTracksGroundItems(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)

    bot.ApplyItemInfo(ItemInfo{
        ObjectID: 201, TemplateID: 57, Count: 25,
        X: 45100, Y: 50100, Z: -3400,
    })

    item, ok := bot.GroundItemByID(201)
    require.True(t, ok)
    require.Equal(t, int32(201), item.ObjectID)
    require.Equal(t, int32(45100), item.X)

    // Unknown and non item objects report false.
    _, ok = bot.GroundItemByID(202)
    require.False(t, ok)
    bot.ApplyNpcInfo(NpcInfo{ObjectID: 7, X: 45200, Y: 50200, Name: "Gremlin"})
    _, ok = bot.GroundItemByID(7)
    require.False(t, ok)

    // The removal of the item clears the lookup.
    bot.RemoveObject(201)
    _, ok = bot.GroundItemByID(201)
    require.False(t, ok)
}

func TestSetHuntingZonePublishesTheSquare(t *testing.T) {
    bot := NewBot("acc1")

    bot.SetHuntingZone(45000, 50000, 1650)
    snap := bot.Snapshot()
    require.NotNil(t, snap.HuntingZone)
    require.Equal(t, int32(45000), snap.HuntingZone.CX)
    require.Equal(t, int32(50000), snap.HuntingZone.CY)
    require.Equal(t, int32(1650), snap.HuntingZone.Half)

    bot.SetHuntingZones([]ZoneView{
        {ID: "keltirs", Name: "keltirs", MinLevel: 1, MaxLevel: 4, Active: true},
        {ID: "goblins", Name: "goblins", MinLevel: 5, MaxLevel: 7, MinGear: 40},
    })
    snap = bot.Snapshot()
    require.Len(t, snap.HuntingZones, 2)
    require.True(t, snap.HuntingZones[0].Active)
}

func TestCountPacketAccountsTraffic(t *testing.T) {
    bot := NewBot("acc1")

    require.Equal(t, int64(0), bot.Snapshot().Packets)
    bot.CountPacket()
    bot.CountPacket()
    bot.CountPacket()

    require.Equal(t, int64(3), bot.Snapshot().Packets)
}

func TestNearestAttackerFindsTheClosestChaser(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)
    spawnNpcInfo(bot, 7, 1000001, 45300)
    spawnNpcInfo(bot, 8, 1000001, 45100)

    // Both gremlins target the character.
    bot.ApplyAttack(Attack{
        AttackerID: 7, X: 45300, Y: 50000, Z: -3500,
        TargetCount: 1, TargetIDs: [AttackTargets]int32{100},
        TargetX: 45000, TargetY: 50000, TargetZ: -3500,
    })
    bot.ApplyAttack(Attack{
        AttackerID: 8, X: 45100, Y: 50000, Z: -3500,
        TargetCount: 1, TargetIDs: [AttackTargets]int32{100},
        TargetX: 45000, TargetY: 50000, TargetZ: -3500,
    })

    attacker, ok := bot.NearestAttacker()
    require.True(t, ok)
    require.Equal(t, int32(8), attacker.ObjectID)
    require.Equal(t, int32(45100), attacker.X)

    // Without a chaser there is no attacker.
    bot.RemoveObject(7)
    bot.RemoveObject(8)
    _, ok = bot.NearestAttacker()
    require.False(t, ok)
}

// TestHasBowAttackerBesidesFindsTheArcherAdd pins the bow add scan of
// the losing-fight verdict: a living attackable npc that targets the
// character while carrying a bow answers true, the excluded object
// and the melee attackers answer false.
func TestHasBowAttackerBesidesFindsTheArcherAdd(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)
    spawnNpcInfo(bot, 7, 1000001, 45300)
    bot.ApplyNpcInfo(NpcInfo{
        ObjectID: 8, TemplateID: 1000469, Attackable: true,
        X: 45200, Y: 50000, Z: -3500, Name: "Kaboo Orc Archer",
        RightHandItem: 14,
    })
    require.True(t, bot.ObjectUsesBow(8), "the scene carries a bow")

    // The melee attacker alone is no bow add.
    bot.ApplyAttack(Attack{
        AttackerID: 7, X: 45300, Y: 50000, Z: -3500,
        TargetCount: 1, TargetIDs: [AttackTargets]int32{100},
        TargetX: 45000, TargetY: 50000, TargetZ: -3500,
    })
    require.False(t, bot.HasBowAttackerBesides(7))

    // The archer that joined the fight is one.
    bot.ApplyAttack(Attack{
        AttackerID: 8, X: 45200, Y: 50000, Z: -3500,
        TargetCount: 1, TargetIDs: [AttackTargets]int32{100},
        TargetX: 45000, TargetY: 50000, TargetZ: -3500,
    })
    require.True(t, bot.HasBowAttackerBesides(7))
    require.False(t, bot.HasBowAttackerBesides(8),
        "the excluded object never counts as the add")
}

func TestZoneHasAttackableReadsTheSquare(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)

    require.False(t, bot.ZoneHasAttackable(nil))
    require.False(t, bot.ZoneHasAttackable(&Zone{CX: 45000, CY: 50000, Half: 300}))

    spawnNpcInfo(bot, 7, 1000001, 45100)
    require.True(t, bot.ZoneHasAttackable(&Zone{CX: 45000, CY: 50000, Half: 300}))

    // A dead mob does not count.
    bot.ApplyStatusUpdate(7, []Attribute{
        {ID: AttrCurHP, Value: 0},
        {ID: AttrMaxHP, Value: 30},
    })
    require.False(t, bot.ZoneHasAttackable(&Zone{CX: 45000, CY: 50000, Half: 300}))
}

// TestZoneHasAttackableBelowAppliesTheLevelCeiling pins the level
// aware emptiness reading of the zone rotation: a square whose only
// survivors sit above the engage ceiling counts as empty (the hunter
// cannot start a fight it can win there), an unresolved level passes
// and a zero ceiling disables the filter.
func TestZoneHasAttackableBelowAppliesTheLevelCeiling(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)
    // Display 6 is the Orc Archer (level 8), display 1 the Gremlin
    // (level 1).
    spawnNpcInfo(bot, 7, 1000006, 45100)
    zone := &Zone{CX: 45000, CY: 50000, Half: 300}

    require.True(t, bot.ZoneHasAttackableBelow(zone, 0),
        "a zero ceiling keeps the plain reading")
    require.True(t, bot.ZoneHasAttackableBelow(zone, 8),
        "the orc passes its own level")
    require.False(t, bot.ZoneHasAttackableBelow(zone, 5),
        "an orc above the ceiling never counts")

    // An unresolved template (level 0) passes the ceiling.
    spawnNpcInfo(bot, 8, 1001277, 45150)
    require.True(t, bot.ZoneHasAttackableBelow(zone, 2))
    bot.RemoveObject(7)
    bot.RemoveObject(8)
    require.False(t, bot.ZoneHasAttackableBelow(nil, 0))
}

// TestNearestAttackablePreferredAppliesThePriorityBias pins the zone
// mob priorities of the target search: every priority point biases
// the pick by 200 units of distance - a preferred mob wins among
// comparably near candidates while a far preferred mob loses to a
// doorstep one, and both the plain and the socially constrained
// variants share the bias.
func TestNearestAttackablePreferredAppliesThePriorityBias(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)
    // A gremlin at 300 units and a rabbit at 600.
    spawnNpcInfo(bot, 7, 1000001, 45300)
    spawnNpcInfo(bot, 8, 1000002, 45600)
    priority := map[int32]int32{1000002: 2}

    // The rabbit (600 - 2x200 = 200) beats the gremlin (300).
    for _, avoidSocial := range []bool{false, true} {
        target, ok := bot.NearestAttackablePreferred(
            1500, nil, nil, 0, avoidSocial, priority, false)
        require.True(t, ok)
        require.Equal(t, int32(8), target.ObjectID)
    }

    // Without the priorities the nearer gremlin wins.
    target, ok := bot.NearestAttackablePreferred(
        1500, nil, nil, 0, false, nil, false)
    require.True(t, ok)
    require.Equal(t, int32(7), target.ObjectID)

    // A far preferred mob loses to the doorstep one: the rabbit at
    // 1200 units scores 800 against the 300 of the gremlin.
    bot.ApplyNpcInfo(NpcInfo{
        ObjectID: 9, TemplateID: 1000002, Attackable: true,
        X: 46200, Y: 50000, Z: -3500,
    })
    bot.RemoveObject(8)
    target, ok = bot.NearestAttackablePreferred(
        1500, nil, nil, 0, false, priority, false)
    require.True(t, ok)
    require.Equal(t, int32(7), target.ObjectID)

    // The search radius still bounds the pick in absolute units: a
    // preferred mob beyond maxDistance never enters the contest.
    _, ok = bot.NearestAttackablePreferred(
        1000, nil, nil, 0, false, priority, false)
    require.True(t, ok)
    _, ok = bot.NearestAttackablePreferred(
        500, nil, nil, 0, false, priority, false)
    require.True(t, ok)
    _, ok = bot.NearestAttackablePreferred(
        300, nil, []int32{7}, 0, false, priority, false)
    require.False(t, ok)
}

// TestNearestAttackablePreferredAvoidsBowWielders pins the archer
// fence of the target search: a bow wielding npc never enters the
// pick while avoidBows is set, the melee neighbor wins the contest
// and the fence lifts for the default search (the defensive answer
// of an attacking archer chooses its target elsewhere).
func TestNearestAttackablePreferredAvoidsBowWielders(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)
    // An orc archer at 200 units and a melee grunt at 500.
    bot.ApplyNpcInfo(NpcInfo{
        ObjectID: 7, TemplateID: 1000006, Attackable: true,
        X: 45200, Y: 50000, Z: -3500, RightHandItem: 14,
    })
    spawnNpcInfo(bot, 8, 1000003, 45500)
    require.True(t, bot.ObjectUsesBow(7))
    require.False(t, bot.ObjectUsesBow(8))

    // The plain search takes the nearer archer.
    target, ok := bot.NearestAttackablePreferred(
        1500, nil, nil, 0, false, nil, false)
    require.True(t, ok)
    require.Equal(t, int32(7), target.ObjectID)

    // The bow fence skips it and takes the melee grunt.
    target, ok = bot.NearestAttackablePreferred(
        1500, nil, nil, 0, false, nil, true)
    require.True(t, ok)
    require.Equal(t, int32(8), target.ObjectID)

    // A ground that holds only the archer reads empty under the
    // fence: the zone rotation must move the bot, not stall it.
    bot.RemoveObject(8)
    _, ok = bot.NearestAttackablePreferred(
        1500, nil, nil, 0, false, nil, true)
    require.False(t, ok)
    require.False(t, bot.ZoneHasPickableWindowed(nil, 0, 0, nil, true))
    require.True(t, bot.ZoneHasPickableWindowed(nil, 0, 0, nil, false))
}

func TestNearestNpcByTemplatesPicksTheClosest(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)
    spawnNpcInfo(bot, 7, 1000001, 45300)
    spawnNpcInfo(bot, 8, 1000003, 45100)

    // Only the wanted templates enter the search.
    target, ok := bot.NearestNpcByTemplates([]int32{1000003}, 1500)
    require.True(t, ok)
    require.Equal(t, int32(8), target.ObjectID)

    _, ok = bot.NearestNpcByTemplates([]int32{1001277}, 1500)
    require.False(t, ok)

    // The distance limit bounds the search.
    _, ok = bot.NearestNpcByTemplates([]int32{1000001}, 100)
    require.False(t, ok)
}

func TestMedianZoneMobLevel(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)

    require.Zero(t, bot.MedianZoneMobLevel(nil))
    zone := &Zone{CX: 45000, CY: 50000, Half: 500}
    require.Zero(t, bot.MedianZoneMobLevel(zone))

    // Gremlin level 1, goblin level 5, orc archer level 8: the median
    // of the sorted [1 5 8] is 5.
    spawnNpcInfo(bot, 7, 1000001, 45100)
    spawnNpcInfo(bot, 8, 1000003, 45200)
    spawnNpcInfo(bot, 9, 1000006, 45300)
    require.Equal(t, int32(5), bot.MedianZoneMobLevel(zone))

    // A mob outside the square never enters the median.
    spawnNpcInfo(bot, 10, 1000006, 46000)
    require.Equal(t, int32(5), bot.MedianZoneMobLevel(zone))
}

func TestCommandQueueDeliversAndDropsOldest(t *testing.T) {
    bot := NewBot("acc1")

    // Commands arrive in the push order.
    bot.PushCommand(Command{Kind: CommandMove, X: 1})
    bot.PushCommand(Command{Kind: CommandAttack, ObjectID: 7})
    select {
    case cmd := <-bot.Commands():
        require.Equal(t, CommandMove, cmd.Kind)
        require.Equal(t, int32(1), cmd.X)
    default:
        t.Fatal("the first queued command must arrive at once")
    }
    select {
    case cmd := <-bot.Commands():
        require.Equal(t, CommandAttack, cmd.Kind)
    default:
        t.Fatal("the second queued command must arrive at once")
    }

    // The overflow drops the oldest commands, the newest survive.
    for i := range commandQueueCapacity + 8 {
        bot.PushCommand(Command{Kind: CommandMove, X: int32(i)})
    }
    received := make([]Command, 0, commandQueueCapacity)
    for {
        select {
        case cmd := <-bot.Commands():
            received = append(received, cmd)
        default:
            goto drained
        }
    }
drained:
    require.Len(t, received, commandQueueCapacity)
    require.Equal(t, int32(8), received[0].X, "the eight oldest dropped")
    require.Equal(
        t, int32(commandQueueCapacity+7), received[len(received)-1].X)
}

func TestPaperdollAndInventoryAccessors(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)

    paperdoll := [PaperdollSlots]int32{}
    paperdoll[1] = 555
    paperdoll[7] = 556
    bot.ApplyPaperdoll(paperdoll)
    require.Equal(t, paperdoll, bot.PaperdollSlotObjectIDs())

    bot.ApplyItemList([]InventoryItem{
        {ObjectID: 1, ItemID: 17, Count: 500, Type2: 5},
        {ObjectID: 2, ItemID: 1060, Count: 30, Type2: 5},
    })
    items := bot.InventoryItems()
    require.Len(t, items, 2)

    // ApplyInventoryUpdate tracks additions, the accessor copies them.
    bot.ApplyInventoryUpdate([]InventoryItem{
        {ObjectID: 3, ItemID: 57, Count: 25, Type2: 4, Change: 1},
    })
    require.Len(t, bot.InventoryItems(), 3)
}

func TestDestroyableItemsRanksQuestAndGearFirst(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)
    bot.ApplyItemList([]InventoryItem{
        {ObjectID: 1, ItemID: 1864, Count: 10, Type2: 5}, // stackable junk
        {ObjectID: 2, ItemID: 1000, Count: 1, Type2: 3},  // quest item
        {ObjectID: 3, ItemID: 34, Count: 1, Type2: 1},    // weapon drop
        {ObjectID: 4, ItemID: 57, Count: 1, Type2: 4},    // adena never
        {
            ObjectID: 5, ItemID: 35, Count: 1, Type2: 0, Equipped: true,
        }, // equipped never
    })

    destroyable := bot.DestroyableItems(5)
    require.Len(t, destroyable, 3)
    require.Equal(t, int32(2), destroyable[0].ObjectID, "quest first")
    require.Equal(t, int32(3), destroyable[1].ObjectID, "weapon second")
    require.Equal(t, int32(1), destroyable[2].ObjectID, "stackable last")
}

func TestApplyAutoAttackFlagsTrackSelfAndUnknown(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)

    bot.ApplyAutoAttackStart(100)
    require.True(t, bot.Snapshot().Character.InCombat)

    // The flag flip bumps the state version even without a visible
    // snapshot field: the combat window keeps the warm state.
    version := bot.Version()
    bot.ApplyAutoAttackStop(100)
    require.Greater(t, bot.Version(), version)

    // Unknown objects are ignored without an error.
    bot.ApplyAutoAttackStart(999)
    bot.ApplyAutoAttackStop(999)
}

// TestShotGaugeRecordsTheBowCycle pins the server-side bow cycle
// store: the RED SetupGauge carries the exact disable window of the
// shot it commits, and the kite retreat reads it through
// SelfBowCycle. A non positive cycle is not a shot.
func TestBreathGaugeRecordsTheWaterBreath(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)
    active, window := bot.SelfBreathGauge()
    require.False(t, active)
    require.Zero(t, window)

    startAt := time.Now()
    bot.ApplyBreathGaugeAt(true, 90000*time.Millisecond, startAt)
    active, window = bot.SelfBreathGauge()
    require.True(t, active)
    require.Equal(t, 90000*time.Millisecond, window)

    bot.ApplyBreathGaugeAt(false, 90000*time.Millisecond,
        startAt.Add(time.Second))
    active, window = bot.SelfBreathGauge()
    require.False(t, active)
    require.Zero(t, window, "the clear gauge drops the announced window")
}

func TestShotGaugeRecordsTheBowCycle(t *testing.T) {
    bot := NewBot("acc1")
    bot.SetCharacter("unittest1", 100, 18, 45000, 50000, -3500, 50, 30)
    at, cycle := bot.SelfBowCycle()
    require.True(t, at.IsZero())
    require.Zero(t, cycle)

    shotAt := time.Now()
    bot.ApplyShotGaugeAt(2965*time.Millisecond, shotAt)
    at, cycle = bot.SelfBowCycle()
    require.True(t, at.Equal(shotAt))
    require.Equal(t, 2965*time.Millisecond, cycle)

    bot.ApplyShotGaugeAt(0, shotAt.Add(time.Second))
    at, cycle = bot.SelfBowCycle()
    require.True(t, at.Equal(shotAt),
        "a non positive cycle must not replace the last shot")
    require.Equal(t, 2965*time.Millisecond, cycle)
}
