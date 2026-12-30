// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "context"
    "fmt"
    "os"
    "path/filepath"
    "strconv"
    "time"

    "github.com/melg8/swarm/internal/swarm/party"
)

// The level 20 D-grade acceptance matrix: 90 elven fighters as 30 triples
// (accounts temp144 through temp233) compare existing elven cells, solo and
// party play, a shield kit and a two-hander kit, and two free triples over
// one shared window. The ranked JSON report lands under runs/.

const (
    // farmLevel20ScenarioID is the scenario registry id.
    farmLevel20ScenarioID = "farm-level20-dgrade"
    // farmLevel20Level is the character level of the whole matrix.
    farmLevel20Level = int32(20)
    // farmLevel20DefaultMinutes is the default measurement window.
    farmLevel20DefaultMinutes = 3.0
    // farmLevel20BaselineAdenaPerHour is the live 23.29 h baseline of the
    // three default level 18 bots (1,111,238 adena / 23.2917 h).
    farmLevel20BaselineAdenaPerHour = 47709.7
    // farmLevel20Stagger spaces the 90 session launches.
    farmLevel20Stagger = 2 * time.Second
    // farmLevel20SamplePeriod is the per-bot telemetry cadence.
    farmLevel20SamplePeriod = time.Second
    // farmLevel20ShutdownGrace bounds the cancel and join teardown.
    farmLevel20ShutdownGrace = 60 * time.Second
    // farmLevel20StartupBudget bounds the 90 character ensures, the reset
    // injection and the staggered session launch.
    farmLevel20StartupBudget = 720 * time.Second
    // farmLevel20GearShield and farmLevel20GearTwohander name the kits.
    farmLevel20GearShield    = "shield"
    farmLevel20GearTwohander = "twohander"
    // farmLevel20ShieldKitRows is one weapon, one shield, ten armor and
    // jewelry pieces and the potion stack.
    farmLevel20ShieldKitRows = 13
    // farmLevel20TwohanderKitRows is one two-handed weapon, ten armor and
    // jewelry pieces and the potion stack.
    farmLevel20TwohanderKitRows = 12
)

// farmLevel20PartyCells repeats the shared party cell across three slots.
func farmLevel20PartyCells(cell string) [3]string {
    return [3]string{cell, cell, cell}
}

// farmLevel20Triples is the exact matrix order: four solo shield band groups,
// four solo two-hander groups, eight party shield triples, four party
// two-hander triples and the two free triples. Party triples repeat their one
// cell for all three slots; free triples stage in the hunting grounds and pick
// their cells themselves.
var farmLevel20Triples = []farmEfficiencyTriple{
    {
        Label: "solo-shield-high-a", Level: 20,
        Gear: farmLevel20GearShield, Party: false, Pinned: true,
        Accounts: [3]string{"temp144", "temp145", "temp146"},
        Cells: [3]string{
            "elven-hex-225", "elven-hex-164", "elven-hex-165",
        },
    },
    {
        Label: "solo-shield-high-b", Level: 20,
        Gear: farmLevel20GearShield, Party: false, Pinned: true,
        Accounts: [3]string{"temp147", "temp148", "temp149"},
        Cells: [3]string{
            "elven-hex-168", "elven-hex-209", "elven-hex-217",
        },
    },
    {
        Label: "solo-shield-high-c", Level: 20,
        Gear: farmLevel20GearShield, Party: false, Pinned: true,
        Accounts: [3]string{"temp150", "temp151", "temp152"},
        Cells: [3]string{
            "elven-hex-190", "elven-hex-193", "elven-hex-288",
        },
    },
    {
        Label: "solo-shield-high-d", Level: 20,
        Gear: farmLevel20GearShield, Party: false, Pinned: true,
        Accounts: [3]string{"temp153", "temp154", "temp155"},
        Cells: [3]string{
            "elven-hex-292", "elven-hex-250", "elven-hex-242",
        },
    },
    {
        Label: "solo-shield-mid-a", Level: 20,
        Gear: farmLevel20GearShield, Party: false, Pinned: true,
        Accounts: [3]string{"temp156", "temp157", "temp158"},
        Cells: [3]string{
            "elven-hex-229", "elven-hex-227", "elven-hex-228",
        },
    },
    {
        Label: "solo-shield-mid-b", Level: 20,
        Gear: farmLevel20GearShield, Party: false, Pinned: true,
        Accounts: [3]string{"temp159", "temp160", "temp161"},
        Cells: [3]string{
            "elven-hex-192", "elven-hex-180", "elven-hex-179",
        },
    },
    {
        Label: "solo-shield-mid-c", Level: 20,
        Gear: farmLevel20GearShield, Party: false, Pinned: true,
        Accounts: [3]string{"temp162", "temp163", "temp164"},
        Cells: [3]string{
            "elven-hex-302", "elven-hex-175", "elven-hex-174",
        },
    },
    {
        Label: "solo-shield-mid-d", Level: 20,
        Gear: farmLevel20GearShield, Party: false, Pinned: true,
        Accounts: [3]string{"temp165", "temp166", "temp167"},
        Cells: [3]string{
            "elven-hex-276", "elven-hex-279", "elven-hex-280",
        },
    },
    {
        Label: "solo-shield-low-a", Level: 20,
        Gear: farmLevel20GearShield, Party: false, Pinned: true,
        Accounts: [3]string{"temp168", "temp169", "temp170"},
        Cells: [3]string{
            "elven-hex-249", "elven-hex-251", "elven-hex-253",
        },
    },
    {
        Label: "solo-shield-low-b", Level: 20,
        Gear: farmLevel20GearShield, Party: false, Pinned: true,
        Accounts: [3]string{"temp171", "temp172", "temp173"},
        Cells: [3]string{
            "elven-hex-236", "elven-hex-241", "elven-hex-243",
        },
    },
    {
        Label: "solo-shield-low-c", Level: 20,
        Gear: farmLevel20GearShield, Party: false, Pinned: true,
        Accounts: [3]string{"temp174", "temp175", "temp176"},
        Cells: [3]string{
            "elven-hex-207", "elven-hex-210", "elven-hex-211",
        },
    },
    {
        Label: "solo-shield-low-d", Level: 20,
        Gear: farmLevel20GearShield, Party: false, Pinned: true,
        Accounts: [3]string{"temp177", "temp178", "temp179"},
        Cells: [3]string{
            "elven-hex-214", "elven-hex-215", "elven-hex-216",
        },
    },
    {
        Label: "solo-2h-high-a", Level: 20,
        Gear: farmLevel20GearTwohander, Party: false, Pinned: true,
        Accounts: [3]string{"temp180", "temp181", "temp182"},
        Cells: [3]string{
            "elven-hex-281", "elven-hex-282", "elven-hex-283",
        },
    },
    {
        Label: "solo-2h-high-b", Level: 20,
        Gear: farmLevel20GearTwohander, Party: false, Pinned: true,
        Accounts: [3]string{"temp183", "temp184", "temp185"},
        Cells: [3]string{
            "elven-hex-285", "elven-hex-287", "elven-hex-255",
        },
    },
    {
        Label: "solo-2h-mid-a", Level: 20,
        Gear: farmLevel20GearTwohander, Party: false, Pinned: true,
        Accounts: [3]string{"temp186", "temp187", "temp188"},
        Cells: [3]string{
            "elven-hex-258", "elven-hex-259", "elven-hex-260",
        },
    },
    {
        Label: "solo-2h-mid-b", Level: 20,
        Gear: farmLevel20GearTwohander, Party: false, Pinned: true,
        Accounts: [3]string{"temp189", "temp190", "temp191"},
        Cells: [3]string{
            "elven-hex-237", "elven-hex-239", "elven-hex-240",
        },
    },
    {
        Label: "party-shield-high-a", Level: 20,
        Gear: farmLevel20GearShield, Party: true, Pinned: true,
        Accounts: [3]string{"temp192", "temp193", "temp194"},
        Cells:    farmLevel20PartyCells("elven-hex-256"),
    },
    {
        Label: "party-shield-high-b", Level: 20,
        Gear: farmLevel20GearShield, Party: true, Pinned: true,
        Accounts: [3]string{"temp195", "temp196", "temp197"},
        Cells:    farmLevel20PartyCells("elven-hex-226"),
    },
    {
        Label: "party-shield-high-c", Level: 20,
        Gear: farmLevel20GearShield, Party: true, Pinned: true,
        Accounts: [3]string{"temp198", "temp199", "temp200"},
        Cells:    farmLevel20PartyCells("elven-hex-277"),
    },
    {
        Label: "party-shield-high-d", Level: 20,
        Gear: farmLevel20GearShield, Party: true, Pinned: true,
        Accounts: [3]string{"temp201", "temp202", "temp203"},
        Cells:    farmLevel20PartyCells("elven-hex-254"),
    },
    {
        Label: "party-shield-high-e", Level: 20,
        Gear: farmLevel20GearShield, Party: true, Pinned: true,
        Accounts: [3]string{"temp204", "temp205", "temp206"},
        Cells:    farmLevel20PartyCells(farmEfficiencyL18PartyCell),
    },
    {
        Label: "party-shield-high-f", Level: 20,
        Gear: farmLevel20GearShield, Party: true, Pinned: true,
        Accounts: [3]string{"temp207", "temp208", "temp209"},
        Cells:    farmLevel20PartyCells("elven-hex-238"),
    },
    {
        Label: "party-shield-mid-a", Level: 20,
        Gear: farmLevel20GearShield, Party: true, Pinned: true,
        Accounts: [3]string{"temp210", "temp211", "temp212"},
        Cells:    farmLevel20PartyCells("elven-hex-261"),
    },
    {
        Label: "party-shield-mid-b", Level: 20,
        Gear: farmLevel20GearShield, Party: true, Pinned: true,
        Accounts: [3]string{"temp213", "temp214", "temp215"},
        Cells:    farmLevel20PartyCells("elven-hex-262"),
    },
    {
        Label: "party-2h-mid-a", Level: 20,
        Gear: farmLevel20GearTwohander, Party: true, Pinned: true,
        Accounts: [3]string{"temp216", "temp217", "temp218"},
        Cells:    farmLevel20PartyCells("elven-hex-263"),
    },
    {
        Label: "party-2h-mid-b", Level: 20,
        Gear: farmLevel20GearTwohander, Party: true, Pinned: true,
        Accounts: [3]string{"temp219", "temp220", "temp221"},
        Cells:    farmLevel20PartyCells("elven-hex-264"),
    },
    {
        Label: "party-2h-low-a", Level: 20,
        Gear: farmLevel20GearTwohander, Party: true, Pinned: true,
        Accounts: [3]string{"temp222", "temp223", "temp224"},
        Cells:    farmLevel20PartyCells("elven-hex-244"),
    },
    {
        Label: "party-2h-low-b", Level: 20,
        Gear: farmLevel20GearTwohander, Party: true, Pinned: true,
        Accounts: [3]string{"temp225", "temp226", "temp227"},
        Cells:    farmLevel20PartyCells("elven-hex-230"),
    },
    {
        Label: "free-shield", Level: 20,
        Gear: farmLevel20GearShield, Party: false, Pinned: false,
        Accounts: [3]string{"temp228", "temp229", "temp230"},
        Cells:    [3]string{"", "", ""},
    },
    {
        Label: "free-2h", Level: 20,
        Gear: farmLevel20GearTwohander, Party: false, Pinned: false,
        Accounts: [3]string{"temp231", "temp232", "temp233"},
        Cells:    [3]string{"", "", ""},
    },
}

// farmLevel20ShieldKit is the D-grade Giran-buyable sword and shield kit:
// Sword of Revolution, Kite Shield, the Brigandine armor set, two Omen
// Beast's Eye Earrings, two Mithril Rings, Necklace of Darkness and the
// potion stack. The jewelry rides as separate rows because C1 jewelry is
// not stackable.
var farmLevel20ShieldKit = []ResetItem{
    {ItemID: 129, Count: 1},  // Sword of Revolution (rhand)
    {ItemID: 629, Count: 1},  // Kite Shield (lhand)
    {ItemID: 352, Count: 1},  // Brigandine Tunic
    {ItemID: 2378, Count: 1}, // Brigandine Gaiters
    {ItemID: 47, Count: 1},   // Helmet
    {ItemID: 606, Count: 1},  // Rip Gauntlets
    {ItemID: 1124, Count: 1}, // Boots of Power
    {ItemID: 851, Count: 1},  // Omen Beast's Eye Earring
    {ItemID: 851, Count: 1},  // Omen Beast's Eye Earring
    {ItemID: 882, Count: 1},  // Mithril Ring
    {ItemID: 882, Count: 1},  // Mithril Ring
    {ItemID: 914, Count: 1},  // Necklace of Darkness
    {ItemID: farmEfficiencyPotionID, Count: farmEfficiencyPotionCount},
}

// farmLevel20TwohanderKit is the D-grade Giran-buyable two-handed kit:
// Two-Handed Sword, the Brigandine armor set, the same jewelry and the
// potion stack, with no shield.
var farmLevel20TwohanderKit = []ResetItem{
    {ItemID: 124, Count: 1},  // Two-Handed Sword (lrhand)
    {ItemID: 352, Count: 1},  // Brigandine Tunic
    {ItemID: 2378, Count: 1}, // Brigandine Gaiters
    {ItemID: 47, Count: 1},   // Helmet
    {ItemID: 606, Count: 1},  // Rip Gauntlets
    {ItemID: 1124, Count: 1}, // Boots of Power
    {ItemID: 851, Count: 1},  // Omen Beast's Eye Earring
    {ItemID: 851, Count: 1},  // Omen Beast's Eye Earring
    {ItemID: 882, Count: 1},  // Mithril Ring
    {ItemID: 882, Count: 1},  // Mithril Ring
    {ItemID: 914, Count: 1},  // Necklace of Darkness
    {ItemID: farmEfficiencyPotionID, Count: farmEfficiencyPotionCount},
}

// farmLevel20Duration reads SWARM_FARM_LEVEL20_MINUTES: a positive float
// overrides the default three minute window.
func farmLevel20Duration() time.Duration {
    minutes := farmLevel20DefaultMinutes
    if raw := os.Getenv("SWARM_FARM_LEVEL20_MINUTES"); raw != "" {
        if parsed, err := strconv.ParseFloat(raw, 64); err == nil &&
            parsed > 0 {
            minutes = parsed
        }
    }

    return time.Duration(minutes * float64(time.Minute))
}

// farmLevel20Timeout computes the scenario bound: the window plus the
// startup budget, the world entry wait and the shutdown grace.
func farmLevel20Timeout() time.Duration {
    return farmLevel20Duration() + farmLevel20StartupBudget +
        onlineWait + farmLevel20ShutdownGrace
}

// farmLevel20Checks is the five check list of the scenario.
func farmLevel20Checks() []Check {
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
            Label: "every bot wore a melee weapon",
            Done:  false, Detail: "",
        },
        {
            ID:    checkFarmKills,
            Label: "at least two thirds of triples scored a kill",
            Done:  false, Detail: "",
        },
        {
            ID:    checkFarmTarget,
            Label: "the best triple beat the 47710 adena/hour baseline",
            Done:  false, Detail: "",
        },
    }
}

// farmLevel20Kit returns a fresh copy of the kit of one gear tier.
func farmLevel20Kit(gear string) []ResetItem {
    switch gear {
    case farmLevel20GearShield:
        return append([]ResetItem(nil), farmLevel20ShieldKit...)
    case farmLevel20GearTwohander:
        return append([]ResetItem(nil), farmLevel20TwohanderKit...)
    default:
        return nil
    }
}

// validateFarmLevel20Kit checks one gear kit: the shield kit carries one right
// hand weapon and one left hand shield, the two-hander kit one left or right
// two-handed weapon and no shield, both carry one potion stack and no adena.
func validateFarmLevel20Kit(gear string, kit []ResetItem) error {
    var wantRows int
    switch gear {
    case farmLevel20GearShield:
        wantRows = farmLevel20ShieldKitRows
    case farmLevel20GearTwohander:
        wantRows = farmLevel20TwohanderKitRows
    default:
        return fmt.Errorf("unknown kit %q", gear)
    }
    if len(kit) != wantRows {
        return fmt.Errorf("%s kit holds %d rows, want %d", gear,
            len(kit), wantRows)
    }
    hands, err := countFarmKitHands(gear, kit)
    if err != nil {
        return err
    }
    if hands.potions != 1 {
        return fmt.Errorf("%s kit has %d potion stacks, want 1",
            gear, hands.potions)
    }
    if gear == farmLevel20GearShield {
        if hands.rhand != 1 || hands.lrhand != 0 || hands.shields != 1 {
            return fmt.Errorf(
                "%s kit has %d rhand, %d lrhand and %d shields,"+
                    " want 1/0/1", gear, hands.rhand, hands.lrhand,
                hands.shields)
        }

        return nil
    }
    if hands.rhand != 0 || hands.lrhand != 1 || hands.shields != 0 {
        return fmt.Errorf(
            "%s kit has %d rhand, %d lrhand and %d shields, want 0/1/0",
            gear, hands.rhand, hands.lrhand, hands.shields)
    }

    return nil
}

// validateFarmLevel20Triples checks the level 20 matrix: unique labels and
// accounts, level 20 and valid kits, known cells and disjoint cell sets across
// pinned triples, with the free triples carrying no cell at all.
func validateFarmLevel20Triples(triples []farmEfficiencyTriple) error {
    return validateFarmMatrix("farm level20", triples,
        validateFarmLevel20TripleMeta)
}

// validateFarmLevel20TripleMeta checks the level, the gear tier and the
// matching gear kit of one triple.
func validateFarmLevel20TripleMeta(triple farmEfficiencyTriple) error {
    if triple.Level != farmLevel20Level {
        return fmt.Errorf("triple %s has level %d, want %d",
            triple.Label, triple.Level, farmLevel20Level)
    }
    if triple.Gear != farmLevel20GearShield &&
        triple.Gear != farmLevel20GearTwohander {
        return fmt.Errorf("triple %s has unknown gear %q",
            triple.Label, triple.Gear)
    }

    return validateFarmLevel20Kit(triple.Gear,
        farmLevel20Kit(triple.Gear))
}

// farmLevel20Reset builds the injected start state of one level 20 slot with
// the D-grade kit of its triple.
func farmLevel20Reset(
    slot farmEfficiencySlot, triple farmEfficiencyTriple,
) characterReset {
    return farmMatrixReset(slot, triple, farmLevel20Kit(triple.Gear))
}

// farmLevel20PartyHub builds the party hub of one level 20 triple.
func farmLevel20PartyHub(triple farmEfficiencyTriple) *party.Hub {
    return farmMatrixPartyHub(triple)
}

// farmLevel20Report is the ranked JSON report artifact with the baseline
// comparison fields.
type farmLevel20Report struct {
    GeneratedAt          string             `json:"generatedAt"`
    WindowSeconds        float64            `json:"windowSeconds"`
    RequestedMinutes     float64            `json:"requestedMinutes"`
    BaselineAdenaPerHour float64            `json:"baselineAdenaPerHour"`
    Triples              []farmTripleReport `json:"triples"`
    Best                 string             `json:"best"`
    BestAdenaPerHour     float64            `json:"bestAdenaPerHour"`
    BestVsBaselinePct    float64            `json:"bestVsBaselinePct"`
    Target               float64            `json:"target"`
}

// farmLevel20ReportPath is the JSON artifact path of one run.
func farmLevel20ReportPath(now time.Time) string {
    return filepath.Join(metricsDir(),
        fmt.Sprintf("farm-level20-%s.json",
            now.Format("20060102-150405")))
}

// writeFarmLevel20Report writes the level 20 JSON report.
func writeFarmLevel20Report(
    report farmLevel20Report, path string,
) error {
    return writeFarmReport(path, report)
}

// applyFarmLevel20Checks updates the four measurement checks with the live
// baseline floor and returns the failed check descriptions.
func applyFarmLevel20Checks(
    test *Test, ranked []farmTripleReport, window, ran time.Duration,
) []string {
    return applyFarmChecks(test, ranked, window, ran,
        farmLevel20BaselineAdenaPerHour, 2, 3)
}

// logFarmLevel20IdleBots names the idle bots of one level 20 triple.
func logFarmLevel20IdleBots(test *Test, report farmTripleReport) {
    logFarmIdleBots(test, "farm-level20", report)
}

// farmLevel20TripleLine renders one level 20 triple summary row.
func farmLevel20TripleLine(report farmTripleReport) string {
    return farmTripleLine("farm-level20", report)
}

// farmLevel20VerdictError answers the level 20 verdict error.
func farmLevel20VerdictError(broken []string) error {
    return farmVerdictError("level20", broken)
}

// finalizeFarmLevel20Report builds the ranked report of one level 20 matrix
// variant, updates the checks, writes the JSON artifact, logs the summaries,
// best row and report path and answers the verdict.
func finalizeFarmLevel20Report(
    test *Test, bots []*farmEfficiencyBot, window, ran time.Duration,
    triples []farmEfficiencyTriple, prefix string,
    reportPath func(time.Time) string, verdict string,
) error {
    reports := make([]farmTripleReport, 0, len(triples))
    for _, triple := range triples {
        reports = append(reports,
            farmEfficiencyTripleReport(triple, bots, ran))
    }
    ranked := rankFarmTriples(reports)
    logFarmRankedReports(test, prefix, ranked)
    best, bestRate := farmBestTriple(ranked)
    var report farmLevel20Report
    report.GeneratedAt = time.Now().UTC().Format(time.RFC3339)
    report.WindowSeconds = ran.Seconds()
    report.RequestedMinutes = window.Minutes()
    report.BaselineAdenaPerHour = farmLevel20BaselineAdenaPerHour
    report.Triples = ranked
    report.Best = best
    report.BestAdenaPerHour = bestRate
    report.BestVsBaselinePct = (bestRate -
        farmLevel20BaselineAdenaPerHour) /
        farmLevel20BaselineAdenaPerHour * 100
    report.Target = farmLevel20BaselineAdenaPerHour
    broken := applyFarmLevel20Checks(test, ranked, window, ran)
    path := reportPath(time.Now())
    if err := writeFarmLevel20Report(report, path); err != nil {
        test.appendLog(prefix + ": the JSON report failed: " +
            err.Error())
        broken = append(broken, "report ("+err.Error()+")")
    } else {
        test.appendLog(prefix + ": JSON report " + path)
    }
    if len(ranked) > 0 {
        test.appendLog(fmt.Sprintf("%s: best %s at"+
            " %.0f adena/hour vs baseline %.0f (%.1f%%)",
            prefix, ranked[0].Label, ranked[0].AdenaPerHour,
            farmLevel20BaselineAdenaPerHour,
            report.BestVsBaselinePct))
    }

    return farmVerdictError(verdict, broken)
}

// finalizeFarmLevel20 builds the ranked report of the 30 triple matrix and
// answers the level 20 verdict.
func finalizeFarmLevel20(
    test *Test, bots []*farmEfficiencyBot, window, ran time.Duration,
) error {
    return finalizeFarmLevel20Report(test, bots, window, ran,
        farmLevel20Triples, "farm-level20", farmLevel20ReportPath,
        "level20")
}

// farmLevel20Plan returns the level 20 scenario plan.
func farmLevel20Plan() farmMatrixPlan {
    return farmMatrixPlan{
        Prefix:        "farm-level20",
        Triples:       farmLevel20Triples,
        Kit:           farmLevel20Kit,
        Stagger:       farmLevel20Stagger,
        EnsurePause:   ensurePause,
        OnlineWait:    onlineWait,
        FarmLevel:     farmLevel20Level,
        SamplePeriod:  farmLevel20SamplePeriod,
        ShutdownGrace: farmLevel20ShutdownGrace,
    }
}

// farmLevel20Scenario runs the 90 bot matrix: resets every temp character,
// launches the staggered sessions, waits for all 90 entries, samples the
// shared window, writes the ranked JSON report and answers the five-check
// verdict.
func farmLevel20Scenario(
    ctx context.Context, m *Manager, t *Test,
) error {
    return runFarmMatrixScenario(ctx, m, t, farmMatrixScenarioSpec{
        Plan:   farmLevel20Plan(),
        Checks: farmLevel20Checks,
        Validate: func() error {
            return validateFarmLevel20Triples(farmLevel20Triples)
        },
        Duration: farmLevel20Duration,
        Finalize: finalizeFarmLevel20,
    })
}
