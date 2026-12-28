// SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
//
// SPDX-License-Identifier: MIT

package acceptance

import (
    "context"
    "fmt"
    "io"
    "log"
    "net"
    "os"
    "time"

    "github.com/melg8/swarm/internal/swarm/connection"
    "github.com/melg8/swarm/internal/swarm/hunt"
    "github.com/melg8/swarm/internal/swarm/proxy"
    "github.com/melg8/swarm/internal/swarm/state"
)

// Character creation constants of the temp elven fighters: the same
// values runBot uses (see cmd/swarm/main.go).
const (
    elfRaceID    = 1
    elfFighterID = 18
    male         = 0
    defaultHair  = 0
    defaultFace  = 0
)

// connectTimeout bounds the login and game dials of a test session.
const connectTimeout = 10 * time.Second

// sessionDialer is the shared connection dialer of the sessions.
//
//nolint:exhaustruct_v5 // the zero defaults are intended
var sessionDialer = &net.Dialer{Timeout: connectTimeout}

// ensurePause separates the creation connection from the test login: the game
// server releases the account when the connection drops, so the second login
// would race it.
const ensurePause = 2 * time.Second

// The reconnect backoff of the supervised sessions, the same shape
// runBotForever uses: a lost session reconnects after the login cooldown, a
// stable one resets the delay.
const (
    sessionReconnectMinDelay = 2 * time.Second
    sessionReconnectMaxDelay = 30 * time.Second
    sessionStableTime        = time.Minute
)

// ensureCharacter connects to the login and game server, creates the temp
// character when it is missing (a level 1 elven fighter with the starter gear
// at the creation spawn) and drops the connection without entering the world.
func (m *Manager) ensureCharacter(
    account string, password string, char string, logLine func(string),
) error {
    auth, game, err := m.openGame(account, password, m.proxy)
    if err != nil {
        return err
    }
    // The creation exchange lands in the run log too, so the prologue tells
    // whether the temp character existed or was created.
    m.tapGame(game, account)
    charList, err := game.Authenticate(gameSessionParams(auth))
    if err != nil {
        _ = game.Close()

        return fmt.Errorf("game authentication: %w", err)
    }
    charList, err = game.EnsureCharacter(connection.CharacterParams{
        Name:      char,
        Race:      elfRaceID,
        Female:    male,
        ClassID:   elfFighterID,
        HairStyle: defaultHair,
        HairColor: defaultHair,
        Face:      defaultFace,
    }, charList)
    if err != nil {
        _ = game.Close()

        return fmt.Errorf("create character: %w", err)
    }
    if _, _, found := charList.FindCharacterByName(char); !found {
        _ = game.Close()

        return fmt.Errorf("character %s missing after creation", char)
    }
    logLine("acceptance: character " + char + " ready on account " + account)

    return game.Close()
}

// gameSessionParams maps the login auth result into the game session
// parameters.
func gameSessionParams(auth *connection.AuthResult,
) connection.GameSessionParams {
    return connection.GameSessionParams{
        Account:    auth.Account,
        LoginOkID1: auth.LoginOkID1,
        LoginOkID2: auth.LoginOkID2,
        PlayOkID1:  auth.PlayOkID1,
        PlayOkID2:  auth.PlayOkID2,
    }
}

// openGame performs the shared connection prologue: the login authentication
// and the game handshake of one temp account. The registrar is the proxy the
// session registers with (nil keeps the process default, a dedicated server
// owns the relay scenario).
func (m *Manager) openGame(
    account string, password string, registrar *proxy.Server,
) (*connection.AuthResult, *connection.GameClient, error) {
    runLog := m.runLogFor(account)
    runLog.Session("login dial %s", m.login)
    loginConn, err := sessionDialer.Dial("tcp", m.login)
    if err != nil {
        runLog.Session("login dial failed: %v", err)

        return nil, nil, fmt.Errorf("login dial: %w", err)
    }
    auth, err := connection.Authenticate(loginConn, account, password)
    if err != nil {
        runLog.Session("login authentication failed: %v", err)

        return nil, nil, fmt.Errorf("authenticate: %w", err)
    }
    runLog.Session("login authenticated, the game server %d waits at %s",
        auth.ServerID, gameAddress(auth))
    if registrar != nil {
        // The emulated login server mirrors the scrambled RSA modulus of the
        // real one.
        registrar.SetRsaModulus(auth.RsaPublicKey)
    }
    runLog.Session("game dial %s", gameAddress(auth))
    gameConn, err := sessionDialer.Dial("tcp", gameAddress(auth))
    if err != nil {
        runLog.Session("game dial failed: %v", err)

        return nil, nil, fmt.Errorf("game dial: %w", err)
    }
    game, err := connection.NewGameClient(gameConn)
    if err != nil {
        runLog.Session("game handshake failed: %v", err)

        return nil, nil, fmt.Errorf("game handshake: %w", err)
    }
    runLog.Session("game handshake accepted (protocol version ok)")
    game.SetLogger(m.logger)

    return auth, game, nil
}

func gameAddress(auth *connection.AuthResult) string {
    return fmt.Sprintf("%d.%d.%d.%d:%d",
        auth.ServerIP[0], auth.ServerIP[1], auth.ServerIP[2], auth.ServerIP[3],
        auth.ServerPort)
}

func (m *Manager) tapGame(game *connection.GameClient, account string) {
    runLog := m.runLogFor(account)
    if runLog == nil {
        return
    }
    game.SetTap(runLog.Recv)
    game.SetSendTap(runLog.Send)
}

// sessionTap is the scenario observation seam of one account: raw receive
// and send packet callbacks run on the session goroutines, so they must copy
// the payload and stay cheap.
type sessionTap struct {
    recv func([]byte)
    send func([]byte)
}

// setSessionTap registers the scenario tap of one account (the scenario taps
// land on every packet of every bot it owns, beyond the single run log).
func (m *Manager) setSessionTap(
    account string, recv func([]byte), send func([]byte),
) {
    m.tapMu.Lock()
    defer m.tapMu.Unlock()
    if m.taps == nil {
        m.taps = make(map[string]*sessionTap)
    }
    m.taps[account] = &sessionTap{recv: recv, send: send}
}

// clearSessionTaps drops every scenario tap of the manager.
func (m *Manager) clearSessionTaps() {
    m.tapMu.Lock()
    defer m.tapMu.Unlock()
    m.taps = nil
}

// sessionTapFor resolves the scenario tap of one account.
func (m *Manager) sessionTapFor(account string) *sessionTap {
    m.tapMu.RLock()
    defer m.tapMu.RUnlock()

    return m.taps[account]
}

// wireSessionTaps wires the session packet taps: the run log observes every
// packet, the proxy recorder keeps its replay history (a client can attach like
// to a fleet bot) and the scenario tap observes the bots of a multi-session
// scenario.
func (m *Manager) wireSessionTaps(
    game *connection.GameClient, account string,
    proxyRecord func([]byte),
) {
    runLog := m.runLogFor(account)
    tap := m.sessionTapFor(account)
    if runLog == nil && proxyRecord == nil && tap == nil {
        return
    }
    game.SetTap(func(payload []byte) {
        if proxyRecord != nil {
            proxyRecord(payload)
        }
        if runLog != nil {
            runLog.Recv(payload)
        }
        if tap != nil && tap.recv != nil {
            tap.recv(payload)
        }
    })
    if runLog != nil || (tap != nil && tap.send != nil) {
        game.SetSendTap(func(payload []byte) {
            if runLog != nil {
                runLog.Send(payload)
            }
            if tap != nil && tap.send != nil {
                tap.send(payload)
            }
        })
    }
}

// sessionLoopHook customizes the hunt loop of one session before the goroutine
// starts: a typed fleet slot applies its wiring through it (the archer sets the
// bow gear profile like the cmd/swarm fleet does). The loop is built inside
// runSession, so a hook is the only injection point that does not fork the
// runner.
type sessionLoopHook func(*hunt.Loop)

// runSession plays the temp character until the context ends with the full
// runBot wiring: login, handshake, authentication, character selection, world
// entry, the hunt loop with the geodata navigator and the proxy registration.
// The autonomous flag mirrors -hunt: the farm scenarios hunt on their own, the
// lifetime and proxy ones stay manual. The hooks run on the fresh loop before
// Run starts.
func (m *Manager) runSession(
    ctx context.Context, account string, password string, char string,
    autonomous bool, registrar *proxy.Server, logLine func(string),
    hooks ...sessionLoopHook,
) error {
    tracker := m.registryTracker(account)
    tracker.ResetSession()

    auth, game, err := m.openGame(account, password, registrar)
    if err != nil {
        return err
    }
    game.SetTracker(tracker)

    // The proxy observes the whole session (the recorder replays it to
    // connecting C1 clients), so a real client can attach like to any fleet
    // bot.
    var proxyRecord func([]byte)
    if registrar != nil {
        sessionRecorder := registrar.RegisterSession(account, game, tracker)
        proxyRecord = sessionRecorder.Record
        defer registrar.UnregisterSession(account, sessionRecorder)
    }
    m.wireSessionTaps(game, account, proxyRecord)

    charList, err := game.Authenticate(gameSessionParams(auth))
    if err != nil {
        return fmt.Errorf("game authentication: %w", err)
    }

    // The temp character must exist before the selection: a fresh database
    // starts with an empty account, so the session creates the missing elven
    // fighter like runBot does.
    charList, err = game.EnsureCharacter(connection.CharacterParams{
        Name:      char,
        Race:      elfRaceID,
        Female:    male,
        ClassID:   elfFighterID,
        HairStyle: defaultHair,
        HairColor: defaultHair,
        Face:      defaultFace,
    }, charList)
    if err != nil {
        return fmt.Errorf("prepare character: %w", err)
    }

    slot, charInfo, found := charList.FindCharacterByName(char)
    if !found {
        return fmt.Errorf("character %s not found", char)
    }
    logLine(fmt.Sprintf("acceptance: playing %s, level %d",
        charInfo.Name, charInfo.Level))

    if err := game.EnterWorld(int32(slot)); err != nil {
        return fmt.Errorf("enter world: %w", err)
    }
    logLine("acceptance: entered the world")

    // The hunt loop always runs: with autonomy it hunts, shops and learns on
    // its own, without it executes manual commands only (the web UI stays
    // interactive). The loop rides its own session context: the supervisor
    // context outlives every session, so a loop started on it would keep
    // ticking against the closed client after a relogin.
    loop := hunt.NewLoop(game, tracker)
    wireSessionLoop(m, loop, tracker, autonomous, logLine, hooks)
    stopLoop := startSessionLoop(ctx, loop.Run)
    defer stopLoop()

    return game.Run(ctx, char)
}

// startSessionLoop starts the hunt loop on a cancellable child of the
// supervisor context and returns the stop function that cancels the child and
// joins the goroutine. A loop started on the long-lived supervisor context
// outlived its session, spamming "use of closed network connection" and
// doubling every decision. The stop runs on every session return path, so the
// next session starts with exactly one loop.
func startSessionLoop(
    ctx context.Context, run func(context.Context),
) func() {
    sessionCtx, cancel := context.WithCancel(ctx)
    done := make(chan struct{})
    go func() {
        defer close(done)
        run(sessionCtx)
    }()

    return func() {
        cancel()
        <-done
    }
}

// wireSessionLoop builds the hunt loop of one session: the logger mirror, the
// navigator (the mesh corridor search when the mesh loaded, the pure grid
// navigator otherwise), the autonomy switch and the type hooks of the typed
// fleet slots.
func wireSessionLoop(
    m *Manager, loop *hunt.Loop, tracker *state.Bot, autonomous bool,
    logLine func(string), hooks []sessionLoopHook,
) {
    loop.SetLogger(sessionLogger(tracker, logLine))
    if m.engine != nil && m.mesh != nil {
        // The scenarios plan through the same mesh corridor search the fleet
        // bot serves; the pure grid navigator answers a different walk.
        loop.SetNavigator(hunt.NewNavmeshNavigator(m.engine, m.mesh))
    } else if m.engine != nil {
        loop.SetNavigator(hunt.NewNavigator(m.engine))
    }
    if autonomous {
        loop.SetHuntingZoneRegion("elven")
    } else {
        loop.SetAutonomy(false)
    }
    for _, hook := range hooks {
        hook(loop)
    }
}

// joinSessionDone joins a supervised session goroutine and discards its error:
// the scenario verdict already names the outcome.
func joinSessionDone(done <-chan error) {
    <-done //nolint:errcheck // teardown join, the error is moot
}

// runSessionSupervised keeps the temp session alive like runBotForever: a lost
// session (the emergency logout, a server kick, a transport error) reconnects
// after the tracker login cooldown with a growing backoff, and the run context
// ends the loop. The supervisor returns when the context ends; the loop itself
// never gives up.
func (m *Manager) runSessionSupervised(
    ctx context.Context, account string, password string, char string,
    registrar *proxy.Server, logLine func(string),
    hooks ...sessionLoopHook,
) {
    delay := sessionReconnectMinDelay
    for {
        started := time.Now()
        err := m.runSession(ctx, account, password, char, true,
            registrar, logLine, hooks...)
        if ctx.Err() != nil {
            return
        }
        if err != nil {
            logLine("acceptance: session lost, reconnecting: " + err.Error())
        }
        tracker := m.registryTracker(account)
        if cooldown := tracker.LoginCooldownRemaining(); cooldown > delay {
            logLine("acceptance: the login cooldown holds the reconnect " +
                "back for " + cooldown.String())
            delay = cooldown
        }
        if time.Since(started) >= sessionStableTime {
            delay = sessionReconnectMinDelay
        }
        logLine("acceptance: reconnecting in " + delay.String())
        select {
        case <-ctx.Done():
            return
        case <-time.After(delay):
        }
        delay = min(delay*2, sessionReconnectMaxDelay)
    }
}

func (m *Manager) registryTracker(account string) *state.Bot {
    if bot, ok := m.registry.Get(account); ok {
        return bot
    }

    return state.NewBot(account)
}

// sessionLogger builds the hunt loop logger: the console copy and the mirrored
// test log lines, so the hunt decisions explain the scenario like the fleet
// sessions.
func sessionLogger(
    tracker *state.Bot, logLine func(string),
) *log.Logger {
    return log.New(io.MultiWriter(os.Stdout, logMirror{
        tracker: tracker,
        logLine: logLine,
    }), "", log.LstdFlags)
}

// logMirror forwards the hunt log lines into the tracker event log and the test
// log.
type logMirror struct {
    tracker *state.Bot
    logLine func(string)
}

func (m logMirror) Write(p []byte) (int, error) {
    line := trimLogSpace(string(p))
    if line == "" {
        return len(p), nil
    }
    m.tracker.RecordEvent(line)
    m.logLine(line)

    return len(p), nil
}

func trimLogSpace(value string) string {
    start := 0
    for start < len(value) && isLogSpace(value[start]) {
        start++
    }
    end := len(value)
    for end > start && isLogSpace(value[end-1]) {
        end--
    }

    return value[start:end]
}

// isLogSpace reports a latin space character.
func isLogSpace(ch byte) bool {
    return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'
}
