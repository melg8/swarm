// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "strings"
    "time"
)

// The temp accounts of the scenarios: temp1 through temp6 with the matching
// passwords and character names. They never collide with the -bots fleet (which
// derives test1, test2, ... from the base account).
const (
    farmAccount    = "temp1"
    farmPassword   = "temp1"
    lifeAccount    = "temp2"
    lifePassword   = "temp2"
    relayAccount   = "temp3"
    relayPassword  = "temp3"
    returnAccount  = "temp4"
    returnPassword = "temp4"
    gearAccount    = "temp5"
    gearPassword   = "temp5"
    entryAccount   = "temp6"
    entryPassword  = "temp6"
    dressAccount   = "temp11"
    dressPassword  = "temp11"
    escapeAccount  = "temp10"
    escapePassword = "temp10"
    pocketAccount  = "temp12"
    pocketPassword = "temp12"
)

// Scenario timeouts: the farm readiness runs the one town visit round - the
// weapon, the pdef armor set, the basic jewels, the spellbooks and the lessons
// in a single village walk - then crosses to the farm zone and kills its first
// mob under the auras. The measured flow took ~8 minutes (472 s and 481 s on
// the local stack) and the bound keeps a two and a half times margin for the
// mob position drift, the walk retries and the road fights: the aggressive mobs
// interrupt the trips (emergency logout, reconnect, retry) and the zone kill
// may wait out a respawn. The lifetime and relay scenarios are short hops.
const (
    farmTimeout = 20 * time.Minute
    lifeTimeout = 4 * time.Minute
)

// zoneReturnTimeout bounds the stuck cell scenario: the walk from the
// village street to the far hunting grounds covers several thousand
// units of geodata route (the dump zone sat 7900 units away), and a
// shopping detour or two may ride along - a quarter of an hour keeps
// the slowest honest run inside the bound.
const zoneReturnTimeout = 15 * time.Minute

// gearGapTimeout bounds the pantsless dump scenario: the recovery is
// one town trip (the walk to the village, the filler buy, the walk
// back) that a road fight or a relogin may stretch - the aggressive
// Kaboo packs of the dump surroundings interrupt the walks the same
// way they interrupted the trip that caused the report. A quarter of
// an hour keeps the slowest honest run inside the bound.
const gearGapTimeout = 15 * time.Minute

// buildingEntryTimeout bounds the trainer hall entry scenario: the weapon run
// town round - the weapon, the armor, the jewels, the spellbooks and the
// teacher segment into the hall - measured ~2.2 minutes on the live stack run
// (the dump's own town visit), the bound leaves room for the walk retries and
// the aggressive road mobs of the village surroundings.
const buildingEntryTimeout = 9 * time.Minute

// lifeOnlineTime is how long the lifetime scenario keeps the bot in the world:
// enough to observe a stable session (the mirrors of tools/mobius_e2e.sh stay
// 45 seconds), short enough to keep the sequential run of all tests snappy.
const lifeOnlineTime = 30 * time.Second

// The buff skills of the elven fighter: the auras the final state of
// the farm scenario demands (Attack Aura 77, Defence Aura 91).
const (
    attackAuraSkillID  = 77
    defenseAuraSkillID = 91
)

// villageEscapeTimeout bounds the refused-click escape scenario: the escape
// window itself is the two minutes of the user contract (villageEscapeWindow,
// measured from the world entry), the scenario budget adds the character
// injection, the login handshake and the graceful shutdown around it.
const villageEscapeTimeout = 5 * time.Minute

// fullDressTimeout bounds the world entry burst scenario: the run is the
// character injection, the login handshake, one burst of the auto equipment and
// the graceful shutdown - the dress itself lands within the ten second window
// of the world entry, the budget keeps the session prologue comfortable.
const fullDressTimeout = 5 * time.Minute

// Definitions returns the acceptance scenario list the web UI serves: the
// level 20 300 bot fleet sweep, the level 20 D-grade farm matrix, the farm
// efficiency matrix, the scroll escape, the city shopping errand, the world
// entry burst of the auto equipment, the village escape of the refused-click
// dump, the farm readiness round, plus the in-process mirrors of the two e2e
// harnesses (tools/mobius_e2e.sh and tools/proxy_e2e.sh), so the whole suite
// runs from one place.
//
//nolint:funlen,maintidx // the scenario registry is one linear table by design
func Definitions() []TestDef {
    return []TestDef{
        {
            ID:      farmLevel20FleetScenarioID,
            Title:   "farm level20 fleet · the 100 triple party sweep",
            Account: farmLevel20FleetMatrix[0].Accounts[0],
            Timeout: farmLevel20FleetTimeout(),
            Description: "Start: 300 melee elven fighters (temp234 " +
                "through temp533) reset as 100 party triples at level " +
                "20 with the Giran-buyable D-grade shield kit. Flow: " +
                "every triple is one party of three sharing one " +
                "distinct existing level-20 eligible elven cell, the " +
                "100 cells chosen evenly across the 133 eligible " +
                "cells of the elven registry (no new farm points, no " +
                "Dion). The 300 sessions launch paced to respect the " +
                "login flood limits, farm the shared window " +
                "(SWARM_FARM_LEVEL20_FLEET_MINUTES, default 10.0 " +
                "minutes) and write the ranked JSON report under " +
                "runs/. Pass: all 300 bots enter the world, hold the " +
                "window, wear a melee weapon and at least two thirds " +
                "of the triples score a kill, and the best triple " +
                "beats the 47710 adena/hour baseline.",
            Scenario: farmLevel20FleetScenario,
        },
        {
            ID:      farmLevel20ScenarioID,
            Title:   "farm level20 · the 30 triple D-grade matrix",
            Account: farmLevel20Triples[0].Accounts[0],
            Timeout: farmLevel20Timeout(),
            Description: "Start: 90 melee elven fighters (temp144 " +
                "through temp233) reset as 30 triples at level 20 with " +
                "Giran-buyable D-grade shield and two-hander kits. " +
                "Flow: the matrix compares solo and party play, " +
                "pinned and free cells and the existing elven cell " +
                "bands; every pinned triple takes disjoint cells of " +
                "the elven registry, party triples share one cell and " +
                "the two free triples wake at the neutral elven " +
                "hunting-ground staging point. The 90 sessions launch " +
                "staggered, farm the shared window " +
                "(SWARM_FARM_LEVEL20_MINUTES, default 3.0 minutes) " +
                "and write the ranked JSON report under runs/ with " +
                "the baseline comparison. Pass: all 90 bots enter " +
                "the world, hold the window, wear a melee weapon and " +
                "score a kill, and the best triple beats the 47710 " +
                "adena/hour baseline.",
            Scenario: farmLevel20Scenario,
        },
        {
            ID:      farmEfficiencyScenarioID,
            Title:   "farm efficiency · the 24 bot melee matrix",
            Account: farmEfficiencyTriples[0].Accounts[0],
            Timeout: farmEfficiencyTimeout(),
            Description: "Start: 24 melee elven fighters (temp30 " +
                "through temp53) reset as eight triples at levels " +
                "18, 15 and 12 with top and mid gear kits. Flow: " +
                "the matrix compares party and solo play, pinned " +
                "and free cells and the level bands; every pinned " +
                "triple takes three disjoint cells of the elven " +
                "registry, party triples share one cell, and the " +
                "free triple wakes at the neutral elven hunting-" +
                "ground staging point. The 24 sessions launch " +
                "staggered, farm the " +
                "shared window (SWARM_FARM_EFFICIENCY_MINUTES, " +
                "default 3.0 minutes) and write the ranked JSON " +
                "report under runs/. Pass: all 24 bots enter the " +
                "world, hold the window, wear their melee weapon " +
                "and score a kill, and the best triple reaches " +
                "the 30000 adena/hour floor.",
            Scenario: farmEfficiencyScenario,
        },
        {
            ID:      scrollEscapeScenarioID,
            Title:   "scroll escape · the town teleport",
            Account: scrollEscapeAccount,
            Timeout: scrollEscapeTimeout,
            Description: "Start: the elven fighter temp26 resets onto " +
                "the Keltir glade (45496 44544 -3704) as the level 15 " +
                "character with one Scroll of Escape in the bag and " +
                "nothing else. Flow: the session " +
                "runs without autonomy so no hunt or town trip " +
                "competes with the scroll, the acceptance seam fires " +
                "the scroll (skill 2013, the 20 second stationary " +
                "cast), the server consumes the item and the " +
                "TeleportToLocation lands the character on the elven " +
                "town respawn ring (the twelve elf_town points of the " +
                "map region data). Pass: the cast window reached the " +
                "snapshot, the cast state carried the blue-white " +
                "vortex art of the C1 client (skill0000), the scroll " +
                "left the bag and the character stood on the town " +
                "ring - the same icon the web UI draws during the " +
                "cast (the map cast plate).",
            Scenario: scrollEscapeScenario,
        },
        {
            ID:      cityShoppingScenarioID,
            Title:   "city shopping · the Gludio top grade kit run",
            Account: cityShoppingAccount,
            Timeout: cityShoppingTimeout,
            Description: "Start: the elven fighter temp25 resets onto " +
                "the Kaboo Orc Grunt SW-5 cell focus (36000 50229 " +
                "-3456) as the level 15 character in the village " +
                "dress with 800 000 adena in the wallet and the " +
                "Forest Bow in the bag. Flow: the " +
                "acceptance-only city shopping seam of the hunt " +
                "loop arms, the bot walks to the Elven Village " +
                "gatekeeper Mirabel, teleports to Gludio, sells the " +
                "village weapon, armor and Forest Bow it replaces at " +
                "Sydnia and Simplon, buys the Falchion, the whole " +
                "no-grade armor set and the Composition Bow there, " +
                "dresses the new kit, teleports back with Bella and " +
                "walks to the start ground, where the hunt resumes. " +
                "Pass: every stage holds - the Gludio arrival, the " +
                "bought weapon, the armor and the bow, the sale of " +
                "the old gear, the worn kit, the return home and a " +
                "kill after the return.",
            Scenario: cityShoppingScenario,
        },
        {
            ID:      kiteProbeScenarioID,
            Title:   "kite timing probe · the retreat window measurement",
            Account: kiteProbeAccount,
            Timeout: kiteProbeTimeout,
            Description: "Start: the elven fighter temp19 resets onto " +
                "the Kaboo Orc Grunt SW-5 cell focus (36000 50229 " +
                "-3456) as the level 7 archer with the bow kit and " +
                "the potion belt. Flow: a raw wire session (no hunt " +
                "loop) dresses the kit, forces bow attacks on the " +
                "cell mobs and walks a ten step retreat delay ladder " +
                "(0 ms to 3000 ms after the own Attack broadcast): " +
                "every round sends one mouse-mode MoveToLocation at " +
                "the ladder delay and watches whether the movement " +
                "starts immediately, is deferred to the bow cycle " +
                "end or never runs, plus a cursor key (WASD) round " +
                "that arms the keyboard movement right after the " +
                "shot and streams the claimed positions through the " +
                "windup while watching the target health (does the " +
                "arrow land while the character moves). Pass: every " +
                "measurement landed - the values themselves are the " +
                "data the improved kite retreat pacing builds on " +
                "(issue #70, the applied experiment half).",
            Scenario: kiteProbeScenario,
        },
        {
            ID:      archerFleetScenarioID,
            Title:   "archer fleet · the five cell kite audit",
            Account: archerFleetSlots[0].Account,
            Timeout: archerFleetTimeout(),
            Description: "Start: five elven fighters (temp20 through " +
                "temp24) reset onto five different Kaboo Orc cells of " +
                "the south-west elven ground (elven-hex-104, 106, " +
                "105, 086 and 087) as the level 7 archers with the " +
                "bow kit. Flow: the five archer sessions launch " +
                "staggered and farm the audit window " +
                "(SWARM_ARCHER_FLEET_MINUTES, default 2.5 minutes, " +
                "the whole scenario under five minutes) while the " +
                "monitor samples every bot at the quarter-second " +
                "cadence and folds the evidence of the five kite " +
                "behaviors: holding the maximum bow distance, " +
                "shooting, regaining the distance before the reload " +
                "ends, re-shooting once the distance is back and " +
                "retreating on a curve that stays near the farm " +
                "point. Pass: every behavior holds for every bot - " +
                "the failure list names exactly which behaviors the " +
                "fleet does not implement today (issue #70, the " +
                "mass acceptance half).",
            Scenario: archerFleetScenario,
        },
        {
            ID:      archerKiteScenarioID,
            Title:   "archer kite · the ranged farm contract",
            Account: archerKiteAccount,
            Timeout: archerKiteTimeout(),
            Description: "Start: the elven fighter temp18 resets " +
                "onto the Kaboo Orc Grunt SW-5 cell focus (36000 " +
                "50229 -3456, the aggressive melee orcs of the " +
                "mass 4 ground) as the level 7 character of the " +
                "vitals table with the bow kit in the bag - the " +
                "short bow, the 600 arrow quiver and the wooden " +
                "outfit - and launches as the archer type of the " +
                "fleet (the gear profile hook the config launch " +
                "wiring mirrors). Flow: the auto equipment dresses " +
                "the kit, the quiver arms behind the bow and the " +
                "bot farms the window (SWARM_ARCHER_KITE_MINUTES, " +
                "default the 10 minute smoke) under the kiting " +
                "contract - the engage requests start the shots " +
                "inside the bow range, every shot broadcast arms " +
                "the windup-end retreat and the reload-tail walk, " +
                "the forced attack at the bow disable end fires " +
                "the next shot, and the closing orcs never stop " +
                "the rhythm. Pass: the bow is worn with the quiver " +
                "on, the same-fight shot gaps sit inside the C1 " +
                "bow cooldown (the shots follow the reload), the " +
                "standing fight samples stay inside the bow band " +
                "(the retreat legs may open wider), the kite log " +
                "lines narrate repeated retreats, the fights " +
                "resolve (one kill per two minutes at least), the " +
                "bot stays online the window with the HP never " +
                "bottoming, and the arrow stock never empties " +
                "(issue #28, the acceptance half of the archer " +
                "support).",
            Scenario: archerKiteScenario,
        },
        {
            ID:      "plaza-herbiel",
            Title:   "plaza Herbiel walk · the ping-pong corridor",
            Account: plazaHerbielAccount,
            Timeout: plazaHerbielTimeout,
            Description: "Start: the elven fighter temp17 wakes ON the " +
                "shop plaza cell of the 2026-09-20 ping-pong report " +
                "(44584 46944 -2920, the Unoren customer stand) as the " +
                "level 15 character of the farm readiness round with " +
                "20,000 SP, 100,000 adena and an empty bag - the " +
                "character is already at the place the ping-pong lived " +
                "on, no walk-in needed. Flow: the weapon run trip arms " +
                "at once (the empty bag, no weapon), the stop ladder " +
                "sells at the stand the character stands on, buys the " +
                "gear across the plaza merchants and then walks the " +
                "2.9 km leg to the grocery trader Herbiel through the " +
                "western village corridor - the leg whose follower " +
                "ping-ponged between two points 63 units apart through " +
                "nine alternating clicks while the server accepted " +
                "every one of them, before the fix made the advance " +
                "gate answer through the same server click transport " +
                "the clicks obey. Pass: the character leaves the plaza " +
                "band (200+ units), crosses the western corridor and " +
                "stands within the interaction distance of Herbiel's " +
                "spawn within the budget - no corridor ban may seal " +
                "the session on the way (the ban system is gone; the " +
                "offline reproduction lives in " +
                "hunt/plaza_pingpong_repro_test.go).",
            Scenario: plazaHerbielScenario,
        },
        {
            ID:      delevelScenarioID,
            Title:   "delevel · the guard death cycle",
            Account: delevelAccount,
            Timeout: delevelTimeout,
            Description: "Start: the elven fighter temp14 wakes ON the " +
                "Green Dryad S-16 hunting cell (43500 54560 -3664, the " +
                "cell focus on its single geodata layer, 3200 units " +
                "south of the Starden guard post) as level 15 with the " +
                "BOTTOM of level experience and the wearable outfit in " +
                "the bag. The cell median is 8 (the Green Dryad and " +
                "the Kaboo Orc Grunt of the ground), so the trigger " +
                "gap holds for the live and the static median alike " +
                "and the target (median + 5) lands at 13 - two guard " +
                "deaths from the level bottom (the Mobius death " +
                "penalty removes a percentage of the level span, every " +
                "death from the bottom crosses one level boundary). " +
                "Flow: the deleveling announces its target level and " +
                "its reason in the webui message (the diagnostics " +
                "carry the target, the start level and the zone " +
                "median), the bot walks to the archer guard, provokes " +
                "it, pays the death penalty, repeats until the target " +
                "and walks home. Pass: the walk made progress (no " +
                "freeze), at least one death paid the penalty, the " +
                "character reached the announced target, the bot " +
                "returned onto the farm ground and NO new deleveling " +
                "started within the no retry window after the finish " +
                "(the anti ping-pong contract - the escalating abort " +
                "wait of the deleveling, the unit ladder lives in " +
                "hunt/delevel_oscillation_test.go).",
            Scenario: delevelScenario,
        },
        {
            ID:      "church-entry",
            Title:   "church entry · the temple NPC walk",
            Account: churchAccount,
            Timeout: churchEntryTimeout,
            Description: "Start: the elven fighter temp13 wakes at the " +
                "village plaza cell in front of the temple (44694 51921 " +
                "-2808, the walk start of the 2026-09-19 owner report) " +
                "as the level 15 character with the starter outfit. " +
                "Flow: the manual walk command aims the temple interior " +
                "cell (44718 52291 -2792) 40 units from the hierarch " +
                "Asterios, the hunt loop (manual only mode) plans the " +
                "route and clicks the segments, the way the owner drives " +
                "the map walks. Pass: the character leaves the plaza, " +
                "crosses the temple entrance and stands on the interior " +
                "cell within the NPC ring (the report held the character " +
                "at the entrance forever - the same click from the real " +
                "client through the proxy refused to enter too).",
            Scenario: churchEntryScenario,
        },
        {
            ID:      "full-dress",
            Title:   "full dress · the world entry burst",
            Account: dressAccount,
            Timeout: fullDressTimeout,
            Description: "Start: the elven fighter temp11 spawns at " +
                "the character creation point of the elven village " +
                "as level 15 with an empty paperdoll and the complete " +
                "outfit in the bag - the Brandish two hander, the " +
                "wooden breastplate, the bone gaiters, the leather " +
                "helmet, the gloves, the apprentice's shoes, both " +
                "earrings, both anguish rings and the necklace " +
                "(eleven wearable pieces, nothing worn). Flow: the " +
                "world entry arms the auto equipment and the burst " +
                "planner sends every independent use item request in " +
                "one tick - the deployed build disables the UseItem " +
                "flood protector (FloodProtectorUseItemInterval = 0) " +
                "and the independent slots never share server state, " +
                "the pair swaps and the displaced pieces wait for " +
                "their confirmations. Pass: every injected piece " +
                "sits on its paperdoll slot within the ten second " +
                "window of the world entry (the retired fixed pause " +
                "between the requests needed over twenty seconds " +
                "for the same bag).",
            Scenario: fullDressScenario,
        },
        {
            ID:      "village-escape",
            Title:   "village escape · the refused-click dump cell",
            Account: escapeAccount,
            Timeout: villageEscapeTimeout,
            Description: "Start: the elven fighter temp10 wakes at the " +
                "reported stuck cell of the 2026-09-14 12:31 dump " +
                "(45768 49848 -3056, the elven village plaza - the " +
                "position test3 held through a whole day of three dumps) " +
                "as the level 15 character of the report with the exact " +
                "state it carried - 87.09 percent of level 15, 1760 sp, " +
                "1312 adena, the Brandish sword, the bone armor set, the " +
                "leather helmet and gloves, the starter jewels, 589 " +
                "arrows and the hunting bow in the bag. Flow: the bot " +
                "walks itself out of the village - the walk plans the " +
                "geodata route through the village streets, the follower " +
                "clicks its segments and the stuck recovery (the varied aim, " +
                "the corridor detours, the server routed hops) owns every " +
                "refused click along the way. Pass: the character stands " +
                "outside the city - 3000+ units from the village plaza, " +
                "past every wall, gate and deck of the geodata - within " +
                "two minutes of the world entry (the dump day held " +
                "characters on that cell forever; the reproductions of " +
                "the corridor and refusal rounds live in " +
                "hunt/corridor_widen_repro_test.go and " +
                "hunt/refusal_signal_repro_test.go).",
            Scenario: villageEscapeScenario,
        },
        {
            ID:      "railing-pocket",
            Title:   "railing pocket · the mesh island cell",
            Account: pocketAccount,
            Timeout: railingPocketTimeout,
            Description: "Start: the elven fighter temp13 wakes at the " +
                "reported route cell of the 2026-09-19 report (43736 " +
                "47048 -2992, the elven village deck cell just off the " +
                "railings) as a level 15 fighter with the standard " +
                "dump outfit. The cell itself is honest ground - the " +
                "server walks clicks in and out of it and the grid " +
                "engine plans out of it - but every axis neighbor " +
                "carries a railing wall bit, so the mesh link graph " +
                "(edge-only connections) holds it as a linkless one " +
                "polygon island whose only way out is the diagonal " +
                "squeeze the server's anti corner cut rule allows. " +
                "Before the pocket escape every plan attempt from " +
                "this cell answered the bare not found and the bot " +
                "stood there forever. Flow: the walk plans the mesh " +
                "pocket escape (the closest reachable route out of " +
                "the stranded component), the follower clicks at the " +
                "refined exit aim and the followup plan cycles route " +
                "from the connected deck. Pass: the character stands " +
                "256+ units from the pocket cell within two minutes " +
                "of the world entry - on connected ground the " +
                "planner routes from (the loop level reproduction " +
                "lives in hunt/railing_pocket_repro_test.go, the " +
                "mesh level one in " +
                "pathfind/navmesh/pocket_test.go).",
            Scenario: railingPocketScenario,
        },
        {
            ID:      "stuck-point-43632",
            Title:   "stuck point 43632 · the frozen terrace spot",
            Account: stuckAccountA,
            Timeout: stuckPointTimeout,
            Description: "Start: the elven fighter temp15 wakes at the " +
                "first stuck position of the 2026-09-20 fleet freeze " +
                "report (43632 50560 -2960, heading 21963 - the elven " +
                "village terrace spot) as a level 15 fighter with the " +
                "standard dump outfit. The spot stands on a link " +
                "component the strict edge only mesh link graph " +
                "cannot leave (52 polygons, the 640x752 box) while " +
                "the grid engine plans out of the very same cell " +
                "through the diagonal squeezes the server movement " +
                "channels allow. The component outgrew the old 320 " +
                "pocket side, so the escape declined and the bots " +
                "stood frozen there (the bare not found, or the " +
                "partial that walks to the component's inner " +
                "boundary and strands it). Flow: the walk plans the " +
                "widened mesh pocket escape (the closest reachable " +
                "route out of the stranded component, the exit aim " +
                "horizontally displaced from the standing point), " +
                "the follower clicks at the refined exit aim and the " +
                "followup plan cycles route from the connected " +
                "ground. Pass: the character stands 256+ units from " +
                "the reported spot within two minutes of the world " +
                "entry (the mesh level reproduction lives in " +
                "pathfind/navmesh/pocket_test.go, the loop level one " +
                "in hunt/stuck_terrace_repro_test.go).",
            Scenario: stuckPointAScenario,
        },
        {
            ID:      "stuck-point-41920",
            Title:   "stuck point 41920 · the frozen terrace spot",
            Account: stuckAccountB,
            Timeout: stuckPointTimeout,
            Description: "Start: the elven fighter temp16 wakes at the " +
                "second stuck position of the 2026-09-20 fleet " +
                "freeze report (41920 52128 -3000, heading 26712 - " +
                "the elven village terrace spot by the north dock " +
                "walk) as a level 15 fighter with the standard dump " +
                "outfit. The spot stands on a link component the " +
                "strict edge only mesh link graph cannot leave (29 " +
                "polygons, the 592x432 box) while the grid engine " +
                "plans out of the very same cell through the " +
                "diagonal squeezes the server movement channels " +
                "allow (the spot also sits 24 units above the " +
                "surrounding ground - the layers stacked directly " +
                "under it answered the closest 3D exit candidates " +
                "and the escape aim degenerated into the standing " +
                "cell before the horizontal displacement floor). " +
                "Flow: the walk plans the widened mesh pocket " +
                "escape, the follower clicks at the refined exit " +
                "aim and the followup plan cycles route from the " +
                "connected ground. Pass: the character stands 256+ " +
                "units from the reported spot within two minutes of " +
                "the world entry (the mesh level reproduction lives " +
                "in pathfind/navmesh/pocket_test.go, the loop level " +
                "one in hunt/stuck_terrace_repro_test.go).",
            Scenario: stuckPointBScenario,
        },
        {
            ID:      classTransferScenarioID,
            Title:   "class transfer · the M2 accept stage",
            Account: classTransferAccount,
            Timeout: classTransferTimeout,
            Description: "Start: the elven fighter temp9 is injected at " +
                "level 19 (the Q00406 start gate) with the milestone " +
                "wallet shape, standing on the approach ring of Master " +
                "Sorius in Gludio (-13440 122493 -3103, 150 units off " +
                "his trainer hall cell). Flow: the manual session " +
                "enters the world, finds Sorius through the world " +
                "store and the dialog walker drives the two-link " +
                "accept route of the chain data (the quest pages of " +
                "the CREATED state - the challenge link runs the " +
                "startQuest event). Pass (the staged gate of the M2 " +
                "vehicle): the quest journal flips to Q00406 cond 1 " +
                "within the budget; the kill stages (the quest trip " +
                "phase) and the Rains class change join in the " +
                "follow-up rounds, the SelfClassID flip closes M2.",
            Scenario: classTransferScenario,
        },
        {
            ID:      milestoneScenarioID,
            Title:   "level milestone · N to N+1",
            Account: milestoneAccount,
            Timeout: milestoneTimeout,
            Description: "Start: the elven fighter temp8 is injected at " +
                "level N (SWARM_LEVEL_MILESTONE_LEVEL, default 10) " +
                "with the near-threshold experience (one twentieth of " +
                "the level span below the N+1 threshold), the template " +
                "vitals of the level, 20,000 SP, 100,000 adena and an " +
                "empty bag, standing at the creation spawn point of the " +
                "elven village. Flow: the bot runs the weapon run town " +
                "round (the gear, the spellbooks, the lessons), walks " +
                "to its band hunting ground through the zone ladder " +
                "and farms the last kills to the level-up. Pass: the " +
                "observed level reaches N+1 within the time budget " +
                "(the UserInfo the server broadcasts on the level-up " +
                "refreshes the tracker); the metrics trail in " +
                "runs/metrics.jsonl receives one row either way.",
            Scenario: levelMilestoneScenario,
        },
        {
            ID:      soakScenarioID,
            Title:   "soak · the M1 metrics trail",
            Account: soakAccount,
            Timeout: soakTimeout(),
            Description: "Start: a fresh level 1 elven fighter temp7 " +
                "enters the world (no database injection, the login " +
                "auto-creates the account). Flow: the supervised hunt " +
                "loop farms the elven lands for the configured window " +
                "(SWARM_SOAK_MINUTES, default the 10 minute smoke; the " +
                "real M1 run sets 480 for the 8 hour proof), the " +
                "stagnation guard watches for no XP gain for M minutes " +
                "and no position change for K minutes, the lost " +
                "sessions reconnect the way the 24/7 supervisor does. " +
                "Pass: the bot stayed online the whole window, the " +
                "stagnation guard never fired and the session ended " +
                "gracefully; one JSON line lands in runs/metrics.jsonl " +
                "either way (date, scenario, duration, start/end level, " +
                "XP per hour, deaths, adena, stuck events, PASS/FAIL).",
            Scenario: soakScenario,
        },
        {
            ID:      "farm-readiness",
            Title:   "farm readiness · level 15",
            Account: farmAccount,
            Timeout: farmTimeout,
            Description: "Start: the elven fighter temp1 spawns at the " +
                "character creation point of the elven village (46045 " +
                "41251 -3440) as level 15 with 20,000 SP, 100,000 adena, " +
                "an empty inventory and no learned skills. Flow: the bot " +
                "walks the village, buys a proper gear set and the " +
                "demanded spellbooks, learns every lesson its SP " +
                "affords (Attack Aura and Defence Aura included), then " +
                "leaves the town for its hunting zone. Pass: the bot " +
                "wears a weapon with armor and jewels, has no " +
                "affordable lesson left, stands inside the farm zone " +
                "under the attack and defence auras and has killed at " +
                "least one mob there after this run started.",
            Scenario: farmReadinessScenario,
        },
        {
            ID:      "building-entry",
            Title:   "building entry · the teacher hall walk",
            Account: entryAccount,
            Timeout: buildingEntryTimeout,
            Description: "Start: the elven fighter temp5 wakes at the " +
                "trainer hall west aisle entrance (44744 51992 -2792, the " +
                "freeze cell of the 2026-09-12 03:56 dump) as the level 15 " +
                "character of the report - 20,000 SP, 100,000 adena and an " +
                "empty inventory, exactly the state the dump's town visit " +
                "began from. Flow: the weapon run trip arms at once, buys " +
                "the gear and the spellbooks across the village merchants " +
                "and then walks the teacher segment from the last stop " +
                "through the building entrance right up to the class master " +
                "inside the hall, and the lessons begin. Pass: the character " +
                "stands within the interaction distance of Ellenia and at " +
                "least one lesson consumed SP (the dump freeze held the " +
                "character at the entrance forever - the frozen corridor " +
                "ban, the detour re-plan and the direct server routed walk " +
                "own the recovery, the reproduction lives in " +
                "hunt/building_entry_test.go).",
            Scenario: buildingEntryScenario,
        },
        {
            ID:      "zone-return",
            Title:   "zone return · stuck dump cell",
            Account: returnAccount,
            Timeout: zoneReturnTimeout,
            Description: "Start: the elven fighter temp4 wakes at the " +
                "reported stuck cell of the 2026-09-12 freeze dump " +
                "(43048 50312 -2992, the elven village street next to " +
                "Herbiel) as the level 14 character of the report with " +
                "the exact inventory it carried - the Brandish sword, " +
                "the wooden armor set, the starter jewels, the arrows, " +
                "the potions, the recipes and the crafting pile, " +
                "31,857 adena and 7,549 sp. Flow: the bot dresses " +
                "itself, picks its hunting zone and walks there " +
                "through the village streets and the geodata route. " +
                "Pass: the bot stands inside its selected hunting " +
                "zone (the freeze of the report left it standing on " +
                "the village cell forever - the round 58 fix and its " +
                "reproduction live in hunt/round58_repro_test.go).",
            Scenario: zoneReturnScenario,
        },
        {
            ID:      "gear-gap",
            Title:   "gear gap refill · pantsless dump",
            Account: gearAccount,
            Timeout: gearGapTimeout,
            Description: "Start: the elven fighter temp5 wakes at the " +
                "reported farm spot of the 2026-09-12 04:58 pantsless " +
                "dump (38344 46248 -3592, the Spore Fungus SW ground) " +
                "as the level 14 character test2 of the report with " +
                "the exact paperdoll it carried - every slot filled " +
                "EXCEPT the segments (the town trip had sold the piece " +
                "for a replacement that never landed) - and the " +
                "13,162 adena of the report, nothing in the bag. " +
                "Flow: the bot picks its hunting zone, the shop " +
                "strategy plans the segments filler against the empty " +
                "slot and the town trip buys it. Pass: the legs slot " +
                "of the paperdoll is dressed again (the report's bot " +
                "farmed on without it - the round 60 gear debt fix " +
                "and its reproduction live in hunt/round60_repro_test.go).",
            Scenario: gearGapScenario,
        },
        {
            ID:      "bot-lifetime",
            Title:   "bot lifetime · world session",
            Account: lifeAccount,
            Timeout: lifeTimeout,
            Description: "Start: the elven fighter temp2 enters the world " +
                "as a fresh level 1 character (no database injection). " +
                "Flow: the in-process mirror of tools/mobius_e2e.sh - the " +
                "session logs in, enters the world, stays online for 30 " +
                "seconds and then shuts down the way the SIGINT path of " +
                "the e2e script does. Pass: the bot was online for the " +
                "whole 30 second window and the session ended gracefully " +
                "(the logout announced, no transport error).",
            Scenario: botLifetimeScenario,
        },
        {
            ID:      "proxy-relay",
            Title:   "proxy relay · C1 client path",
            Account: relayAccount,
            Timeout: relayTimeout,
            Description: "Start: the elven fighter temp3 enters the world " +
                "behind a dedicated client proxy bound to ephemeral ports " +
                "(the main -proxy listeners stay untouched). Flow: the " +
                "in-process mirror of tools/proxy_e2e.sh - a fake C1 " +
                "client logs into the emulated login server with arbitrary " +
                "credentials, sees the one character of the bot, enters " +
                "the world through the recorded replay, walks the bot " +
                "through the live relay and reads the locally answered net " +
                "pings. Pass: every step of the client path completed - " +
                "the login, the char list, the world replay, the movement " +
                "echo and the ping answers.",
            Scenario: proxyRelayScenario,
        },
        {
            ID:      waterBreathScenarioID,
            Title:   "water breath · the broad elven matrix",
            Account: waterBreathPrimaryAccount,
            Timeout: waterBreathTimeout(),
            Description: "Start: up to 100 fresh elven fighters " +
                "(SWARM_WATER_BREATH_BOTS, default 34, cap 100; " +
                "accounts temp27 through temp155 clear of the " +
                "other scenarios) wake in the varied elven village " +
                "states: database low Z spawns on dry ground and in " +
                "the lake, dry controls, raw vertical low moves " +
                "followed by a dry ValidatePosition, and pinned " +
                "farm route bots on the grid and the navmesh. Flow: " +
                "the per bot raw packet tap folds the cyan " +
                "SetupGauge, SystemMessage 297, the outgoing " +
                "MoveToLocation and ValidatePosition packets, the " +
                "geodata terrain class and the tracker vitals over " +
                "the shared window (SWARM_WATER_BREATH_MINUTES, " +
                "default 5 minutes) into a JSON report under " +
                "runs/. Pass: every bot entered, the window held, " +
                "the report landed, and dry ground breath damage " +
                "and a dry breath death were observed - the " +
                "confirmation of the stale water gauge cause.",
            Scenario: waterBreathScenario,
        },
        {
            ID:      waterReproScenarioID,
            Title:   "water breath · minimal deterministic repro",
            Account: waterReproAccount,
            Timeout: waterReproTimeout,
            Description: "Start: the fresh elven fighter temp89 " +
                "wakes dry on the elven village street " +
                "(44584,46944,-2984) at level 15. Flow: it walks " +
                "400 units east to a low Z waypoint (-3848) inside " +
                "the elven water cuboid, the cyan breath gauge " +
                "starts, and the bot keeps validating the dry " +
                "terrain Z (-2992) at that same spot until it dies " +
                "or five minutes pass. Pass: the cyan gauge started " +
                "on the low move, stayed active at the dry station " +
                "through the dry breath hits, the breath damage " +
                "landed on dry ground and killed the character - " +
                "every check passing is the bug reproduced.",
            Scenario: waterReproScenario,
        },
        {
            ID:      waterFixScenarioID,
            Title:   "water breath · stale gauge fix (hunt loop)",
            Account: waterFixAccount,
            Timeout: waterFixTimeout,
            Description: "Start: the fresh elven fighter temp99 " +
                "wakes dry on the elven village street " +
                "(44584,46944,-2984) at level 15. Flow: it walks " +
                "400 units east to a low Z waypoint (-3848) inside " +
                "the elven water cuboid, the cyan breath gauge " +
                "starts, the bot validates the dry terrain Z " +
                "(-2992) at that same spot while holding it, and " +
                "the real hunt loop runs in the manual idle phase " +
                "with the geodata navigator. The bot must push the " +
                "dry geodata height and force the server zone " +
                "revalidation to clear the stale gauge. Pass: the " +
                "cyan gauge started, a same-point revalidation " +
                "trigger left the bot, the gauge cleared on dry " +
                "ground and stayed clear, no breath damage landed " +
                "and the character stayed alive.",
            Scenario: waterFixScenario,
        },
    }
}

// AccountList renders the comma separated temp account list of the
// startup log line.
func AccountList() string {
    accounts := Definitions()
    if len(accounts) == 0 {
        return ""
    }
    var list strings.Builder
    list.WriteString(accounts[0].Account)
    for _, def := range accounts[1:] {
        list.WriteString(", ")
        list.WriteString(def.Account)
    }

    return list.String()
}

// DefinitionsIDs returns the ids of the registered scenarios in
// definition order. The CLI uses this for `-acceptance list` so an
// agent discovers the scenarios without a Manager instance (and
// without the temp bots landing in a registry).
func DefinitionsIDs() []string {
    defs := Definitions()
    ids := make([]string, 0, len(defs))
    for _, def := range defs {
        ids = append(ids, def.ID)
    }

    return ids
}
