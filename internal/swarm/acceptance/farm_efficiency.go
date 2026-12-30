// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "math"
    "os"
    "path/filepath"
    "sort"
    "strconv"
    "strings"
    "time"

    "github.com/melg8/swarm/internal/swarm/hunt"
    "github.com/melg8/swarm/internal/swarm/huntdata"
    "github.com/melg8/swarm/internal/swarm/npcdata"
    "github.com/melg8/swarm/internal/swarm/party"
    "github.com/melg8/swarm/internal/swarm/pathfind"
    "github.com/melg8/swarm/internal/swarm/state"
)

// The farm efficiency acceptance matrix: 24 melee elven fighters as 8 triples
// (accounts temp30 through temp53) compare solo and party play, high and mid
// cell bands, levels 18/15/12, top and mid gear and pinned versus free cells
// over one shared window. The ranked report lands as JSON under runs/.

const (
    // farmEfficiencyScenarioID is the scenario registry id.
    farmEfficiencyScenarioID = "farm-efficiency"
    // farmEfficiencyDefaultMinutes is the default measurement window.
    farmEfficiencyDefaultMinutes = 3.0
    // farmEfficiencyTargetAdenaPerHour is the floor the best triple must hit.
    farmEfficiencyTargetAdenaPerHour = 30000.0
    // farmEfficiencyStagger spaces the 24 session launches.
    farmEfficiencyStagger = 2 * time.Second
    // farmEfficiencySamplePeriod is the per-bot telemetry cadence.
    farmEfficiencySamplePeriod = time.Second
    // farmEfficiencyShutdownGrace bounds the cancel and join teardown.
    farmEfficiencyShutdownGrace = 45 * time.Second
    // farmEfficiencyStartupBudget bounds character ensure and injection.
    farmEfficiencyStartupBudget = 180 * time.Second
    // farmEfficiencyGearTop and farmEfficiencyGearMid name the two kits.
    farmEfficiencyGearTop = "top"
    farmEfficiencyGearMid = "mid"
    // farmEfficiencyKitRows is the injected kit row count: twelve
    // wearables plus one healing potion stack.
    farmEfficiencyKitRows = 13
    // farmEfficiencyPotionID is the lesser healing potion (1060) the
    // elven grocery merchant sells.
    farmEfficiencyPotionID = int32(1060)
    // farmEfficiencyPotionCount keeps the carried stock above the restock
    // floor so the shopping planner never plans a town trip mid-window.
    farmEfficiencyPotionCount = int32(40)
    // farmEfficiencyFreeSpotX and Y are the neutral elven hunting-ground
    // staging point outside every cell polygon: the free economy picks its
    // own cells without spending the window walking from town.
    farmEfficiencyFreeSpotX = int32(28000)
    farmEfficiencyFreeSpotY = int32(48479)
    // farmEfficiencyCellOffset is the party follower offset from the focus.
    farmEfficiencyCellOffset = int32(120)
    // farmEfficiencyL18PartyCell is the shared cell of the level 18 party.
    farmEfficiencyL18PartyCell = "elven-hex-252"
    // farmEfficiencyL15PartyCell is the shared cell of the level 15 party.
    farmEfficiencyL15PartyCell = "elven-hex-225"
)

// The farm efficiency check ids: the world entry gate plus the ranked matrix
// window, armament, kill and target verdicts.
const (
    checkFarmWindow = "window"
    checkFarmArmed  = "armed"
    checkFarmKills  = "kills"
    checkFarmTarget = "target"
)

// farmEfficiencyTriple is one row of the 24 bot matrix: three sorted slots
// share a level, a gear kit, the party and pin flags and the target cells.
type farmEfficiencyTriple struct {
    Label    string
    Level    int32
    Gear     string
    Party    bool
    Pinned   bool
    Accounts [3]string
    Cells    [3]string
}

// farmEfficiencyTriples is the exact matrix order: eight triples covering the
// high, mid-high and mid bands at levels 18, 15 and 12. Party triples repeat
// their one cell for all three slots; the free triple stages in the hunting
// grounds and picks its cells itself.
var farmEfficiencyTriples = []farmEfficiencyTriple{
    {
        Label: "solo-top-l18-high", Level: 18,
        Gear: farmEfficiencyGearTop, Party: false, Pinned: true,
        Accounts: [3]string{"temp30", "temp31", "temp32"},
        Cells: [3]string{
            "elven-hex-256", "elven-hex-277", "elven-hex-254",
        },
    },
    {
        Label: "party-top-l18-high", Level: 18,
        Gear: farmEfficiencyGearTop, Party: true, Pinned: true,
        Accounts: [3]string{"temp33", "temp34", "temp35"},
        Cells: [3]string{
            farmEfficiencyL18PartyCell, farmEfficiencyL18PartyCell,
            farmEfficiencyL18PartyCell,
        },
    },
    {
        Label: "solo-top-l15-midhigh", Level: 15,
        Gear: farmEfficiencyGearTop, Party: false, Pinned: true,
        Accounts: [3]string{"temp36", "temp37", "temp38"},
        Cells: [3]string{
            "elven-hex-226", "elven-hex-209", "elven-hex-217",
        },
    },
    {
        Label: "party-top-l15-midhigh", Level: 15,
        Gear: farmEfficiencyGearTop, Party: true, Pinned: true,
        Accounts: [3]string{"temp39", "temp40", "temp41"},
        Cells: [3]string{
            farmEfficiencyL15PartyCell, farmEfficiencyL15PartyCell,
            farmEfficiencyL15PartyCell,
        },
    },
    {
        Label: "solo-top-l12-mid", Level: 12,
        Gear: farmEfficiencyGearTop, Party: false, Pinned: true,
        Accounts: [3]string{"temp42", "temp43", "temp44"},
        Cells: [3]string{
            "elven-hex-168", "elven-hex-165", "elven-hex-164",
        },
    },
    {
        Label: "solo-mid-l18-high", Level: 18,
        Gear: farmEfficiencyGearMid, Party: false, Pinned: true,
        Accounts: [3]string{"temp45", "temp46", "temp47"},
        Cells: [3]string{
            "elven-hex-238", "elven-hex-292", "elven-hex-288",
        },
    },
    {
        Label: "solo-top-l18-free", Level: 18,
        Gear: farmEfficiencyGearTop, Party: false, Pinned: false,
        Accounts: [3]string{"temp48", "temp49", "temp50"},
        Cells:    [3]string{"", "", ""},
    },
    {
        Label: "solo-top-l18-midband", Level: 18,
        Gear: farmEfficiencyGearTop, Party: false, Pinned: true,
        Accounts: [3]string{"temp51", "temp52", "temp53"},
        Cells: [3]string{
            waterCell190, waterCell193, waterCell229,
        },
    },
}

// farmEfficiencyTopKit is the top melee kit: God's Blade, Dragon Shield,
// the Dragon armor set, two earrings, two rings, a necklace and the healing
// potion stack. Rings ride as two separate rows because C1 jewelry is not
// stackable.
var farmEfficiencyTopKit = []ResetItem{
    {ItemID: 82, Count: 1},   // God's Blade (rhand)
    {ItemID: 634, Count: 1},  // Dragon Shield (lhand)
    {ItemID: 375, Count: 1},  // Dragon Scale Mail
    {ItemID: 389, Count: 1},  // Dragon Scale Gaiters
    {ItemID: 504, Count: 1},  // Dragon Helmet
    {ItemID: 2476, Count: 1}, // Dragon Gauntlets
    {ItemID: 2445, Count: 1}, // Dragon Scale Boots
    {ItemID: 858, Count: 1},  // Sand Dragon Earring
    {ItemID: 862, Count: 1},  // Inferno Earring
    {ItemID: 889, Count: 1},  // Ring of Aurakyria
    {ItemID: 889, Count: 1},  // Ring of Aurakyria
    {ItemID: 920, Count: 1},  // Dragon Necklace
    {ItemID: farmEfficiencyPotionID, Count: farmEfficiencyPotionCount},
}

// farmEfficiencyMidKit is the mid melee kit: Samurai Longsword, Square
// Shield, the Mithril armor set, two earrings, two rings, a necklace and
// the healing potion stack. The duplicate jewelry rides as separate rows.
var farmEfficiencyMidKit = []ResetItem{
    {ItemID: 135, Count: 1}, // Samurai Longsword (rhand)
    {ItemID: 630, Count: 1}, // Square Shield (lhand)
    {ItemID: 58, Count: 1},  // Mithril Breastplate
    {ItemID: 59, Count: 1},  // Mithril Gaiters
    {ItemID: 499, Count: 1}, // Mithril Helmet
    {ItemID: 720, Count: 1}, // Reinforced Gloves
    {ItemID: 724, Count: 1}, // Reinforced Boots
    {ItemID: 845, Count: 1}, // Cat's Eye Earring
    {ItemID: 845, Count: 1}, // Cat's Eye Earring
    {ItemID: 882, Count: 1}, // Mithril Ring
    {ItemID: 882, Count: 1}, // Mithril Ring
    {ItemID: 908, Count: 1}, // Necklace of Wisdom
    {ItemID: farmEfficiencyPotionID, Count: farmEfficiencyPotionCount},
}

// farmEfficiencyDuration reads SWARM_FARM_EFFICIENCY_MINUTES: a positive
// float overrides the default three minute window.
func farmEfficiencyDuration() time.Duration {
    minutes := farmEfficiencyDefaultMinutes
    if raw := os.Getenv("SWARM_FARM_EFFICIENCY_MINUTES"); raw != "" {
        if parsed, err := strconv.ParseFloat(raw, 64); err == nil &&
            parsed > 0 {
            minutes = parsed
        }
    }

    return time.Duration(minutes * float64(time.Minute))
}

// farmEfficiencyTimeout computes the scenario bound: the window plus the
// startup budget, the world entry wait and the shutdown grace.
func farmEfficiencyTimeout() time.Duration {
    return farmEfficiencyDuration() + farmEfficiencyStartupBudget +
        onlineWait + farmEfficiencyShutdownGrace
}

// farmEfficiencyChecks is the five check list of the scenario.
func farmEfficiencyChecks() []Check {
    return []Check{
        {
            ID: checkOnline, Label: labelEnteredWorld, Done: false,
            Detail: "",
        },
        {
            ID:    checkFarmWindow,
            Label: "the measurement window held",
            Done:  false, Detail: "",
        },
        {
            ID:    checkFarmArmed,
            Label: "every bot wore its melee weapon",
            Done:  false, Detail: "",
        },
        {
            ID:    checkFarmKills,
            Label: "every triple scored a kill",
            Done:  false, Detail: "",
        },
        {
            ID:    checkFarmTarget,
            Label: "the best triple reached 30000 adena/hour",
            Done:  false, Detail: "",
        },
    }
}

// farmEfficiencyKit returns a fresh copy of the kit of one gear tier.
func farmEfficiencyKit(gear string) []ResetItem {
    switch gear {
    case farmEfficiencyGearTop:
        return append([]ResetItem(nil), farmEfficiencyTopKit...)
    case farmEfficiencyGearMid:
        return append([]ResetItem(nil), farmEfficiencyMidKit...)
    default:
        return nil
    }
}

// farmEfficiencyCellIndex indexes the elven hunting cells by id.
func farmEfficiencyCellIndex() map[string]huntdata.Cell {
    cells := huntdata.ElvenHuntingCells()
    index := make(map[string]huntdata.Cell, len(cells))
    for _, cell := range cells {
        index[cell.ID] = cell
    }

    return index
}

// farmKitHands counts the hand gear and potion stacks of one kit.
type farmKitHands struct {
    rhand   int
    lrhand  int
    shields int
    potions int
}

// validateFarmEfficiencyKit checks one gear kit: twelve wearables plus one
// healing potion stack, one weapon in the right hand, one shield in the
// left hand and no adena.
func validateFarmEfficiencyKit(gear string, kit []ResetItem) error {
    if len(kit) != farmEfficiencyKitRows {
        return fmt.Errorf("%s kit holds %d rows, want %d", gear,
            len(kit), farmEfficiencyKitRows)
    }
    hands, err := countFarmKitHands(gear, kit)
    if err != nil {
        return err
    }
    if hands.rhand != 1 || hands.shields != 1 {
        return fmt.Errorf("%s kit has %d weapons and %d shields, want 1/1",
            gear, hands.rhand, hands.shields)
    }
    if hands.potions != 1 {
        return fmt.Errorf("%s kit has %d potion stacks, want 1",
            gear, hands.potions)
    }

    return nil
}

// countFarmKitHands validates every kit row and counts the hand gear and the
// potion stack; every row must be wearable or the potion and no adena rides
// the list.
func countFarmKitHands(
    gear string, kit []ResetItem,
) (farmKitHands, error) {
    var hands farmKitHands
    for _, item := range kit {
        if item.Count <= 0 {
            return hands, fmt.Errorf(
                "%s kit item %d has a non-positive count",
                gear, item.ItemID)
        }
        if item.ItemID == adenaItemID {
            return hands, fmt.Errorf("%s kit must not inject adena", gear)
        }
        if item.ItemID == farmEfficiencyPotionID {
            hands.potions++

            continue
        }
        stats, ok := npcdata.ItemGearStats(item.ItemID)
        if !ok {
            return hands, fmt.Errorf("%s kit item %d has no gear stats",
                gear, item.ItemID)
        }
        if stats.Type == "" || stats.BodyPart == "" {
            return hands, fmt.Errorf("%s kit item %d is not wearable",
                gear, item.ItemID)
        }
        if stats.Type == "Weapon" {
            switch stats.BodyPart {
            case "rhand":
                hands.rhand++
            case "lrhand":
                hands.lrhand++
            }
        }
        if stats.Type == "Armor" && stats.BodyPart == "lhand" {
            hands.shields++
        }
    }

    return hands, nil
}

// validateFarmMatrix checks the matrix shared by the farm scenario tables:
// unique labels and accounts, valid per-row metadata and kits, known cells
// and disjoint cell sets across pinned triples, with free triples carrying no
// cell at all.
func validateFarmMatrix(
    name string, triples []farmEfficiencyTriple,
    validateMeta func(farmEfficiencyTriple) error,
) error {
    if len(triples) == 0 {
        return fmt.Errorf("%s matrix is empty", name)
    }
    cells := farmEfficiencyCellIndex()
    labels := make(map[string]bool, len(triples))
    accounts := make(map[string]bool, len(triples)*3)
    usedCells := make(map[string]bool, len(triples)*3)
    for _, triple := range triples {
        if err := validateFarmMatrixTriple(name, triple, cells, labels,
            accounts, usedCells, validateMeta); err != nil {
            return err
        }
    }

    return nil
}

// validateFarmMatrixTriple checks one matrix row against the seen labels,
// accounts and pinned cells.
func validateFarmMatrixTriple(
    name string, triple farmEfficiencyTriple,
    cells map[string]huntdata.Cell,
    labels, accounts, usedCells map[string]bool,
    validateMeta func(farmEfficiencyTriple) error,
) error {
    if triple.Label == "" {
        return fmt.Errorf("%s triple has an empty label", name)
    }
    if labels[triple.Label] {
        return fmt.Errorf("duplicate %s label %s", name, triple.Label)
    }
    labels[triple.Label] = true
    if err := validateMeta(triple); err != nil {
        return err
    }
    localCells, err := collectFarmMatrixCells(name, triple, cells, accounts)
    if err != nil {
        return err
    }

    return claimFarmMatrixCells(triple.Label, localCells, usedCells)
}

// validateFarmEfficiencyTriples checks the efficiency matrix.
func validateFarmEfficiencyTriples(triples []farmEfficiencyTriple) error {
    return validateFarmMatrix("farm efficiency", triples,
        validateFarmEfficiencyTripleMeta)
}

// validateFarmEfficiencyTripleMeta checks the level, the gear tier and the
// matching gear kit of one triple.
func validateFarmEfficiencyTripleMeta(triple farmEfficiencyTriple) error {
    if triple.Level < 1 || int(triple.Level) > len(elvenFighterVitals) {
        return fmt.Errorf("triple %s has invalid level %d",
            triple.Label, triple.Level)
    }
    if triple.Gear != farmEfficiencyGearTop &&
        triple.Gear != farmEfficiencyGearMid {
        return fmt.Errorf("triple %s has unknown gear %q",
            triple.Label, triple.Gear)
    }

    return validateFarmEfficiencyKit(triple.Gear,
        farmEfficiencyKit(triple.Gear))
}

// collectFarmMatrixCells registers the three accounts of one triple and
// returns its distinct pinned cells after validating every slot cell.
func collectFarmMatrixCells(
    name string, triple farmEfficiencyTriple,
    cells map[string]huntdata.Cell, accounts map[string]bool,
) (map[string]bool, error) {
    localCells := make(map[string]bool, 3)
    partyCell := ""
    for i := range triple.Accounts {
        account := triple.Accounts[i]
        if account == "" {
            return nil, fmt.Errorf("triple %s has an empty account",
                triple.Label)
        }
        if accounts[account] {
            return nil, fmt.Errorf("duplicate %s account %s", name, account)
        }
        accounts[account] = true
        cellID := triple.Cells[i]
        if !triple.Pinned {
            if cellID != "" {
                return nil, fmt.Errorf(triple.Label+
                    " is free but names cell %s", cellID)
            }

            continue
        }
        if cellID == "" {
            return nil, fmt.Errorf("pinned triple %s has an empty cell",
                triple.Label)
        }
        if _, ok := cells[cellID]; !ok {
            return nil, fmt.Errorf("triple %s names unknown cell %s",
                triple.Label, cellID)
        }
        if !triple.Party && localCells[cellID] {
            return nil, fmt.Errorf("solo triple %s repeats cell %s",
                triple.Label, cellID)
        }
        if triple.Party {
            if partyCell != "" && partyCell != cellID {
                return nil, fmt.Errorf("party triple %s names two cells",
                    triple.Label)
            }
            partyCell = cellID
        }
        localCells[cellID] = true
    }

    return localCells, nil
}

// claimFarmMatrixCells registers the pinned cells of one triple and rejects a
// cell another pinned triple already claimed.
func claimFarmMatrixCells(
    label string, localCells, usedCells map[string]bool,
) error {
    for cellID := range localCells {
        if usedCells[cellID] {
            return fmt.Errorf("triple %s shares pinned cell %s",
                label, cellID)
        }
        usedCells[cellID] = true
    }

    return nil
}

// farmEfficiencySlot is one concrete bot launch: the account, the target cell
// (empty for the free triple) and the resolved spawn position.
type farmEfficiencySlot struct {
    Account string
    Cell    string
    X       int32
    Y       int32
    Z       int32
}

// farmMatrixSlots resolves the three spawn positions of one triple: solo
// slots wake on their cell focus, party followers shift +120 on X and Y, and
// the free triple wakes at the neutral elven hunting-ground staging point.
func farmMatrixSlots(
    triple farmEfficiencyTriple, engine *pathfind.Engine,
) ([]farmEfficiencySlot, error) {
    if !triple.Pinned {
        slots := make([]farmEfficiencySlot, 0, len(triple.Accounts))
        for i := range triple.Accounts {
            slots = append(slots, farmEfficiencySlot{
                Account: triple.Accounts[i],
                Cell:    "",
                X:       farmEfficiencyFreeSpotX,
                Y:       farmEfficiencyFreeSpotY,
                Z: fleetSpawnZ(engine, farmEfficiencyFreeSpotX,
                    farmEfficiencyFreeSpotY),
            })
        }

        return slots, nil
    }
    cells := farmEfficiencyCellIndex()
    slots := make([]farmEfficiencySlot, 0, len(triple.Accounts))
    for i := range triple.Accounts {
        cellID := triple.Cells[i]
        cell, ok := cells[cellID]
        if !ok {
            return nil, fmt.Errorf("triple %s names unknown cell %s",
                triple.Label, cellID)
        }
        x, y := cell.FocusX, cell.FocusY
        if triple.Party {
            switch i {
            case 1:
                x += farmEfficiencyCellOffset
            case 2:
                y += farmEfficiencyCellOffset
            }
        }
        slots = append(slots, farmEfficiencySlot{
            Account: triple.Accounts[i],
            Cell:    cellID,
            X:       x,
            Y:       y,
            Z:       fleetSpawnZ(engine, x, y),
        })
    }

    return slots, nil
}

// The elven fighter stat bonuses the server applies to the level vitals:
// CON 36 scales HP and CP by 1.28 and MEN 26 scales MP by 1.3.
const (
    farmEfficiencyConBonus = 1.28
    farmEfficiencyMenBonus = 1.3
)

// farmEfficiencyVitals scales the level gain-table vitals with the server
// stat bonuses: a lower injected current HP would land as a wounded start.
func farmEfficiencyVitals(level int32) (int32, int32, int32) {
    gain := elvenFighterVitals[level-1]

    return int32(math.Round(float64(gain.HP) * farmEfficiencyConBonus)),
        int32(math.Round(float64(gain.MP) * farmEfficiencyMenBonus)),
        int32(math.Round(float64(gain.CP) * farmEfficiencyConBonus))
}

// farmMatrixReset builds the injected start state of one slot: the triple
// level bottom experience, an empty wallet and SP, the supplied gear kit in
// the bag and the stat-scaled vitals of the level (the server recomputes the
// maxima at login, and a lower current HP lands as a wounded start).
func farmMatrixReset(
    slot farmEfficiencySlot, triple farmEfficiencyTriple,
    kit []ResetItem,
) characterReset {
    hp, mp, cp := farmEfficiencyVitals(triple.Level)

    return characterReset{
        Account: slot.Account,
        Char:    slot.Account,
        Level:   triple.Level,
        Exp:     soakExperienceTable[triple.Level-1],
        SP:      0,
        Adena:   0,
        Items:   kit,
        X:       slot.X,
        Y:       slot.Y,
        Z:       slot.Z,
        MaxHP:   hp,
        MaxMP:   mp,
        MaxCP:   cp,
    }
}

// farmEfficiencyReset builds the injected start state of one efficiency slot.
func farmEfficiencyReset(
    slot farmEfficiencySlot, triple farmEfficiencyTriple,
) characterReset {
    return farmMatrixReset(slot, triple, farmEfficiencyKit(triple.Gear))
}

// farmMatrixPartyHub builds the hub of a party triple: one group led by the
// first account with all three accounts listed; solo triples get nil.
func farmMatrixPartyHub(triple farmEfficiencyTriple) *party.Hub {
    if !triple.Party {
        return nil
    }
    members := []string{
        triple.Accounts[0], triple.Accounts[1], triple.Accounts[2],
    }

    return party.NewHub(&party.Config{
        Groups: []party.Group{{
            Leader:      triple.Accounts[0],
            Members:     members,
            GatherFirst: false,
        }},
    })
}

// farmEfficiencyPartyHub builds the party hub of one efficiency triple.
func farmEfficiencyPartyHub(triple farmEfficiencyTriple) *party.Hub {
    return farmMatrixPartyHub(triple)
}

// farmBotSample is one periodic observation of a farm bot.
type farmBotSample struct {
    At         time.Time
    Online     bool
    Dead       bool
    Walking    bool
    Adena      int32
    Kills      int32
    Deaths     int32
    Level      int32
    Exp        int32
    HPPct      float64
    ManaPct    float64
    CellID     string
    WeaponWorn bool
}

// farmBotStats is the per-bot outcome folded from the samples: the earned
// deltas, the final level and wallet, the health and mana extremes, the time
// spent walking, dead or offline and the cell trail.
type farmBotStats struct {
    Account        string   `json:"account"`
    AdenaDelta     int64    `json:"adena_delta"`
    AdenaEnd       int64    `json:"adena_end"`
    Kills          int64    `json:"kills"`
    Deaths         int64    `json:"deaths"`
    Level          int32    `json:"level"`
    ExpDelta       int64    `json:"exp_delta"`
    HPMinPct       float64  `json:"hp_min_pct"`
    HPEndPct       float64  `json:"hp_end_pct"`
    ManaMinPct     float64  `json:"mana_min_pct"`
    ManaEndPct     float64  `json:"mana_end_pct"`
    Dead           bool     `json:"dead"`
    DeadSeconds    float64  `json:"dead_seconds"`
    WalkingSeconds float64  `json:"walking_seconds"`
    OfflineSeconds float64  `json:"offline_seconds"`
    CellsVisited   []string `json:"cells_visited"`
    LastCell       string   `json:"last_cell"`
    WeaponWorn     bool     `json:"weapon_worn"`
}

// farmTripleReport is one ranked row of the JSON report.
type farmTripleReport struct {
    Label               string         `json:"label"`
    Level               int32          `json:"level"`
    Gear                string         `json:"gear"`
    Party               bool           `json:"party"`
    Pinned              bool           `json:"pinned"`
    Accounts            []string       `json:"accounts"`
    TargetCells         []string       `json:"targetCells"`
    CeilingAdenaPerHour float64        `json:"ceilingAdenaPerHour"`
    TotalAdenaDelta     int64          `json:"totalAdenaDelta"`
    AdenaPerHour        float64        `json:"adenaPerHour"`
    AdenaPerHourPerBot  float64        `json:"adenaPerHourPerBot"`
    Kills               int64          `json:"kills"`
    KillsPerHour        float64        `json:"killsPerHour"`
    AdenaPerKill        float64        `json:"adenaPerKill"`
    ExpDelta            int64          `json:"expDelta"`
    ExpPerHour          float64        `json:"expPerHour"`
    Deaths              int64          `json:"deaths"`
    CeilingCapture      float64        `json:"ceilingCapture"`
    Bots                []farmBotStats `json:"bots"`
}

// farmEfficiencyReport is the ranked JSON report artifact.
type farmEfficiencyReport struct {
    GeneratedAt      string             `json:"generatedAt"`
    WindowSeconds    float64            `json:"windowSeconds"`
    RequestedMinutes float64            `json:"requestedMinutes"`
    Triples          []farmTripleReport `json:"triples"`
    Best             string             `json:"best"`
    Target           float64            `json:"target"`
}

// farmEfficiencyBot is the live state of one matrix slot: the triple and slot
// it belongs to, the manager resolving its tracker and the collected samples.
type farmEfficiencyBot struct {
    triple  farmEfficiencyTriple
    slot    farmEfficiencySlot
    manager *Manager
    samples []farmBotSample
}

func (b *farmEfficiencyBot) tracker() *state.Bot {
    return b.manager.registryTracker(b.slot.Account)
}

// farmEfficiencySampleOf reads one sample from the live tracker.
func farmEfficiencySampleOf(
    at time.Time, tracker *state.Bot,
) farmBotSample {
    metrics := tracker.Metrics()
    kind, ok := tracker.SelfWeaponKind()
    var sample farmBotSample
    sample.At = at
    sample.Online = tracker.Status() == state.StatusOnline
    sample.Dead = tracker.SelfDead()
    sample.Walking = tracker.SelfWalking()
    sample.Adena = tracker.InventoryStats().Adena
    sample.Kills = metrics.Kills
    sample.Deaths = metrics.Deaths
    sample.Level = tracker.SelfLevel()
    sample.Exp = tracker.SelfExp()
    sample.HPPct = tracker.SelfHealthPercent()
    sample.ManaPct = tracker.SelfManaPercent()
    sample.CellID = tracker.HuntCell().ID
    sample.WeaponWorn = ok && kind != ""

    return sample
}

// summarizeFarmBot folds one bot's samples into the stats of the report. The
// interval before each sample carries the previous sample's walking, dead and
// offline state.
func summarizeFarmBot(
    account string, samples []farmBotSample,
) farmBotStats {
    var stats farmBotStats
    stats.Account = account
    stats.CellsVisited = make([]string, 0)
    stats.HPMinPct = 100
    stats.ManaMinPct = 100
    if len(samples) == 0 {
        return stats
    }
    first := samples[0]
    last := samples[len(samples)-1]
    stats.AdenaDelta = int64(last.Adena) - int64(first.Adena)
    stats.AdenaEnd = int64(last.Adena)
    stats.Kills = int64(last.Kills) - int64(first.Kills)
    stats.Deaths = int64(last.Deaths) - int64(first.Deaths)
    stats.Level = last.Level
    stats.ExpDelta = int64(last.Exp) - int64(first.Exp)
    stats.HPEndPct = last.HPPct
    stats.ManaEndPct = last.ManaPct
    prev := first
    seenCells := make(map[string]bool)
    for i, sample := range samples {
        if sample.HPPct < stats.HPMinPct {
            stats.HPMinPct = sample.HPPct
        }
        if sample.ManaPct < stats.ManaMinPct {
            stats.ManaMinPct = sample.ManaPct
        }
        if sample.Dead {
            stats.Dead = true
        }
        if sample.WeaponWorn {
            stats.WeaponWorn = true
        }
        if sample.CellID != "" && !seenCells[sample.CellID] {
            seenCells[sample.CellID] = true
            stats.CellsVisited = append(stats.CellsVisited, sample.CellID)
        }
        if sample.CellID != "" {
            stats.LastCell = sample.CellID
        }
        if i > 0 {
            addFarmSampleInterval(&stats, prev,
                sample.At.Sub(prev.At).Seconds())
        }
        prev = sample
    }

    return stats
}

// addFarmSampleInterval adds one sample gap to the walking, dead and
// offline seconds of the previous sample's state.
func addFarmSampleInterval(
    stats *farmBotStats, prev farmBotSample, dt float64,
) {
    if dt <= 0 {
        return
    }
    if prev.Dead {
        stats.DeadSeconds += dt
    }
    if prev.Walking {
        stats.WalkingSeconds += dt
    }
    if !prev.Online {
        stats.OfflineSeconds += dt
    }
}

// farmEfficiencyTargetCells answers the distinct target cells of one triple:
// the three solo cells, the one shared party cell or none for the free triple.
func farmEfficiencyTargetCells(
    triple farmEfficiencyTriple,
) []string {
    cells := make([]string, 0, len(triple.Cells))
    if !triple.Pinned {
        return cells
    }
    seen := make(map[string]bool, len(triple.Cells))
    for _, cellID := range triple.Cells {
        if cellID == "" || seen[cellID] {
            continue
        }
        seen[cellID] = true
        cells = append(cells, cellID)
    }

    return cells
}

// farmEfficiencyCeilingAdenaPerHour answers the theoretical adena ceiling of
// one triple: the distinct cell species adena per respawn cycle at 3600 s per
// hour; the free triple has no pinned ceiling and answers zero.
func farmEfficiencyCeilingAdenaPerHour(
    triple farmEfficiencyTriple,
) float64 {
    if !triple.Pinned {
        return 0
    }
    cells := farmEfficiencyCellIndex()
    total := 0.0
    for _, cellID := range farmEfficiencyTargetCells(triple) {
        cell, ok := cells[cellID]
        if !ok {
            continue
        }
        spawnAdena := 0.0
        for _, mob := range cell.Mobs {
            combat, ok := npcdata.NPCCombatProfile(mob.TemplateID)
            if !ok {
                continue
            }
            spawnAdena += combat.Adena * float64(mob.Count)
        }
        avgRespawn := float64(cell.RespawnMin+cell.RespawnMax) / 2
        if avgRespawn <= 0 {
            continue
        }
        total += spawnAdena * 3600 / avgRespawn
    }

    return total
}

// summarizeFarmTriple aggregates the three bot stats into the report row; the
// hourly rates use the actual sampled window.
func summarizeFarmTriple(
    triple farmEfficiencyTriple, bots []farmBotStats,
    window time.Duration,
) farmTripleReport {
    var report farmTripleReport
    report.Label = triple.Label
    report.Level = triple.Level
    report.Gear = triple.Gear
    report.Party = triple.Party
    report.Pinned = triple.Pinned
    report.Accounts = []string{
        triple.Accounts[0], triple.Accounts[1], triple.Accounts[2],
    }
    report.TargetCells = farmEfficiencyTargetCells(triple)
    report.CeilingAdenaPerHour =
        farmEfficiencyCeilingAdenaPerHour(triple)
    report.Bots = append([]farmBotStats(nil), bots...)
    for _, bot := range bots {
        report.TotalAdenaDelta += bot.AdenaDelta
        report.Kills += bot.Kills
        report.Deaths += bot.Deaths
        report.ExpDelta += bot.ExpDelta
    }
    hours := window.Hours()
    if hours > 0 {
        report.AdenaPerHour =
            float64(report.TotalAdenaDelta) / hours
        report.KillsPerHour = float64(report.Kills) / hours
        report.ExpPerHour = float64(report.ExpDelta) / hours
        if len(bots) > 0 {
            report.AdenaPerHourPerBot =
                report.AdenaPerHour / float64(len(bots))
        }
    }
    if report.Kills > 0 {
        report.AdenaPerKill =
            float64(report.TotalAdenaDelta) / float64(report.Kills)
    }
    if report.CeilingAdenaPerHour > 0 {
        report.CeilingCapture =
            report.AdenaPerHour / report.CeilingAdenaPerHour
    }

    return report
}

// rankFarmTriples orders the triple reports by joint adena per hour
// descending, breaking ties by label ascending.
func rankFarmTriples(
    reports []farmTripleReport,
) []farmTripleReport {
    ranked := append([]farmTripleReport(nil), reports...)
    sort.SliceStable(ranked, func(i, j int) bool {
        if ranked[i].AdenaPerHour != ranked[j].AdenaPerHour {
            return ranked[i].AdenaPerHour > ranked[j].AdenaPerHour
        }

        return ranked[i].Label < ranked[j].Label
    })

    return ranked
}

// farmEfficiencyReportPath is the JSON artifact path of one run.
func farmEfficiencyReportPath(now time.Time) string {
    return filepath.Join(metricsDir(),
        fmt.Sprintf("farm-efficiency-%s.json",
            now.Format("20060102-150405")))
}

// writeFarmReport marshals and writes a ranked farm JSON report.
func writeFarmReport(path string, report any) error {
    payload, err := json.MarshalIndent(report, "", "  ")
    if err != nil {
        return fmt.Errorf("marshal farm report: %w", err)
    }
    payload = append(payload, '\n')
    if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
        return fmt.Errorf("create farm report dir: %w", err)
    }
    file, err := os.OpenFile(path,
        os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
    if err != nil {
        return fmt.Errorf("open farm report: %w", err)
    }
    defer func() {
        _ = file.Close()
    }()
    if _, err := file.Write(payload); err != nil {
        return fmt.Errorf("write farm report: %w", err)
    }

    return nil
}

// writeFarmEfficiencyReport writes the efficiency JSON report.
func writeFarmEfficiencyReport(
    report farmEfficiencyReport, path string,
) error {
    return writeFarmReport(path, report)
}

// farmMatrixPlan is the shared plan of one farm matrix scenario: the triple
// table, the kit lookup, the launch stagger and the delevel farm level.
type farmMatrixPlan struct {
    Prefix        string
    Triples       []farmEfficiencyTriple
    Kit           func(gear string) []ResetItem
    Stagger       time.Duration
    EnsurePause   time.Duration
    OnlineWait    time.Duration
    FarmLevel     int32
    SamplePeriod  time.Duration
    ShutdownGrace time.Duration
}

// ensureGap answers the pause between two character ensures of the plan.
func (p farmMatrixPlan) ensureGap() time.Duration {
    if p.EnsurePause > 0 {
        return p.EnsurePause
    }

    return ensurePause
}

// onlineDeadline answers the world entry wait of the plan.
func (p farmMatrixPlan) onlineDeadline() time.Duration {
    if p.OnlineWait > 0 {
        return p.OnlineWait
    }

    return onlineWait
}

// prepareFarmMatrix resolves every slot, creates the missing temp characters,
// logs the wake lines, injects all resets and returns the bots in matrix
// order.
func prepareFarmMatrix(
    m *Manager, test *Test, plan farmMatrixPlan,
) ([]*farmEfficiencyBot, error) {
    allSlots := make([][]farmEfficiencySlot, 0, len(plan.Triples))
    for _, triple := range plan.Triples {
        slots, err := farmMatrixSlots(triple, m.engine)
        if err != nil {
            return nil, err
        }
        allSlots = append(allSlots, slots)
    }
    resets := make([]characterReset, 0, len(plan.Triples)*3)
    for i, triple := range plan.Triples {
        for _, slot := range allSlots[i] {
            if err := m.ensureCharacter(slot.Account, slot.Account,
                slot.Account, test.appendLog); err != nil {
                return nil, fmt.Errorf("ensure character %s: %w",
                    slot.Account, err)
            }
            time.Sleep(plan.ensureGap())
            test.appendLog(fmt.Sprintf("%s: slot %s wakes on %s at"+
                " (%d, %d, %d)", plan.Prefix, slot.Account,
                farmMatrixSlotLabel(slot), slot.X, slot.Y, slot.Z))
            resets = append(resets, farmMatrixReset(slot, triple,
                plan.Kit(triple.Gear)))
        }
    }
    for _, reset := range resets {
        if err := m.injectReset(reset, test); err != nil {
            return nil, fmt.Errorf("inject start state %s: %w",
                reset.Account, err)
        }
    }
    time.Sleep(plan.ensureGap())
    bots := make([]*farmEfficiencyBot, 0, len(resets))
    for i, triple := range plan.Triples {
        for _, slot := range allSlots[i] {
            bots = append(bots, &farmEfficiencyBot{
                triple:  triple,
                slot:    slot,
                manager: m,
                samples: make([]farmBotSample, 0, 256),
            })
        }
    }

    return bots, nil
}

// farmMatrixSlotLabel names the target ground of one slot in the log.
func farmMatrixSlotLabel(slot farmEfficiencySlot) string {
    if slot.Cell == "" {
        return "free"
    }

    return slot.Cell
}

// launchFarmMatrix starts the supervised melee sessions staggered by the plan:
// pinned slots lock their cell (and farm level when set) and party slots join
// the shared hub of their triple; the default loop profile is the fighter.
func launchFarmMatrix(
    ctx context.Context, m *Manager, test *Test,
    bots []*farmEfficiencyBot, plan farmMatrixPlan,
) {
    hubs := make(map[string]*party.Hub, len(plan.Triples))
    for _, triple := range plan.Triples {
        if hub := farmMatrixPartyHub(triple); hub != nil {
            hubs[triple.Label] = hub
        }
    }
    for i, bot := range bots {
        m.ensureFleetTracker(bot.slot.Account)
        triple := bot.triple
        slot := bot.slot
        hub := hubs[triple.Label]
        hook := func(loop *hunt.Loop) {
            if triple.Pinned {
                loop.SetCellPin(slot.Cell)
                if plan.FarmLevel > 0 {
                    loop.SetFarmLevel(plan.FarmLevel)
                }
            }
            if hub != nil {
                loop.SetParty(hub, slot.Account)
            }
        }
        go m.runSessionSupervised(ctx, slot.Account, slot.Account,
            slot.Account, m.proxy, test.appendLog, hook)
        if i+1 < len(bots) {
            time.Sleep(plan.Stagger)
        }
    }
}

// waitFarmMatrixOnline waits until every tracker entered the world and
// updates the online check with the full count.
func waitFarmMatrixOnline(
    ctx context.Context, bots []*farmEfficiencyBot, test *Test,
    period time.Duration, wait time.Duration,
) error {
    if wait <= 0 {
        wait = onlineWait
    }
    deadline := time.Now().Add(wait)
    entered := make([]bool, len(bots))
    count := 0
    for {
        if ctx.Err() != nil {
            return fmt.Errorf("cancelled: %w", ctx.Err())
        }
        for i, bot := range bots {
            if entered[i] {
                continue
            }
            if bot.tracker().Status() == state.StatusOnline {
                entered[i] = true
                count++
            }
        }
        detail := fmt.Sprintf("%d of %d bots entered the world",
            count, len(bots))
        if count == len(bots) {
            test.updateCheck(checkOnline, true, detail)

            return nil
        }
        test.updateCheck(checkOnline, false, detail)
        if time.Now().After(deadline) {
            return fmt.Errorf("only %s within %s", detail, wait)
        }
        select {
        case <-ctx.Done():
            return fmt.Errorf("cancelled: %w", ctx.Err())
        case <-time.After(period):
        }
    }
}

// sampleFarmMatrix samples every bot once per period through the window,
// including one sample at the start and one at the deadline.
func sampleFarmMatrix(
    ctx context.Context, bots []*farmEfficiencyBot,
    deadline time.Time, period time.Duration,
) {
    for {
        at := time.Now()
        for _, bot := range bots {
            bot.samples = append(bot.samples,
                farmEfficiencySampleOf(at, bot.tracker()))
        }
        if ctx.Err() != nil || !at.Before(deadline) {
            return
        }
        wait := period
        if remain := time.Until(deadline); remain < wait {
            wait = remain
        }
        select {
        case <-ctx.Done():
            return
        case <-time.After(wait):
        }
    }
}

// joinFarmMatrix waits bounded by the shutdown grace for every tracker to
// leave the online state.
func joinFarmMatrix(
    bots []*farmEfficiencyBot, grace, period time.Duration,
) {
    deadline := time.Now().Add(grace)
    for time.Now().Before(deadline) {
        allIdle := true
        for _, bot := range bots {
            if bot.tracker().Status() == state.StatusOnline {
                allIdle = false

                break
            }
        }
        if allIdle {
            return
        }
        time.Sleep(period)
    }
}

// farmEfficiencyTripleReport builds the report row of one triple from the
// matching bots in matrix order.
func farmEfficiencyTripleReport(
    triple farmEfficiencyTriple, bots []*farmEfficiencyBot,
    window time.Duration,
) farmTripleReport {
    stats := make([]farmBotStats, 0, len(triple.Accounts))
    for _, bot := range bots {
        if bot.triple.Label != triple.Label {
            continue
        }
        stats = append(stats,
            summarizeFarmBot(bot.slot.Account, bot.samples))
    }

    return summarizeFarmTriple(triple, stats, window)
}

// applyFarmChecks updates the four measurement checks from the ranked reports
// and returns the failed check descriptions in check order; target is the
// hourly adena floor the best triple must reach and minNum/minDen is the
// scoring-triple fraction the matrix must reach.
func applyFarmChecks(
    test *Test, ranked []farmTripleReport, window, ran time.Duration,
    target float64, minNum int, minDen int,
) []string {
    var broken []string
    windowOK := ran >= window*9/10
    windowDetail := fmt.Sprintf("%s of %s sampled",
        ran.Round(time.Second), window.Round(time.Second))
    test.updateCheck(checkFarmWindow, windowOK, windowDetail)
    if !windowOK {
        broken = append(broken,
            checkFarmWindow+" ("+windowDetail+")")
    }
    total, armed, killers, scoringTriples := 0, 0, 0, 0
    for _, report := range ranked {
        tripleKills := int64(0)
        for _, bot := range report.Bots {
            total++
            if bot.WeaponWorn {
                armed++
            }
            if bot.Kills >= 1 {
                killers++
            }
            tripleKills += bot.Kills
        }
        if tripleKills >= 1 {
            scoringTriples++
        }
    }
    armedOK := total > 0 && armed == total
    armedDetail := fmt.Sprintf("%d of %d bots wore a melee weapon",
        armed, total)
    test.updateCheck(checkFarmArmed, armedOK, armedDetail)
    if !armedOK {
        broken = append(broken,
            checkFarmArmed+" ("+armedDetail+")")
    }
    needTriples := (len(ranked)*minNum + minDen - 1) / minDen
    killsOK := len(ranked) > 0 && scoringTriples >= needTriples
    killsDetail := fmt.Sprintf(
        "%d of %d triples scored a kill (%d of %d bots)",
        scoringTriples, len(ranked), killers, total)
    test.updateCheck(checkFarmKills, killsOK, killsDetail)
    if !killsOK {
        broken = append(broken,
            checkFarmKills+" ("+killsDetail+")")
    }
    bestLabel, bestRate := farmBestTriple(ranked)
    targetOK := bestRate >= target
    targetDetail := fmt.Sprintf("best %s at %.0f adena/hour"+
        " (target %.0f)", bestLabel, bestRate, target)
    test.updateCheck(checkFarmTarget, targetOK, targetDetail)
    if !targetOK {
        broken = append(broken,
            checkFarmTarget+" ("+targetDetail+")")
    }

    return broken
}

// applyFarmEfficiencyChecks updates the efficiency checks.
func applyFarmEfficiencyChecks(
    test *Test, ranked []farmTripleReport, window, ran time.Duration,
) []string {
    return applyFarmChecks(test, ranked, window, ran,
        farmEfficiencyTargetAdenaPerHour, 1, 1)
}

// farmBestTriple returns the label and hourly rate of the best ranked triple.
func farmBestTriple(ranked []farmTripleReport) (string, float64) {
    if len(ranked) == 0 {
        return "", 0
    }

    return ranked[0].Label, ranked[0].AdenaPerHour
}

// logFarmIdleBots names the bots of one triple that scored no kill in the
// window, so a single idle slot stays visible without failing the run.
func logFarmIdleBots(test *Test, prefix string, report farmTripleReport) {
    for _, bot := range report.Bots {
        if bot.Kills > 0 {
            continue
        }
        test.appendLog(fmt.Sprintf("%s: %s (%s)"+
            " scored no kill, last cell %s", prefix, bot.Account,
            report.Label, bot.LastCell))
    }
}

// logFarmEfficiencyIdleBots logs the idle bots of the efficiency scenario.
func logFarmEfficiencyIdleBots(test *Test, report farmTripleReport) {
    logFarmIdleBots(test, "farm-efficiency", report)
}

// farmVerdictError answers nil when every check held and names the failed
// checks otherwise.
func farmVerdictError(name string, broken []string) error {
    if len(broken) == 0 {
        return nil
    }

    return errors.New("farm " + name + " failed: " +
        strings.Join(broken, "; "))
}

// farmEfficiencyVerdictError answers the efficiency verdict error.
func farmEfficiencyVerdictError(broken []string) error {
    return farmVerdictError("efficiency", broken)
}

// farmTripleLine renders one triple summary row for the log.
func farmTripleLine(prefix string, report farmTripleReport) string {
    return fmt.Sprintf("%s: %s l%d %s party=%t"+
        " pinned=%t - %.0f adena/h (bot %.0f), %d kills, %d deaths,"+
        " %.0f exp/h, ceiling %.0f (capture %.1f%%)",
        prefix, report.Label, report.Level, report.Gear, report.Party,
        report.Pinned, report.AdenaPerHour, report.AdenaPerHourPerBot,
        report.Kills, report.Deaths, report.ExpPerHour,
        report.CeilingAdenaPerHour, report.CeilingCapture*100)
}

// logFarmRankedReports logs the ranked summary rows and the idle bots.
func logFarmRankedReports(
    test *Test, prefix string, ranked []farmTripleReport,
) {
    for i, report := range ranked {
        test.appendLog(fmt.Sprintf("%s: #%d %s", prefix, i+1,
            farmTripleLine(prefix, report)))
        logFarmIdleBots(test, prefix, report)
    }
}

// finalizeFarmEfficiency builds the ranked report, updates the checks, writes
// the JSON artifact, logs the summaries, best row and report path and answers
// the verdict.
func finalizeFarmEfficiency(
    test *Test, bots []*farmEfficiencyBot, window, ran time.Duration,
) error {
    reports := make([]farmTripleReport, 0,
        len(farmEfficiencyTriples))
    for _, triple := range farmEfficiencyTriples {
        reports = append(reports,
            farmEfficiencyTripleReport(triple, bots, ran))
    }
    ranked := rankFarmTriples(reports)
    logFarmRankedReports(test, "farm-efficiency", ranked)
    best, _ := farmBestTriple(ranked)
    var report farmEfficiencyReport
    report.GeneratedAt = time.Now().UTC().Format(time.RFC3339)
    report.WindowSeconds = ran.Seconds()
    report.RequestedMinutes = window.Minutes()
    report.Triples = ranked
    report.Best = best
    report.Target = farmEfficiencyTargetAdenaPerHour
    broken := applyFarmEfficiencyChecks(test, ranked, window, ran)
    path := farmEfficiencyReportPath(time.Now())
    if err := writeFarmEfficiencyReport(report, path); err != nil {
        test.appendLog("farm-efficiency: the JSON report failed: " +
            err.Error())
        broken = append(broken, "report ("+err.Error()+")")
    } else {
        test.appendLog("farm-efficiency: JSON report " + path)
    }
    if len(ranked) > 0 {
        test.appendLog(fmt.Sprintf("farm-efficiency: best %s at"+
            " %.0f adena/hour (target %.0f)", ranked[0].Label,
            ranked[0].AdenaPerHour,
            farmEfficiencyTargetAdenaPerHour))
    }

    return farmEfficiencyVerdictError(broken)
}

// farmMatrixScenarioSpec is one scenario run over a farm matrix plan.
type farmMatrixScenarioSpec struct {
    Plan     farmMatrixPlan
    Checks   func() []Check
    Validate func() error
    Duration func() time.Duration
    Finalize func(*Test, []*farmEfficiencyBot, time.Duration,
        time.Duration) error
}

// runFarmMatrixScenario resets the temp characters, launches the staggered
// sessions, waits for every entry, samples the shared window and answers the
// finalize verdict.
func runFarmMatrixScenario(
    ctx context.Context, m *Manager, t *Test,
    spec farmMatrixScenarioSpec,
) error {
    test := t
    test.setChecks(spec.Checks())
    if err := spec.Validate(); err != nil {
        return err
    }
    bots, err := prepareFarmMatrix(m, test, spec.Plan)
    if err != nil {
        return err
    }
    sessionCtx, cancelSession := context.WithCancel(ctx)
    defer cancelSession()
    launchFarmMatrix(sessionCtx, m, test, bots, spec.Plan)
    if err := waitFarmMatrixOnline(ctx, bots, test,
        spec.Plan.SamplePeriod, spec.Plan.onlineDeadline()); err != nil {
        cancelSession()
        joinFarmMatrix(bots, spec.Plan.ShutdownGrace,
            spec.Plan.SamplePeriod)

        return fmt.Errorf("world entry: %w", err)
    }
    window := spec.Duration()
    test.appendLog(fmt.Sprintf("%s: all %d bots are online, the %s"+
        " window is running", spec.Plan.Prefix, len(bots), window))
    windowStart := time.Now()
    deadline := windowStart.Add(window)
    sampleFarmMatrix(ctx, bots, deadline, spec.Plan.SamplePeriod)
    ran := time.Since(windowStart)
    cancelSession()
    joinFarmMatrix(bots, spec.Plan.ShutdownGrace, spec.Plan.SamplePeriod)

    return spec.Finalize(test, bots, window, ran)
}

// farmEfficiencyPlan returns the efficiency scenario plan.
func farmEfficiencyPlan() farmMatrixPlan {
    return farmMatrixPlan{
        Prefix:        "farm-efficiency",
        Triples:       farmEfficiencyTriples,
        Kit:           farmEfficiencyKit,
        Stagger:       farmEfficiencyStagger,
        EnsurePause:   ensurePause,
        OnlineWait:    onlineWait,
        FarmLevel:     0,
        SamplePeriod:  farmEfficiencySamplePeriod,
        ShutdownGrace: farmEfficiencyShutdownGrace,
    }
}

// farmEfficiencyScenario runs the 24 bot matrix: resets every temp character,
// launches the staggered sessions, waits for all 24 entries, samples the shared
// window, writes the ranked JSON report and answers the five-check verdict.
func farmEfficiencyScenario(
    ctx context.Context, m *Manager, t *Test,
) error {
    return runFarmMatrixScenario(ctx, m, t, farmMatrixScenarioSpec{
        Plan:   farmEfficiencyPlan(),
        Checks: farmEfficiencyChecks,
        Validate: func() error {
            return validateFarmEfficiencyTriples(farmEfficiencyTriples)
        },
        Duration: farmEfficiencyDuration,
        Finalize: finalizeFarmEfficiency,
    })
}
