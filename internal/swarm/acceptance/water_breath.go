// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "os"
    "path/filepath"
    "sync"
    "time"

    "github.com/melg8/swarm/internal/swarm/hunt"
    "github.com/melg8/swarm/internal/swarm/pathfind"
    "github.com/melg8/swarm/internal/swarm/state"
)

// The water breath broad scenario: up to 100 elven fighters in varied
// database states and walk routes around the elven village while a per bot
// wire observation folds the cyan SetupGauge, the drowning SystemMessage, the
// outgoing movement packets and the tracker vitals into a JSON report. The
// scenario confirms which entry paths produce the stale water gauge and dry
// breath damage.

const (
    // waterBreathScenarioID is the scenario registry id.
    waterBreathScenarioID = "water-breath"
    // waterBreathDefaultMinutes is the default measurement window: the
    // natural regeneration delays the dry breath death to about four and a
    // half minutes after entering the world.
    waterBreathDefaultMinutes = 5.0
    // waterBreathDefaultBots is the default slot count.
    waterBreathDefaultBots = 34
    // waterBreathMaxBots caps the slot count of the broad matrix.
    waterBreathMaxBots = 100
    // waterBreathPace spaces logins off the login flood protector.
    waterBreathPace = 450 * time.Millisecond
    // waterBreathSamplePeriod is the per bot vitals sampling cadence.
    waterBreathSamplePeriod = 500 * time.Millisecond
    // waterBreathDryHoldPeriod is the dry ValidatePosition cadence of the
    // scripted vertical rows once they reached the low waypoint.
    waterBreathDryHoldPeriod = time.Second
    // waterBreathStartupBudget bounds ensure, reset and launch work.
    waterBreathStartupBudget = 150 * time.Second
    // waterBreathShutdownGrace bounds the cancel and join teardown.
    waterBreathShutdownGrace = 45 * time.Second
    // waterBreathScriptTimeout bounds one raw script step.
    waterBreathScriptTimeout = 40 * time.Second
    // waterBreathLowZ is the low Z used by the vertical zone entry script.
    waterBreathLowZ = int32(-3848)
    // waterBreathDryLevel is the injected level of the raw idle bots.
    waterBreathDryLevel = int32(15)
    // waterBreathFarmLevel is the injected level of the farm route bots.
    waterBreathFarmLevel = int32(18)
)

// The scripted and farm variants of the broad matrix.
const (
    waterVariantDBLowDry      = "db-low-dry-idle"
    waterVariantDBLowLake     = "db-low-lake-idle"
    waterVariantDBDryControl  = "db-dry-control-idle"
    waterVariantRawVertical   = "raw-vertical-dry-validate"
    waterVariantFarmGrid      = "farm-grid-pin"
    waterVariantFarmNavmesh   = "farm-navmesh-pin"
    waterScriptIdle           = "idle"
    waterScriptVerticalDry    = "vertical-dry"
    waterNavigatorGrid        = "grid"
    waterNavigatorNavmesh     = "navmesh"
    waterNavigatorNone        = "raw"
    waterBreathCheckWindow    = "window"
    waterBreathCheckReport    = "report"
    waterBreathCheckDryBreath = "dry-breath"
    waterBreathCheckDryDeath  = "dry-death"
)

// waterBreathPrimaryAccount is the scenario registry account.
const waterBreathPrimaryAccount = "temp27"

// waterSpot is one dry or low ground position resolved from the geodata.
type waterSpot struct {
    X int32 `json:"x"`
    Y int32 `json:"y"`
    Z int32 `json:"z"`
}

// waterBreathSlot is one bot launch of the broad matrix.
type waterBreathSlot struct {
    Account   string `json:"account"`
    Variant   string `json:"variant"`
    Script    string `json:"script"`
    X         int32  `json:"x"`
    Y         int32  `json:"y"`
    Z         int32  `json:"z"`
    MoveX     int32  `json:"moveX"`
    MoveY     int32  `json:"moveY"`
    DryZ      int32  `json:"dryZ"`
    LowZ      int32  `json:"lowZ"`
    Cell      string `json:"cell"`
    Navigator string `json:"navigator"`
}

// waterBreathBot is the live state of one launched slot.
type waterBreathBot struct {
    slot    waterBreathSlot
    tracker *state.Bot
    obs     *waterBotObservation
}

// waterBreathBotReport is the JSON friendly per bot entry of the report.
type waterBreathBotReport struct {
    Account        string          `json:"account"`
    Variant        string          `json:"variant"`
    Script         string          `json:"script"`
    Spawn          waterSpot       `json:"spawn"`
    Move           waterSpot       `json:"move"`
    LowZ           int32           `json:"lowZ"`
    Cell           string          `json:"cell"`
    Navigator      string          `json:"navigator"`
    GaugeStarts    int             `json:"gaugeStarts"`
    GaugeClears    int             `json:"gaugeClears"`
    GaugeActive    bool            `json:"gaugeActive"`
    GaugeMax       int32           `json:"gaugeMax"`
    GaugeStartMS   int64           `json:"gaugeStartMs"`
    GaugeClearMS   int64           `json:"gaugeClearMs"`
    BreathHits     int             `json:"breathHits"`
    DryBreathHits  int             `json:"dryBreathHits"`
    ZoneBreathHits int             `json:"zoneBreathHits"`
    BreathDamage   int64           `json:"breathDamage"`
    FirstBreathMS  int64           `json:"firstBreathMs"`
    LastBreathPos  string          `json:"lastBreathPos"`
    LastBreath     waterSpot       `json:"lastBreath"`
    MoveSends      int             `json:"moveSends"`
    ZoneMoveSends  int             `json:"zoneMoveSends"`
    LowMoveSends   int             `json:"lowMoveSends"`
    ValidateSends  int             `json:"validateSends"`
    LowValidates   int             `json:"lowValidates"`
    DryValidates   int             `json:"dryValidates"`
    ZoneValidates  int             `json:"zoneValidates"`
    LastMove       *waterMove      `json:"lastMove"`
    LastValidate   *waterValidate  `json:"lastValidate"`
    FirstLowMove   *waterMove      `json:"firstLowMove"`
    FirstLowValid  *waterValidate  `json:"firstLowValidate"`
    FirstDryValid  *waterValidate  `json:"firstDryValidate"`
    Samples        int             `json:"samples"`
    OnlineSeen     bool            `json:"onlineSeen"`
    HPMinPct       float64         `json:"hpMinPct"`
    DeadSeen       bool            `json:"deadSeen"`
    FirstDeadMS    int64           `json:"firstDeadMs"`
    Events         []waterBotEvent `json:"events"`
}

// waterBreathSummary folds the matrix evidence by variant.
type waterBreathSummary struct {
    Bots           int                        `json:"bots"`
    Online         int                        `json:"online"`
    GaugeBots      int                        `json:"gaugeBots"`
    ActiveAtEnd    int                        `json:"activeAtEnd"`
    DryBreathBots  int                        `json:"dryBreathBots"`
    ZoneBreathBots int                        `json:"zoneBreathBots"`
    DryDeathBots   int                        `json:"dryDeathBots"`
    ByVariant      map[string]waterVariantRow `json:"byVariant"`
}

// waterVariantRow is the evidence sum of one variant.
type waterVariantRow struct {
    Bots          int `json:"bots"`
    GaugeBots     int `json:"gaugeBots"`
    DryBreathBots int `json:"dryBreathBots"`
    DeadBots      int `json:"deadBots"`
    GaugeCleared  int `json:"gaugeClearedBots"`
}

// waterBreathReport is the JSON report written under runs/.
type waterBreathReport struct {
    GeneratedAt   string                 `json:"generatedAt"`
    WindowSeconds float64                `json:"windowSeconds"`
    RequestedMins float64                `json:"requestedMinutes"`
    StartedAt     string                 `json:"startedAt"`
    FinishedAt    string                 `json:"finishedAt"`
    Summary       waterBreathSummary     `json:"summary"`
    Bots          []waterBreathBotReport `json:"bots"`
}

// waterBreathAccounts returns the 100 fresh temp accounts of the matrix,
// clear of the accounts owned by the other scenarios.
func waterBreathAccounts() []string {
    accounts := make([]string, 0, waterBreathMaxBots)
    accounts = append(accounts, "temp27", "temp28", "temp29")
    for i := 54; i <= 88; i++ {
        accounts = append(accounts, "temp"+itoa(i))
    }
    for i := 93; i <= 98; i++ {
        accounts = append(accounts, "temp"+itoa(i))
    }
    for i := 100; i <= 155; i++ {
        accounts = append(accounts, "temp"+itoa(i))
    }

    return accounts
}

// waterBreathDuration reads SWARM_WATER_BREATH_MINUTES.
func waterBreathDuration() time.Duration {
    minutes := waterBreathDefaultMinutes
    if raw := os.Getenv("SWARM_WATER_BREATH_MINUTES"); raw != "" {
        if parsed, err := parsePositiveFloat(raw); err == nil {
            minutes = parsed
        }
    }

    return time.Duration(minutes * float64(time.Minute))
}

// waterBreathDuration parses a positive float environment value.
func parsePositiveFloat(raw string) (float64, error) {
    var parsed float64
    if _, err := fmt.Sscanf(raw, "%f", &parsed); err != nil {
        return 0, err
    }
    if parsed <= 0 {
        return 0, errors.New("value must be positive")
    }

    return parsed, nil
}

// waterBreathBotCount reads SWARM_WATER_BREATH_BOTS (capped at 100).
func waterBreathBotCount() int {
    count := waterBreathDefaultBots
    if raw := os.Getenv("SWARM_WATER_BREATH_BOTS"); raw != "" {
        if parsed, err := parsePositiveInt(raw); err == nil {
            count = parsed
        }
    }
    if count > waterBreathMaxBots {
        count = waterBreathMaxBots
    }
    if count < 1 {
        count = 1
    }

    return count
}

// parsePositiveInt parses a positive integer environment value.
func parsePositiveInt(raw string) (int, error) {
    var parsed int
    if _, err := fmt.Sscanf(raw, "%d", &parsed); err != nil {
        return 0, err
    }
    if parsed <= 0 {
        return 0, errors.New("value must be positive")
    }

    return parsed, nil
}

// waterBreathTimeout bounds the whole broad scenario under ten minutes by
// default (3.6 min window + 3 min startup + 90 s entry + 45 s teardown).
func waterBreathTimeout() time.Duration {
    return waterBreathDuration() + waterBreathStartupBudget +
        onlineWait + waterBreathShutdownGrace
}

// waterBreathChecks is the check list of the broad scenario.
func waterBreathChecks() []Check {
    return []Check{
        {
            ID: checkOnline, Label: labelEnteredWorld, Done: false,
            Detail: "",
        },
        {
            ID:    waterBreathCheckWindow,
            Label: "the observation window held",
            Done:  false, Detail: "",
        },
        {
            ID:    waterBreathCheckReport,
            Label: "the JSON report landed",
            Done:  false, Detail: "",
        },
        {
            ID:    waterBreathCheckDryBreath,
            Label: "dry breath damage observed",
            Done:  false, Detail: "",
        },
        {
            ID:    waterBreathCheckDryDeath,
            Label: "dry breath death observed",
            Done:  false, Detail: "",
        },
    }
}

// waterBreathDrySpots resolves the dry village ground candidates: the known
// dry spots plus a deterministic scan of the terrain above the water surface.
func waterBreathDrySpots(engine *pathfind.Engine) []waterSpot {
    spots := []waterSpot{
        {X: 43048, Y: 50312, Z: -2992},
        {X: 44584, Y: 46944, Z: -2984},
        {X: 33000, Y: 42000, Z: -3464},
        {X: 33000, Y: 45000, Z: -3696},
        {X: 33500, Y: 47000, Z: -3688},
    }
    if engine == nil {
        return spots
    }
    seen := make(map[[2]int32]bool, len(spots))
    for _, spot := range spots {
        seen[[2]int32{spot.X, spot.Y}] = true
    }
    for x := int32(34500); x <= 48500; x += 1400 {
        for y := int32(42000); y <= 54000; y += 1400 {
            key := [2]int32{x, y}
            if seen[key] || !inElvenWaterZone(x, y, waterBreathLowZ) {
                continue
            }
            height, err := engine.ClosestHeight(
                float64(x), float64(y), 0)
            if err != nil {
                continue
            }
            z := int32(height)
            if z <= elvenWaterMaxZ {
                continue
            }
            seen[key] = true
            spots = append(spots, waterSpot{X: x, Y: y, Z: z})
        }
    }

    return spots
}

// waterBreathLakeSpots returns the lake ground control positions.
func waterBreathLakeSpots() []waterSpot {
    return []waterSpot{
        {X: 47136, Y: 46564, Z: -3848},
        {X: 47050, Y: 46600, Z: -3848},
        {X: 47200, Y: 46500, Z: -3848},
        {X: 47180, Y: 46650, Z: -3848},
        {X: 46900, Y: 46400, Z: -3848},
        {X: 47300, Y: 46700, Z: -3848},
    }
}

// The shared elven cell ids of the farm route rows.
const (
    waterCell190 = "elven-hex-190"
    waterCell193 = "elven-hex-193"
    waterCell229 = "elven-hex-229"
)

// waterBreathFarmCells is the cell set of the farm route rows.
var waterBreathFarmCells = []string{
    waterCell190, waterCell193, waterCell229,
    "elven-hex-315", "elven-hex-327", "elven-hex-337",
    "elven-hex-343", "elven-hex-367", "elven-hex-384",
    "elven-hex-334", "elven-hex-335",
}

// waterBreathExtraCells is the cell set of the repeated farm rows.
var waterBreathExtraCells = []string{
    waterCell190, waterCell193, waterCell229,
    "elven-hex-315", "elven-hex-327", "elven-hex-337",
    "elven-hex-343", "elven-hex-367", "elven-hex-384",
}

// waterBreathSlot builds one matrix row with all fields explicit.
func waterBreathSlotAt(
    account string, variant string, script string, spot waterSpot,
    lowZ int32, cell string, navigator string,
) waterBreathSlot {
    return waterBreathSlot{
        Account:   account,
        Variant:   variant,
        Script:    script,
        X:         spot.X,
        Y:         spot.Y,
        Z:         spot.Z,
        MoveX:     0,
        MoveY:     0,
        DryZ:      0,
        LowZ:      lowZ,
        Cell:      cell,
        Navigator: navigator,
    }
}

// waterVerticalTarget resolves the horizontal low move target of a raw
// vertical row: a dry terrain point inside the water cuboid at least 100
// units away from the spawn, so the server accepts the MoveToLocation.
func waterVerticalTarget(
    engine *pathfind.Engine, spot waterSpot,
) waterSpot {
    offsets := [][2]int32{
        {400, 0}, {0, 400}, {-400, 0}, {0, -400},
    }
    for _, offset := range offsets {
        tx := spot.X + offset[0]
        ty := spot.Y + offset[1]
        if tx < elvenWaterMinX || tx >= elvenWaterMaxX ||
            ty < elvenWaterMinY || ty >= elvenWaterMaxY {
            continue
        }
        z := spot.Z
        if engine != nil {
            height, err := engine.ClosestHeight(
                float64(tx), float64(ty), 0)
            if err != nil {
                continue
            }
            z = int32(height)
        }
        if z <= elvenWaterMaxZ {
            continue
        }

        return waterSpot{X: tx, Y: ty, Z: z}
    }

    return waterSpot{X: spot.X + 400, Y: spot.Y, Z: spot.Z}
}

// buildWaterBreathSlots builds the deterministic varied matrix up to count.
//
//nolint:cyclop,funlen // the matrix recipe is one ordered table
func buildWaterBreathSlots(
    engine *pathfind.Engine, count int,
) []waterBreathSlot {
    if count < 1 {
        count = 1
    }
    if count > waterBreathMaxBots {
        count = waterBreathMaxBots
    }
    accounts := waterBreathAccounts()
    dry := waterBreathDrySpots(engine)
    lake := waterBreathLakeSpots()
    slots := make([]waterBreathSlot, 0, count)
    next := func() string {
        return accounts[len(slots)]
    }
    add := func(variant, script string, spot waterSpot,
        lowZ int32, cell, navigator string,
    ) {
        if len(slots) >= count {
            return
        }
        slots = append(slots, waterBreathSlotAt(next(), variant,
            script, spot, lowZ, cell, navigator))
    }
    addDBLowDry := func(i int) {
        spot := dry[i%len(dry)]
        spot.Z = waterBreathLowZ
        add(waterVariantDBLowDry, waterScriptIdle, spot,
            waterBreathLowZ, "", waterNavigatorNone)
    }
    addRawVertical := func(i int) {
        spot := dry[(i+1)%len(dry)]
        target := waterVerticalTarget(engine, spot)
        before := len(slots)
        add(waterVariantRawVertical, waterScriptVerticalDry, spot,
            waterBreathLowZ, "", waterNavigatorNone)
        if len(slots) > before {
            slot := &slots[len(slots)-1]
            slot.MoveX = target.X
            slot.MoveY = target.Y
            slot.DryZ = target.Z
        }
    }
    addDBLowLake := func(i int) {
        spot := lake[i%len(lake)]
        add(waterVariantDBLowLake, waterScriptIdle, spot,
            waterBreathLowZ, "", waterNavigatorNone)
    }
    addDryControl := func(i int) {
        spot := dry[(i+2)%len(dry)]
        add(waterVariantDBDryControl, waterScriptIdle, spot,
            waterBreathLowZ, "", waterNavigatorNone)
    }
    addFarm := func(cell string, navigator string) {
        spawn := waterSpot{
            X: elvenSpawnX, Y: elvenSpawnY, Z: elvenSpawnZ,
        }
        variant := waterVariantFarmGrid
        if navigator == waterNavigatorNavmesh {
            variant = waterVariantFarmNavmesh
        }
        add(variant, waterScriptIdle, spawn, waterBreathLowZ,
            cell, navigator)
    }
    // Core coverage order: DB low spawns, raw vertical trigger, controls and
    // the farm route grid/navmesh pairs.
    for i := range 4 {
        addDBLowDry(i)
    }
    for i := range 4 {
        addRawVertical(i)
    }
    for i := range 2 {
        addDBLowLake(i)
    }
    for i := range 2 {
        addDryControl(i)
    }
    for _, cell := range waterBreathFarmCells {
        addFarm(cell, waterNavigatorGrid)
        addFarm(cell, waterNavigatorNavmesh)
    }
    // Extra rows fill the matrix up to the 100 bot ceiling.
    for i := range 12 {
        addDBLowDry(i + 4)
    }
    for i := range 12 {
        addRawVertical(i + 4)
    }
    for i := range 6 {
        addDBLowLake(i + 2)
    }
    for i := range 4 {
        addDryControl(i + 2)
    }
    for range 2 {
        for _, cell := range waterBreathExtraCells {
            addFarm(cell, waterNavigatorGrid)
            addFarm(cell, waterNavigatorNavmesh)
        }
    }

    return slots
}

// waterBreathReset builds the injected start state of one slot.
func waterBreathReset(slot waterBreathSlot) characterReset {
    level := waterBreathDryLevel
    var items []ResetItem
    if slot.Variant == waterVariantFarmGrid ||
        slot.Variant == waterVariantFarmNavmesh {
        level = waterBreathFarmLevel
        items = farmEfficiencyKit(farmEfficiencyGearTop)
    }
    hp, mp, cp := farmEfficiencyVitals(level)

    return characterReset{
        Account: slot.Account,
        Char:    slot.Account,
        Level:   level,
        Exp:     soakExperienceTable[level-1],
        SP:      0,
        Adena:   0,
        Items:   items,
        X:       slot.X,
        Y:       slot.Y,
        Z:       slot.Z,
        MaxHP:   hp,
        MaxMP:   mp,
        MaxCP:   cp,
    }
}

// prepareWaterBreath ensures every character and injects the start states.
func prepareWaterBreath(
    m *Manager, test *Test, slots []waterBreathSlot,
) error {
    for i, slot := range slots {
        if err := m.ensureCharacter(slot.Account, slot.Account,
            slot.Account, test.appendLog); err != nil {
            return fmt.Errorf("ensure character %s: %w",
                slot.Account, err)
        }
        if i+1 < len(slots) {
            time.Sleep(waterBreathPace)
        }
    }
    for _, slot := range slots {
        if err := m.injectReset(waterBreathReset(slot), test); err != nil {
            return fmt.Errorf("inject start state %s: %w",
                slot.Account, err)
        }
    }
    time.Sleep(ensurePause)

    return nil
}

// waterBreathBots builds the observation records before launch.
func waterBreathBots(
    m *Manager, slots []waterBreathSlot, started time.Time,
) []*waterBreathBot {
    bots := make([]*waterBreathBot, 0, len(slots))
    for _, slot := range slots {
        m.ensureFleetTracker(slot.Account)
        tracker := m.registryTracker(slot.Account)
        obs := newWaterBotObservation(slot.Account, tracker, m.engine,
            started)
        bots = append(bots, &waterBreathBot{
            slot: slot, tracker: tracker, obs: obs,
        })
    }

    return bots
}

// launchWaterBreath starts every bot staggered off the flood protector.
func launchWaterBreath(
    ctx context.Context, m *Manager, test *Test,
    bots []*waterBreathBot, wg *sync.WaitGroup,
) {
    for i, bot := range bots {
        slot := bot.slot
        m.setSessionTap(slot.Account, bot.obs.onRecv, bot.obs.onSend)
        wg.Add(1)
        if waterBreathIsFarm(slot.Variant) {
            hook := waterBreathLoopHook(m, slot)
            go func(b *waterBreathBot, h sessionLoopHook) {
                defer wg.Done()
                m.runSessionSupervised(ctx, b.slot.Account,
                    b.slot.Account, b.slot.Account, nil,
                    test.appendLog, h)
            }(bot, hook)
        } else {
            go func(b *waterBreathBot) {
                defer wg.Done()
                runWaterBreathRaw(ctx, m, b)
            }(bot)
        }
        if i+1 < len(bots) {
            time.Sleep(waterBreathPace)
        }
    }
}

// waterBreathIsFarm reports whether the slot runs the hunt loop.
func waterBreathIsFarm(variant string) bool {
    return variant == waterVariantFarmGrid ||
        variant == waterVariantFarmNavmesh
}

// waterBreathLoopHook wires the pinned cell and the navigator override.
func waterBreathLoopHook(
    m *Manager, slot waterBreathSlot,
) sessionLoopHook {
    return func(loop *hunt.Loop) {
        loop.SetCellPin(slot.Cell)
        if slot.Navigator == waterNavigatorGrid && m.engine != nil {
            loop.SetNavigator(hunt.NewNavigator(m.engine))
        }
    }
}

// runWaterBreathRaw runs one raw session without the hunt loop: the idle
// rows just hold the world, the vertical rows walk low then validate dry.
func runWaterBreathRaw(
    ctx context.Context, m *Manager, bot *waterBreathBot,
) {
    slot := bot.slot
    tracker := m.registryTracker(slot.Account)
    tracker.ResetSession()
    auth, game, err := m.openGame(slot.Account, slot.Account, m.proxy)
    if err != nil {
        bot.obs.notifyEvent(time.Now(), "error", err.Error())

        return
    }
    game.SetTracker(tracker)
    m.wireSessionTaps(game, slot.Account, nil)
    charList, err := game.Authenticate(gameSessionParams(auth))
    if err != nil {
        _ = game.Close()
        bot.obs.notifyEvent(time.Now(), "error", err.Error())

        return
    }
    accSlot, _, found := charList.FindCharacterByName(slot.Account)
    if !found {
        _ = game.Close()
        bot.obs.notifyEvent(time.Now(), "error", "character missing")

        return
    }
    if err := game.EnterWorld(int32(accSlot)); err != nil {
        _ = game.Close()
        bot.obs.notifyEvent(time.Now(), "error", err.Error())

        return
    }
    runCtx, cancel := context.WithCancel(ctx)
    defer cancel()
    done := make(chan struct{}, 1)
    go func() {
        _ = game.Run(runCtx, slot.Account)
        done <- struct{}{}
    }()
    defer func() {
        cancel()
        select {
        case <-done:
        case <-time.After(10 * time.Second):
        }
        _ = game.Close()
    }()
    if !waitWaterBreathReady(runCtx, tracker, done) {
        return
    }
    bot.obs.notifyEvent(time.Now(), "online", "raw entry")
    if slot.Script == waterScriptVerticalDry &&
        runWaterBreathVertical(runCtx, game, tracker, bot) {
        runWaterBreathHoldDry(runCtx, game, slot, bot, done)
    }
    select {
    case <-ctx.Done():
    case <-done:
    }
}

// waitWaterBreathReady waits for the own position or the session end.
func waitWaterBreathReady(
    ctx context.Context, tracker *state.Bot, done <-chan struct{},
) bool {
    deadline := time.Now().Add(30 * time.Second)
    for time.Now().Before(deadline) {
        if _, _, _, ok := tracker.SelfPosition(); ok {
            return true
        }
        select {
        case <-ctx.Done():
            return false
        case <-done:
            return false
        case <-time.After(100 * time.Millisecond):
        }
    }

    return false
}

// runWaterBreathVertical sends the horizontal low move, waits for the cyan
// gauge, then validates the dry terrain Z at the reached dry XY coordinates.
func runWaterBreathVertical(
    ctx context.Context, game gameSender, tracker *state.Bot,
    bot *waterBreathBot,
) bool {
    slot := bot.slot
    if err := game.WalkTo(slot.MoveX, slot.MoveY, slot.LowZ); err != nil {
        bot.obs.notifyEvent(time.Now(), "error", err.Error())

        return false
    }
    bot.obs.notifyEvent(time.Now(), "walk-low",
        fmt.Sprintf("target=(%d,%d,%d)", slot.MoveX, slot.MoveY,
            slot.LowZ))
    if !waitWaterBreathGauge(ctx, bot.obs) {
        bot.obs.notifyEvent(time.Now(), "no-gauge", "low move refused")

        return false
    }
    arrived := waitWaterBreathArrival(
        ctx, tracker, slot.MoveX, slot.MoveY, slot.LowZ)
    if !arrived {
        bot.obs.notifyEvent(time.Now(), "no-arrival", "low move stuck")
    }
    if err := game.ClaimValidatePosition(
        slot.MoveX, slot.MoveY, slot.DryZ, 0); err != nil {
        bot.obs.notifyEvent(time.Now(), "error", err.Error())

        return false
    }
    bot.obs.notifyEvent(time.Now(), "verify-dry",
        fmt.Sprintf("pos=(%d,%d,%d)", slot.MoveX, slot.MoveY,
            slot.DryZ))

    return true
}

// runWaterBreathHoldDry keeps reporting the dry standing coordinates like a
// client standing still on dry ground, while the server stays in the water.
func runWaterBreathHoldDry(
    ctx context.Context, game gameSender, slot waterBreathSlot,
    bot *waterBreathBot, done <-chan struct{},
) {
    ticker := time.NewTicker(waterBreathDryHoldPeriod)
    defer ticker.Stop()
    for {
        select {
        case <-ctx.Done():
            return
        case <-done:
            return
        case <-ticker.C:
            err := game.ClaimValidatePosition(
                slot.MoveX, slot.MoveY, slot.DryZ, 0)
            if err != nil {
                bot.obs.notifyEvent(time.Now(), "error", err.Error())

                return
            }
        }
    }
}

// gameSender is the raw packet subset of the game client the scripts use.
type gameSender interface {
    WalkTo(x int32, y int32, z int32) error
    ClaimValidatePosition(
        x int32, y int32, z int32, heading int32,
    ) error
}

// waitWaterBreathGauge waits for the first cyan gauge start.
func waitWaterBreathGauge(
    ctx context.Context, obs *waterBotObservation,
) bool {
    deadline := time.Now().Add(waterBreathScriptTimeout)
    for time.Now().Before(deadline) {
        if obs.snapshot().gaugeStarts > 0 {
            return true
        }
        select {
        case <-ctx.Done():
            return false
        case <-time.After(100 * time.Millisecond):
        }
    }

    return false
}

// waitWaterBreathArrival waits for the movement broadcast to reach the low
// waypoint.
func waitWaterBreathArrival(
    ctx context.Context, tracker *state.Bot,
    x, y, lowZ int32,
) bool {
    deadline := time.Now().Add(waterBreathScriptTimeout)
    for time.Now().Before(deadline) {
        cx, cy, cz, ok := tracker.SelfPosition()
        if ok && abs32(cx-x) <= 80 && abs32(cy-y) <= 80 &&
            cz <= lowZ+32 {
            return true
        }
        select {
        case <-ctx.Done():
            return false
        case <-time.After(100 * time.Millisecond):
        }
    }

    return false
}

// waitWaterBreathSelfArrival waits for the server arrival broadcast of the
// played character: the tracker sample can run ahead of the movement tick,
// and a dry validation sent during the last in flight tick races the server
// movement update.
func waitWaterBreathSelfArrival(
    ctx context.Context, obs *waterBotObservation, baseline int,
) bool {
    deadline := time.Now().Add(waterBreathScriptTimeout)
    for time.Now().Before(deadline) {
        if obs.snapshot().selfArrivals > baseline {
            return true
        }
        select {
        case <-ctx.Done():
            return false
        case <-time.After(100 * time.Millisecond):
        }
    }

    return false
}

// waitWaterBreathOnline waits until every bot entered the world.
func waitWaterBreathOnline(
    ctx context.Context, bots []*waterBreathBot, test *Test,
) error {
    deadline := time.Now().Add(onlineWait)
    for {
        if ctx.Err() != nil {
            return fmt.Errorf("cancelled: %w", ctx.Err())
        }
        count := 0
        for _, bot := range bots {
            if bot.tracker.Status() == state.StatusOnline {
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
            return fmt.Errorf("only %s within %s", detail, onlineWait)
        }
        select {
        case <-ctx.Done():
            return fmt.Errorf("cancelled: %w", ctx.Err())
        case <-time.After(waterBreathSamplePeriod):
        }
    }
}

// sampleWaterBreath records one vitals sample per bot through the window.
func sampleWaterBreath(
    ctx context.Context, bots []*waterBreathBot, deadline time.Time,
) time.Duration {
    start := time.Now()
    for {
        at := time.Now()
        for _, bot := range bots {
            bot.obs.sample(at, bot.tracker)
        }
        if ctx.Err() != nil || !at.Before(deadline) {
            return time.Since(start)
        }
        wait := waterBreathSamplePeriod
        if remain := time.Until(deadline); remain < wait {
            wait = remain
        }
        select {
        case <-ctx.Done():
            return time.Since(start)
        case <-time.After(wait):
        }
    }
}

// joinWaterBreath waits bounded for every session goroutine to unwind.
func joinWaterBreath(bots []*waterBreathBot, wg *sync.WaitGroup) {
    done := make(chan struct{})
    go func() {
        wg.Wait()
        close(done)
    }()
    select {
    case <-done:
        return
    case <-time.After(waterBreathShutdownGrace):
    }
    deadline := time.Now().Add(10 * time.Second)
    for time.Now().Before(deadline) {
        allIdle := true
        for _, bot := range bots {
            if bot.tracker.Status() == state.StatusOnline {
                allIdle = false

                break
            }
        }
        if allIdle {
            return
        }
        time.Sleep(waterBreathSamplePeriod)
    }
}

// waterBreathBotReportOf converts one live observation to its report row.
func waterBreathBotReportOf(
    bot *waterBreathBot, started time.Time,
) waterBreathBotReport {
    snap := bot.obs.snapshot()
    offset := func(at time.Time) int64 {
        if at.IsZero() {
            return 0
        }

        return at.Sub(started).Milliseconds()
    }

    return waterBreathBotReport{
        Account: bot.slot.Account,
        Variant: bot.slot.Variant,
        Script:  bot.slot.Script,
        Spawn: waterSpot{
            X: bot.slot.X, Y: bot.slot.Y, Z: bot.slot.Z,
        },
        Move: waterSpot{
            X: bot.slot.MoveX, Y: bot.slot.MoveY, Z: bot.slot.DryZ,
        },
        LowZ:           bot.slot.LowZ,
        Cell:           bot.slot.Cell,
        Navigator:      bot.slot.Navigator,
        GaugeStarts:    snap.gaugeStarts,
        GaugeClears:    snap.gaugeClears,
        GaugeActive:    snap.gaugeActive,
        GaugeMax:       snap.gaugeMax,
        GaugeStartMS:   offset(snap.gaugeStartAt),
        GaugeClearMS:   offset(snap.gaugeClearAt),
        BreathHits:     snap.breathHits,
        DryBreathHits:  snap.dryBreathHits,
        ZoneBreathHits: snap.zoneBreathHits,
        BreathDamage:   snap.breathDamage,
        FirstBreathMS:  offset(snap.firstBreathAt),
        LastBreathPos:  snap.lastBreathPos,
        LastBreath: waterSpot{
            X: snap.lastBreathX, Y: snap.lastBreathY, Z: snap.lastBreathZ,
        },
        MoveSends:     snap.moveSends,
        ZoneMoveSends: snap.zoneMoveSends,
        LowMoveSends:  snap.lowMoveSends,
        ValidateSends: snap.validateSends,
        LowValidates:  snap.lowValidates,
        DryValidates:  snap.dryValidates,
        ZoneValidates: snap.zoneValidates,
        LastMove:      snap.lastMove,
        LastValidate:  snap.lastValidate,
        FirstLowMove:  snap.firstLowMove,
        FirstLowValid: snap.firstLowValid,
        FirstDryValid: snap.firstDryValid,
        Samples:       snap.samples,
        OnlineSeen:    snap.onlineSeen,
        HPMinPct:      snap.hpMinPct,
        DeadSeen:      snap.deadSeen,
        FirstDeadMS:   offset(snap.firstDeadAt),
        Events:        snap.events,
    }
}

// summarizeWaterBreath folds the report rows into the counter table.
func summarizeWaterBreath(rows []waterBreathBotReport) waterBreathSummary {
    summary := waterBreathSummary{
        Bots: len(rows), Online: 0, GaugeBots: 0, ActiveAtEnd: 0,
        DryBreathBots: 0, ZoneBreathBots: 0, DryDeathBots: 0,
        ByVariant: make(map[string]waterVariantRow),
    }
    for _, row := range rows {
        variant := summary.ByVariant[row.Variant]
        variant.Bots++
        if row.OnlineSeen {
            summary.Online++
        }
        if row.GaugeStarts > 0 {
            summary.GaugeBots++
            variant.GaugeBots++
        }
        if row.GaugeActive {
            summary.ActiveAtEnd++
        }
        if row.GaugeClears > 0 {
            variant.GaugeCleared++
        }
        if row.DryBreathHits > 0 {
            summary.DryBreathBots++
            variant.DryBreathBots++
        }
        if row.ZoneBreathHits > 0 {
            summary.ZoneBreathBots++
        }
        if row.DeadSeen {
            variant.DeadBots++
            if row.DryBreathHits > 0 {
                summary.DryDeathBots++
            }
        }
        summary.ByVariant[row.Variant] = variant
    }

    return summary
}

// writeWaterBreathReport writes the report JSON under runs/.
func writeWaterBreathReport(
    report waterBreathReport, at time.Time,
) (string, error) {
    dir := metricsDir()
    if err := os.MkdirAll(dir, 0o755); err != nil {
        return "", fmt.Errorf("create report dir: %w", err)
    }
    data, err := json.MarshalIndent(report, "", "  ")
    if err != nil {
        return "", fmt.Errorf("encode report: %w", err)
    }
    path := filepath.Join(dir, "water-breath-"+
        at.Format("20060102-150405")+".json")
    if err := os.WriteFile(path, data, 0o600); err != nil {
        return "", fmt.Errorf("write report: %w", err)
    }

    return path, nil
}

// finalizeWaterBreath writes the report and applies the verdict checks.
func finalizeWaterBreath(
    test *Test, bots []*waterBreathBot, started time.Time,
    window, ran time.Duration,
) error {
    rows := make([]waterBreathBotReport, 0, len(bots))
    for _, bot := range bots {
        rows = append(rows, waterBreathBotReportOf(bot, started))
    }
    finished := time.Now()
    summary := summarizeWaterBreath(rows)
    report := waterBreathReport{
        GeneratedAt:   finished.UTC().Format(time.RFC3339),
        WindowSeconds: ran.Seconds(),
        RequestedMins: window.Minutes(),
        StartedAt:     started.UTC().Format(time.RFC3339),
        FinishedAt:    finished.UTC().Format(time.RFC3339),
        Summary:       summary,
        Bots:          rows,
    }
    broken := applyWaterBreathChecks(test, summary, ran, window)
    path, err := writeWaterBreathReport(report, finished)
    if err != nil {
        test.appendLog("water-breath: report failed: " + err.Error())
        test.updateCheck(waterBreathCheckReport, false, err.Error())
        broken = append(broken, waterBreathCheckReport)
    } else {
        test.updateCheck(waterBreathCheckReport, true, path)
        test.appendLog("water-breath: JSON report " + path)
    }
    test.appendLog(fmt.Sprintf(
        "water-breath: %d bots, %d gauge, %d active, %d dry breath,"+
            " %d dry death", summary.Bots, summary.GaugeBots,
        summary.ActiveAtEnd, summary.DryBreathBots,
        summary.DryDeathBots))
    for variant, row := range summary.ByVariant {
        test.appendLog(fmt.Sprintf(
            "water-breath: %s bots=%d gauge=%d dry-breath=%d"+
                " cleared=%d dead=%d", variant, row.Bots,
            row.GaugeBots, row.DryBreathBots, row.GaugeCleared,
            row.DeadBots))
    }
    if len(broken) > 0 {
        return fmt.Errorf("water-breath checks failed: %v", broken)
    }

    return nil
}

// applyWaterBreathChecks updates the window and evidence checks.
func applyWaterBreathChecks(
    test *Test, summary waterBreathSummary, ran, window time.Duration,
) []string {
    var broken []string
    windowOK := ran >= window*9/10
    test.updateCheck(waterBreathCheckWindow, windowOK, fmt.Sprintf(
        "%s of %s sampled", ran.Round(time.Second),
        window.Round(time.Second)))
    if !windowOK {
        broken = append(broken, waterBreathCheckWindow)
    }
    dryBreath := summary.DryBreathBots > 0
    test.updateCheck(waterBreathCheckDryBreath, dryBreath, fmt.Sprintf(
        "%d bots hit on dry ground", summary.DryBreathBots))
    if !dryBreath {
        broken = append(broken, waterBreathCheckDryBreath)
    }
    dryDeath := summary.DryDeathBots > 0
    test.updateCheck(waterBreathCheckDryDeath, dryDeath, fmt.Sprintf(
        "%d bots died after dry breath damage",
        summary.DryDeathBots))
    if !dryDeath {
        broken = append(broken, waterBreathCheckDryDeath)
    }

    return broken
}

// waterBreathScenario runs the broad live observation matrix.
func waterBreathScenario(
    ctx context.Context, m *Manager, t *Test,
) error {
    test := t
    test.setChecks(waterBreathChecks())
    slots := buildWaterBreathSlots(m.engine, waterBreathBotCount())
    if err := validateWaterBreathSlots(slots); err != nil {
        return err
    }
    started := time.Now()
    if err := prepareWaterBreath(m, test, slots); err != nil {
        return err
    }
    bots := waterBreathBots(m, slots, started)
    defer m.clearSessionTaps()
    sessionCtx, cancelSession := context.WithCancel(ctx)
    defer cancelSession()
    var wg sync.WaitGroup
    launchWaterBreath(sessionCtx, m, test, bots, &wg)
    if err := waitWaterBreathOnline(ctx, bots, test); err != nil {
        cancelSession()
        joinWaterBreath(bots, &wg)

        return fmt.Errorf("world entry: %w", err)
    }
    window := waterBreathDuration()
    test.appendLog(fmt.Sprintf("water-breath: all %d bots are online,"+
        " the %s window is running", len(bots), window))
    deadline := time.Now().Add(window)
    ran := sampleWaterBreath(ctx, bots, deadline)
    cancelSession()
    joinWaterBreath(bots, &wg)

    return finalizeWaterBreath(test, bots, started, window, ran)
}

// validateWaterBreathSlots verifies the matrix invariants.
func validateWaterBreathSlots(slots []waterBreathSlot) error {
    if len(slots) == 0 {
        return errors.New("water breath matrix is empty")
    }
    if len(slots) > waterBreathMaxBots {
        return fmt.Errorf("matrix has %d bots above cap %d",
            len(slots), waterBreathMaxBots)
    }
    accounts := make(map[string]bool, len(slots))
    for _, slot := range slots {
        if slot.Account == "" || accounts[slot.Account] {
            return fmt.Errorf("invalid or duplicate account %q",
                slot.Account)
        }
        accounts[slot.Account] = true
        if slot.X == 0 && slot.Y == 0 {
            return fmt.Errorf("slot %s has empty position",
                slot.Account)
        }
        if slot.Script == waterScriptVerticalDry {
            if !inElvenWaterZone(slot.MoveX, slot.MoveY, waterBreathLowZ) {
                return fmt.Errorf("slot %s move (%d,%d) outside water",
                    slot.Account, slot.MoveX, slot.MoveY)
            }
            if slot.DryZ <= elvenWaterMaxZ {
                return fmt.Errorf("slot %s dry Z %d below surface",
                    slot.Account, slot.DryZ)
            }
        }
    }

    return nil
}
