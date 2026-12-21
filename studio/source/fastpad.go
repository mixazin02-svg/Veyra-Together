// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	rtc "github.com/pion/webrtc/v4"
)

// Native input path (stage 8.2). The guest's Go code reads SDL3 and sends
// binary packets straight to the owner's Go code over a dedicated, unordered,
// non-retransmitted Pion DataChannel. JavaScript only signals, gates and adds
// keyboard input. The SDP travels over the panel's existing WebRTC link,
// whose DTLS fingerprints the two people already compared ("Сверка"), so the
// native channel inherits that authentication.

const fastLabel = "vt8-pad"
const fastID uint16 = 7

var fastBusy [2]atomic.Bool // owner, guest

type fastRequest struct {
	Op        string          `json:"op"`
	SDP       string          `json:"sdp"`
	ICE       []rtc.ICEServer `json:"ice"`
	On        bool            `json:"on"`
	Slot      int64           `json:"slot"`
	Rate      int             `json:"rate"`
	Reset     bool            `json:"reset"`
	Zone      *deadZone       `json:"zone"`
	Relay     bool            `json:"relay"`
	LAN       bool            `json:"lan"` // LAN mode: host candidates only, no STUN
	Tailscale bool            `json:"-"`   // 13.2: tailnet addresses only (tailscale.go)
}

func fastPC(servers []rtc.ICEServer, lan, relay, tailscale bool) (*rtc.PeerConnection, error) {
	var ice []rtc.ICEServer
	for _, s := range servers {
		if len(ice) == 8 {
			break
		}
		var urls []string
		for _, u := range s.URLs {
			if len(u) < 256 && (strings.HasPrefix(u, "stun:") || strings.HasPrefix(u, "turn:") || strings.HasPrefix(u, "turns:")) {
				urls = append(urls, u)
			}
		}
		if len(urls) > 0 {
			ice = append(ice, rtc.ICEServer{URLs: urls, Username: s.Username, Credential: s.Credential})
		}
	}
	if lan {
		ice = nil
	} else if len(ice) == 0 && !fastLoopback && !relay {
		ice = []rtc.ICEServer{{URLs: []string{"stun:stun.cloudflare.com:3478", "stun:stun.l.google.com:19302"}}}
	}
	se := rtc.SettingEngine{}
	se.SetIncludeLoopbackCandidate(fastLoopback)
	applyRoute(&se, tailscale) // the «Tailscale» choice (tailscale.go)
	cfg := rtc.Configuration{ICEServers: ice}
	if relay {
		cfg.ICETransportPolicy = rtc.ICETransportPolicyRelay
	}
	return rtc.NewAPI(rtc.WithSettingEngine(se)).NewPeerConnection(cfg)
}

var fastLoopback = false // tests only

func fastChannel(pc *rtc.PeerConnection) (*rtc.DataChannel, error) {
	ordered, negotiated, retransmits, id := false, true, uint16(0), fastID
	return pc.CreateDataChannel(fastLabel, &rtc.DataChannelInit{Ordered: &ordered, Negotiated: &negotiated, MaxRetransmits: &retransmits, ID: &id})
}

func fastDescription(ctx context.Context, pc *rtc.PeerConnection, offer bool) (string, error) {
	var s rtc.SessionDescription
	var err error
	if offer {
		s, err = pc.CreateOffer(nil)
	} else {
		s, err = pc.CreateAnswer(nil)
	}
	if err != nil {
		return "", err
	}
	gathered := rtc.GatheringCompletePromise(pc)
	if err = pc.SetLocalDescription(s); err != nil {
		return "", err
	}
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-gathered:
	case <-time.After(4 * time.Second):
	}
	return pc.LocalDescription().SDP, nil
}
func fastRemote(pc *rtc.PeerConnection, offer bool, s string) error {
	if len(s) > 32768 || !strings.Contains(s, "m=application ") || strings.Contains(s, "m=video ") || strings.Contains(s, "m=audio ") {
		return errors.New("bad description")
	}
	kind := rtc.SDPTypeAnswer
	if offer {
		kind = rtc.SDPTypeOffer
	}
	return pc.SetRemoteDescription(rtc.SessionDescription{Type: kind, SDP: s})
}

// fastSocket is the panel's control channel for the native input path, on either side.
func (b *bridge) fastSocket(w http.ResponseWriter, r *http.Request, origin, secret string) {
	up := websocket.Upgrader{HandshakeTimeout: 2 * time.Second, CheckOrigin: func(r *http.Request) bool { return r.Header.Get("Origin") == origin }}
	ws, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer ws.Close()
	ws.SetReadLimit(65536)
	ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	kind, msg, err := ws.ReadMessage()
	if err != nil || kind != websocket.TextMessage || string(msg) != secret {
		return
	}
	var req fastRequest
	if ws.ReadJSON(&req) != nil || req.Op != "host" && req.Op != "guest" {
		return
	}
	ws.SetReadDeadline(time.Time{})
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	var wmu sync.Mutex
	emit := func(v any) bool {
		wmu.Lock()
		defer wmu.Unlock()
		ws.SetWriteDeadline(time.Now().Add(time.Second))
		return ws.WriteJSON(v) == nil
	}
	host := req.Op == "host"
	in := make(chan fastRequest, 4)
	go func() {
		defer cancel()
		for {
			typ, data, err := ws.ReadMessage()
			if err != nil {
				return
			}
			if typ == websocket.BinaryMessage && len(data) == len(report{}) && !host {
				sender.setOverlay(report(data))
				continue
			}
			var m fastRequest
			if typ != websocket.TextMessage || json.Unmarshal(data, &m) != nil {
				return
			}
			select {
			case in <- m:
			default:
			}
		}
	}()
	b.fastLink(ctx, req, emit, in)
}

// fastLink runs one native input connection for the panel's WebSocket or for
// the native guest (10.0). emit receives {"sdp"}, {"state"} and {"stats"};
// in carries the answer (owner) and gate changes (guest).
func (b *bridge) fastLink(ctx context.Context, req fastRequest, emit func(any) bool, in <-chan fastRequest) {
	role := 0
	if req.Op == "guest" {
		role = 1
	}
	if !fastBusy[role].CompareAndSwap(false, true) {
		return
	}
	defer fastBusy[role].Store(false)
	// The keyboard ticker must end with this channel even when the main session survives.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	host := req.Op == "host"
	pc, err := fastPC(req.ICE, req.LAN, req.Relay, req.Tailscale)
	if err != nil {
		emit(map[string]string{"state": "failed"})
		return
	}
	defer pc.Close()
	dc, err := fastChannel(pc)
	if err != nil {
		emit(map[string]string{"state": "failed"})
		return
	}
	opened := make(chan struct{})
	closed := make(chan struct{})
	var openOnce, closeOnce sync.Once
	dc.OnOpen(func() { openOnce.Do(func() { close(opened) }) })
	dc.OnClose(func() { closeOnce.Do(func() { close(closed) }) })
	pc.OnConnectionStateChange(func(s rtc.PeerConnectionState) {
		if s == rtc.PeerConnectionStateFailed || s == rtc.PeerConnectionStateClosed {
			closeOnce.Do(func() { close(closed) })
		}
	})
	if host {
		var lastSeq atomic.Uint32
		dc.OnMessage(func(m rtc.DataChannelMessage) {
			if m.IsString || len(m.Data) < packetV1 {
				return
			}
			lastSeq.Store(binary.BigEndian.Uint32(m.Data))
			b.Lock()
			if ctx.Err() == nil {
				b.feed(srcNative, m.Data)
			}
			b.Unlock()
		})
		go func() {
			// Echo the newest sequence number so the guest can measure input RTT.
			t := time.NewTicker(500 * time.Millisecond)
			defer t.Stop()
			var sent uint32
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
					if n := lastSeq.Load(); n != sent && dc.ReadyState() == rtc.DataChannelStateOpen {
						sent = n
						dc.Send(binary.BigEndian.AppendUint32(nil, n))
					}
				}
			}
		}()
	} else {
		dc.OnMessage(func(m rtc.DataChannelMessage) {
			if !m.IsString && len(m.Data) == 4 {
				sender.echoed(binary.BigEndian.Uint32(m.Data), time.Now())
			}
		})
		if fastRemote(pc, true, req.SDP) != nil {
			emit(map[string]string{"state": "failed"})
			return
		}
	}
	sdp, err := fastDescription(ctx, pc, host)
	if err != nil || !emit(map[string]string{"sdp": sdp}) {
		return
	}
	deadline := time.NewTimer(20 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	var answered, open bool
	defer func() {
		if !host {
			sender.detach(dc)
		}
	}()
	if !host {
		// Without an SDL3 thread (no controller library, keyboard only) keep sending from here.
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case <-time.After(sender.period()):
					if !padLoop.Load() {
						sender.step(nil, padFocused(), time.Now())
					}
				}
			}
		}()
	}
	cpu := newCPUMeter()
	for {
		select {
		case <-ctx.Done():
			return
		case <-closed:
			emit(map[string]string{"state": "closed"})
			return
		case <-deadline.C:
			if !open {
				emit(map[string]string{"state": "failed"})
				return
			}
		case <-opened:
			opened = nil
			open = true
			if !host {
				sender.attachContext(ctx, dc)
			}
			emit(map[string]string{"state": "open"})
		case m := <-in:
			switch {
			case host && m.Op == "answer" && !answered:
				if fastRemote(pc, false, m.SDP) != nil {
					emit(map[string]string{"state": "failed"})
					return
				}
				answered = true
			case !host && m.Op == "gate":
				sender.gateFor(dc, m.On, m.Slot, m.Rate, m.Zone)
			case m.Op == "close":
				return
			}
		case <-tick.C:
			if p, ok := cpu.sample(); ok {
				stats.Lock()
				stats.cpu.add(p)
				stats.Unlock()
			}
			if open && !emit(map[string]any{"stats": stats.snapshot()}) {
				return
			}
		}
	}
}

// padSender is the guest side: called from the SDL3 thread on every poll.
type padSender struct {
	mu       sync.Mutex
	dc       *rtc.DataChannel
	gate     bool
	slot     int64
	overlay  report
	interval time.Duration
	zone     zoneConfig
	seq      uint32
	last     report
	lastSent time.Time
	repeatAt time.Time
	edges    []sentEdge
	echo     [256]struct {
		seq uint32
		at  time.Time
	}
}
type sentEdge struct {
	edge
	at time.Time
}

var sender = &padSender{slot: -1, interval: 4 * time.Millisecond, zone: defaultZone}

func (s *padSender) attachContext(ctx context.Context, dc *rtc.DataChannel) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() != nil {
		return
	}
	s.dc, s.gate, s.last, s.edges, s.lastSent = dc, false, report{}, nil, time.Time{}
}
func (s *padSender) detach(dc *rtc.DataChannel) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dc == dc {
		s.dc, s.gate, s.overlay = nil, false, report{}
	}
}
func (s *padSender) active() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dc != nil
}

// Gate commands can still be queued while switching between the two data channels.
func (s *padSender) gateFor(dc *rtc.DataChannel, on bool, slot int64, rate int, zone *deadZone) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if dc != s.dc {
		return
	}
	s.gate, s.slot, s.zone = on, slot, zone.config()
	switch rate {
	case 1000:
		s.interval = time.Millisecond
	case 500:
		s.interval = 2 * time.Millisecond
	case 125: // 11.0
		s.interval = 8 * time.Millisecond
	default:
		s.interval = 4 * time.Millisecond
	}
	if !on {
		s.overlay = report{}
	}
}
func (s *padSender) setOverlay(r report) {
	s.mu.Lock()
	s.overlay = r
	s.mu.Unlock()
}
func (s *padSender) period() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.interval
}
func (s *padSender) echoed(seq uint32, now time.Time) {
	s.mu.Lock()
	e := s.echo[seq%256]
	s.mu.Unlock()
	if e.seq == seq && !e.at.IsZero() {
		stats.Lock()
		stats.rtt.add(ms(now.Sub(e.at)))
		stats.Unlock()
	}
}

var padMask = [16]uint16{4096, 8192, 16384, 32768, 256, 512, 0, 0, 32, 16, 64, 128, 1, 2, 4, 8}

// sdlReport maps one SDL3 sample exactly like the panel's JavaScript does.
func sdlReport(st sdlState, z zoneConfig) report {
	var r report
	var bits uint16
	for i, m := range padMask {
		if st.Buttons&(1<<i) != 0 {
			bits |= m
		}
	}
	binary.LittleEndian.PutUint16(r[:2], bits)
	trigger := func(v int16) uint8 {
		return uint8(roundHalf(255 * z.triggerValue(max(0, float64(v)/32767))))
	}
	r[2], r[3] = trigger(st.Axes[4]), trigger(st.Axes[5])
	var a [4]float64
	for i := range 4 {
		a[i] = float64(st.Axes[i]) / 32767
		if st.Axes[i] < 0 {
			a[i] = float64(st.Axes[i]) / 32768
		}
		if i%2 == 1 {
			a[i] = -a[i]
		}
	}
	a[0], a[1] = z.stickXY(a[0], a[1])
	a[2], a[3] = z.stickXY(a[2], a[3])
	for i := range 4 {
		binary.LittleEndian.PutUint16(r[4+2*i:], uint16(int16(roundHalf(32767*a[i]))))
	}
	return r
}
func roundHalf(v float64) float64 { return math.Floor(v + 0.5) } // JavaScript Math.round

// merge adds keyboard or browser-gamepad input from the panel to the SDL state.
func merge(a, k report) report {
	binary.LittleEndian.PutUint16(a[:2], binary.LittleEndian.Uint16(a[:2])|binary.LittleEndian.Uint16(k[:2]))
	a[2], a[3] = max(a[2], k[2]), max(a[3], k[3])
	for i := 4; i < 12; i += 2 {
		if k[i] != 0 || k[i+1] != 0 {
			a[i], a[i+1] = k[i], k[i+1]
		}
	}
	return a
}

// step builds and sends a packet: immediately on change, once more 6 ms after
// a button edge, otherwise every 22 ms as a keepalive.
func (s *padSender) step(states []sdlState, active bool, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dc == nil || s.dc.BufferedAmount() > 1024 {
		return
	}
	dc := s.dc
	s.build(states, active, now, func(pkt []byte) bool { return dc.Send(pkt) == nil })
}
func (s *padSender) testStep(states []sdlState, now time.Time, send func([]byte)) {
	s.build(states, true, now, func(pkt []byte) bool { send(pkt); return true })
}
func (s *padSender) build(states []sdlState, active bool, now time.Time, send func([]byte) bool) {
	var r report
	if s.gate && active {
		for _, st := range states {
			if int64(st.Slot) == s.slot {
				z := s.zone
				if p, ok := tuningFor(st); ok {
					st, z = p.apply(st)
				}
				r = sdlReport(st, z)
			}
		}
		r = merge(r, s.overlay)
	}
	changed := r != s.last
	edgeNow := digital(r) != digital(s.last)
	if !changed && now.Sub(s.lastSent) < 22*time.Millisecond && (s.repeatAt.IsZero() || now.Before(s.repeatAt)) {
		return
	}
	s.seq++
	s.repeatAt = time.Time{}
	if edgeNow {
		s.repeatAt = now.Add(6 * time.Millisecond)
	}
	var hist []edge
	keep := s.edges[:0]
	for _, e := range s.edges {
		if age := now.Sub(e.at); age <= edgeMaxAge*time.Millisecond {
			keep = append(keep, e)
			e.age = uint16(age / time.Millisecond)
			hist = append(hist, e.edge)
		}
	}
	s.edges = keep
	if edgeNow {
		b := binary.LittleEndian.Uint16(r[:2])
		s.edges = append(s.edges, sentEdge{edge{seq: s.seq, buttons: b, lt: r[2], rt: r[3]}, now})
		if len(s.edges) > maxEdges {
			s.edges = s.edges[1:]
		}
	}
	if !send(encodePacket(s.seq, r, hist)) {
		return
	}
	s.echo[s.seq%256] = struct {
		seq uint32
		at  time.Time
	}{s.seq, now}
	s.last, s.lastSent = r, now
	stats.Lock()
	stats.sent++
	stats.Unlock()
}
