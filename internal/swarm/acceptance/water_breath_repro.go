// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "context"
    "errors"
    "fmt"
    "time"

    "github.com/melg8/swarm/internal/swarm/connection"
    "github.com/melg8/swarm/internal/swarm/state"
)

// The water breath minimal deterministic reproduction: one fresh elven
// fighter wakes dry at the village street inside the elven water cuboid XY
// box, walks 400 units horizontally to a low Z waypoint inside the cuboid
// (the cyan breath gauge starts), then validates and keeps reporting the dry
// terrain Z at that same spot. The server keeps the cached WATER state, the
// gauge stays active on dry ground, the 1% breath damage ticks until the
// character dies - every check passing is the bug reproduced.

const (
    // waterReproScenarioID is the minimal reproduction registry id.
    waterReproScenarioID = "water-breath-repro"
    // waterReproAccount is the fresh account owned by the reproduction.
    waterReproAccount = "temp89"
    // waterReproPassword is the account password (the account name).
    waterReproPassword = "temp89"
    // waterReproLevel is the injected elven fighter level.
    waterReproLevel = int32(15)
    // The dry start: the elven village street inside the water cuboid XY box.
    waterReproSpawnX = int32(44584)
    waterReproSpawnY = int32(46944)
    waterReproSpawnZ = int32(-2984)
    // The low waypoint 400 units east inside the cuboid, and the dry terrain
    // height at that spot.
    waterReproMoveX = int32(44984)
    waterReproMoveY = int32(46944)
    waterReproDryZ  = int32(-2992)
    waterReproLowZ  = int32(-3848)
    // waterReproDryStartWait is the clean dry observation before the move.
    waterReproDryStartWait = 2 * time.Second
    // waterReproHoldPeriod is the dry ValidatePosition cadence.
    waterReproHoldPeriod = time.Second
    // waterReproWindow bounds the wait for the dry death after the validate.
    waterReproWindow = 5 * time.Minute
    // waterReproTimeout bounds the scenario including startup and teardown.
    waterReproTimeout = 6 * time.Minute
    // waterReproSamplePeriod is the vitals sampling cadence.
    waterReproSamplePeriod = 250 * time.Millisecond
)

// The scenario check ids of the minimal reproduction.
const (
    waterReproCheckDryStart  = "repro-dry-start"
    waterReproCheckGauge     = "repro-gauge"
    waterReproCheckHeld      = "repro-gauge-held"
    waterReproCheckDryDamage = "repro-dry-damage"
    waterReproCheckDryDeath  = "repro-dry-death"
)

// waterReproChecks is the initial check list of the reproduction.
func waterReproChecks() []Check {
    return []Check{
        {
            ID: checkOnline, Label: labelEnteredWorld, Done: false,
            Detail: "",
        },
        {
            ID:     waterReproCheckDryStart,
            Label:  "started dry without the breath gauge",
            Done:   false,
            Detail: "",
        },
        {
            ID:     waterReproCheckGauge,
            Label:  "the cyan gauge started on the low move",
            Done:   false,
            Detail: "",
        },
        {
            ID:     waterReproCheckHeld,
            Label:  "the gauge stayed active at dry coordinates",
            Done:   false,
            Detail: "",
        },
        {
            ID:     waterReproCheckDryDamage,
            Label:  "breath damage landed on dry ground",
            Done:   false,
            Detail: "",
        },
        {
            ID:     waterReproCheckDryDeath,
            Label:  "the character died on dry ground",
            Done:   false,
            Detail: "",
        },
    }
}

// waterReproReset builds the dry level 15 start state of the reproduction.
func waterReproReset() characterReset {
    hp, mp, cp := farmEfficiencyVitals(waterReproLevel)

    return characterReset{
        Account: waterReproAccount,
        Char:    waterReproAccount,
        Level:   waterReproLevel,
        Exp:     soakExperienceTable[waterReproLevel-1],
        SP:      0,
        Adena:   0,
        Items:   nil,
        X:       waterReproSpawnX,
        Y:       waterReproSpawnY,
        Z:       waterReproSpawnZ,
        MaxHP:   hp,
        MaxMP:   mp,
        MaxCP:   cp,
    }
}

// prepareWaterRepro ensures the character and injects the dry start state.
func prepareWaterRepro(m *Manager, test *Test) error {
    if err := m.ensureCharacter(waterReproAccount, waterReproPassword,
        waterReproAccount, test.appendLog); err != nil {
        return fmt.Errorf("ensure character: %w", err)
    }
    time.Sleep(ensurePause)
    if err := m.injectReset(waterReproReset(), test); err != nil {
        return fmt.Errorf("inject start state: %w", err)
    }
    time.Sleep(ensurePause)

    return nil
}

// waterReproSession is the live raw session of the reproduction.
type waterReproSession struct {
    game       *connection.GameClient
    tracker    *state.Bot
    obs        *waterBotObservation
    cancel     context.CancelFunc
    holdCancel context.CancelFunc
    done       chan struct{}
}

// stopHold stops the dry ValidatePosition hold loop.
func (s *waterReproSession) stopHold() {
    if s.holdCancel != nil {
        s.holdCancel()
        s.holdCancel = nil
    }
}

// close stops the session and closes the transport.
func (s *waterReproSession) close() {
    s.stopHold()
    s.cancel()
    select {
    case <-s.done:
    case <-time.After(10 * time.Second):
    }
    _ = s.game.Close()
}

// openWaterReproSession opens the world session with the observation tap.
func openWaterReproSession(
    ctx context.Context, m *Manager,
) (*waterReproSession, error) {
    tracker := m.registryTracker(waterReproAccount)
    tracker.ResetSession()
    obs := newWaterBotObservation(waterReproAccount, tracker, m.engine,
        time.Now())
    m.setSessionTap(waterReproAccount, obs.onRecv, obs.onSend)
    auth, game, err := m.openGame(waterReproAccount, waterReproPassword,
        m.proxy)
    if err != nil {
        m.clearSessionTaps()

        return nil, err
    }
    game.SetTracker(tracker)
    m.wireSessionTaps(game, waterReproAccount, nil)
    charList, err := game.Authenticate(gameSessionParams(auth))
    if err != nil {
        _ = game.Close()
        m.clearSessionTaps()

        return nil, fmt.Errorf("game authentication: %w", err)
    }
    accSlot, _, found := charList.FindCharacterByName(waterReproAccount)
    if !found {
        _ = game.Close()
        m.clearSessionTaps()

        return nil, errors.New("character missing after reset")
    }
    if err := game.EnterWorld(int32(accSlot)); err != nil {
        _ = game.Close()
        m.clearSessionTaps()

        return nil, fmt.Errorf("enter world: %w", err)
    }
    runCtx, cancel := context.WithCancel(ctx)
    done := make(chan struct{}, 1)
    go func() {
        _ = game.Run(runCtx, waterReproAccount)
        done <- struct{}{}
    }()

    return &waterReproSession{
        game: game, tracker: tracker, obs: obs, cancel: cancel,
        holdCancel: nil, done: done,
    }, nil
}

// waterReproScenario runs the minimal deterministic reproduction.
func waterReproScenario(
    ctx context.Context, m *Manager, t *Test,
) error {
    test := t
    test.setChecks(waterReproChecks())
    if err := prepareWaterRepro(m, test); err != nil {
        return err
    }
    sess, err := openWaterReproSession(ctx, m)
    if err != nil {
        return fmt.Errorf("open raw session: %w", err)
    }
    defer func() {
        sess.close()
        m.clearSessionTaps()
    }()
    if !waitWaterBreathReady(ctx, sess.tracker, sess.done) {
        return errors.New("the character did not enter the world")
    }
    test.updateCheck(checkOnline, true, "entered the dry village street")
    test.appendLog("water-breath-repro: online at the dry start")
    if !checkWaterReproDryStart(ctx, test, sess) {
        return errors.New("the dry start was not clean")
    }
    if err := runWaterReproScript(ctx, test, sess); err != nil {
        return err
    }
    observed := observeWaterRepro(ctx, sess)

    return verdictWaterRepro(test, sess, observed)
}

// checkWaterReproDryStart verifies no gauge and dry terrain before the move.
func checkWaterReproDryStart(
    ctx context.Context, test *Test, sess *waterReproSession,
) bool {
    select {
    case <-ctx.Done():
    case <-time.After(waterReproDryStartWait):
    }
    sess.obs.sample(time.Now(), sess.tracker)
    snap := sess.obs.snapshot()
    terrain, known := waterTerrainAbove(sess.obs.engine,
        waterReproSpawnX, waterReproSpawnY)
    dry := known && terrain > elvenWaterMaxZ
    ok := snap.gaugeStarts == 0 && !snap.gaugeActive && dry &&
        sess.tracker.Status() == state.StatusOnline
    detail := fmt.Sprintf("gaugeStarts=%d terrain=%d dry=%t",
        snap.gaugeStarts, terrain, dry)
    test.updateCheck(waterReproCheckDryStart, ok, detail)
    test.appendLog("water-breath-repro: dry start " + detail)

    return ok
}

// waterStaleScript is the shared stale water entry script of the repro and
// fix scenarios: walk to the low waypoint, wait for the cyan gauge and the
// arrival, then validate the dry station and start the dry hold.
type waterStaleScript struct {
    label         string
    checkID       string
    game          gameSender
    tracker       *state.Bot
    obs           *waterBotObservation
    setHoldCancel func(context.CancelFunc)
    hold          func(context.Context)
}

// runWaterStaleScript executes the shared stale entry steps.
func runWaterStaleScript(
    ctx context.Context, test *Test, script waterStaleScript,
) error {
    arrivalsBefore := script.obs.snapshot().selfArrivals
    err := script.game.WalkTo(waterReproMoveX, waterReproMoveY,
        waterReproLowZ)
    if err != nil {
        return fmt.Errorf("walk low: %w", err)
    }
    script.obs.notifyEvent(time.Now(), "walk-low", fmt.Sprintf(
        "target=(%d,%d,%d)", waterReproMoveX, waterReproMoveY,
        waterReproLowZ))
    if !waitWaterBreathGauge(ctx, script.obs) {
        test.updateCheck(script.checkID, false,
            "no cyan gauge after the low move")

        return errors.New("the low move did not start the cyan gauge")
    }
    snap := script.obs.snapshot()
    test.updateCheck(script.checkID, true, fmt.Sprintf(
        "cyan gauge %d ms", snap.gaugeMax))
    test.appendLog(fmt.Sprintf(
        "%s: cyan gauge started max=%d ms",
        script.label, snap.gaugeMax))
    if !waitWaterBreathArrival(ctx, script.tracker, waterReproMoveX,
        waterReproMoveY, waterReproLowZ) {
        return errors.New("the low move did not reach the waypoint")
    }
    if !waitWaterBreathSelfArrival(ctx, script.obs, arrivalsBefore) {
        return errors.New("the server did not broadcast the low arrival")
    }
    if err := script.game.ClaimValidatePosition(waterReproMoveX,
        waterReproMoveY, waterReproDryZ, 0); err != nil {
        return fmt.Errorf("dry validate: %w", err)
    }
    script.obs.notifyEvent(time.Now(), "verify-dry", fmt.Sprintf(
        "pos=(%d,%d,%d)", waterReproMoveX, waterReproMoveY,
        waterReproDryZ))
    test.appendLog(fmt.Sprintf(
        "%s: dry validate sent pos=(%d,%d,%d)",
        script.label, waterReproMoveX, waterReproMoveY, waterReproDryZ))
    holdCtx, cancelHold := context.WithCancel(ctx)
    script.setHoldCancel(cancelHold)
    go script.hold(holdCtx)

    return nil
}

// runWaterReproScript walks to the low waypoint, then validates dry terrain.
func runWaterReproScript(
    ctx context.Context, test *Test, sess *waterReproSession,
) error {
    return runWaterStaleScript(ctx, test, waterStaleScript{
        label:   "water-breath-repro",
        checkID: waterReproCheckGauge,
        game:    sess.game,
        tracker: sess.tracker,
        obs:     sess.obs,
        setHoldCancel: func(cancel context.CancelFunc) {
            sess.holdCancel = cancel
        },
        hold: func(holdCtx context.Context) {
            holdWaterReproDry(holdCtx, sess)
        },
    })
}

// holdWaterReproDry keeps reporting the dry station like an idle client.
func holdWaterReproDry(ctx context.Context, sess *waterReproSession) {
    ticker := time.NewTicker(waterReproHoldPeriod)
    defer ticker.Stop()
    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            _ = sess.game.ClaimValidatePosition(waterReproMoveX,
                waterReproMoveY, waterReproDryZ, 0)
        }
    }
}

// waterReproObservation is the folded live observation of the window.
type waterReproObservation struct {
    snap         waterBotSnapshot
    sawDryActive bool
    heldAtDryHit bool
}

// observeWaterRepro samples the bot until the dry death or the window end.
func observeWaterRepro(
    ctx context.Context, sess *waterReproSession,
) waterReproObservation {
    deadline := time.Now().Add(waterReproWindow)
    var observed waterReproObservation
    for {
        now := time.Now()
        sess.obs.sample(now, sess.tracker)
        snap := sess.obs.snapshot()
        observed.snap = snap
        if snap.gaugeActive && !snap.deadSeen {
            observed.sawDryActive = true
        }
        if snap.dryBreathHits > 0 && snap.gaugeActive &&
            snap.gaugeClears == 0 {
            observed.heldAtDryHit = true
        }
        if snap.deadSeen || ctx.Err() != nil || !now.Before(deadline) {
            return observed
        }
        select {
        case <-ctx.Done():
        case <-time.After(waterReproSamplePeriod):
        }
    }
}

// verdictWaterRepro folds the observation into the pass/fail contract.
func verdictWaterRepro(
    test *Test, sess *waterReproSession, observed waterReproObservation,
) error {
    snap := observed.snap
    gaugeOK := snap.gaugeStarts > 0
    heldOK := gaugeOK && observed.sawDryActive &&
        observed.heldAtDryHit
    heldDetail := fmt.Sprintf(
        "clears=%d active=%t atDryHit=%t",
        snap.gaugeClears, observed.sawDryActive, observed.heldAtDryHit)
    test.updateCheck(waterReproCheckHeld, heldOK, heldDetail)
    terrain, known := waterTerrainAbove(sess.obs.engine,
        snap.lastBreathX, snap.lastBreathY)
    damageOK := snap.dryBreathHits > 0 && known &&
        terrain > elvenWaterMaxZ
    damageDetail := fmt.Sprintf(
        "dryHits=%d damage=%d pos=%s terrain=%d",
        snap.dryBreathHits, snap.breathDamage, snap.lastBreathPos,
        terrain)
    test.updateCheck(waterReproCheckDryDamage, damageOK, damageDetail)
    deathOK := snap.deadSeen && damageOK
    deathDetail := fmt.Sprintf("dead=%t hpMin=%.1f%%",
        snap.deadSeen, snap.hpMinPct)
    test.updateCheck(waterReproCheckDryDeath, deathOK, deathDetail)
    test.appendLog("water-breath-repro: held " + heldDetail)
    test.appendLog("water-breath-repro: damage " + damageDetail)
    test.appendLog("water-breath-repro: death " + deathDetail)
    var broken []string
    if !gaugeOK {
        broken = append(broken, waterReproCheckGauge)
    }
    if !heldOK {
        broken = append(broken, waterReproCheckHeld)
    }
    if !damageOK {
        broken = append(broken, waterReproCheckDryDamage)
    }
    if !deathOK {
        broken = append(broken, waterReproCheckDryDeath)
    }
    if len(broken) > 0 {
        return fmt.Errorf("water breath repro checks failed: %v", broken)
    }
    deadMS := snap.firstDeadAt.Sub(snap.gaugeStartAt).Milliseconds()
    test.appendLog(fmt.Sprintf(
        "water-breath-repro: reproduced - gauge %d ms, %d dry hits,"+
            " death %d ms after gauge hp=%.1f%%", snap.gaugeMax,
        snap.dryBreathHits, deadMS, snap.hpMinPct))

    return nil
}
