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
    "github.com/melg8/swarm/internal/swarm/hunt"
    "github.com/melg8/swarm/internal/swarm/state"
)

// The water breath gauge fix acceptance: the fresh elven fighter temp99 is
// driven through the deterministic stale water entry path (the low Z move
// that starts the cyan breath gauge, then the dry village station that keeps
// it alive) while the real hunt loop runs in the manual idle phase with the
// geodata navigator. The fix must detect the active cyan gauge over dry ground,
// push the dry geodata height and force the server zone revalidation so the
// gauge clears without breath damage or death.

const (
    // waterFixScenarioID is the fix acceptance registry id.
    waterFixScenarioID = "water-breath-fix"
    // waterFixAccount is the fresh account owned by the fix scenario.
    waterFixAccount = "temp99"
    // waterFixPassword is the account password (the account name).
    waterFixPassword = "temp99"
    // waterFixDryStartWait is the clean dry observation before the move.
    waterFixDryStartWait = 2 * time.Second
    // waterFixClearWait bounds the wait for the clear after the loop runs.
    waterFixClearWait = 30 * time.Second
    // waterFixStabilityWindow confirms the cleared gauge stays clear.
    waterFixStabilityWindow = 4 * time.Second
    // waterFixSamplePeriod is the vitals and observation sampling cadence.
    waterFixSamplePeriod = 100 * time.Millisecond
    // waterFixTimeout bounds the scenario including startup and teardown.
    waterFixTimeout = 3 * time.Minute
    // waterFixShutdownGrace bounds the session and loop teardown.
    waterFixShutdownGrace = 15 * time.Second
)

// The scenario check ids of the fix acceptance.
const (
    waterFixCheckDryStart = "fix-dry-start"
    waterFixCheckGauge    = "fix-gauge"
    waterFixCheckTrigger  = "fix-trigger"
    waterFixCheckCleared  = "fix-cleared"
    waterFixCheckNoDamage = "fix-no-damage"
    waterFixCheckAlive    = "fix-alive"
)

// waterFixChecks is the initial check list of the fix acceptance.
func waterFixChecks() []Check {
    return []Check{
        {
            ID: checkOnline, Label: labelEnteredWorld, Done: false,
            Detail: "",
        },
        {
            ID:    waterFixCheckDryStart,
            Label: "started dry without the breath gauge",
            Done:  false, Detail: "",
        },
        {
            ID:    waterFixCheckGauge,
            Label: "the cyan gauge started on the low move",
            Done:  false, Detail: "",
        },
        {
            ID:    waterFixCheckTrigger,
            Label: "the bot forced the zone revalidation",
            Done:  false, Detail: "",
        },
        {
            ID:    waterFixCheckCleared,
            Label: "the cyan gauge cleared on dry ground",
            Done:  false, Detail: "",
        },
        {
            ID:    waterFixCheckNoDamage,
            Label: "no breath damage landed on dry ground",
            Done:  false, Detail: "",
        },
        {
            ID:    waterFixCheckAlive,
            Label: "stayed alive on dry ground",
            Done:  false, Detail: "",
        },
    }
}

// waterFixReset builds the dry level 15 start state of the fix scenario.
func waterFixReset() characterReset {
    reset := waterReproReset()
    reset.Account = waterFixAccount
    reset.Char = waterFixAccount

    return reset
}

// prepareWaterFix ensures the character and injects the dry start state.
func prepareWaterFix(m *Manager, test *Test) error {
    if err := m.ensureCharacter(waterFixAccount, waterFixPassword,
        waterFixAccount, test.appendLog); err != nil {
        return fmt.Errorf("ensure character: %w", err)
    }
    time.Sleep(ensurePause)
    if err := m.injectReset(waterFixReset(), test); err != nil {
        return fmt.Errorf("inject start state: %w", err)
    }
    time.Sleep(ensurePause)

    return nil
}

// waterFixSession is the live session of the fix acceptance: the raw game
// client with the observation tap and the hunt loop started after the stale
// hold is established.
type waterFixSession struct {
    game       *connection.GameClient
    tracker    *state.Bot
    obs        *waterBotObservation
    cancel     context.CancelFunc
    holdCancel context.CancelFunc
    stopLoop   func()
    done       chan struct{}
}

// stopHold stops the dry ValidatePosition hold loop.
func (s *waterFixSession) stopHold() {
    if s.holdCancel != nil {
        s.holdCancel()
        s.holdCancel = nil
    }
}

// close stops the hold and loop and closes the transport.
func (s *waterFixSession) close() {
    s.stopHold()
    if s.stopLoop != nil {
        s.stopLoop()
        s.stopLoop = nil
    }
    s.cancel()
    select {
    case <-s.done:
    case <-time.After(waterFixShutdownGrace):
    }
    _ = s.game.Close()
}

// openWaterFixSession opens the world session with the observation tap.
func openWaterFixSession(
    ctx context.Context, m *Manager,
) (*waterFixSession, error) {
    tracker := m.registryTracker(waterFixAccount)
    tracker.ResetSession()
    obs := newWaterBotObservation(waterFixAccount, tracker, m.engine,
        time.Now())
    m.setSessionTap(waterFixAccount, obs.onRecv, obs.onSend)
    auth, game, err := m.openGame(waterFixAccount, waterFixPassword,
        m.proxy)
    if err != nil {
        m.clearSessionTaps()

        return nil, err
    }
    game.SetTracker(tracker)
    m.wireSessionTaps(game, waterFixAccount, nil)
    charList, err := game.Authenticate(gameSessionParams(auth))
    if err != nil {
        _ = game.Close()
        m.clearSessionTaps()

        return nil, fmt.Errorf("game authentication: %w", err)
    }
    accSlot, _, found := charList.FindCharacterByName(waterFixAccount)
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
        _ = game.Run(runCtx, waterFixAccount)
        done <- struct{}{}
    }()

    return &waterFixSession{
        game: game, tracker: tracker, obs: obs, cancel: cancel,
        holdCancel: nil, stopLoop: nil, done: done,
    }, nil
}

// startWaterFixLoop starts the real hunt loop of the session in the manual
// idle phase with the geodata navigator: only the stale water breath recovery
// may act while the scenario holds the dry position.
func (s *waterFixSession) startWaterFixLoop(
    ctx context.Context, m *Manager, logLine func(string),
) {
    loop := hunt.NewLoop(s.game, s.tracker)
    loop.SetLogger(sessionLogger(s.tracker, logLine))
    if m.engine != nil {
        loop.SetNavigator(hunt.NewNavigator(m.engine))
    }
    loop.SetAutonomy(false)
    s.stopLoop = startSessionLoop(ctx, loop.Run)
}

// waterFixScenario runs the live fix acceptance.
func waterFixScenario(
    ctx context.Context, m *Manager, t *Test,
) error {
    test := t
    test.setChecks(waterFixChecks())
    if err := prepareWaterFix(m, test); err != nil {
        return err
    }
    sess, err := openWaterFixSession(ctx, m)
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
    test.appendLog("water-breath-fix: online at the dry start")
    if !checkWaterFixDryStart(ctx, test, sess) {
        return errors.New("the dry start was not clean")
    }
    if err := runWaterFixScript(ctx, test, sess); err != nil {
        return err
    }
    sess.startWaterFixLoop(ctx, m, test.appendLog)
    observed := observeWaterFix(ctx, sess, waterFixClearWait)

    return verdictWaterFix(test, sess, observed)
}

// checkWaterFixDryStart verifies no gauge and dry terrain before the move.
func checkWaterFixDryStart(
    ctx context.Context, test *Test, sess *waterFixSession,
) bool {
    select {
    case <-ctx.Done():
    case <-time.After(waterFixDryStartWait):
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
    test.updateCheck(waterFixCheckDryStart, ok, detail)
    test.appendLog("water-breath-fix: dry start " + detail)

    return ok
}

// runWaterFixScript walks to the low waypoint, validates the dry station and
// keeps holding it like an idle client while the loop will run.
func runWaterFixScript(
    ctx context.Context, test *Test, sess *waterFixSession,
) error {
    return runWaterStaleScript(ctx, test, waterStaleScript{
        label:   "water-breath-fix",
        checkID: waterFixCheckGauge,
        game:    sess.game,
        tracker: sess.tracker,
        obs:     sess.obs,
        setHoldCancel: func(cancel context.CancelFunc) {
            sess.holdCancel = cancel
        },
        hold: func(holdCtx context.Context) {
            holdWaterFixDry(holdCtx, sess)
        },
    })
}

// holdWaterFixDry keeps reporting the dry station like an idle client.
func holdWaterFixDry(ctx context.Context, sess *waterFixSession) {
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

// waterFixObservation is the folded live observation of the fix acceptance.
type waterFixObservation struct {
    snap               waterBotSnapshot
    cleared            bool
    clearedOnDry       bool
    clearTerrain       int32
    reactivated        bool
    trackerGaugeActive bool
}

// waterFixGaugeCleared reports whether the observer saw the gauge clear and
// hold the cleared state.
func waterFixGaugeCleared(snap waterBotSnapshot) bool {
    return snap.gaugeClears > 0 && !snap.gaugeActive
}

// noteClear records the first clear transition and the terrain under the
// tracked position at that moment.
func (o *waterFixObservation) noteClear(
    now time.Time, sess *waterFixSession, snap waterBotSnapshot,
) {
    o.cleared = true
    x, y, _, ok := sess.tracker.SelfPosition()
    if ok {
        terrain, known := waterTerrainAbove(sess.obs.engine, x, y)
        o.clearTerrain = terrain
        o.clearedOnDry = known && terrain > elvenWaterMaxZ
    }
    sess.obs.notifyEvent(now, "fix-clear", fmt.Sprintf(
        "terrain=%d dry=%t triggers=%d",
        o.clearTerrain, o.clearedOnDry, snap.triggerSends))
}

// waterFixStopped reports whether the observation loop reached a stop
// condition: death, cancellation or the clear wait deadline.
func waterFixStopped(
    ctx context.Context, snap waterBotSnapshot,
    clearedAt time.Time, now time.Time, deadline time.Time,
) bool {
    if snap.deadSeen || ctx.Err() != nil {
        return true
    }

    return clearedAt.IsZero() && now.After(deadline)
}

// observeWaterFix samples the bot until the gauge clears and the stability
// window passes, the character dies or the wait deadline expires.
func observeWaterFix(
    ctx context.Context, sess *waterFixSession, wait time.Duration,
) waterFixObservation {
    deadline := time.Now().Add(wait)
    var observed waterFixObservation
    var clearedAt time.Time
    for {
        now := time.Now()
        sess.obs.sample(now, sess.tracker)
        snap := sess.obs.snapshot()
        observed.snap = snap
        if clearedAt.IsZero() && waterFixGaugeCleared(snap) {
            clearedAt = now
            observed.noteClear(now, sess, snap)
        }
        if !clearedAt.IsZero() {
            if snap.gaugeActive {
                observed.reactivated = true
            }
            if now.Sub(clearedAt) >= waterFixStabilityWindow {
                break
            }
        }
        if waterFixStopped(ctx, snap, clearedAt, now, deadline) {
            break
        }
        select {
        case <-ctx.Done():
        case <-time.After(waterFixSamplePeriod):
        }
    }
    active, _ := sess.tracker.SelfBreathGauge()
    observed.trackerGaugeActive = active

    return observed
}

// waterFixVerdict is the boolean result of one fix observation.
type waterFixVerdict struct {
    gaugeOK    bool
    triggerOK  bool
    clearedOK  bool
    noDamageOK bool
    aliveOK    bool
}

// evaluateWaterFix computes the verdict booleans of the observation.
func evaluateWaterFix(
    sess *waterFixSession, observed waterFixObservation,
) waterFixVerdict {
    snap := observed.snap

    return waterFixVerdict{
        gaugeOK:    waterFixGaugeOK(snap),
        triggerOK:  snap.triggerSends > 0,
        clearedOK:  waterFixClearedOK(observed, snap),
        noDamageOK: waterFixNoDamageOK(snap),
        aliveOK:    waterFixAliveOK(sess, observed, snap),
    }
}

// waterFixGaugeOK reports whether the cyan gauge started with a max time.
func waterFixGaugeOK(snap waterBotSnapshot) bool {
    return snap.gaugeStarts > 0 && snap.gaugeMax > 0
}

// waterFixClearedOK reports whether the gauge cleared on dry ground and
// stayed clear through the stability window.
func waterFixClearedOK(
    observed waterFixObservation, snap waterBotSnapshot,
) bool {
    return observed.cleared && observed.clearedOnDry &&
        waterFixGaugeCleared(snap) && !observed.reactivated
}

// waterFixNoDamageOK reports whether no breath hit landed on the character.
func waterFixNoDamageOK(snap waterBotSnapshot) bool {
    return snap.breathHits == 0 && snap.dryBreathHits == 0
}

// waterFixAliveOK reports whether the character stayed alive, online and
// free of the tracked breath gauge at the end of the observation.
func waterFixAliveOK(
    sess *waterFixSession, observed waterFixObservation,
    snap waterBotSnapshot,
) bool {
    return !snap.deadSeen && snap.hpMinPct > 0 &&
        !sess.tracker.SelfDead() &&
        sess.tracker.Status() == state.StatusOnline &&
        !observed.trackerGaugeActive
}

// broken lists the failed check ids of the verdict.
func (v waterFixVerdict) broken() []string {
    checks := []struct {
        ok bool
        id string
    }{
        {v.gaugeOK, waterFixCheckGauge},
        {v.triggerOK, waterFixCheckTrigger},
        {v.clearedOK, waterFixCheckCleared},
        {v.noDamageOK, waterFixCheckNoDamage},
        {v.aliveOK, waterFixCheckAlive},
    }
    var broken []string
    for _, check := range checks {
        if !check.ok {
            broken = append(broken, check.id)
        }
    }

    return broken
}

// verdictWaterFix folds the observation into the pass/fail contract.
func verdictWaterFix(
    test *Test, sess *waterFixSession, observed waterFixObservation,
) error {
    snap := observed.snap
    verdict := evaluateWaterFix(sess, observed)
    triggerDetail := fmt.Sprintf("triggers=%d moves=%d validates=%d",
        snap.triggerSends, snap.moveSends, snap.validateSends)
    clearedDetail := fmt.Sprintf(
        "clears=%d active=%t dry=%t terrain=%d reactivated=%t",
        snap.gaugeClears, snap.gaugeActive, observed.clearedOnDry,
        observed.clearTerrain, observed.reactivated)
    damageDetail := fmt.Sprintf("hits=%d dryHits=%d damage=%d",
        snap.breathHits, snap.dryBreathHits, snap.breathDamage)
    aliveDetail := fmt.Sprintf(
        "dead=%t hpMin=%.1f%% online=%t trackerGauge=%t",
        snap.deadSeen, snap.hpMinPct,
        sess.tracker.Status() == state.StatusOnline,
        observed.trackerGaugeActive)

    test.updateCheck(waterFixCheckTrigger, verdict.triggerOK,
        triggerDetail)
    test.updateCheck(waterFixCheckCleared, verdict.clearedOK,
        clearedDetail)
    test.updateCheck(waterFixCheckNoDamage, verdict.noDamageOK,
        damageDetail)
    test.updateCheck(waterFixCheckAlive, verdict.aliveOK, aliveDetail)
    test.appendLog("water-breath-fix: trigger " + triggerDetail)
    test.appendLog("water-breath-fix: cleared " + clearedDetail)
    test.appendLog("water-breath-fix: damage " + damageDetail)
    test.appendLog("water-breath-fix: alive " + aliveDetail)
    broken := verdict.broken()
    if len(broken) > 0 {
        return fmt.Errorf("water breath fix checks failed: %v", broken)
    }
    test.appendLog(fmt.Sprintf(
        "water-breath-fix: fixed - gauge %d ms, cleared %d ms after "+
            "start, %d revalidation trigger(s), hpMin=%.1f%%",
        snap.gaugeMax,
        snap.gaugeClearAt.Sub(snap.gaugeStartAt).Milliseconds(),
        snap.triggerSends, snap.hpMinPct))

    return nil
}
