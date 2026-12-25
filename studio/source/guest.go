// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/interceptor/pkg/nack"
	rtc "github.com/pion/webrtc/v4"
)

// Native guest (10.0, stage 1 of the plan "Veyra Together без WebView2").
//
// The friend's PC needs only Veyra.exe: Go speaks PeerJS, joins the owner's
// room as the browser guest would and runs the same session protocol on the
// "vc10" data connection (check number, caps, ping, offer/answer, armed,
// buzz, bye, resume proof). Video goes to VTPlay (H.264 from the owner's
// browser track or from Native RTP), game audio (Opus) to a small ffplay
// process without a window, gamepads are read by SDL3 in Go. Qt shows the
// screen through VeyraGuest (exports.go). The owner keeps the 9.3 panel.

// ---- state shown by Qt ---------------------------------------------------------

type guestPad struct {
	Slot    uint32   `json:"slot"`
	Name    string   `json:"name"`
	Buttons uint16   `json:"buttons"`
	Axes    [6]int16 `json:"axes"`
}

type guestState struct {
	Phase     string      `json:"phase"`          // idle, connecting, check, waiting, playing, resuming, ended
	AudioFlow bool        `json:"audioFlow"`      // 12.1: packets arrive, muted or not
	AudioPlay bool        `json:"audioPlay"`      // and reach the speakers
	View      *viewReport `json:"view,omitempty"` // 13.0: what VTPlay really shows
	Rumble    int         `json:"rumbleState"`

	Meeting string `json:"meeting"`
	Ways    string `json:"ways"` // 14.1: where the friend can be found (meet.go)

	Note    string  `json:"note"` // 10.5: the last quality request
	Text    string  `json:"text"`
	Error   string  `json:"error"`
	Room    string  `json:"room"`
	Check   string  `json:"check"`
	Resumed bool    `json:"resumed"`
	RTT     int     `json:"rtt"`
	Armed   bool    `json:"armed"`
	Focused bool    `json:"focused"`
	Input   string  `json:"input"` // native, panel, off
	InRTT   int     `json:"inputRtt"`
	PollHz  int     `json:"pollHz"`
	Video   string  `json:"video"` // browser, rtp, ""
	Rate    float64 `json:"rate"`
	FPS     float64 `json:"fps"`
	Frames  uint64  `json:"frames"`
	Skipped uint64  `json:"skipped"`
	Player  string  `json:"player"`
	// 10.1 latency breakdown (hostext.go): owner time per frame, packet spread
	OwnerMs  float64    `json:"ownerMs"`
	SpreadMs float64    `json:"spreadMs"`
	Audio    bool       `json:"audio"`
	Muted    bool       `json:"muted"`
	Volume   int        `json:"volume"`
	Pads     []guestPad `json:"pads"`
	Slot     int64      `json:"slot"`
	Route    string     `json:"route"`
	Version  string     `json:"version"`
	Keyboard bool       `json:"keyboard"` // 10.2: keys of the panel act as a gamepad
	Relay    bool       `json:"relay"`    // 10.2: this session goes through TURN
	Turn     string     `json:"turn"`     // saved TURN: application or server, never a key
	Reply    string     `json:"reply"`    // 10.3: the VR3 answer to a VC3 invitation
	Embed    bool       `json:"embed"`    // 10.4: video inside the Veyra window
	InRate   int        `json:"inRate"`   // 11.0: chosen input rate, 0 = automatic
	Friend   string     `json:"friend"`   // 10.7: connecting to this friend (friends.go)
	Profile  string     `json:"profile"`  // 11.0: the owner's quality profile
	Path     string     `json:"path"`     // 11.0: lan, p2p or turn: the selected ICE pair
	// 11.0: the video's numbers for the diagnostics page; absent while unknown
	Diag  map[string]any `json:"diag,omitempty"`
	Sound *soundReport   `json:"sound,omitempty"` // 13.4 (soundbox.go)
	// 13.3 (nethealth.go): the network of the last seconds, what holds the
	// picture back, and the owner's version against this PC ("old", "new")
	Net     *netReport `json:"net,omitempty"`
	Verdict string     `json:"verdict"`
	// 16.2 (homelink.go): each PC's own link to its router
	Home      *homeReport  `json:"home,omitempty"`
	OwnerHome *homeReport  `json:"ownerHome,omitempty"`
	Summary   *gameSummary `json:"summary,omitempty"` // 13.4: after the game (summary.go)
	Peer      string       `json:"peer"`
	PeerAge   string       `json:"peerAge"`
	Paused    bool         `json:"paused"`         // 14.1: the owner's Veyra gives no frames now (pause.go)
	Ask       string       `json:"ask"`            // 14.2 (ask.go): "", wait, no or late
	CanAsk    bool         `json:"canAsk"`         // the owner's Together knows the question
	Resp      *respState   `json:"resp,omitempty"` // 16.1 (response.go)
}

type guestCommand struct {
	Op     string      `json:"op"` // state, start, stop, pads, slot, audio, rumble
	Code   string      `json:"code"`
	Route  string      `json:"route"` // auto, lan
	GPU    bool        `json:"gpu"`
	Slot   *int64      `json:"slot"`
	Mute   *bool       `json:"mute"`
	Volume *int        `json:"volume"`
	Tag    string      `json:"tag"`  // update-start
	On     *bool       `json:"on"`   // keyboard
	TURN   *turnConfig `json:"turn"` // turn: save (kind "" forgets)
	View   *viewRect   `json:"view"` // 10.4: where the embedded video goes
	Dir    string      `json:"dir"`  // 10.5: quality: down or up
	Rate   *int        `json:"rate"` // 11.0: input-rate: 0, 125, 250, 500 or 1000
}

type nativeGuest struct {
	mu      sync.Mutex
	st      guestState
	cancel  context.CancelFunc
	run     uint64
	slot    int64 // chosen gamepad slot, -1 = first connected
	pads    []sdlState
	padStop chan struct{}
	effects chan [8]byte
	volume  atomic.Int32
	muted   atomic.Bool
	audioUp chan struct{} // volume changed: restart the audio sink
	keys    atomic.Bool
	copied  chan struct{} // 10.3: the VR3 answer was copied (invite.go)
	quality chan string   // 10.5: ask the owner for a lighter or better picture
	outbox  chan any      // 10.7: friend messages for the live session
	asks    chan string   // 14.2 (ask.go)
	rate    atomic.Int32  // 11.0: input send rate in Hz, 0 = automatic
	game    gameLog       // 13.4 (summary.go)
}

var guest = &nativeGuest{slot: -1, st: guestState{Phase: "idle", Input: "off", Slot: -1, Volume: 100, Route: "auto", Version: togetherVersion}}

func init() {
	guest.volume.Store(100)
	guest.keys.Store(true)
	guest.st.Keyboard = true
	guest.audioUp = make(chan struct{}, 1)
	guest.copied = make(chan struct{}, 1)
	guest.quality = make(chan string, 1)
	guest.outbox = make(chan any, 4)
	guest.asks = make(chan string, 4)
}

func (g *nativeGuest) update(f func(*guestState)) {
	g.mu.Lock()
	f(&g.st)
	g.mu.Unlock()
}

// command runs one request from Qt (or the test harness) and returns the state.
func (g *nativeGuest) command(raw []byte) []byte {
	var c guestCommand
	if len(raw) > 0 && json.Unmarshal(raw, &c) != nil {
		c.Op = "state"
	}
	if c.Op == "ui" {
		return screens.command(raw) // 16.3: how smooth the screens are (screenwatch.go)
	}
	defer func(op string, at time.Time) { screens.took(op, time.Since(at)) }(c.Op, time.Now())
	if strings.HasPrefix(c.Op, "owner-") {
		return hostNative.command(raw) // 10.2: the native owner (owner.go)
	}
	if strings.HasPrefix(c.Op, "bell") {
		return bellCommand(raw) // 14.2: calls while Veyra is closed (bell.go)
	}
	if strings.HasPrefix(c.Op, "menu") {
		return gameMenu.command(raw) // 14.2: the menu over the game (padmenu.go)
	}
	if strings.HasPrefix(c.Op, "check-") {
		return checks.command(raw) // 13.4: the check before a game (precheck.go)
	}
	if c.Op == "friends" || (strings.HasPrefix(c.Op, "friend-") && c.Op != "friend-join") {
		return friends.command(raw) // 10.7 (friends.go)
	}
	switch c.Op {
	case "pad-tune", "pad-reset", "server-save", "smooth-save", "studio-read":
		return g.configure(raw)
	case "input-rate":
		if c.Rate != nil {
			v := *c.Rate
			if v != 125 && v != 250 && v != 500 && v != 1000 {
				v = 0
			}
			g.rate.Store(int32(v))
			g.update(func(s *guestState) { s.InRate = v })
			if gt := guestGate.Load(); gt != nil {
				(*gt)() // the running session sends at the new rate
			}
		}
	case "friend-join":
		// 10.7: connect to a friend's room (friends.go): no code, no check number.
		f, ok := findFriend(c.Code)
		if !ok {
			g.update(func(s *guestState) { s.Error = "Такого друга нет в списке." })
			break
		}
		if f.Blocked {
			g.update(func(s *guestState) {
				s.Error = "«" + f.Name + "» заблокирован. Снимите блокировку в списке друзей."
			})
			break
		}
		route := validRoute(c.Route)
		friendCalls.want(f.Key) // 11.3: the friend's app shows "хочет поиграть"
		g.start(guestConfig{Code: friendRoom(f.Key), Route: route, GPU: c.GPU, Secret: f.Key, Friend: f.Name, Since: time.Now()})
	case "start":
		code, vc3, err := parseInvitation(c.Code)
		if err != nil {
			g.update(func(s *guestState) { s.Error = err.Error() })
			break
		}
		route := validRoute(c.Route)
		g.start(guestConfig{Code: code, Invite: vc3, Route: route, GPU: c.GPU})
	case "stop":
		g.stop("Сеанс завершён.")
	case "view":
		if c.View != nil {
			setPlayerView(*c.View)
		}
	case "embed":
		if c.On != nil {
			embedOn.Store(*c.On)
		}
	case "quality":
		if c.Dir == "down" || c.Dir == "up" {
			select {
			case g.quality <- c.Dir:
			default:
			}
		}
	case "ask": // 14.2: control, cancel or back (ask.go)
		g.ask(c.Dir)
	case "response": // 16.1 (response.go)
		g.respond(c.On == nil || *c.On)
	case "copied":
		select {
		case g.copied <- struct{}{}:
		default:
		}
	case "pads":
		g.watchPads()
	case "pad-view":
		return g.padViewJSON() // 10.6: the gamepad check (padview.go)
	case "slot":
		if c.Slot != nil {
			g.mu.Lock()
			g.slot = *c.Slot
			g.st.Slot = *c.Slot
			g.st.Rumble = 0
			g.mu.Unlock()
			g.regate()
		}
	case "audio":
		if c.Mute != nil {
			g.muted.Store(*c.Mute)
			g.update(func(s *guestState) { s.Muted = *c.Mute })
		}
		if c.Volume != nil {
			v := min(100, max(0, *c.Volume))
			if g.volume.Swap(int32(v)) != int32(v) {
				select {
				case g.audioUp <- struct{}{}:
				default:
				}
			}
			g.update(func(s *guestState) { s.Volume = v })
		}
	case "turn":
		if c.TURN != nil {
			if err := saveTurn(*c.TURN); err != nil {
				g.update(func(s *guestState) { s.Error = err.Error() })
			} else {
				g.update(func(s *guestState) { s.Error = "" })
			}
		}
	case "lang":
		setViewLang(c.Code)
	case "theme":
		setViewTheme(c.Code)
	case "accent":
		setViewAccent(c.Code)
	case "motion":
		return viewMotion(c.Code)
	case "frames":
		return viewFrames(c.Code) // 17.0 (cover.go)
	case "draw":
		return viewDraw(c.Code) // 17.1 (DrawOffer.qml)
	case "engine-stream":
		// 11.0 Zero Copy: this Veyra encodes the frame for Together itself, so
		// "Кадр Veyra" does not need its virtual camera (engine_windows.go).
		out, _ := json.Marshal(map[string]bool{"ready": engineStreamReady()})
		return out
	case "keyboard":
		if c.On != nil {
			g.keys.Store(*c.On)
			g.update(func(s *guestState) { s.Keyboard = *c.On })
		}
	case "rumble":
		g.watchPads()
		g.rumble(160, 160, 300)
	case "update", "update-check", "update-start":
		// 10.2: the Qt home screen also offers the one-click update (updater.go),
		// so a guest who never opens the panel gets it too.
		return qtUpdate(c.Op, c.Tag)
	case "report", "report-show", "report-state":
		return reports.command(c.Op) // 13.4 (report.go)
	case "measure":
		// A snapshot for the home latency measurement (MEASURE-RU.md).
		g.mu.Lock()
		st := g.st
		g.mu.Unlock()
		out, _ := json.MarshalIndent(map[string]any{
			"version": togetherVersion, "at": time.Now().Format(time.RFC3339), "role": "guest-native",
			"route": st.Route, "sessionRttMs": st.RTT, "video": map[string]any{"path": st.Video, "fps": st.FPS, "mbps": st.Rate, "frames": st.Frames, "skipped": st.Skipped, "player": st.Player, "ownerMs": st.OwnerMs, "frameArrivalSpreadMs": st.SpreadMs, "shown": st.View},
			"input": stats.snapshot(), "inputPath": st.Input, "audio": st.Audio,
			// 11.0: profile, input rate, the selected ICE pair and the receiver's numbers
			"profile": st.Profile, "inputRateHz": st.InRate, "path": st.Path, "rtp": st.Diag,
			"net": st.Net, "home": st.Home, "ownerHome": st.OwnerHome, "verdict": st.Verdict, "ownerVersion": st.Peer,
			"response": readResponses(), // 16.1, the newest last
		}, "", " ")
		return out
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.st.Pads = g.st.Pads[:0]
	for _, p := range g.pads {
		g.st.Pads = append(g.st.Pads, guestPad{Slot: p.Slot, Name: p.Name, Buttons: p.Buttons, Axes: p.Axes})
	}
	g.st.Embed = embedOn.Load()
	g.st.Turn = ""
	if t, ok := loadTurn(); ok {
		g.st.Turn = t.label()
	}
	out, _ := json.Marshal(g.st)
	return out
}

// ---- gamepads -----------------------------------------------------------------

// watchPads starts the SDL3 loop once; it lives while the process does,
// unless the panel's own /controllers socket already owns SDL.
func (g *nativeGuest) watchPads() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.padStop != nil {
		return
	}
	if !padBusy.CompareAndSwap(false, true) {
		return
	}
	g.padStop = make(chan struct{})
	g.effects = make(chan [8]byte, 1)
	stop, effects := g.padStop, g.effects
	go func() {
		defer guard("guest-pads")
		defer padBusy.Store(false)
		runPads(stop, effects, func(list []sdlState) bool {
			g.mu.Lock()
			changed := len(list) != len(g.pads)
			if !changed {
				for i := range list {
					if list[i].Slot != g.pads[i].Slot {
						changed = true
						break
					}
				}
			}
			if changed {
				g.st.Rumble = 0
				// Keep the explicit selection on disconnect. Never hand input to another
				// controller without the player choosing it.
			}
			g.pads = slices.Clone(list)
			g.mu.Unlock()
			if changed {
				g.regate()
			}
			return true
		}, func(slot uint32, ok bool) bool {
			if g.activeSlot() == int64(slot) {
				g.update(func(st *guestState) {
					if ok {
						st.Rumble = 1
					} else {
						st.Rumble = -1
					}
				})
			}
			return true
		})
		g.mu.Lock()
		if g.padStop == stop {
			g.padStop = nil
		}
		g.mu.Unlock()
	}()
}

// activeSlot is the chosen gamepad or the first connected one.
func (g *nativeGuest) activeSlot() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.slot >= 0 {
		return g.slot
	}
	if len(g.pads) > 0 {
		return int64(g.pads[0].Slot)
	}
	return -1
}

func (g *nativeGuest) rumble(low, high uint8, ms uint16) {
	slot := g.activeSlot()
	g.mu.Lock()
	effects := g.effects
	g.mu.Unlock()
	if slot < 0 || effects == nil {
		return
	}
	var e [8]byte
	binary.LittleEndian.PutUint32(e[:4], uint32(slot))
	e[4], e[5] = low, high
	binary.LittleEndian.PutUint16(e[6:], ms)
	select {
	case <-effects:
	default:
	}
	select {
	case effects <- e:
	default:
	}
}

// regate applies armed/slot to the input sender (native channel or panel channel 42).
var guestGate atomic.Pointer[func()]

func (g *nativeGuest) regate() {
	if f := guestGate.Load(); f != nil {
		(*f)()
	}
}

// ---- session ------------------------------------------------------------------

type guestConfig struct {
	Code  string
	Route string // auto, lan, turn
	GPU   bool
	ICE   []rtc.ICEServer // turn: resolved once, kept for a resume
	// resume
	Secret string
	Count  int
	Since  time.Time
	Invite string // 10.3: a VC3 invitation (10.4: with the room code, or alone)
	Direct bool   // 10.4: the room failed, this run uses the invitation
	Friend string // 10.7: Secret is this friend's key, Code its room
}

// patience is how long a resume (or a friend's room) is retried.
func (c guestConfig) patience() time.Duration {
	if c.Friend != "" && c.Count == 0 {
		return friendWait
	}
	return 90 * time.Second
}

// All asynchronous callbacks belong to one generation, including retry timers.
func (g *nativeGuest) updateRun(run uint64, f func(*guestState)) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if run == g.run {
		f(&g.st)
	}
}

func (g *nativeGuest) start(cfg guestConfig) { g.startRun(cfg, nil) }
func (g *nativeGuest) startRun(cfg guestConfig, previous *uint64) {
	// 13.2: only a start by the user asks for Tailscale. A reconnect tries
	// again while Tailscale comes back, and a stale one shows no error.
	if previous == nil && cfg.Route == "tailscale" && !tailscaleHere() {
		g.update(func(s *guestState) { s.Error = noTailscale })
		return
	}
	g.watchPads()
	g.mu.Lock()
	if previous != nil && g.run != *previous {
		g.mu.Unlock()
		return
	}
	if g.cancel != nil {
		g.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	g.cancel = cancel
	g.run++
	run := g.run
	g.st = guestState{Phase: "connecting", Text: "Ищем друга…", Room: cfg.Code, Input: "off", Slot: g.slot, Volume: int(g.volume.Load()), Muted: g.muted.Load(), Route: cfg.Route, Version: togetherVersion, Keyboard: g.keys.Load(), Relay: cfg.Route == "turn", InRate: int(g.rate.Load()), Resp: lastResponses()}
	if previous == nil {
		g.game.reset()
		covers.begin(friendKey(cfg.Friend, cfg.Secret))
	} else {
		g.game.again()
	}
	select {
	case <-g.copied:
	default:
	}
	for len(g.asks) > 0 {
		<-g.asks // meant for the session before
	}
	if cfg.Code == "" && cfg.Invite != "" {
		g.st.Text = "Готовим ответ на приглашение…"
	}
	if cfg.Secret != "" {
		g.st.Phase = "resuming"
		g.st.Text = "Восстанавливаем сеанс " + cfg.Code + "…"
	}
	if cfg.Friend != "" {
		g.st.Friend, g.st.Room = cfg.Friend, ""
		if cfg.Count == 0 {
			g.st.Phase, g.st.Text = "connecting", "Подключаемся к другу «"+cfg.Friend+"»…"
			if !cfg.Since.IsZero() && time.Since(cfg.Since) > 5*time.Second {
				g.st.Text = "Ждём «" + cfg.Friend + "»: у него в Veyra Together появилось, что вы хотите поиграть. Как только он нажмёт «Позвать», картинка откроется…"
			}
		}
	}
	g.mu.Unlock()
	logEvent("guest: start route=%s resume=%v invite=%v", cfg.Route, cfg.Secret != "", cfg.Invite != "")
	go func() {
		defer guard("guest-keys")
		keyboardPad(ctx, g.keys.Load, padFocused)
	}()
	go func() {
		defer guard("guest")
		next := g.session(ctx, run, cfg)
		g.mu.Lock()
		current := g.run == run
		g.mu.Unlock()
		if !current {
			return
		}
		if next != nil {
			// Reconnect to the same room with the key of the session that ended.
			delay := 2 * time.Second
			if next.Friend != "" && next.Count == 0 {
				delay = 4 * time.Second // 10.7: waiting for the friend's room
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}
			g.startRun(*next, &run)
		}
	}()
}

// ask (14.2) hands a request to the running session (ask.go).
func (g *nativeGuest) ask(what string) {
	select {
	case g.asks <- what:
	default:
	}
}

func (g *nativeGuest) stop(reason string) {
	friendCalls.unwantAll()
	g.mu.Lock()
	cancel := g.cancel
	g.cancel = nil
	g.run++
	if g.st.Phase != "idle" {
		g.over()
		g.st.Phase = "ended"
		g.st.Text = reason
		g.st.Armed = false
		g.st.Input, g.st.Video, g.st.Audio, g.st.Reply, g.st.Focused, g.st.Ask = "off", "", false, "", false, ""
	}
	g.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (g *nativeGuest) finish(run uint64, reason string, failed bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.run != run {
		return
	}
	g.run++
	if g.cancel != nil {
		g.cancel()
		g.cancel = nil
	}
	friendCalls.unwantAll()
	g.over()
	g.st.Phase = "ended"
	g.st.Armed = false
	g.st.Input, g.st.Video, g.st.Audio, g.st.Reply, g.st.Focused, g.st.Ask = "off", "", false, "", false, ""
	if failed {
		g.st.Error = reason
		g.st.Text = ""
	} else {
		g.st.Text = reason
	}
}

// over (13.4) sums the game up; the caller holds the lock.
func (g *nativeGuest) over() {
	if g.st.Phase != "ended" {
		g.st.Summary = g.game.summary("guest", g.st.Friend, time.Now())
		covers.end("guest", g.game.length(), g.game.meanPing())
	}
}

var fingerprintRE = regexp.MustCompile(`(?i)a=fingerprint:sha-256 ([0-9A-F:]+)`)

// checkNumber matches the panel: SHA-256 over both fingerprints, sorted, "|".
func checkNumber(local, remote string) (string, string) {
	var prints []string
	for _, sdp := range []string{local, remote} {
		m := fingerprintRE.FindStringSubmatch(sdp)
		if m == nil {
			return "", ""
		}
		prints = append(prints, m[1])
	}
	slices.Sort(prints)
	joined := strings.Join(prints, "|")
	sum := sha256.Sum256([]byte(joined))
	return fmt.Sprintf("%06d", binary.BigEndian.Uint32(sum[:4])%1000000), joined
}

func resumeProofHex(secret, who, prints string) string {
	key, err := hex.DecodeString(secret)
	if err != nil {
		return ""
	}
	m := hmac.New(sha256.New, key)
	m.Write([]byte("vt-resume|" + who + "|" + prints))
	return hex.EncodeToString(m.Sum(nil))
}

func guestICE(cfg guestConfig) []rtc.ICEServer {
	if hostOnly(cfg.Route) {
		return nil
	}
	if cfg.Route == "turn" {
		return cfg.ICE
	}
	return []rtc.ICEServer{{URLs: []string{"stun:stun.cloudflare.com:3478", "stun:stun.l.google.com:19302", "stun:stun1.l.google.com:19302"}}}
}

// guestPC receives the owner's browser tracks: H.264 (any common profile) and Opus.
func guestPC(cfg guestConfig) (*rtc.PeerConnection, error) {
	me := &rtc.MediaEngine{}
	fb := []rtc.RTCPFeedback{{Type: "nack"}, {Type: "nack", Parameter: "pli"}, {Type: "transport-cc"}}
	for i, profile := range []string{"42e01f", "42001f", "4d001f", "64001f"} {
		c := rtc.RTPCodecParameters{RTPCodecCapability: rtc.RTPCodecCapability{MimeType: rtc.MimeTypeH264, ClockRate: 90000, SDPFmtpLine: "level-asymmetry-allowed=1;packetization-mode=1;profile-level-id=" + profile, RTCPFeedback: fb}, PayloadType: rtc.PayloadType(102 + 2*i)}
		if err := me.RegisterCodec(c, rtc.RTPCodecTypeVideo); err != nil {
			return nil, err
		}
	}
	opus := rtc.RTPCodecParameters{RTPCodecCapability: rtc.RTPCodecCapability{MimeType: rtc.MimeTypeOpus, ClockRate: 48000, Channels: 2, SDPFmtpLine: "minptime=10;useinbandfec=1", RTCPFeedback: []rtc.RTCPFeedback{{Type: "transport-cc"}}}, PayloadType: 111}
	if err := me.RegisterCodec(opus, rtc.RTPCodecTypeAudio); err != nil {
		return nil, err
	}
	ir := &interceptor.Registry{}
	if err := rtc.ConfigureNackWithOptions(me, ir, []nack.GeneratorOption{nack.GeneratorInterval(nackEvery), nack.GeneratorSize(1024)}); err != nil {
		return nil, err
	}
	if err := rtc.ConfigureRTCPReports(ir); err != nil {
		return nil, err
	}
	if err := rtc.ConfigureTWCCSender(me, ir); err != nil {
		return nil, err
	}
	se := rtc.SettingEngine{}
	se.SetIncludeLoopbackCandidate(fastLoopback)
	applyRoute(&se, cfg.Route == "tailscale")         // the «Tailscale» choice (tailscale.go)
	se.SetSRTPReplayProtectionWindow(rtpReplayWindow) // 13.2: accept resends (rtpguest.go)
	if cfg.Code == "" && cfg.Invite != "" {
		// VC3: ICE starts with the answer, while the owner may still be
		// pasting it; Pion would give up after 30 s of checks. A lost link
		// is still noticed by the session ping within 12 s.
		se.SetICETimeouts(5*time.Second, 10*time.Minute, 2*time.Second)
	}
	api := rtc.NewAPI(rtc.WithMediaEngine(me), rtc.WithInterceptorRegistry(ir), rtc.WithSettingEngine(se))
	c := rtc.Configuration{ICEServers: guestICE(cfg)}
	if cfg.Route == "turn" {
		// As in the panel: TURN means relay only, the address stays hidden.
		c.ICETransportPolicy = rtc.ICETransportPolicyRelay
	}
	return api.NewPeerConnection(c)
}

// session runs one connection to the room. It returns the configuration of a
// resume attempt when a verified session was lost, otherwise nil.
func (g *nativeGuest) session(ctx context.Context, run uint64, cfg guestConfig) *guestConfig {
	if ctx.Err() != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	fail := func(s string) *guestConfig { g.finish(run, s, true); return nil }
	resumeOrFail := func(reason string) *guestConfig {
		if cfg.Secret != "" && time.Since(cfg.Since) < cfg.patience() {
			g.updateRun(run, func(s *guestState) {
				s.Text = "Ждём второй ПК в комнате " + cfg.Code + "…"
				if cfg.Friend != "" && cfg.Count == 0 {
					s.Text = "Ждём «" + cfg.Friend + "»: у него в Veyra Together появилось, что вы хотите поиграть. Как только он нажмёт «Позвать», картинка откроется…"
				}
			})
			return &cfg
		}
		if cfg.Friend != "" && cfg.Count == 0 {
			return fail("«" + cfg.Friend + "» так и не открыл показ. Попросите друга нажать «Позвать» и подключитесь снова.")
		}
		return fail(reason)
	}

	if cfg.Route == "turn" && len(cfg.ICE) == 0 {
		t, ok := loadTurn()
		if !ok {
			return fail("Настройте TURN: Metered или свой сервер.")
		}
		g.updateRun(run, func(s *guestState) { s.Text = "Запрашиваем TURN…" })
		ice, err := t.servers(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fail(err.Error())
		}
		cfg.ICE = ice
	}
	// 10.4: one invitation carries a room code and a VC3 offer. The room
	// (no answer needed) is tried first; without the meeting server the
	// guest goes on with the VC3 offer and shows a VR3 answer.
	fallback := func(why string) *guestConfig {
		if cfg.Code == "" || cfg.Invite == "" || cfg.Secret != "" {
			return nil
		}
		logEvent("guest: room failed (%s), using the invitation", why)
		g.updateRun(run, func(s *guestState) {
			s.Text = "Сервер встреч недоступен — подключаемся по приглашению напрямую…"
		})
		return &guestConfig{Invite: cfg.Invite, Route: cfg.Route, GPU: cfg.GPU, ICE: cfg.ICE, Direct: true}
	}
	var pj *meetPoint
	var pjIn chan peerMsg
	var signalLost <-chan struct{}
	if cfg.Code != "" {
		var err error
		pj, err = dialMeetingRetry(ctx, "vcg10-"+randomUUID(), func(n int) {
			if n > 1 {
				g.updateRun(run, func(s *guestState) {
					s.Text = fmt.Sprintf("Серверы встреч не ответили · попытка %d из 3…", n)
				})
			}
		})
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			if next := fallback(peerJSReason(err)); next != nil {
				return next
			}
			return resumeOrFail(noMeeting(err))
		}
		defer pj.close()
		pjIn = pj.in
		signalLost = pj.done
	}
	g.updateRun(run, func(x *guestState) {
		if x.Meeting = "offline"; pj != nil {
			x.Meeting, x.Ways = "primary", pj.ways()
		}
	})
	pc, err := guestPC(cfg)
	if err != nil {
		return fail("Ошибка native WebRTC")
	}
	defer pc.Close()
	var dc *rtc.DataChannel
	if cfg.Code == "" {
		dc, err = sessionChannel(pc)
	} else {
		ordered := true
		dc, err = pc.CreateDataChannel("vc10", &rtc.DataChannelInit{Ordered: &ordered})
	}
	if err != nil {
		return fail("Ошибка native WebRTC")
	}
	room := "vc10-" + cfg.Code
	conn := "dc_" + randomHex(5)

	// Events from Pion callbacks run on this goroutine, one at a time.
	events := make(chan func(), 64)
	post := func(f func()) {
		select {
		case events <- f:
		case <-ctx.Done():
		}
	}
	var inviteCands []string
	if cfg.Code == "" {
		id, offer, err := unpackInvite(cfg.Invite, "VC3")
		if err != nil {
			return fail("Проверьте приглашение VC3.")
		}
		// As the panel does: the owner's candidates wait until the answer
		// was copied, so ICE does not time out while the owner pastes it.
		inviteCands = sdpCandLine.FindAllString(offer, -1)
		if pc.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeOffer, SDP: sdpCandDrop.ReplaceAllString(offer, "")}) != nil {
			return fail("Проверьте приглашение VC3.")
		}
		answer, err := pc.CreateAnswer(nil)
		if err == nil {
			err = pc.SetLocalDescription(answer)
		}
		if err != nil {
			return fail("Не удалось согласовать соединение.")
		}
		g.updateRun(run, func(s *guestState) { s.Text = "Собираем сетевые адреса, до 12 секунд…" })
		local, err := gatherAll(ctx, pc, cfg.Route == "turn")
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fail(err.Error())
		}
		reply := packInvite("VR3", id, local)
		g.updateRun(run, func(s *guestState) {
			s.Phase, s.Reply = "reply", reply
			s.Text = "Отправьте ответ VR3 владельцу и оставьте окно открытым. Когда он вставит ответ, появится число для сверки."
		})
	} else {
		var offerSent atomic.Bool
		var early []json.RawMessage
		var earlyMu sync.Mutex
		sendCandidate := func(raw json.RawMessage) {
			payload, _ := json.Marshal(pjCandidate{Candidate: raw, Type: "data", ConnectionID: conn})
			pj.send(peerMsg{Type: "CANDIDATE", Payload: payload, Dst: room})
		}
		pc.OnICECandidate(func(c *rtc.ICECandidate) {
			if c == nil {
				return
			}
			raw, _ := json.Marshal(c.ToJSON())
			earlyMu.Lock()
			defer earlyMu.Unlock()
			if !offerSent.Load() {
				early = append(early, raw)
				return
			}
			sendCandidate(raw)
		})
		offer, err := pc.CreateOffer(nil)
		if err == nil {
			err = pc.SetLocalDescription(offer)
		}
		if err != nil {
			return fail("Ошибка native WebRTC")
		}
		payload, _ := json.Marshal(pjOffer{SDP: pjSDP{Type: "offer", SDP: offer.SDP}, Type: "data", ConnectionID: conn, Label: "vc10", Reliable: true, Serialization: "json"})
		if pj.send(peerMsg{Type: "OFFER", Payload: payload, Dst: room}) != nil {
			if next := fallback("offer send failed"); next != nil {
				return next
			}
			return resumeOrFail("Связь с серверами встреч прервалась. Проверьте интернет и начните заново.")
		}
		earlyMu.Lock()
		offerSent.Store(true)
		for _, raw := range early {
			sendCandidate(raw)
		}
		early = nil
		earlyMu.Unlock()
	}
	g.updateRun(run, func(s *guestState) {
		if s.Phase == "connecting" {
			s.Text = "Устанавливаем защищённое соединение…"
		}
	})

	s := &guestSession{g: g, run: run, cfg: cfg, ctx: ctx, pc: pc, dc: dc, post: post}
	opened := make(chan struct{})
	dc.OnOpen(func() { close(opened) })
	dc.OnMessage(func(m rtc.DataChannelMessage) {
		var v map[string]json.RawMessage
		if len(m.Data) > 65536 || json.Unmarshal(m.Data, &v) != nil {
			return
		}
		post(func() { s.receive(v) })
	})
	closed := make(chan struct{})
	var closeOnce sync.Once
	dc.OnClose(func() { closeOnce.Do(func() { close(closed) }) })
	pc.OnConnectionStateChange(func(st rtc.PeerConnectionState) {
		switch st {
		case rtc.PeerConnectionStateFailed, rtc.PeerConnectionStateClosed:
			closeOnce.Do(func() { close(closed) })
		case rtc.PeerConnectionStateDisconnected:
			post(func() {
				s.outage = time.Now()
				g.updateRun(run, func(x *guestState) {
					x.Text = "Связь прервалась · кнопки отпущены · восстанавливаем…"
				})
				s.gate()
			})
		case rtc.PeerConnectionStateConnected:
			post(func() {
				if !s.outage.IsZero() {
					d := time.Since(s.outage)
					s.outage = time.Time{}
					g.updateRun(run, func(x *guestState) {
						x.Text = fmt.Sprintf("Связь восстановлена через %.1f с", d.Seconds())
					})
					s.gate()
				}
			})
		}
	})
	pc.OnTrack(func(t *rtc.TrackRemote, rr *rtc.RTPReceiver) {
		go drainRTCP(rr) // 13.2 (rtpguest.go)
		post(func() { s.track(t) })
	})

	var remoteSet bool
	var pending []rtc.ICECandidateInit
	limit := 50 * time.Second // 14.1: the slowest way (dht.go) needs up to 20 s
	slow := time.NewTimer(7 * time.Second)
	defer slow.Stop()
	var release <-chan time.Time
	var copied chan struct{}
	if cfg.Code == "" {
		limit, release, copied = 10*time.Minute, time.After(45*time.Second), g.copied
	} else if cfg.Invite != "" && cfg.Secret == "" {
		limit = 25 * time.Second // the room did not answer: the invitation is next
	}
	deadline := time.NewTimer(limit)
	defer deadline.Stop()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	ping := time.NewTicker(1500 * time.Millisecond)
	defer ping.Stop()
	defer s.close()
	for {
		select {
		case <-ctx.Done():
			if s.ready && !s.farewell {
				s.send(map[string]any{"bye": true})
				time.Sleep(150 * time.Millisecond)
			}
			return nil
		case v := <-g.outbox:
			if s.ready {
				s.send(v)
			}
		case what := <-g.asks:
			s.askFor(what)
		case dir := <-g.quality:
			if s.ready && s.vt6 == "playing" {
				s.send(map[string]string{"vt6": "quality", "dir": dir})
				text := "Попросили владельца снизить качество."
				if dir == "up" {
					text = "Попросили владельца повысить качество."
				}
				g.updateRun(run, func(x *guestState) { x.Note = text })
			}
		case <-slow.C:
			if cfg.Code != "" && !remoteSet && !s.open && cfg.Secret == "" {
				g.updateRun(run, func(x *guestState) {
					if x.Phase == "connecting" {
						x.Text = "Ищем друга и запасными путями, это может занять до 20 секунд…"
					}
				})
			}
		case <-copied:
			copied = nil
			release = time.After(5 * time.Second)
		case <-release:
			release, copied = nil, nil
			zero := uint16(0)
			for _, row := range inviteCands {
				pc.AddICECandidate(rtc.ICECandidateInit{Candidate: row[2:], SDPMLineIndex: &zero})
			}
			if !s.open {
				g.updateRun(run, func(x *guestState) {
					if x.Phase == "reply" {
						x.Text = "Ждём, когда владелец вставит ответ VR3…"
					}
				})
			}
		case <-signalLost:
			// Process any final answer or offer before reporting the disconnect.
			if len(pjIn) > 0 {
				continue
			}
			signalLost = nil
			// Once the answer is set, ICE and the media session can finish without signalling.
			if !s.open && !remoteSet {
				if next := fallback("meeting server disconnected"); next != nil {
					return next
				}
				return resumeOrFail("Связь с серверами встреч прервалась. Проверьте интернет и начните заново.")
			}
		case m := <-pjIn:
			switch m.Type {
			case "ANSWER":
				var a pjAnswer
				if remoteSet || json.Unmarshal(m.Payload, &a) != nil || a.ConnectionID != conn {
					continue
				}
				if pc.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeAnswer, SDP: a.SDP.SDP}) != nil {
					return fail("Не удалось согласовать соединение.")
				}
				remoteSet = true
				for _, c := range pending {
					pc.AddICECandidate(c)
				}
				pending = nil
			case "CANDIDATE":
				var c struct {
					Candidate    rtc.ICECandidateInit `json:"candidate"`
					ConnectionID string               `json:"connectionId"`
				}
				if json.Unmarshal(m.Payload, &c) != nil || c.ConnectionID != conn {
					continue
				}
				if remoteSet {
					pc.AddICECandidate(c.Candidate)
				} else if len(pending) < 64 {
					pending = append(pending, c.Candidate)
				}
			case "EXPIRE":
				if !s.open && !remoteSet {
					if cfg.Secret != "" {
						return resumeOrFail("Второй ПК не вернулся. Начните новый сеанс.")
					}
					if next := fallback("the room is not on the server"); next != nil {
						return next
					}
					return fail("Показ с таким кодом не найден. Проверьте цифры. Код действует, пока у друга открыт экран с ним; на обоих ПК нужна Veyra Together 14.1 или новее.")
				}
			}
		case <-opened:
			opened = nil
			deadline.Stop()
			if pj != nil {
				time.AfterFunc(5*time.Second, pj.close) // 14.1: met; a lost session looks for a room again
			}
			if !s.connected() {
				return fail("Не удалось согласовать соединение.")
			}
		case f := <-events:
			f()
			if s.done != "" {
				if s.failed {
					if s.open {
						time.Sleep(150 * time.Millisecond) // 14.1: let "failed" out first
					}
					return fail(s.done)
				}
				g.finish(run, s.done, false)
				return nil
			}
		case <-closed:
			if s.farewell {
				g.finish(run, "Друг завершил сеанс.", false)
				return nil
			}
			return s.lost("Связь с другом потеряна.")
		case <-deadline.C:
			if s.open {
				continue
			}
			if cfg.Secret != "" {
				return resumeOrFail("Второй ПК не вернулся. Начните новый сеанс.")
			}
			if next := fallback("no answer in the room"); next != nil {
				return next
			}
			if cfg.Code == "" {
				return fail("Соединение не установлено. Проверьте, что владелец вставил ответ VR3; если не помогает, нужен TURN.")
			}
			return fail("Не удалось связать два ПК. Проверьте интернет на обоих; если не помогает, нужен TURN или Tailscale («Сеть»).")
		case <-ping.C:
			if !s.open {
				continue
			}
			if time.Since(s.pong) > 12*time.Second {
				return s.lost("Нет ответа от второго ПК.")
			}
			s.send(map[string]any{"ping": float64(time.Since(s.epoch).Microseconds()) / 1000})
			if p := icePath(s.pc); p != "" {
				s.g.updateRun(s.run, func(x *guestState) { x.Path = p })
			}
		case <-tick.C:
			s.second()
		}
	}
}

// guestSession is the protocol state of one connection.
type guestSession struct {
	verdict        verdictHold // 13.3
	homeOn         bool        // 16.2 (homelink.go)
	lastAudioCount uint64
	lastAudioRx    uint64
	lastPlayer     *playerNums // 13.0: the VT9 sample the rates were taken from
	lastView       *viewReport
	g              *nativeGuest
	run            uint64
	cfg            guestConfig
	ctx            context.Context
	pc             *rtc.PeerConnection
	dc             *rtc.DataChannel
	pad            *rtc.DataChannel // negotiated id 42: panel input path and echo
	diag           *rtc.DataChannel // negotiated id 44: quality probe
	post           func(func())
	open           bool
	ready          bool
	approved       bool
	armed          bool
	farewell       bool
	peerMeets      bool // 14.1: the owner opens rooms outside PeerJS too
	peerAsks       bool // 14.2 (ask.go): the owner's Together knows "ask"
	askedAt        time.Time
	askNext        time.Time
	askSaid        time.Time
	resumed        bool
	secret         string
	prints         string
	proof          string // owner's proof that arrived before the check number
	epoch          time.Time
	pong           time.Time
	outage         time.Time
	done           string
	failed         bool

	ownerInput int
	nativeWant bool
	fastIn     chan fastRequest
	fastOpen   bool
	rtpOn      bool
	rtpCancel  context.CancelFunc
	video      *videoFeed
	audio      context.CancelFunc
	audioPkts  atomic.Uint64            // written to the speakers
	audioRx    atomic.Uint64            // 12.1: received, muted or not
	box        atomic.Pointer[soundBox] // 13.4 (guestsound.go)
	oldSound   atomic.Bool              // ffplay plays: our own output did not open
	soundPast  []soundSample
	lastBytes  uint64
	lastFrames uint64
	vt6        string    // invite phase: accepted, connecting, playing
	fpsAt      time.Time // 10.7.1: when the last frame count came
	cleanup    []func()
}

func (s *guestSession) send(v any) {
	if !s.open || s.dc.ReadyState() != rtc.DataChannelStateOpen {
		return
	}
	b, err := json.Marshal(v)
	if err != nil || len(b) >= 16300 {
		return
	}
	if s.cfg.Code == "" {
		s.dc.SendText(string(b)) // VC3 "session" channel: the panel reads text only
		return
	}
	s.dc.Send(b) // PeerJS 1.5 "json" serialization reads binary
}

func (s *guestSession) close() {
	guestRTT.Store(0)
	guestProfile.Store("")
	for i := len(s.cleanup) - 1; i >= 0; i-- {
		s.cleanup[i]()
	}
	if s.pad != nil {
		sender.detach(s.pad)
	}
	if s.rtpCancel != nil {
		s.rtpCancel()
	}
	if s.audio != nil {
		s.audio()
	}
	if s.video != nil {
		s.video.close()
	}
	s.g.rumble(0, 0, 0)
}

// connected runs once the "vc10" channel opened: the same steps as attach()/connected() in app.js.
func (s *guestSession) connected() bool {
	check, prints := checkNumber(s.pc.LocalDescription().SDP, s.pc.RemoteDescription().SDP)
	if check == "" {
		return false
	}
	s.open, s.prints, s.epoch, s.pong = true, prints, time.Now(), time.Now()
	ordered, negotiated, retransmits := false, true, uint16(0)
	id := uint16(42)
	pad, err := s.pc.CreateDataChannel("pad", &rtc.DataChannelInit{Ordered: &ordered, Negotiated: &negotiated, MaxRetransmits: &retransmits, ID: &id})
	if err == nil {
		s.pad = pad
		pad.OnMessage(func(m rtc.DataChannelMessage) {
			if !m.IsString && len(m.Data) == 4 {
				sender.echoed(binary.BigEndian.Uint32(m.Data), time.Now())
			}
		})
		pad.OnOpen(func() { s.post(func() { s.usePanelInput() }) })
	}
	inOrder := true
	id44 := uint16(44)
	diag, err := s.pc.CreateDataChannel("diagnostics", &rtc.DataChannelInit{Ordered: &inOrder, Negotiated: &negotiated, ID: &id44})
	if err == nil {
		s.diag = diag
		diag.OnOpen(func() {
			b, _ := json.Marshal(map[string]any{"caps": map[string]string{"h264": "efficient"}, "gpu": ""})
			diag.SendText(string(b))
		})
		diag.OnMessage(func(m rtc.DataChannelMessage) {
			if !m.IsString || len(m.Data) > 2048 {
				return
			}
			var v struct {
				Done  float64 `json:"done"`
				Nonce float64 `json:"nonce"`
			}
			if json.Unmarshal(m.Data, &v) == nil && v.Done > 0 && v.Done <= 2097152 {
				b, _ := json.Marshal(map[string]float64{"ack": v.Nonce})
				diag.SendText(string(b))
			}
		})
	}
	gate := func() { s.post(func() { s.gate() }) }
	guestGate.Store(&gate)
	s.cleanup = append(s.cleanup, func() { guestGate.CompareAndSwap(&gate, nil) })
	s.g.updateRun(s.run, func(x *guestState) {
		x.Phase, x.Check = "check", check
		x.Text = "Назовите владельцу число «Сверка» и дождитесь показа."
		if s.cfg.Friend != "" && s.cfg.Count == 0 {
			x.Phase, x.Text = "connecting", "Проверяем ключ друга…"
		}
	})
	logEvent("guest: connected check=%s", check)
	s.send(map[string]any{"caps": map[string]any{"input": 2, "native": true, "sound2": true, "version": togetherVersion}})
	if s.cfg.Secret != "" {
		s.send(map[string]any{"resumeProof": resumeProofHex(s.cfg.Secret, "guest", prints)})
		if s.proof != "" {
			s.checkProof(s.proof)
		}
	}
	return true
}

func (s *guestSession) checkProof(proof string) {
	if s.cfg.Secret == "" || s.resumed {
		return
	}
	if s.prints == "" {
		s.proof = proof
		return
	}
	want := resumeProofHex(s.cfg.Secret, "owner", s.prints)
	if subtle.ConstantTimeCompare([]byte(want), []byte(proof)) != 1 {
		return
	}
	s.resumed = true
	s.g.updateRun(s.run, func(x *guestState) {
		x.Resumed = true
		x.Text = "Сеанс восстановлен: ключ прошлого сеанса совпал. Ждём показ, управление снова у владельца."
		if s.cfg.Friend != "" && s.cfg.Count == 0 {
			x.Text = "Это «" + s.cfg.Friend + "»: ключ друга совпал. Ждём показ."
		}
	})
	if s.cfg.Friend != "" && s.cfg.Count == 0 {
		touchFriend(s.cfg.Secret, "guest")
	}
}

// lost resumes a verified session that already showed video, as the panel does.
func (s *guestSession) lost(reason string) *guestConfig {
	count := s.cfg.Count
	if s.ready && s.secret != "" && !s.farewell && count < 3 && (s.cfg.Code != "" || s.peerMeets) {
		code := s.cfg.Code
		if code == "" {
			code = friendRoom(s.secret) // 14.1: both know it, although they met without a server
		}
		next := guestConfig{Code: code, Route: s.cfg.Route, GPU: s.cfg.GPU, ICE: s.cfg.ICE, Secret: s.secret, Count: count + 1, Since: time.Now(), Friend: s.cfg.Friend}
		s.g.updateRun(s.run, func(x *guestState) {
			x.Phase, x.Armed, x.Ask = "resuming", false, ""
			x.Text = reason + " Переподключаемся автоматически…"
		})
		logEvent("guest: lost (%s), resuming #%d", reason, next.Count)
		return &next
	}
	if s.cfg.Secret != "" && time.Since(s.cfg.Since) < s.cfg.patience() && !s.ready {
		next := s.cfg
		return &next
	}
	s.g.finish(s.run, reason, true)
	return nil
}

func (s *guestSession) receive(m map[string]json.RawMessage) {
	str := func(k string) (string, bool) {
		var v string
		raw, ok := m[k]
		return v, ok && json.Unmarshal(raw, &v) == nil
	}
	boolean := func(k string) (bool, bool) {
		var v bool
		raw, ok := m[k]
		return v, ok && json.Unmarshal(raw, &v) == nil
	}
	if raw, ok := m["vt6"]; ok {
		var v string
		json.Unmarshal(raw, &v)
		s.vt6Message(v, m)
		return
	}
	if _, ok := m["vx"]; ok {
		return
	}
	if v, ok := boolean("bye"); ok && v {
		s.farewell = true
		return
	}
	if v, ok := str("profile"); ok && s.ready {
		s.setProfile(v)
		return
	}
	if v, ok := str("resume"); ok && s.ready && len(v) == 64 {
		if _, err := hex.DecodeString(v); err == nil {
			s.secret = v
		}
		return
	}
	if raw, ok := m["friend"]; ok {
		if s.ready {
			friends.message(raw) // 10.7 (friends.go)
		}
		return
	}
	if v, ok := str("resumeProof"); ok {
		s.checkProof(v)
		return
	}
	if raw, ok := m["caps"]; ok {
		var c struct {
			Input   int    `json:"input"`
			Native  bool   `json:"native"`
			Version string `json:"version"`
		}
		json.Unmarshal(raw, &c)
		version, age := peerVersion(c.Version) // 13.3
		logEvent("guest: owner's version %q %s", version, age)
		s.peerMeets, s.peerAsks = meetsAnywhere(version), knowsAsk(version)
		s.g.updateRun(s.run, func(x *guestState) { x.Peer, x.PeerAge, x.CanAsk = version, age, s.peerAsks })
		noteFriendVersion(s.cfg.Secret, version)
		s.ownerInput = c.Input
		if c.Native && !s.nativeWant {
			s.nativeWant = true
			s.send(map[string]any{"ni": map[string]bool{"want": true}})
		}
		return
	}
	if raw, ok := m["ni"]; ok {
		var n struct {
			Offer string `json:"offer"`
		}
		if json.Unmarshal(raw, &n) == nil && n.Offer != "" && s.fastIn == nil {
			s.startFast(n.Offer)
		}
		return
	}
	if raw, ok := m["home"]; ok { // 16.2: once a second
		var h homeReport
		if json.Unmarshal(raw, &h) == nil {
			s.g.updateRun(s.run, func(x *guestState) {
				if x.OwnerHome = &h; h.Via == "" {
					x.OwnerHome = nil
				}
			})
		}
		return
	}
	if raw, ok := m["buzz"]; ok {
		var b []int
		if s.ready && s.armed && json.Unmarshal(raw, &b) == nil && len(b) == 3 && b[0] >= 0 && b[0] <= 255 && b[1] >= 0 && b[1] <= 255 && b[2] >= 0 && b[2] <= 1000 {
			s.g.rumble(uint8(b[0]), uint8(b[1]), uint16(b[2]))
		}
		return
	}
	if raw, ok := m["ping"]; ok {
		s.send(map[string]json.RawMessage{"pong": raw})
		return
	}
	if raw, ok := m["pong"]; ok {
		var at float64
		if json.Unmarshal(raw, &at) == nil {
			s.pong = time.Now()
			rtt := float64(time.Since(s.epoch).Microseconds())/1000 - at
			if rtt >= 0 && rtt < 60000 {
				guestRTT.Store(int64(rtt * float64(time.Millisecond))) // 11.0: the RTP loss wait (rtpguest.go)
				s.g.updateRun(s.run, func(x *guestState) { x.RTT = int(rtt + 0.5) })
			}
		}
		return
	}
	if v, ok := str("offer"); ok && !s.approved {
		s.approved = true
		if err := s.answer(v); err != nil {
			s.done, s.failed = "Не удалось согласовать трансляцию. Попробуйте подключиться заново.", true
			return
		}
		s.ready = true
		if s.cfg.Friend != "" {
			friendCalls.unwant(s.cfg.Secret)
		}
		out := s.g.outbox
		gen := friends.attach(func(v any) {
			select {
			case out <- v:
			default:
			}
		})
		s.cleanup = append(s.cleanup, func() { friends.detach(gen) })
		s.g.updateRun(s.run, func(x *guestState) {
			if x.Phase != "playing" {
				x.Phase = "waiting"
			}
			x.Text = "Показ начался. Дождитесь передачи управления."
		})
		return
	}
	if v, ok := boolean("focused"); ok && s.ready && s.armed {
		if !v {
			s.g.rumble(0, 0, 0)
		}
		s.g.updateRun(s.run, func(x *guestState) {
			x.Focused = v
			if v {
				x.Text = "Вы управляете Xbox."
			} else {
				x.Text = "Пауза. Попросите владельца проверить активное окно."
			}
		})
		return
	}
	if v, ok := str("asked"); ok {
		s.asked(v) // 14.2 (ask.go)
		return
	}
	if v, ok := boolean("armed"); ok && s.ready {
		s.g.rumble(0, 0, 0)
		if v && !s.askedAt.IsZero() {
			s.g.rumble(110, 150, 160) // the gamepad says "yours"
		}
		s.armed, s.askedAt, s.askSaid = v, time.Time{}, time.Time{}
		s.gate()
		s.g.updateRun(s.run, func(x *guestState) {
			x.Armed, x.Focused, x.Ask = v, v, ""
			if v {
				x.Text = "Управление передано вам."
			} else {
				x.Text = "Управление у владельца."
			}
		})
	}
}

// answer accepts the owner's media offer on the session connection.
func (s *guestSession) answer(sdp string) error {
	if len(sdp) > 65536 {
		return errors.New("offer too large")
	}
	if err := s.pc.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeOffer, SDP: sdp}); err != nil {
		return err
	}
	a, err := s.pc.CreateAnswer(nil)
	if err != nil {
		return err
	}
	if err := s.pc.SetLocalDescription(a); err != nil {
		return err
	}
	s.send(map[string]string{"answer": s.pc.LocalDescription().SDP})
	return nil
}

func (s *guestSession) track(t *rtc.TrackRemote) {
	mime := strings.ToLower(t.Codec().MimeType)
	switch {
	case mime == strings.ToLower(rtc.MimeTypeH264):
		if s.video != nil || s.rtpOn {
			return
		}
		feed, err := openVideoFeed(s.ctx, s.cfg.GPU)
		if err != nil {
			s.g.updateRun(s.run, func(x *guestState) { x.Error = "Не удалось открыть проигрыватель." })
			return
		}
		s.video = feed
		pc := s.pc
		go func() {
			defer guard("guest-video")
			err := pumpRTP(s.ctx, t, feed.w, func() { sendPLI(pc, t) }, feed.stats, nil)
			feed.w.Close()
			if s.ctx.Err() == nil && !errors.Is(err, io.EOF) {
				s.post(func() {
					s.g.updateRun(s.run, func(x *guestState) { x.Error = "Ошибка видеодекодера." })
				})
			}
		}()
		s.g.updateRun(s.run, func(x *guestState) { x.Video, x.Phase = "browser", "playing" })
		logEvent("guest: video track %s", t.Codec().SDPFmtpLine)
	case mime == strings.ToLower(rtc.MimeTypeOpus):
		if s.audio != nil {
			return
		}
		ctx, cancel := context.WithCancel(s.ctx)
		s.audio = cancel
		go s.playAudio(ctx, t)
		s.g.updateRun(s.run, func(x *guestState) { x.Audio = true })
	default:
		go func() {
			buf := make([]byte, 1500)
			for {
				if _, _, err := t.Read(buf); err != nil {
					return
				}
			}
		}()
	}
}

// ---- input ---------------------------------------------------------------------

// gate turns the sender on only while control is handed over and the link is up.
func (s *guestSession) gate() {
	on := s.armed && s.ready && s.outage.IsZero()
	slot := s.g.activeSlot()
	if s.fastOpen && s.fastIn != nil {
		select {
		case s.fastIn <- fastRequest{Op: "gate", On: on, Slot: slot, Rate: s.inputRate(), Quick: s.g.rate.Load() == 0}:
		default:
		}
		return
	}
	sender.quickly(s.pad, s.g.rate.Load() == 0)
	sender.gateFor(s.pad, on, slot, s.inputRate(), nil)
}

// inputRate (11.0) is the chosen send rate: 125, 250, 500 or 1000 Hz, or
// automatic: 500 Hz when the other PC answers within 10 ms (a LAN), else 250.
func (s *guestSession) inputRate() int {
	switch r := int(s.g.rate.Load()); r {
	case 125, 250, 500, 1000:
		return r
	}
	s.g.mu.Lock()
	rtt := s.g.st.RTT
	s.g.mu.Unlock()
	if rtt > 0 && rtt <= 10 {
		return 500
	}
	return 250
}

// usePanelInput sends gamepad packets over the session's channel 42, as the
// panel does, until the native input channel opens.
func (s *guestSession) usePanelInput() {
	if s.fastOpen || s.pad == nil {
		return
	}
	sender.attachContext(s.ctx, s.pad)
	s.gate()
	s.g.updateRun(s.run, func(x *guestState) { x.Input = "panel" })
}

func (s *guestSession) startFast(offer string) {
	in := make(chan fastRequest, 4)
	s.fastIn = in
	ctx, cancel := context.WithCancel(s.ctx)
	s.cleanup = append(s.cleanup, cancel)
	emit := func(v any) bool {
		m, _ := v.(map[string]string)
		switch {
		case m["sdp"] != "":
			s.post(func() { s.send(map[string]any{"ni": map[string]string{"answer": m["sdp"]}}) })
		case m["state"] == "open":
			s.post(func() {
				s.fastOpen = true
				s.gate()
				s.g.updateRun(s.run, func(x *guestState) { x.Input = "native" })
			})
		case m["state"] == "closed" || m["state"] == "failed":
			s.post(func() {
				s.fastOpen = false
				s.usePanelInput()
			})
		}
		return true
	}
	go func() {
		defer guard("guest-fast")
		current.fastLink(ctx, fastRequest{Op: "guest", SDP: offer, ICE: guestICE(s.cfg), LAN: hostOnly(s.cfg.Route), Relay: s.cfg.Route == "turn", Tailscale: s.cfg.Route == "tailscale"}, emit, in)
		s.post(func() {
			if s.fastIn == in {
				s.fastIn, s.fastOpen = nil, false
				s.usePanelInput()
			}
		})
	}()
}

// ---- Native RTP from the owner's encoder (vt6) ---------------------------------

// setProfile (11.0) follows the owner's quality profile: it sets how long the
// RTP receiver waits for a lost packet (lossWait).
func (s *guestSession) setProfile(p string) {
	p = validProfile(p)
	guestProfile.Store(p)
	s.g.updateRun(s.run, func(x *guestState) { x.Profile = p })
}

func (s *guestSession) vt6Message(kind string, m map[string]json.RawMessage) {
	switch kind {
	case "invite":
		var inv struct {
			Codec   string `json:"codec"`
			Height  int    `json:"height"`
			Rate    int    `json:"rate"`
			RTP     bool   `json:"rtp"`
			Profile string `json:"profile"`
		}
		b, _ := json.Marshal(m)
		json.Unmarshal(b, &inv)
		s.setProfile(inv.Profile)
		if s.approved || s.vt6 != "" {
			return
		}
		// VTPlay takes raw H.264 from Native RTP; other Native modes need the panel.
		if !inv.RTP || inv.Codec != "h264" || !nativeRTPAvailable {
			s.send(map[string]string{"vt6": "decline"})
			return
		}
		s.vt6 = "accepted"
		// 10.2: parity for Native RTP (fec.go); 11.9: VTPlay decodes H.265 too.
		// 11.9.2: only with GPU output, which decodes on the video card: in
		// "cpu" mode FFmpeg decodes one-slice H.265 on a single core, too slow
		// for 1080p60 on older processors, so that guest asks for H.264.
		codecs := guestCodecs(s.cfg.GPU)
		if s.cfg.GPU && canDecodeAV1(s.ctx) {
			codecs = append([]string{codecAV1}, codecs...)
		}
		s.send(map[string]any{"vt6": "accept", "fec": true, "fec2": true, "fec3": true, "codecs": codecs})
		s.g.updateRun(s.run, func(x *guestState) { x.Text = "Подключение Native RTP…" })
	case "reset":
		if s.vt6 == "connecting" || s.vt6 == "waiting" {
			if s.rtpCancel != nil {
				s.rtpCancel()
			}
			s.vt6 = "accepted"
		}
	case "pause": // 14.1 (pause.go)
		var on bool
		json.Unmarshal(m["on"], &on)
		ownerPaused.Store(on)
		s.g.updateRun(s.run, func(x *guestState) { x.Paused = on })
	case "offer":
		var sdp string
		json.Unmarshal(m["sdp"], &sdp)
		if s.vt6 != "accepted" || sdp == "" || len(sdp) > 32768 {
			return
		}
		s.vt6 = "connecting"
		ownerPaused.Store(false)
		s.startRTP(sdp)
	case "failed":
		if s.vt6 != "" {
			s.done, s.failed = "Второй ПК закрыл Native. Повторите сеанс.", true
		}
	}
}

var canDecodeAV1 = func(context.Context) bool { return false }

func (s *guestSession) startRTP(sdp string) {
	if s.rtpCancel != nil {
		s.rtpCancel()
	}
	ctx, cancel := context.WithCancel(s.ctx)
	s.rtpCancel = cancel
	s.rtpOn = true
	emit := func(v any) bool {
		m, _ := v.(map[string]any)
		if m == nil {
			return true
		}
		s.post(func() {
			if ctx.Err() != nil {
				return
			}
			if answer, ok := m["sdp"].(string); ok {
				s.vt6 = "waiting"
				s.send(map[string]string{"vt6": "answer", "sdp": answer})
				return
			}
			if msg, ok := m["error"].(string); ok {
				if retry, _ := m["retry"].(bool); retry {
					if strings.Contains(msg, "декодер") {
						s.cfg.GPU = false
					}
					cancel()
					s.vt6 = "accepted"
					s.send(map[string]string{"vt6": "retry"})
					s.g.updateRun(s.run, func(x *guestState) { x.Text = "Восстанавливаем RTP…" })
					return
				}
				s.send(map[string]string{"vt6": "failed"})
				s.done, s.failed = msg, true
				return
			}
			if f, ok := m["frames"].(uint64); ok && f > 0 && s.vt6 == "waiting" {
				s.vt6 = "playing"
				s.send(map[string]string{"vt6": "received"})
			}
			s.g.updateRun(s.run, func(x *guestState) {
				x.Video, x.Phase = "rtp", "playing"
				x.Rate, _ = m["rate"].(float64)
				x.Player, _ = m["player"].(string)
				if d, ok := m["details"].(string); ok {
					x.Player = strings.TrimPrefix(strings.TrimSpace(d+" · "+x.Player), "· ")
				}
				if f, ok := m["frames"].(uint64); ok {
					// 10.7.1: frames per second for the bar under the video
					if now := time.Now(); !s.fpsAt.IsZero() && f >= x.Frames && now.Sub(s.fpsAt) > 200*time.Millisecond {
						x.FPS = float64(f-x.Frames) / now.Sub(s.fpsAt).Seconds()
					}
					s.fpsAt = time.Now()
				}
				x.Frames, _ = m["frames"].(uint64)
				x.OwnerMs, _ = m["ownerMs"].(float64)
				x.SpreadMs, _ = m["spreadMs"].(float64)
				if v, ok := m["net"].(*netReport); ok { // 13.3: once a second
					x.Net = v
					x.Verdict = s.verdict.note("guest", s.g.game.placed(guestVerdict(v, x.View, x.RTT, x.FPS), x.Home, x.OwnerHome), v, x.RTT, x.Rate, x.FPS, time.Now())
					s.g.game.second(x.Verdict, v, x.RTT, 0, x.Rate, x.FPS, time.Now())
				}
				if d, ok := m["diag"].(map[string]any); ok {
					x.Diag = d
					x.Skipped, _ = d["skipped"].(uint64)
				}
			})
		})
		return true
	}
	go func() {
		defer guard("guest-rtp")
		var relay []rtc.ICEServer
		if s.cfg.Route == "turn" {
			relay = s.cfg.ICE // 10.5: the video stays on the relay too
		}
		receiveNativeRTP(ctx, current, sdp, s.cfg.GPU, s.cfg.Route, relay, emit)
	}()
}

// second refreshes the numbers shown in Qt and keeps the bridge alive for
// the shared Native RTP receiver, which stops when the panel heartbeat ends.
type deviceReport struct {
	Present, Focus, Audio bool // Audio: Opus packets arrive (12.1; before: were played)
	Kind                  int32
	Rumble                int
	// 12.1: the guest turned the sound off itself; Played is nil from older
	// guests, else whether the packets reach the speakers.
	Muted  bool
	Played *bool       `json:",omitempty"`
	View   *viewReport `json:",omitempty"` // 13.0
	Net    *netReport  `json:",omitempty"` // 13.3
	Home   *homeReport `json:",omitempty"` // 16.2
}

func (d deviceReport) label() string {
	if !d.Present {
		return "none"
	}
	switch d.Kind {
	case 2, 3:
		return "Xbox"
	case 4:
		return "DualShock 3"
	case 5:
		return "DualShock 4"
	case 6:
		return "DualSense"
	case 7, 8, 9, 10:
		return "Switch"
	}
	return "SDL"
}
func (s *guestSession) second() {
	s.askTick(time.Now())
	if s.open && s.dc != nil {
		if !s.homeOn {
			s.homeOn = true
			s.cleanup = append(s.cleanup, home.hold())
		}
		slot := s.g.activeSlot()
		d := deviceReport{Focus: padFocused(), Home: home.link.report(time.Now())}
		s.g.mu.Lock()
		s.g.st.Home = d.Home
		d.Audio = s.g.st.AudioFlow
		d.Muted = s.g.st.Muted
		played := s.g.st.AudioPlay
		d.Played = &played
		d.View = s.g.st.View
		d.Net = s.g.st.Net
		d.Rumble = s.g.st.Rumble
		for _, p := range s.g.pads {
			if int64(p.Slot) == slot {
				d.Present = true
				d.Kind = p.Kind
			}
		}
		s.g.mu.Unlock()
		s.send(map[string]any{"device12": d})
	}
	if b := current; b != nil {
		b.Lock()
		b.beat, b.ended = time.Now(), false
		b.Unlock()
	}
	snap := stats.snapshot()
	inRTT, pollHz := 0, 0
	if r, ok := snap["rttMs"].(map[string]any); ok {
		if v, ok := r["p50"].(float64); ok {
			inRTT = int(v + 0.5)
		}
	}
	if r, ok := snap["pollMs"].(map[string]any); ok {
		if v, ok := r["p50"].(float64); ok && v > 0 {
			pollHz = int(1000/v + 0.5)
		}
	}
	var rate, fps, spread float64
	var frames, skipped uint64
	player := ""
	if s.video != nil {
		_, spread, _ = s.video.stats.timing.p50()
		n, f := s.video.stats.bytes.Load(), s.video.stats.frames.Load()
		rate = float64(n-s.lastBytes) * 8e-6
		fps = float64(f - s.lastFrames)
		s.lastBytes, s.lastFrames = n, f
		frames, skipped = f, s.video.stats.skipped.Load()
		player, _ = s.video.line.Load().(string)
		if !s.video.alive() {
			s.g.updateRun(s.run, func(x *guestState) {
				x.Error = "Окно VTPlay закрыто. Завершите сеанс и подключитесь снова."
			})
		}
	}
	sound := s.soundNow(time.Now())
	s.g.updateRun(s.run, func(x *guestState) {
		x.Sound = sound
		count, rx := s.audioPkts.Load(), s.audioRx.Load()
		x.AudioPlay = count > s.lastAudioCount
		x.AudioFlow = rx > s.lastAudioRx
		s.lastAudioCount, s.lastAudioRx = count, rx
		x.InRTT, x.PollHz = inRTT, pollHz
		x.View = s.playerView()
		if s.video != nil {
			x.Rate, x.FPS, x.Frames, x.Skipped, x.Player, x.SpreadMs = rate, fps, frames, skipped, player, spread
		}
	})
}

// playerView (13.0): the newest per-second view of VTPlay, nil without one.
func (s *guestSession) playerView() *viewReport {
	n := playerNow.Load()
	if n == nil {
		return nil
	}
	if n != s.lastPlayer {
		prev := s.lastPlayer
		s.lastPlayer = n
		if v, ok := n.view(prev); ok {
			s.lastView = &v
		} else {
			s.lastView = nil
		}
	} else if time.Since(n.At) > 3*time.Second {
		s.lastView = nil
	}
	return s.lastView
}

// ---- media sinks ----------------------------------------------------------------

type videoFeed struct {
	w     io.WriteCloser
	stats *rtpStats
	line  *atomic.Value
	alive func() bool
	close func()
}

// guestCodecs (11.9.2) are the codecs this guest asks for, best first.
func guestCodecs(gpu bool) []string {
	if gpu {
		return []string{codecHEVC, codecH264}
	}
	return []string{codecH264}
}
