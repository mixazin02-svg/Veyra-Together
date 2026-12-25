// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/big"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	rtc "github.com/pion/webrtc/v4"
)

// Native owner (10.2, stage 2 of the plan "Veyra Together без WebView2").
//
// The owner's PC needs no browser either: Go opens the PeerJS room, answers
// the guest's "vc10" connection and runs the owner half of the session
// protocol the panel runs in app.js (check number, caps, native input
// channel, Native RTP invite, media offer with game sound, armed, focused,
// buzz, resume secret and proof). Video is Native RTP from VTEncode (the
// Veyra frame or the Veyra window), game sound is the Veyra process captured
// by WASAPI and encoded to Opus by ffmpeg, input goes to the bridge exactly
// as from the panel. Qt shows the screen through VeyraGuest ("owner-…" ops).
// The panel stays available for everything else (TURN, WebView2 video,
// other windows, the quality lab).

type ownerState struct {
	Phase        string      `json:"phase"` // idle, opening, waiting, check, starting, live, resuming, ended
	TestAudio    string      `json:"testAudio"`
	AudioState   string      `json:"audioState"`
	Level        int32       `json:"level"`
	Recoveries   int32       `json:"audioRetries"`
	GuestPad     string      `json:"guestPad"`
	GuestFocus   bool        `json:"guestFocus"`
	GuestAudio   bool        `json:"guestAudio"`
	GuestMuted   bool        `json:"guestMuted"`          // 12.1: the guest turned its sound off
	GuestSilent  bool        `json:"guestSilent"`         // 12.1: packets arrive but are not played
	Resp         *respResult `json:"resp,omitempty"`      // 16.1: the friend measured the response (response.go)
	GuestView    *viewReport `json:"guestView,omitempty"` // 13.0: what the friend's screen shows
	GuestRumble  int         `json:"guestRumble"`
	MediaRetries int         `json:"mediaRetries"`

	Meeting string `json:"meeting"`

	Text       string  `json:"text"`
	Error      string  `json:"error"`
	Code       string  `json:"code"`
	Check      string  `json:"check"`
	Resumed    bool    `json:"resumed"`
	RTT        int     `json:"rtt"`
	Armed      bool    `json:"armed"`
	Background bool    `json:"background"`
	Xbox       string  `json:"xbox"` // bridge status: idle, loading, ready…
	Input      string  `json:"input"`
	InputAt    int64   `json:"inputAgeMs"`
	Video      string  `json:"video"`
	Rate       float64 `json:"rate"`
	Audio      bool    `json:"audio"`
	Hear       bool    `json:"hear"` // 11.4: the owner hears the game (audiotap_windows.c)
	Mute       string  `json:"mute"` // 11.4: "", "ok" (silent here, the friend hears) or "fail"
	Route      string  `json:"route"`
	Height     int     `json:"height"`
	Bitrate    int     `json:"bitrate"`
	Source     string  `json:"source"`   // frame (Veyra engine frame) or window
	Paused     bool    `json:"paused"`   // 14.1: Veyra gives no frames now, the game goes on after it (pause.go)
	Ask        bool    `json:"ask"`      // 14.2: the friend asks for control (ask.go)
	AskError   string  `json:"askError"` // why «Отдать» did not work
	FellBack   bool    `json:"fellBack"` // 13.0: "frame" was chosen, the window is shown
	Available  bool    `json:"available"`
	Version    string  `json:"version"`
	Ways       string  `json:"ways"`   // 14.1: where the friend can find us (meet.go)
	Mode       string  `json:"mode"`   // 10.3: room (six digits over PeerJS) or invite (VC3, no server)
	Invite     string  `json:"invite"` // the VC3 text while the owner waits for VR3
	// 10.5: quality during the stream and the encoder in use
	FPS     int    `json:"fps"`
	Auto    bool   `json:"auto"`
	Encoder string `json:"encoder"`
	Note    string `json:"note"` // the friend's last request
	// 11.0: the frame goes through Veyra's virtual camera (a Veyra without the
	// Together stream, or a GPU it refused): the screen turns the camera on.
	Camera  bool `json:"camera,omitempty"`
	VHeight int  `json:"vheight"` // what the encoder sends now
	VFPS    int  `json:"vfps"`
	Target  int  `json:"target"` // Mbit/s the encoder aims at
	Bwe     int  `json:"bwe"`    // 13.1: the path's estimate from TWCC, Mbit/s
	// 13.1: how long packets waited in the send queue (pacer.go) over the
	// last second: average and longest, ms
	QueueMs     float64      `json:"queueMs"`
	QueuePeakMs float64      `json:"queuePeakMs"`
	Oberon      *oberonState `json:"oberon,omitempty"`
	Turn        string       `json:"turn"`    // 10.5: the saved TURN settings (turn.go), for the owner's screen
	Friend      string       `json:"friend"`  // 10.7: the friend this room waits for (friends.go)
	Profile     string       `json:"profile"` // 11.0: latency, balanced, quality, weak or custom
	Codec       string       `json:"codec"`   // 11.9: the owner's choice: auto, h264 or hevc
	VCodec      string       `json:"vcodec"`  // 11.9: what the encoder sends now
	Limit       int          `json:"limit"`   // 13.3: the most the target may reach now
	GuestNet    *netReport   `json:"guestNet,omitempty"`
	Home        *homeReport  `json:"home,omitempty"` // 16.2 (homelink.go): this PC and its router
	GuestHome   *homeReport  `json:"guestHome,omitempty"`
	Loss        float64      `json:"loss"`              // 13.3: % lost on the way to the friend
	SentFPS     float64      `json:"sentFps"`           // frames a second that left
	Verdict     string       `json:"verdict"`           // 13.3: what holds the picture back (nethealth.go)
	Summary     *gameSummary `json:"summary,omitempty"` // 13.4: after the game (summary.go)
	Peer        string       `json:"peer"`              // 13.3: the friend's version, "" before 13.3
	PeerAge     string       `json:"peerAge"`           // old or new against this PC
	Path        string       `json:"path"`              // 11.0: lan, p2p or turn: the selected ICE pair
}

type ownerCommand struct {
	Op     string `json:"op"` // owner-state, owner-start, owner-approve, owner-arm, owner-background, owner-stop
	Route  string `json:"route"`
	Height int    `json:"height"`
	Rate   int    `json:"rate"`
	Source string `json:"source"`
	On     *bool  `json:"on"`
	Invite bool   `json:"invite"` // owner-start: VC3 instead of a PeerJS room
	Code   string `json:"code"`   // owner-reply: the guest's VR3 answer
	FPS    int    `json:"fps"`    // 10.5: 30 or 60; 13.0: or 120
	Auto   *bool  `json:"auto"`   // 10.5: automatic quality (default on)
	Slot   *int   `json:"slot"`   // owner-oberon: the friend's player number
	// 11.0: the quality profile; the guest's wait for lost packets follows it
	Profile string `json:"profile"`
	Codec   string `json:"codec"` // 11.9: auto, h264 or hevc
}

type nativeOwner struct {
	probeStop context.CancelFunc
	probeID   uint64
	mu        sync.Mutex
	st        ownerState
	cancel    context.CancelFunc
	run       uint64
	cmds      chan func(*ownerSession)
	game      gameLog // 13.4 (summary.go)
}

// 11.4: whether the owner hears the game while sharing. Off: the speakers get
// silence and the friend still gets the sound (audiotap_windows.c).
var ownerHear = func() *atomic.Bool { b := &atomic.Bool{}; b.Store(true); return b }()

// ownerMute: 0 not asked, 1 the speakers are silent and the friend hears the
// game, 2 asked but Veyra's sound could not be taken (the owner still hears).
var ownerMute atomic.Int32

var hearLoaded sync.Once

func loadHear() { hearLoaded.Do(func() { ownerHear.Store(readView().Hear != "off") }) }

var hostNative = &nativeOwner{st: ownerState{Phase: "idle", Route: "auto", Height: 1080, Bitrate: 20, Source: "frame", FPS: 60, Auto: true, Version: togetherVersion}}

// nativeBusy: one Native video at a time, from the panel or from Qt.
var nativeBusy atomic.Bool

// ownerActive keeps the panel from taking the bridge while Qt runs the room.
var ownerActive atomic.Bool

func (o *nativeOwner) update(f func(*ownerState)) {
	o.mu.Lock()
	f(&o.st)
	o.mu.Unlock()
}

// do runs f on the session goroutine, if a session is running.
func (o *nativeOwner) do(f func(*ownerSession)) {
	o.mu.Lock()
	c := o.cmds
	o.mu.Unlock()
	if c == nil {
		return
	}
	select {
	case c <- f:
	default:
	}
}

func (o *nativeOwner) command(raw []byte) []byte {
	var c ownerCommand
	json.Unmarshal(raw, &c)
	loadHear()
	switch c.Op {
	case "owner-sound-test":
		o.testSound()
	case "owner-hear":
		if c.On != nil {
			ownerHear.Store(*c.On)
			v := readView()
			v.Hear = map[bool]string{false: "off"}[*c.On]
			writeView(v)
		}
	case "owner-pad":
		return ownerPadJSON() // 10.6: what reached this PC from the friend (padview.go)
	case "owner-start":
		route := validRoute(c.Route)
		v := videoChoice(c)
		o.start(ownerConfig{Route: route, Height: v.Height, FPS: v.FPS, Rate: v.Rate, Source: v.Source, Manual: v.Manual, Profile: v.Profile, Codec: v.Codec, Invite: c.Invite})
	case "owner-set":
		// 10.5: the owner changes the picture, source, bitrate or automatic
		// quality during the stream; before it, this is the next start's choice.
		v := videoChoice(c)
		o.update(func(x *ownerState) {
			x.Height, x.FPS, x.Bitrate, x.Source, x.Auto, x.Profile, x.Codec = v.Height, v.FPS, v.Rate, v.Source, !v.Manual, v.Profile, v.Codec
		})
		o.do(func(s *ownerSession) { s.setVideo(v) })
	case "owner-oberon":
		// 10.5: Oberon Remote Input from the Qt screen (oberon.go), as in the panel.
		if b := current; b != nil {
			body, _ := json.Marshal(map[string]any{"on": c.On, "slot": c.Slot})
			if c.On == nil && c.Slot == nil {
				body = nil
			}
			b.Lock()
			st := b.oberonAPI(body)
			b.Unlock()
			o.update(func(x *ownerState) { x.Oberon = &st })
		}
	case "owner-reply":
		code := c.Code
		o.do(func(s *ownerSession) { s.reply(code) })
	case "owner-approve":
		o.do(func(s *ownerSession) { s.approve() })
	case "owner-arm":
		if c.On != nil {
			on := *c.On
			o.do(func(s *ownerSession) { s.arm(on) })
		}
	case "owner-ask": // 14.2: the answer to «Дай поиграть» (ask.go)
		if c.On != nil {
			on := *c.On
			o.do(func(s *ownerSession) { s.askAnswer(on) })
		}
	case "owner-background":
		if c.On != nil {
			on := *c.On
			o.do(func(s *ownerSession) { s.background(on) })
		}
	case "owner-friend":
		// 10.7: open the room of a friend (friends.go): no code, no check number.
		f, ok := findFriend(c.Code)
		if !ok {
			o.update(func(x *ownerState) { x.Error = "Такого друга нет в списке." })
			break
		}
		if f.Blocked {
			o.update(func(x *ownerState) {
				x.Error = "«" + f.Name + "» заблокирован. Снимите блокировку в списке друзей."
			})
			break
		}
		route := validRoute(c.Route)
		v := videoChoice(c)
		o.start(ownerConfig{Route: route, Height: v.Height, FPS: v.FPS, Rate: v.Rate, Source: v.Source, Manual: v.Manual, Profile: v.Profile, Codec: v.Codec, Code: friendRoom(f.Key), Secret: f.Key, Friend: f.Name, Since: time.Now()})
	case "owner-stop":
		o.stop("Сеанс завершён.")
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.st.Available = nativeRTPAvailable || ownerVideo != nil
	o.st.Hear = ownerHear.Load()
	o.st.Mute = [...]string{"", "ok", "fail"}[ownerMute.Load()%3]
	o.st.Turn = turnLabel()
	if b := current; b != nil {
		b.Lock()
		o.st.Xbox = b.status()
		if o.st.Oberon != nil {
			st := b.oberonAPI(nil)
			o.st.Oberon = &st
		}
		o.st.Background = b.background
		b.Unlock()
	}
	out, _ := json.Marshal(o.st)
	return out
}

type ownerConfig struct {
	Route  string
	Height int
	FPS    int // 10.5: 30, 60 or (13.0) 120 (0 = 60)
	Rate   int
	Source string
	Manual bool            // 10.5: automatic quality off
	ICE    []rtc.ICEServer // 10.5: TURN servers when Route is "turn"
	Code   string
	Secret string // resume: the secret of the session that was lost
	Count  int
	Since  time.Time
	Invite bool
	Friend string // 10.7: Secret is this friend's key, Code its room
	// 11.0: the quality profile (validProfile), sent to the guest
	Profile string
	Codec   string // 11.9: validCodec
}

// videoChoice validates the picture settings of owner-start and owner-set.
func videoChoice(c ownerCommand) ownerConfig {
	v := ownerConfig{Height: 1080, FPS: 60, Rate: 20, Source: "frame"}
	if c.Height == 720 || c.Height == 1440 {
		v.Height = c.Height
	}
	if c.FPS == 30 || c.FPS == 120 { // 13.0: 120 for Veyra with frame generation
		v.FPS = c.FPS
	}
	if c.Rate >= 3 && c.Rate <= 150 {
		v.Rate = c.Rate
	}
	if c.Source == "window" {
		v.Source = "window"
	}
	v.Manual = c.Auto != nil && !*c.Auto
	v.Profile = validProfile(c.Profile)
	v.Codec = validCodec(c.Codec)
	return v
}

// validCodec (11.9): "auto" (H.265 when the friend's version decodes it and
// this NVIDIA GPU encodes it, otherwise H.264), "h264" or "hevc".
func validCodec(c string) string {
	switch c {
	case codecH264, codecHEVC, codecAV1:
		return c
	}
	return "auto"
}

// sendCodec (11.9) is the codec the video starts with: H.265 only when the
// owner allows it and the guest said it takes it.
func sendCodec(choice string, guestHEVC bool) string {
	if guestHEVC && choice != codecH264 {
		return codecHEVC
	}
	return codecH264
}

// validProfile (11.0) keeps the known quality profiles: minimum latency,
// balanced, maximum quality, weak connection and custom.
func validProfile(p string) string {
	switch p {
	case "latency", "balanced", "quality", "weak", "custom":
		return p
	}
	return ""
}

func roomCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%06d", n.Int64())
}

// All asynchronous callbacks belong to one generation, including retry timers.
func (o *nativeOwner) updateRun(run uint64, f func(*ownerState)) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if run == o.run {
		f(&o.st)
	}
}

func (o *nativeOwner) start(cfg ownerConfig) { o.startRun(cfg, nil) }
func (o *nativeOwner) startRun(cfg ownerConfig, previous *uint64) {
	if current == nil {
		o.update(func(s *ownerState) { s.Error = "VeyraLink не запущен." })
		return
	}
	// 13.2: only a start by the user asks for Tailscale. A reconnect tries
	// again while Tailscale comes back, and a stale one shows no error.
	if previous == nil && cfg.Route == "tailscale" && !tailscaleHere() {
		o.update(func(s *ownerState) { s.Error = noTailscale })
		return
	}
	o.mu.Lock()
	if previous != nil && o.run != *previous {
		o.mu.Unlock()
		return
	}
	if o.probeStop != nil {
		o.probeStop()
		o.probeStop = nil
		o.probeID++
	}
	if o.cancel != nil {
		o.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	o.cancel = cancel
	o.run++
	run := o.run
	cmds := make(chan func(*ownerSession), 16)
	o.cmds = cmds
	if cfg.Code == "" {
		cfg.Code = roomCode()
	}
	o.st = ownerState{Phase: "opening", Text: "Открываем комнату…", Code: cfg.Code, Route: cfg.Route, Height: cfg.Height, Bitrate: cfg.Rate, Source: cfg.Source, Version: togetherVersion, Mode: "room", FPS: cfg.FPS, Auto: !cfg.Manual, Profile: cfg.Profile, Codec: cfg.Codec, Oberon: o.st.Oberon}
	if cfg.Invite {
		o.st.Code, o.st.Mode, o.st.Text = "", "invite", "Открываем комнату для друга…"
	}
	if cfg.Secret != "" {
		o.st.Phase, o.st.Text = "resuming", "Ждём друга в той же комнате…"
	}
	if cfg.Friend != "" {
		o.st.Friend, o.st.Code = cfg.Friend, ""
		if cfg.Count == 0 {
			o.st.Phase, o.st.Text = "waiting", "Позвали «"+cfg.Friend+"». Если у него открыт Veyra Together, там уже появилась кнопка «Подключиться» — писать ему не нужно."
		}
	}
	if previous == nil {
		o.game.reset()
		o.game.own = true
		covers.begin(friendKey(cfg.Friend, cfg.Secret))
		if warmEncoder != nil {
			go warmEncoder() // 14.1
		}
	} else {
		o.game.again()
	}
	ownerActive.Store(true)
	freshBridge()
	o.mu.Unlock()
	logEvent("owner: start route=%s resume=%v invite=%v", cfg.Route, cfg.Secret != "", cfg.Invite)
	go func() {
		defer guard("owner")
		next := o.session(ctx, run, cfg, cmds)
		o.mu.Lock()
		cur := o.run == run
		o.mu.Unlock()
		if cur && next != nil {
			select {
			case <-ctx.Done():
			case <-time.After(time.Second):
				o.startRun(*next, &run)
			}
		}
	}()
}

func (o *nativeOwner) stop(reason string) {
	o.mu.Lock()
	cancel := o.cancel
	o.cancel = nil
	o.cmds = nil
	o.run++
	if o.st.Phase != "idle" {
		o.over()
		o.st.Phase, o.st.Text, o.st.Armed = "ended", reason, false
		o.st.Invite, o.st.Code, o.st.Audio, o.st.Video, o.st.Input = "", "", false, "", ""
		o.st.FellBack, o.st.Ask, o.st.AskError = false, false, ""
	}
	if cancel != nil {
		cancel()
		ownerRelease()
	}
	o.mu.Unlock()
}

// finish ends the run with a message unless a newer run replaced it.
func (o *nativeOwner) finish(run uint64, reason string, failed bool) {
	o.mu.Lock()
	if o.run != run {
		o.mu.Unlock()
		return
	}
	o.run++
	if o.cancel != nil {
		o.cancel()
	}
	o.cancel = nil
	o.cmds = nil
	o.over()
	o.st.Phase, o.st.Armed = "ended", false
	o.st.Invite, o.st.Code, o.st.Audio, o.st.Video, o.st.Input = "", "", false, "", ""
	o.st.FellBack, o.st.Ask, o.st.AskError = false, false, ""
	if failed {
		o.st.Error, o.st.Text = reason, ""
	} else {
		o.st.Text = reason
	}
	ownerRelease()
	o.mu.Unlock()
}

// over (13.4) sums the game up; the caller holds the lock.
func (o *nativeOwner) over() {
	if o.st.Phase != "ended" {
		o.st.Summary = o.game.summary("owner", o.st.Friend, time.Now())
		covers.end("owner", o.game.length(), o.game.meanPing())
	}
}

// ownerRelease gives the bridge back: buttons released, control off.
func ownerRelease() {
	defer ownerActive.Store(false)
	clearOwnerInput()
}
func clearOwnerInput() {
	if b := current; b != nil {
		b.Lock()
		b.takeBack()
		b.Unlock()
	}
}

// ---- one connection --------------------------------------------------------------

type ownerSession struct {
	meter     soundMeter
	guestSeen time.Time
	slow      slowDecoder // 13.0: the friend's decoder falls behind
	o         *nativeOwner
	run       uint64
	cfg       ownerConfig
	ctx       context.Context
	pc        *rtc.PeerConnection
	dc        *rtc.DataChannel
	pad       *rtc.DataChannel
	post      func(func())
	open      bool
	approved  bool // check confirmed (or resume proof): video may start
	offered   bool // media offer sent
	ready     bool // guest answered the media offer
	armed     bool
	farewell  bool
	resumed   bool
	secret    string
	prints    string
	proof     string // guest proof that arrived before the check number
	epoch     time.Time
	pong      time.Time
	lastIn    time.Time
	echoAt    time.Time
	done      string
	failed    bool
	nativeIn  bool

	fastIn       chan fastRequest
	vt6          string      // invited, connecting, waiting, playing
	verdict      verdictHold // 13.3
	homeOn       bool        // 16.2 (homelink.go)
	peerHome     bool        // and the friend's Together understands it
	fec, fec2    bool        // the friend takes parity (fec.go), and the 13.3 one (fecrs.go)
	fec3         bool        // 13.4: over whole frames (fecwide.go)
	av1          bool
	mediaRetries int
	hevc         bool // 11.9: the guest decodes H.265
	video        context.CancelFunc
	videoIn      chan vidRequest
	audio        *rtc.TrackLocalStaticRTP
	sound2       bool        // 13.4: the friend takes the second copy (soundcopy.go)
	copies       soundCopies // how many go out
	stopSink     func()
	cleanup      []func()

	invitePC  *rtc.PeerConnection // VC3 offer of the invitation
	roomPC    *rtc.PeerConnection // the guest who came through the room
	direct    bool                // the session runs on the VC3 connection
	peerMeets bool                // 14.1: the friend finds rooms without PeerJS
	askedAt   time.Time           // 14.2 (ask.go): the friend asks for control since
	askNext   time.Time           // and may ask again after this
	inviteID  string              // VC3: the id the VR3 answer must carry
	answered  bool                // VC3: the answer was applied
	connectBy time.Time           // VC3: give up when the channel is not open by then
}

func (s *ownerSession) send(v any) {
	if !s.open || s.dc.ReadyState() != rtc.DataChannelStateOpen {
		return
	}
	b, err := json.Marshal(v)
	if err != nil || len(b) >= 16300 {
		return
	}
	if s.direct {
		s.dc.SendText(string(b)) // VC3 "session" channel: the panel reads text only
		return
	}
	s.dc.Send(b) // PeerJS 1.5 "json" serialization reads binary
}

func ownerPC(cfg ownerConfig) (*rtc.PeerConnection, error) {
	me := &rtc.MediaEngine{}
	opus := rtc.RTPCodecParameters{RTPCodecCapability: rtc.RTPCodecCapability{MimeType: rtc.MimeTypeOpus, ClockRate: 48000, Channels: 2, SDPFmtpLine: "minptime=10;useinbandfec=1"}, PayloadType: 111}
	if err := me.RegisterCodec(opus, rtc.RTPCodecTypeAudio); err != nil {
		return nil, err
	}
	se := rtc.SettingEngine{}
	se.SetIncludeLoopbackCandidate(fastLoopback)
	applyRoute(&se, cfg.Route == "tailscale") // the «Tailscale» choice (tailscale.go)
	c := rtc.Configuration{ICEServers: ownerICE(cfg)}
	if cfg.Route == "turn" {
		c.ICETransportPolicy = rtc.ICETransportPolicyRelay // 10.5: as the guest's TURN
	}
	return rtc.NewAPI(rtc.WithMediaEngine(me), rtc.WithSettingEngine(se)).NewPeerConnection(c)
}

// ownerICE (10.5): STUN, nothing on a LAN, or the TURN servers fetched at the start.
func ownerICE(cfg ownerConfig) []rtc.ICEServer {
	return guestICE(guestConfig{Route: cfg.Route, ICE: cfg.ICE})
}

// session keeps the room open and serves one guest. It returns the next
// configuration when a verified session was lost and should be resumed.
func (o *nativeOwner) session(ctx context.Context, run uint64, cfg ownerConfig, cmds chan func(*ownerSession)) *ownerConfig {
	if ctx.Err() != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	fail := func(msg string) *ownerConfig { o.finish(run, msg, true); return nil }
	if cfg.Route == "turn" && len(cfg.ICE) == 0 {
		// 10.5: TURN for the owner too, from the same settings as the guest's (turn.go).
		t, ok := loadTurn()
		if !ok {
			return fail("Настройте TURN: Metered или свой сервер.")
		}
		o.updateRun(run, func(x *ownerState) { x.Text = "Запрашиваем TURN…" })
		ice, err := t.servers(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fail(err.Error())
		}
		cfg.ICE = ice
	}
	var pj *meetPoint
	var pjIn chan peerMsg
	var signalLost <-chan struct{}
	unset := func() {} // takes our call back from the friend's screen
	defer func() {
		unset()
		if pj != nil {
			pj.close()
		}
	}()
	if !cfg.Invite {
		var err error
		for attempt := 0; attempt < 3; attempt++ {
			pj, err = dialMeetingRetry(ctx, "vc10-"+cfg.Code, func(n int) {
				if n > 1 {
					o.updateRun(run, func(s *ownerState) {
						s.Text = fmt.Sprintf("Серверы встреч не ответили · попытка %d из 3…", n)
					})
				}
			})
			if err == nil || ctx.Err() != nil || cfg.Secret != "" || err.Error() != "unavailable-id" {
				break
			}
			cfg.Code = roomCode()
			o.updateRun(run, func(s *ownerState) { s.Code = cfg.Code })
		}
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			if cfg.Secret != "" && time.Since(cfg.Since) < 90*time.Second {
				return &cfg // the old room id may still be held by the server
			}
			return fail(noMeeting(err))
		}
		pjIn = pj.in
		if cfg.Friend != "" { // 14.1: he sees the call now (pairs.go)
			unset = friendCalls.board.set(cfg.Secret, "host")
		}
		signalLost = pj.done
		if cfg.Secret == "" {
			o.updateRun(run, func(s *ownerState) {
				s.Phase, s.Text = "waiting", "Назовите другу код комнаты. Он вводит его в Veyra Together как гость."
			})
		}
	}

	events := make(chan func(), 64)
	post := func(f func()) {
		select {
		case events <- f:
		case <-ctx.Done():
		}
	}
	s := &ownerSession{o: o, run: run, cfg: cfg, ctx: ctx, post: post, secret: cfg.Secret}
	defer s.close()
	var conn string
	var remoteSet bool
	pending := map[string][]rtc.ICECandidateInit{} // by connection: a candidate may overtake its offer
	opened := make(chan struct{})
	closed := make(chan struct{})
	var closeOnce sync.Once
	// Two ways may race (the room and the VC3 offer): the first channel that
	// opens wins, the other connection is closed.
	bind := func(pc *rtc.PeerConnection, dc *rtc.DataChannel) {
		dc.OnOpen(func() {
			post(func() {
				if s.dc != nil {
					if s.dc != dc {
						dc.Close()
					}
					return
				}
				s.dc, s.pc, s.direct = dc, pc, pc == s.invitePC
				for _, other := range []*rtc.PeerConnection{s.invitePC, s.roomPC} {
					if other != nil && other != pc {
						other.Close()
					}
				}
				logEvent("owner: connected, direct=%v", s.direct)
				close(opened)
			})
		})
		dc.OnMessage(func(m rtc.DataChannelMessage) {
			var v map[string]json.RawMessage
			if len(m.Data) > 65536 || json.Unmarshal(m.Data, &v) != nil {
				return
			}
			post(func() {
				if s.dc == dc {
					s.receive(v)
				}
			})
		})
		dc.OnClose(func() {
			post(func() {
				if s.dc == dc {
					closeOnce.Do(func() { close(closed) })
				}
			})
		})
	}
	watch := func(pc *rtc.PeerConnection) {
		pc.OnConnectionStateChange(func(st rtc.PeerConnectionState) {
			if st == rtc.PeerConnectionStateFailed || st == rtc.PeerConnectionStateClosed {
				post(func() {
					if s.pc == pc {
						closeOnce.Do(func() { close(closed) })
					}
				})
			}
		})
	}
	var vc3Offer string
	var wait <-chan time.Time
	if cfg.Secret != "" {
		wait = time.After(90 * time.Second)
		if cfg.Friend != "" && cfg.Count == 0 {
			wait = time.After(friendHold)
		}
	}
	// 14.1: the friend needs six digits only, and they are there as soon as one
	// way to meet works (meet.go). The long invitation, which needs no server but
	// an answer from the friend, is gathered meanwhile for the case that none does.
	inviteText := func(x *ownerState) {
		switch {
		case cfg.Route == "lan":
			x.Text = "Приглашение для локальной сети. Отправьте его другу и вставьте ответ VR3."
		case cfg.Code != "":
			x.Text = "Скажите другу код или отправьте в чат: он введёт его в Veyra Together и подключится."
		default:
			x.Text = "Серверы встреч не отвечают, поэтому короткого кода нет. Отправьте другу большое приглашение и вставьте его ответ ниже."
		}
	}
	if cfg.Invite {
		wait = time.After(10 * time.Minute)
		want := cfg.Code
		cfg.Code, s.cfg.Code = "", ""
		met := cfg.Route == "lan" // whether the servers have had their say
		show := func() {
			if !met || cfg.Code == "" && vc3Offer == "" {
				return
			}
			if s.dc != nil || s.answered {
				return
			}
			o.updateRun(run, func(x *ownerState) {
				x.Phase, x.Code, x.Error = "invite", cfg.Code, ""
				if vc3Offer != "" {
					x.Invite = makeInvitation(cfg.Code, vc3Offer)
				}
				inviteText(x)
			})
		}
		if msg := s.makeInvite(ctx, bind, watch, func(vc3 string, err error) {
			if err != nil {
				s.done, s.failed = err.Error(), true
				return
			}
			vc3Offer = vc3
			logEvent("owner: invitation ready, room=%v (%d chars)", cfg.Code != "", len(vc3))
			show()
		}); msg != "" {
			return fail(msg)
		}
		if !met {
			go func(code string) {
				defer guard("owner-room")
				var p *meetPoint
				var err error
				for attempt := 0; attempt < 3; attempt++ {
					p, err = dialMeeting(ctx, "vc10-"+code)
					if err == nil || err.Error() != "unavailable-id" {
						break
					}
					code = roomCode()
				}
				select {
				case events <- func() {
					met = true
					if err != nil {
						logEvent("owner: room for the invitation: %v", err)
					} else if s.dc != nil { // the big invitation was faster
						p.close()
					} else {
						pj, pjIn, signalLost = p, p.in, p.done
						cfg.Code, s.cfg.Code = code, code
						o.updateRun(run, func(x *ownerState) { x.Meeting, x.Ways = "primary", p.ways() })
					}
					show()
				}:
				case <-ctx.Done():
					if p != nil {
						p.close()
					}
				}
			}(want)
		}
	}
	o.updateRun(run, func(x *ownerState) {
		if x.Meeting = "offline"; pj != nil {
			x.Meeting, x.Ways = "primary", pj.ways()
		}
	})
	ping := time.NewTicker(1500 * time.Millisecond)
	defer ping.Stop()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			if s.open && !s.farewell {
				s.send(map[string]any{"bye": true})
				time.Sleep(150 * time.Millisecond)
			}
			return nil
		case <-wait:
			if cfg.Invite {
				return fail("Время ожидания истекло. Создайте новое приглашение.")
			}
			if cfg.Friend != "" && cfg.Count == 0 {
				return fail("Друг «" + cfg.Friend + "» так и не подключился. Нажмите «Позвать» ещё раз, когда он будет готов.")
			}
			return fail("Друг не вернулся. Создайте комнату заново.")
		case <-signalLost:
			// Process any final answer or offer before reporting the disconnect.
			if len(pjIn) > 0 {
				continue
			}
			signalLost = nil
			if s.dc != nil || s.roomPC != nil {
				continue
			}
			if cfg.Invite {
				// Keep the gathered VC3 offer usable even when the optional code expires.
				cfg.Code, s.cfg.Code = "", ""
				o.updateRun(run, func(x *ownerState) {
					x.Meeting, x.Ways, x.Code = "offline", "", ""
					if vc3Offer != "" {
						x.Invite = makeInvitation("", vc3Offer)
					}
					inviteText(x)
				})
				continue
			}
			if cfg.Secret != "" && time.Since(cfg.Since) < 90*time.Second {
				return &cfg
			}
			return fail("Связь с серверами встреч прервалась. Проверьте интернет и начните заново.")
		case m := <-pjIn:
			switch m.Type {
			case "OFFER":
				if isKnock(m) {
					// 11.3: a friend's app asks whether we share (friendcall.go)
					if cfg.Friend != "" && s.roomPC == nil && s.dc == nil {
						answerKnock(pj, m)
					}
					continue
				}
				var off pjOffer
				if json.Unmarshal(m.Payload, &off) != nil || off.Label != "vc10" || off.SDP.Type != "offer" || len(off.SDP.SDP) > 65536 {
					continue
				}
				if s.dc != nil || s.roomPC != nil && off.ConnectionID == conn {
					continue // one guest per room; a lost guest comes back to a new room run
				}
				if s.roomPC != nil { // 14.1: the friend tries again, the first try did not get through
					s.roomPC.Close()
					remoteSet = false
				}
				pc, err := ownerPC(cfg)
				if err != nil {
					return fail("Ошибка native WebRTC")
				}
				s.roomPC = pc
				if !cfg.Invite {
					s.connectBy = time.Now().Add(50 * time.Second)
				}
				conn = off.ConnectionID
				peer, id := m.Src, conn
				pc.OnICECandidate(func(c *rtc.ICECandidate) {
					if c == nil {
						return
					}
					raw, _ := json.Marshal(c.ToJSON())
					payload, _ := json.Marshal(pjCandidate{Candidate: raw, Type: "data", ConnectionID: id})
					pj.send(peerMsg{Type: "CANDIDATE", Payload: payload, Dst: peer})
				})
				pc.OnDataChannel(func(dc *rtc.DataChannel) {
					if dc.Label() != "vc10" {
						return
					}
					bind(pc, dc)
				})
				watch(pc)
				if pc.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeOffer, SDP: off.SDP.SDP}) != nil {
					return fail("Не удалось согласовать соединение.")
				}
				answer, err := pc.CreateAnswer(nil)
				if err == nil {
					err = pc.SetLocalDescription(answer)
				}
				if err != nil {
					return fail("Не удалось согласовать соединение.")
				}
				payload, _ := json.Marshal(pjAnswer{SDP: pjSDP{Type: "answer", SDP: answer.SDP}, Type: "data", ConnectionID: conn})
				pj.send(peerMsg{Type: "ANSWER", Payload: payload, Dst: peer})
				remoteSet = true
				for _, c := range pending[conn] {
					pc.AddICECandidate(c)
				}
				pending = map[string][]rtc.ICECandidateInit{}
				o.updateRun(run, func(x *ownerState) { x.Text = "Друг подключается…" })
			case "CANDIDATE":
				var c struct {
					Candidate    rtc.ICECandidateInit `json:"candidate"`
					ConnectionID string               `json:"connectionId"`
				}
				if json.Unmarshal(m.Payload, &c) != nil || s.dc != nil && c.ConnectionID != conn {
					continue
				}
				if remoteSet && c.ConnectionID == conn {
					s.roomPC.AddICECandidate(c.Candidate)
				} else if q := pending[c.ConnectionID]; len(q) < 64 && len(pending) < 8 {
					pending[c.ConnectionID] = append(q, c.Candidate)
				}
			}
		case <-opened:
			opened = nil
			wait = nil
			if !s.connected() {
				return fail("Не удалось согласовать соединение.")
			}
			// 14.1: met. The last candidates may still be on their way; then the
			// servers are left alone until a lost friend must be found again.
			unset()
			if pj != nil {
				time.AfterFunc(5*time.Second, pj.close)
			}
		case f := <-events:
			f()
		case f := <-cmds:
			f(s)
		case <-closed:
			closed = nil
			if s.farewell {
				o.finish(run, "Друг завершил сеанс.", false)
				return nil
			}
			return s.lost("Связь с другом потеряна.")
		case <-ping.C:
			if !s.open {
				continue
			}
			if time.Since(s.pong) > 12*time.Second {
				return s.lost("Нет ответа от второго ПК.")
			}
			s.send(map[string]any{"ping": float64(time.Since(s.epoch).Microseconds()) / 1000})
			if p := icePath(s.pc); p != "" {
				s.o.updateRun(s.run, func(x *ownerState) { x.Path = p })
			}
		case <-tick.C:
			if s.dc == nil && !s.open && !s.connectBy.IsZero() && time.Now().After(s.connectBy) {
				return fail("Соединение не установлено. Проверьте сеть обоих ПК; если не помогает, гостю нужен TURN.")
			}
			s.second()
		}
		if s.done != "" {
			if s.failed {
				s.flush()
				return fail(s.done)
			}
			o.finish(run, s.done, false)
			return nil
		}
	}
}

// flush (14.1) lets the last message ("failed") reach the friend before the
// connection closes. Without it he read «Связь с другом потеряна.» and his PC
// kept calling back.
func (s *ownerSession) flush() {
	if s.open {
		time.Sleep(150 * time.Millisecond)
	}
}

func (s *ownerSession) close() {
	for i := len(s.cleanup) - 1; i >= 0; i-- {
		s.cleanup[i]()
	}
	if s.video != nil {
		s.video()
	}
	for _, pc := range []*rtc.PeerConnection{s.pc, s.invitePC, s.roomPC} {
		if pc != nil {
			pc.Close()
		}
	}
}

// freshBridge (10.6.1) clears "the session ended" left by Veyra's start: the
// Together module reports a closed panel (VeyraPanel(0)), and without the
// panel nothing reopened it, so the video stopped at once with "Сеанс прерван
// или окно свёрнуто". Ctrl+Alt+F12 still ends the session after this.
func freshBridge() {
	clearOwnerInput()
	if b := current; b != nil {
		b.Lock()
		b.ended, b.beat = false, time.Now()
		b.Unlock()
	}
}

// lost keeps the room for a verified session: the guest comes back with the
// resume secret, as between two panels.
func (s *ownerSession) lost(reason string) *ownerConfig {
	s.o.mu.Lock()
	if s.o.run != s.run {
		s.o.mu.Unlock()
		return nil
	}
	clearOwnerInput()
	s.o.mu.Unlock()
	if s.ready && s.secret != "" && !s.farewell && s.cfg.Count < 3 && (!s.direct && s.cfg.Code != "" || s.peerMeets) {
		next := s.cfg
		if s.direct || next.Code == "" {
			next.Code = friendRoom(s.secret) // 14.1: both know it, although they met without a server
		}
		next.Secret, next.Count, next.Since = s.secret, s.cfg.Count+1, time.Now()
		next.Invite = false // the guest comes back through the room
		s.o.updateRun(s.run, func(x *ownerState) {
			x.Phase, x.Armed, x.Ask = "resuming", false, false
			x.Text = reason + " Ждём друга в той же комнате…"
		})
		logEvent("owner: lost (%s), resuming #%d", reason, next.Count)
		return &next
	}
	s.o.finish(s.run, reason, true)
	return nil
}

// connected runs once the "vc10" channel opened.
func (s *ownerSession) connected() bool {
	check, prints := checkNumber(s.pc.LocalDescription().SDP, s.pc.RemoteDescription().SDP)
	if check == "" {
		return false
	}
	s.open, s.prints, s.epoch, s.pong = true, prints, time.Now(), time.Now()
	ordered, negotiated, retransmits := false, true, uint16(0)
	id := uint16(42)
	if pad, err := s.pc.CreateDataChannel("pad", &rtc.DataChannelInit{Ordered: &ordered, Negotiated: &negotiated, MaxRetransmits: &retransmits, ID: &id}); err == nil {
		s.pad = pad
		pad.OnMessage(func(m rtc.DataChannelMessage) {
			if m.IsString {
				return
			}
			data := m.Data
			s.post(func() { s.input(data) })
		})
	}
	inOrder := true
	id44 := uint16(44)
	if diag, err := s.pc.CreateDataChannel("diagnostics", &rtc.DataChannelInit{Ordered: &inOrder, Negotiated: &negotiated, ID: &id44}); err == nil {
		diag.OnMessage(func(rtc.DataChannelMessage) {}) // the quality lab lives in the panel
	}
	s.o.updateRun(s.run, func(x *ownerState) {
		x.Phase, x.Check = "check", check
		x.Text = "Сверьте число с другом. Если совпало, начните показ."
		if s.cfg.Secret != "" {
			x.Phase, x.Text = "resuming", "Проверяем ключ прошлого сеанса…"
			if s.cfg.Friend != "" && s.cfg.Count == 0 {
				x.Text = "Проверяем ключ друга…"
			}
		}
	})
	logEvent("owner: connected check=%s", check)
	s.send(map[string]any{"caps": map[string]any{"input": 2, "native": true, "version": togetherVersion}})
	if s.cfg.Secret != "" {
		s.send(map[string]any{"resumeProof": resumeProofHex(s.cfg.Secret, "owner", prints)})
		if s.proof != "" {
			s.checkProof(s.proof)
		}
	}
	return true
}

func (s *ownerSession) checkProof(proof string) {
	if s.cfg.Secret == "" || s.resumed {
		return
	}
	if s.prints == "" {
		s.proof = proof
		return
	}
	want := resumeProofHex(s.cfg.Secret, "guest", s.prints)
	if subtle.ConstantTimeCompare([]byte(want), []byte(proof)) != 1 {
		return
	}
	s.resumed = true
	s.o.updateRun(s.run, func(x *ownerState) {
		x.Resumed = true
		x.Text = "Сеанс восстановлен: ключ совпал. Показ продолжается, управление у вас."
		if s.cfg.Friend != "" && s.cfg.Count == 0 {
			x.Text = "Это «" + s.cfg.Friend + "»: ключ друга совпал. Начинаем показ."
		}
	})
	if s.cfg.Friend != "" && s.cfg.Count == 0 {
		touchFriend(s.cfg.Secret, "owner")
	}
	s.approve()
}

// approve starts the video once the owner confirmed the check number.
func (s *ownerSession) approve() {
	if !s.open || s.approved {
		return
	}
	s.approved = true
	s.invite()
}

func (s *ownerSession) invite() {
	s.vt6 = "invited"
	fps := s.cfg.FPS
	if fps == 0 {
		fps = 60
	}
	s.send(map[string]any{"vt6": "invite", "codec": "h264", "rate": s.cfg.Rate, "height": s.cfg.Height, "rtp": true, "fps": fps, "profile": s.cfg.Profile})
	s.o.updateRun(s.run, func(x *ownerState) {
		x.Phase = "starting"
		x.Text = "Ждём согласия друга на видеоканал Native RTP…"
	})
}

func (s *ownerSession) receive(m map[string]json.RawMessage) {
	str := func(k string) (string, bool) {
		var v string
		raw, ok := m[k]
		return v, ok && json.Unmarshal(raw, &v) == nil
	}
	if raw, ok := m["ask"]; ok {
		s.askMessage(raw) // 14.2 (ask.go)
		return
	}
	if raw, ok := m["device12"]; ok {
		var msg deviceReport
		if s.open && json.Unmarshal(raw, &msg) == nil {
			s.guestSeen = time.Now()
			s.o.updateRun(s.run, func(x *ownerState) {
				x.GuestPad = msg.label()
				x.GuestFocus = msg.Focus
				x.GuestAudio = msg.Audio
				x.GuestMuted = msg.Muted
				x.GuestSilent = msg.Audio && !msg.Muted && msg.Played != nil && !*msg.Played
				x.GuestView = msg.View
				x.GuestNet = msg.Net
				x.GuestHome = msg.Home
				x.GuestRumble = msg.Rumble
			})
			if msg.Net != nil {
				s.copies.follow(s.sound2, msg.Net.Loss)
			}
			if s.vt6 == "playing" && !s.cfg.Manual && s.videoIn != nil && s.slow.report(msg.View, time.Now()) {
				s.o.updateRun(s.run, func(x *ownerState) {
					x.Note = "У друга не успевает декодер — уменьшаем картинку."
				})
				select {
				case s.videoIn <- vidRequest{Op: "slow"}:
				default:
				}
			}
		}
		return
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
	var bye bool
	if raw, ok := m["bye"]; ok && json.Unmarshal(raw, &bye) == nil && bye {
		s.farewell = true
		return
	}
	if v, ok := str("resumeProof"); ok {
		s.checkProof(v)
		return
	}
	if raw, ok := m["friend"]; ok {
		if s.ready {
			friends.message(raw) // 10.7 (friends.go)
		}
		return
	}
	if raw, ok := m["resp"]; ok {
		if r := responseTold(raw); r != nil && s.ready {
			logEvent("owner: the friend measured %d ms from a press to the picture, console and game %d", r.Ms, r.Rest)
			s.o.updateRun(s.run, func(x *ownerState) { x.Resp = r })
		}
		return
	}
	if raw, ok := m["caps"]; ok {
		var c struct {
			Version string `json:"version"`
			Sound2  bool   `json:"sound2"`
		}
		json.Unmarshal(raw, &c)
		s.sound2 = c.Sound2
		s.copies.follow(s.sound2, 0)
		version, age := peerVersion(c.Version) // 13.3
		logEvent("owner: friend's version %q %s", version, age)
		s.peerMeets = meetsAnywhere(version)
		s.peerHome = knowsHome(version)
		s.o.updateRun(s.run, func(x *ownerState) { x.Peer, x.PeerAge = version, age })
		noteFriendVersion(s.cfg.Secret, version)
		return
	}
	if raw, ok := m["ni"]; ok {
		var n struct {
			Want   bool   `json:"want"`
			Answer string `json:"answer"`
		}
		if json.Unmarshal(raw, &n) != nil {
			return
		}
		if n.Want && s.fastIn == nil {
			s.startFast()
		} else if n.Answer != "" && s.fastIn != nil {
			select {
			case s.fastIn <- fastRequest{Op: "answer", SDP: n.Answer}:
			default:
			}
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
				ownerRTT.Store(int64(rtt * float64(time.Millisecond)))
				s.o.updateRun(s.run, func(x *ownerState) { x.RTT = int(rtt + 0.5) })
			}
		}
		return
	}
	if v, ok := str("answer"); ok && s.offered && !s.ready {
		if s.pc.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeAnswer, SDP: v}) != nil {
			s.done, s.failed = "Друг не принял трансляцию.", true
			return
		}
		s.ready = true
		s.secret = randomHex(32)
		s.send(map[string]any{"resume": s.secret})
		o := s.o
		gen := friends.attach(func(v any) { o.do(func(s *ownerSession) { s.send(v) }) })
		s.cleanup = append(s.cleanup, func() { friends.detach(gen) })
		s.o.updateRun(s.run, func(x *ownerState) {
			x.Phase = "live"
			x.Text = "Идёт показ. Передавайте управление только тому, кому доверяете."
			if s.resumed {
				x.Text = "Показ восстановлен. Управление у вас: передайте его снова, когда будете готовы."
			}
			if s.cfg.Friend != "" && s.cfg.Count == 0 {
				x.Text = "Идёт показ · друг «" + s.cfg.Friend + "». Передайте управление, когда будете готовы."
			}
		})
	}
}

// ---- video (Native RTP) ---------------------------------------------------------

// vidRequest is one request on /native6 (video_windows.go), shared since 10.2.
type vidRequest struct {
	Op, Codec, SDP        string
	HWND                  uintptr
	Rate, Height, FPS     int
	RTP, Adaptive, Render bool
	Live, Player8         bool
	Hardware              bool
	GPU9                  bool
	FEC                   bool   // 10.2: the guest takes parity on a "vt-fec" channel (fec.go)
	FEC2                  bool   // 13.3: and the stronger one (fecrs.go)
	FEC3                  bool   // 13.4: over whole frames (fecwide.go)
	Embed                 bool   // 10.4: VTPlay inside the Veyra window (embed_windows.go)
	Encoder               string // 10.5: nvenc (default), amf, qsv or x264 (encoder.go)
	LAN                   bool
	Relay                 []rtc.ICEServer `json:"-"` // 10.5: TURN only (mediaConfig); never from the panel
	Tailscale             bool            `json:"-"` // 13.2: tailnet addresses only (tailscale.go)
}

// ownerVideo serves the RTP video; serveRTP on Windows. Tests replace it.
var ownerVideo func(ctx context.Context, b *bridge, r vidRequest, in <-chan vidRequest, emit func(any) bool, fail func(string))

func (s *ownerSession) vt6Message(kind string, m map[string]json.RawMessage) {
	switch kind {
	case "accept":
		if s.vt6 != "invited" {
			return
		}
		var fec bool
		json.Unmarshal(m["fec"], &fec)
		s.fec = fec
		s.fec2, s.fec3 = false, false
		json.Unmarshal(m["fec2"], &s.fec2) // 13.3 (fecrs.go)
		json.Unmarshal(m["fec3"], &s.fec3) // 13.4 (fecwide.go)
		// 11.9: an 11.9 guest lists the codecs it decodes; older ones take H.264 only
		var codecs []string
		json.Unmarshal(m["codecs"], &codecs)
		s.hevc = slices.Contains(codecs, codecHEVC)
		s.av1 = slices.Contains(codecs, codecAV1)
		s.startVideo()
	case "decline":
		if s.vt6 == "invited" {
			s.vt6 = ""
			s.approved = false
			s.o.updateRun(s.run, func(x *ownerState) {
				x.Phase = "check"
				x.Error = "Друг отказался от видео Native RTP. Попросите его обновить Veyra Together до этой версии."
			})
		}
	case "answer":
		var sdp string
		json.Unmarshal(m["sdp"], &sdp)
		if s.vt6 == "connecting" && sdp != "" && len(sdp) <= 32768 {
			s.vt6 = "waiting"
			select {
			case s.videoIn <- vidRequest{Op: "answer", SDP: sdp}:
			default:
			}
		}
	case "received":
		if s.vt6 == "waiting" {
			s.vt6 = "playing"
			s.offerMedia()
		}
	case "retry":
		if s.vt6 != "waiting" && s.vt6 != "playing" && s.vt6 != "connecting" {
			return
		}
		if s.mediaRetries >= 3 {
			s.done, s.failed = "Не удалось восстановить видео. Проверьте декодер и соединение.", true
			return
		}
		s.mediaRetries++
		if s.vt6 == "waiting" || s.vt6 == "playing" || s.vt6 == "connecting" {
			s.o.updateRun(s.run, func(x *ownerState) { x.Text = "Восстанавливаем RTP…" })
			s.startVideo()
		}
	case "failed":
		if s.vt6 != "" {
			s.done, s.failed = "Второй ПК закрыл Native. Повторите сеанс.", true
		}
	case "quality":
		// 10.5: the friend asks for a lighter or a better picture.
		var dir string
		json.Unmarshal(m["dir"], &dir)
		if s.vt6 != "playing" || (dir != "down" && dir != "up") {
			return
		}
		note := "Друг попросил снизить качество — снижаем."
		if dir == "up" {
			note = "Друг попросил повысить качество — повышаем, если позволяет ваш лимит."
		}
		s.o.updateRun(s.run, func(x *ownerState) { x.Note = note })
		select {
		case s.videoIn <- vidRequest{Op: dir}:
		default:
		}
	}
}

// setVideo (10.5) keeps the choice for the next start and, while the video
// plays, hands it to the running encoder.
func (s *ownerSession) setVideo(v ownerConfig) {
	s.cfg.Height, s.cfg.FPS, s.cfg.Rate, s.cfg.Source, s.cfg.Manual = v.Height, v.FPS, v.Rate, v.Source, v.Manual
	s.cfg.Codec = v.Codec // 11.9: from the next start of the video
	if v.Profile != s.cfg.Profile {
		s.cfg.Profile = v.Profile
		if s.ready {
			s.send(map[string]any{"profile": v.Profile})
		}
	}
	if s.vt6 != "playing" || s.videoIn == nil {
		return
	}
	s.o.updateRun(s.run, func(x *ownerState) { x.Note = "" })
	select {
	case s.videoIn <- vidRequest{Op: "set", Height: v.Height, FPS: v.FPS, Rate: v.Rate, Render: v.Source == "frame", Adaptive: !v.Manual}:
	default:
	}
}

func (s *ownerSession) startVideo() {
	if s.video != nil {
		s.video()
	}
	if ownerVideo == nil {
		s.send(map[string]string{"vt6": "failed"})
		s.done, s.failed = "Native RTP недоступен на этом ПК.", true
		return
	}
	s.vt6 = "connecting"
	s.o.updateRun(s.run, func(x *ownerState) { x.Paused = false })
	fps := s.cfg.FPS
	if fps == 0 {
		fps = 60
	}
	req := vidRequest{Op: "host", LAN: hostOnly(s.cfg.Route), Tailscale: s.cfg.Route == "tailscale", Codec: sendCodec(s.cfg.Codec, s.hevc), HWND: veyraWindow(), Rate: s.cfg.Rate, Height: s.cfg.Height, FPS: fps, RTP: true, Live: true, Render: s.cfg.Source == "frame", Adaptive: !s.cfg.Manual, FEC: s.fec, FEC2: s.fec && s.fec2, FEC3: s.fec && s.fec3}
	if s.av1 && (s.cfg.Codec == "auto" || s.cfg.Codec == codecAV1) && s.mediaRetries == 0 {
		req.Codec = codecAV1
	}
	if s.mediaRetries > 0 {
		req.Codec = codecH264
	}
	if s.cfg.Route == "turn" {
		req.Relay = s.cfg.ICE
	}
	ctx, cancel := context.WithCancel(s.ctx)
	s.video = cancel
	in := make(chan vidRequest, 2)
	s.videoIn = in
	emit := func(v any) bool {
		m, _ := v.(map[string]any)
		if sm, ok := v.(map[string]string); ok {
			m = map[string]any{}
			for k, x := range sm {
				m[k] = x
			}
		}
		if m == nil {
			return true
		}
		s.post(func() {
			if s.videoIn != in {
				return
			}
			if sdp, ok := m["sdp"].(string); ok {
				s.send(map[string]string{"vt6": "offer", "sdp": sdp})
				s.o.updateRun(s.run, func(x *ownerState) { x.Text = "Согласуем зашифрованный видеоканал…" })
				return
			}
			if msg, ok := m["error"].(string); ok {
				if req.Codec != codecH264 && s.mediaRetries == 0 && s.vt6 != "playing" {
					s.mediaRetries++
					s.send(map[string]string{"vt6": "reset"})
					s.startVideo()
					return
				}
				s.send(map[string]string{"vt6": "failed"})
				s.done, s.failed = msg, true
				return
			}
			if v, ok := m["paused"].(bool); ok {
				s.send(map[string]any{"vt6": "pause", "on": v})
			}
			s.o.updateRun(s.run, func(x *ownerState) {
				if v, ok := m["paused"].(bool); ok {
					x.Paused = v
				}
				if v, ok := m["rate"].(float64); ok {
					x.Rate = v
				}
				if v, ok := m["details"].(string); ok {
					x.Video = v
				}
				// 10.5: what the encoder sends now (video7_windows.go, status)
				if v, ok := m["height"].(int); ok {
					x.VHeight = v
				}
				if v, ok := m["fps"].(int); ok {
					x.VFPS = v
				}
				if v, ok := m["target"].(int); ok {
					x.Target = v
				}
				if v, ok := m["bwe"].(int); ok {
					x.Bwe = v
				}
				if v, ok := m["queueMs"].(float64); ok {
					x.QueueMs = v
				}
				if v, ok := m["queuePeakMs"].(float64); ok {
					x.QueuePeakMs = v
				}
				if v, ok := m["limit"].(int); ok {
					x.Limit = v
				}
				if v, ok := m["loss"].(float64); ok { // 13.3: once a second
					x.Loss = v
					x.SentFPS, _ = m["sentFps"].(float64)
					x.Verdict = s.verdict.note("owner", s.o.game.placed(ownerVerdict(x.GuestNet, x.GuestView, x, x.Loss, x.SentFPS), x.Home, x.GuestHome), x.GuestNet, x.RTT, x.Rate, x.SentFPS, time.Now())
					s.o.game.second(x.Verdict, x.GuestNet, x.RTT, x.Loss, x.Rate, x.SentFPS, time.Now())
				}
				if v, ok := m["auto"].(bool); ok {
					x.Auto = v
				}
				if v, ok := m["encoder"].(string); ok {
					x.Encoder = v
				}
				if v, ok := m["codec"].(string); ok {
					x.VCodec = v
				}
				if v, ok := m["camera"].(bool); ok {
					x.Camera = v
				}
				// 10.7.1: the frame fell back to the window (video7_windows.go)
				if v, ok := m["note"].(string); ok {
					x.Note = v
				}
				if v, ok := m["fellBack"].(bool); ok {
					x.FellBack = v
				}
				if v, ok := m["source"].(string); ok && v != x.Source && (v == "frame" || v == "window") {
					x.Source, s.cfg.Source = v, v
					if v == "frame" {
						x.FellBack = false
					}
				}
			})
		})
		return true
	}
	fail := func(msg string) { emit(map[string]any{"error": msg}) }
	b := current
	sRetry := s.mediaRetries > 0
	go func() {
		defer guard("owner-video")
		if sRetry {
			for i := 0; i < 60 && nativeBusy.Load(); i++ {
				select {
				case <-ctx.Done():
					return
				case <-time.After(25 * time.Millisecond):
				}
			}
		}
		if !nativeBusy.CompareAndSwap(false, true) {
			fail("Видео уже идёт в другом сеансе Together.")
			return
		}
		defer nativeBusy.Store(false)
		ownerVideo(ctx, b, req, in, emit, fail)
	}()
}

// offerMedia renegotiates the session connection, as sendApprovedStream()
// in app.js: with Native RTP it carries only the game sound, if any.
func (s *ownerSession) offerMedia() {
	if s.offered {
		return
	}
	if track := ownerAudio(context.WithValue(context.WithValue(s.ctx, meterKey{}, &s.meter), soundCopyKey{}, &s.copies)); track != nil {
		if _, err := s.pc.AddTransceiverFromTrack(track, rtc.RTPTransceiverInit{Direction: rtc.RTPTransceiverDirectionSendonly}); err == nil {
			s.audio = track
			s.o.updateRun(s.run, func(x *ownerState) { x.Audio = true })
		}
	}
	offer, err := s.pc.CreateOffer(nil)
	if err == nil {
		err = s.pc.SetLocalDescription(offer)
	}
	if err != nil {
		s.done, s.failed = "Не удалось начать показ.", true
		return
	}
	s.offered = true
	s.send(map[string]string{"offer": s.pc.LocalDescription().SDP})
}

// ---- input ------------------------------------------------------------------------

// input is one packet from channel 42 (the guest's panel path).
func (s *ownerSession) input(data []byte) {
	if !s.armed || !s.ready {
		return
	}
	b := current
	b.Lock()
	if s.ctx.Err() != nil {
		b.Unlock()
		return
	}
	b.beat = time.Now()
	_, ok := b.feed(srcPanel, data)
	b.Unlock()
	if !ok {
		return
	}
	s.lastIn = time.Now()
	// Echo the sequence number now and then: the guest measures input RTT.
	if len(data) >= 4 && time.Since(s.echoAt) > 500*time.Millisecond && s.pad.BufferedAmount() == 0 {
		s.echoAt = time.Now()
		s.pad.Send(data[:4])
	}
}

// startFast opens the native input channel the guest asked for (fastpad.go).
func (s *ownerSession) startFast() {
	in := make(chan fastRequest, 4)
	s.fastIn = in
	ctx, cancel := context.WithCancel(s.ctx)
	s.cleanup = append(s.cleanup, cancel)
	emit := func(v any) bool {
		switch m := v.(type) {
		case map[string]string:
			s.post(func() {
				switch {
				case m["sdp"] != "":
					s.send(map[string]any{"ni": map[string]string{"offer": m["sdp"]}})
				case m["state"] == "open":
					s.nativeIn = true
					s.o.updateRun(s.run, func(x *ownerState) { x.Input = "native" })
				case m["state"] == "closed" || m["state"] == "failed":
					s.nativeIn = false
					s.o.updateRun(s.run, func(x *ownerState) { x.Input = "panel" })
				}
			})
		}
		return true
	}
	b := current
	req := fastRequest{Op: "host", ICE: ownerICE(s.cfg), LAN: hostOnly(s.cfg.Route), Relay: s.cfg.Route == "turn", Tailscale: s.cfg.Route == "tailscale"}
	go func() {
		defer guard("owner-fast")
		b.fastLink(ctx, req, emit, in)
		s.post(func() {
			if s.fastIn == in {
				s.fastIn, s.nativeIn = nil, false
			}
		})
	}()
}

// arm hands control to the guest or takes it back (the panel's "control" button).
func (s *ownerSession) arm(on bool) {
	if !s.ready {
		return
	}
	b := current
	b.Lock()
	if b.ended || s.ctx.Err() != nil {
		b.Unlock()
		return
	}
	if on {
		if msg := b.prepare(); msg != "" {
			b.Unlock()
			s.o.updateRun(s.run, func(x *ownerState) { x.Error = msg })
			return
		}
		b.give()
		if b.sink == nil || s.stopSink == nil {
			sink := newSink()
			b.sink = sink
			stop := make(chan struct{})
			s.stopSink = func() { close(stop) }
			s.cleanup = append(s.cleanup, func() {
				if s.stopSink != nil {
					s.stopSink()
					s.stopSink = nil
				}
			})
			go s.drain(sink, stop)
		}
	} else {
		b.takeBack()
	}
	b.beat = time.Now()
	b.Unlock()
	s.armed, s.askedAt = on, time.Time{} // 14.2: the question, if any, is answered
	s.send(map[string]any{"armed": on})
	s.o.updateRun(s.run, func(x *ownerState) {
		x.Armed, x.Error, x.Ask, x.AskError = on, "", false, ""
		if on {
			x.Text = "Управление у друга. Держите окно Veyra активным или включите управление в фоне."
		} else {
			x.Text = "Управление у вас."
		}
	})
}

func (s *ownerSession) background(on bool) {
	b := current
	b.Lock()
	defer b.Unlock()
	if s.ctx.Err() == nil {
		b.setBackground(on)
	}
}

// drain carries the bridge's notices to the guest: focus state and rumble.
func (s *ownerSession) drain(sink *hostSink, stop chan struct{}) {
	for {
		select {
		case <-stop:
			return
		case <-sink.wake:
		}
		status, rumble := sink.take()
		s.post(func() {
			if status == "ok" || status == "wait" {
				s.send(map[string]any{"focused": status == "ok"})
			}
			if rumble != nil {
				s.send(map[string]any{"buzz": []int{int(rumble[0]), int(rumble[1]), int(binary.LittleEndian.Uint16(rumble[2:]))}})
			}
		})
	}
}

// second keeps the bridge alive and the state fresh.
func (s *ownerSession) second() {
	if !s.open {
		return
	}
	// 10.6.2: from the open data channel, not from "ready": the video starts
	// when the friend accepts it, before the media answer makes the session
	// ready, and serveRTP stops it when the beat is older than 10 s. Before
	// 10.5 the panel's heartbeat covered that gap.
	if b := current; b != nil {
		b.Lock()
		if b.ended {
			b.Unlock()
			s.done = "Управление остановлено. Сеанс завершён."
			return
		}
		b.beat = time.Now()
		b.Unlock()
	}
	s.askTick(time.Now())
	if !s.homeOn {
		s.homeOn = true
		s.cleanup = append(s.cleanup, home.hold())
	}
	mine := home.link.report(time.Now())
	if s.peerHome {
		if mine != nil {
			s.send(map[string]any{"home": mine})
		} else {
			s.send(map[string]any{"home": homeReport{}}) // not known (any more)
		}
	}
	s.o.updateRun(s.run, func(x *ownerState) {
		x.Home = mine
		if x.Audio {
			x.AudioState, x.Level = s.meter.read(time.Now())
			x.Recoveries = s.meter.attempts.Load()
		}
		if time.Since(s.guestSeen) > 4*time.Second {
			x.GuestPad = ""
			x.GuestFocus = false
			x.GuestAudio, x.GuestMuted, x.GuestSilent, x.GuestView = false, false, false, nil
			x.GuestNet, x.GuestHome = nil, nil
			x.GuestRumble = 0
		}
		x.MediaRetries = s.mediaRetries
		if s.lastIn.IsZero() {
			x.InputAt = -1
		} else {
			x.InputAt = time.Since(s.lastIn).Milliseconds()
		}
		if x.Input == "" {
			x.Input = "panel"
		}
	})
}

// makeInvite prepares the VC3 offer. It returns a message on failure.
// 14.1: the addresses are gathered in the background; ready runs on the
// session's thread with the invitation. The string returned is an error text.
func (s *ownerSession) makeInvite(ctx context.Context, bind func(*rtc.PeerConnection, *rtc.DataChannel), watch func(*rtc.PeerConnection), ready func(vc3 string, err error)) string {
	pc, err := ownerPC(s.cfg)
	if err != nil {
		return "Ошибка native WebRTC"
	}
	s.invitePC = pc
	watch(pc)
	dc, err := sessionChannel(pc)
	if err != nil {
		return "Ошибка native WebRTC"
	}
	bind(pc, dc)
	offer, err := pc.CreateOffer(nil)
	if err == nil {
		err = pc.SetLocalDescription(offer)
	}
	if err != nil {
		return "Не удалось согласовать соединение."
	}
	go func() {
		defer guard("owner-invite")
		sdp, err := gatherAll(ctx, pc, s.cfg.Route == "turn")
		s.post(func() {
			if s.dc != nil { // the friend came through the room meanwhile
				return
			}
			if err != nil {
				ready("", err)
				return
			}
			s.inviteID = randomHex(8)
			ready(packInvite("VC3", s.inviteID, sdp), nil)
		})
	}()
	return ""
}

// reply applies the guest's VR3 answer to the VC3 invitation.
func (s *ownerSession) reply(code string) {
	if s.inviteID == "" || s.answered {
		return
	}
	id, sdp, err := unpackInvite(code, "VR3")
	if err == nil && id != s.inviteID {
		err = errInvite
	}
	if err == nil {
		err = s.invitePC.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeAnswer, SDP: sdp})
	}
	if err != nil {
		s.o.updateRun(s.run, func(x *ownerState) {
			x.Error = "Нужен полный ответ VR3 именно на это приглашение."
		})
		return
	}
	s.answered = true
	s.connectBy = time.Now().Add(50 * time.Second)
	s.o.updateRun(s.run, func(x *ownerState) {
		x.Phase, x.Error, x.Text = "connecting", "", "Ждём соединения со вторым ПК…"
	})
}

// Test the process loopback locally. Never start a peer or an encoder here.
var ownAudioToken func() string

func (o *nativeOwner) testSound() {
	o.mu.Lock()
	defer o.mu.Unlock()
	if ownAudioToken == nil || o.probeStop != nil || (o.st.Phase != "idle" && o.st.Phase != "ended") {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	o.probeID++
	n := o.probeID
	o.probeStop = cancel
	o.st.TestAudio = "testing"
	go func() {
		defer guard("test-audio")
		defer cancel()
		var m soundMeter
		err := captureApp(ownAudioToken(), ctx.Done(), func(data []byte) error { m.sample(data, time.Now()); return nil })
		o.mu.Lock()
		defer o.mu.Unlock()
		if n != o.probeID {
			return
		}
		o.probeStop = nil
		o.st.TestAudio = "silent"
		if m.heard.Load() > 0 {
			o.st.TestAudio = "signal"
		} else if err != nil || m.last.Load() == 0 {
			o.st.TestAudio = "waiting"
		}
	}()
}
