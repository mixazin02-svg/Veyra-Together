// SPDX-License-Identifier: GPL-3.0-only
package main

// 10.1: a second console transport. Oberon Remote Input
// (https://github.com/SamsidParty/OberonRemote, by SamsidParty) is a
// Microsoft Store app for Xbox that injects gamepad input on the console. It
// connects to a "remote" on the local network and polls it for controller
// state. VeyraLink can act as that remote, so the guest's gamepad reaches the
// Xbox without the Xbox V2 input channel. No Oberon code is used here: this
// file speaks the same small protocol.
//
//	remote listens on ws://<PC>:26401
//	remote → Xbox on connect: 0x0A | machine name (handshake)
//	Xbox → remote: 0xFA | 4 × (left motor, right motor, LT motor, RT motor)
//	remote → Xbox: 100 bytes, 4 × 25-byte slots, slot i at i·25:
//	  [0] 0xFF when the slot has a controller (byte 0 is also the packet type)
//	  [1..12] LX, LY, RX, RY, LT, RT as int16 LE (Y positive = down)
//	  [13] A B X Y LB RB Menu View (bit 7 → 0)
//	  [14] – LS RS Up Down Left Right Guide (bit 7 → 0)
//
// The Xbox side turns Menu+View pressed together into the Guide button.
// Guide is never forwarded for a guest, so View is dropped while both are held.

import (
	"encoding/binary"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const oberonPort = 26401
const oberonPacket = 100

// oberonLink is the listener and the console's polling connection.
type oberonLink struct {
	mu       sync.Mutex
	srv      *http.Server
	conn     *websocket.Conn
	peer     string
	slot     int
	fifo     []report
	cur      report
	curAt    time.Time
	lastPoll time.Time
	polls    int
	hz       int
	hzAt     time.Time
	motors   [4]byte
	buzzAt   time.Time
	err      string
}

// oberonFrame converts one 12-byte report into an Oberon controller slot.
func oberonFrame(r report, out []byte) {
	bits := binary.LittleEndian.Uint16(r[:2])
	if bits&16 != 0 && bits&32 != 0 {
		bits &^= 32 // Menu+View would become Guide on the console
	}
	axis := func(at int) int16 {
		v := int16(binary.LittleEndian.Uint16(r[at:]))
		if v == -32768 {
			v = -32767
		}
		return v
	}
	put := func(at int, v int16) { binary.LittleEndian.PutUint16(out[at:], uint16(v)) }
	out[0] = 0xFF
	put(1, axis(4))
	put(3, axis(6))
	put(5, axis(8))
	put(7, axis(10))
	put(9, int16(int(r[2])*32767/255))
	put(11, int16(int(r[3])*32767/255))
	var g1, g2 byte
	for i, m := range []uint16{4096, 8192, 16384, 32768, 256, 512, 16, 32} {
		if bits&m != 0 {
			g1 |= 1 << (7 - i)
		}
	}
	for i, m := range []uint16{64, 128, 1, 2, 4, 8} {
		if bits&m != 0 {
			g2 |= 1 << (6 - i)
		}
	}
	out[13], out[14] = g1, g2
}

// push queues a state. States that differ only in sticks replace each other;
// every button or trigger transition is kept so a poll delivers it.
func (o *oberonLink) push(r report) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if n := len(o.fifo); n > 0 && digital(o.fifo[n-1]) == digital(r) {
		o.fifo[n-1] = r
		return
	}
	if len(o.fifo) >= maxQueued {
		o.fifo = o.fifo[1:]
	}
	o.fifo = append(o.fifo, r)
}

func (o *oberonLink) release() {
	o.mu.Lock()
	o.fifo = append(o.fifo[:0], report{})
	o.mu.Unlock()
}

// next picks the state for one poll. A release of a button is held back until
// the press has been visible for minHold, like the Xbox V2 queue does.
func (o *oberonLink) next(now time.Time) report {
	// states with the same buttons as the current one only move sticks
	for len(o.fifo) > 0 && digital(o.fifo[0]) == digital(o.cur) {
		o.cur, o.fifo = o.fifo[0], o.fifo[1:]
	}
	if len(o.fifo) > 0 {
		n := o.fifo[0]
		if digital(o.cur)&^digital(n) == 0 || now.Sub(o.curAt) >= minHold {
			if digital(n) != digital(o.cur) {
				o.curAt = now
			}
			o.cur = n
			o.fifo = o.fifo[1:]
		}
	}
	return o.cur
}

func (o *oberonLink) packet(now time.Time) []byte {
	o.mu.Lock()
	defer o.mu.Unlock()
	out := make([]byte, oberonPacket)
	r := o.next(now)
	oberonFrame(r, out[o.slot*25:o.slot*25+25])
	out[0] = 0xFF
	o.lastPoll = now
	o.polls++
	if now.Sub(o.hzAt) >= time.Second {
		o.hz = int(float64(o.polls) / now.Sub(o.hzAt).Seconds())
		o.polls, o.hzAt = 0, now
	}
	return out
}

func (o *oberonLink) ready() bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.conn != nil && time.Since(o.lastPoll) < time.Second
}

func (o *oberonLink) connected() bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.conn != nil
}

func privatePeer(ip net.IP) bool {
	return ip != nil && (ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast())
}

// rumble turns the console's motor levels for our slot into panel feedback
// (strong, weak, duration ms), at most every 60 ms while they stay on.
func (o *oberonLink) rumble(msg []byte, now time.Time) ([4]byte, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	var m [4]byte
	if len(msg) == 17 {
		copy(m[:], msg[1+o.slot*4:5+o.slot*4])
	}
	changed := m != o.motors
	o.motors = m
	on := m[0] != 0 || m[1] != 0 || m[2] != 0 || m[3] != 0
	if !changed && (!on || now.Sub(o.buzzAt) < 60*time.Millisecond) {
		return [4]byte{}, false
	}
	o.buzzAt = now
	strong, weak := m[0], m[1]
	if strong == 0 && weak == 0 {
		strong, weak = byte(int(m[2])*2/5), byte(int(m[3])*2/5)
	}
	var out [4]byte
	out[0], out[1] = strong, weak
	if strong != 0 || weak != 0 {
		binary.LittleEndian.PutUint16(out[2:], 120)
	}
	return out, true
}

func (b *bridge) oberonServe(o *oberonLink, w http.ResponseWriter, r *http.Request) {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if !privatePeer(net.ParseIP(host)) {
		http.Error(w, "Forbidden", 403)
		return
	}
	up := websocket.Upgrader{HandshakeTimeout: 3 * time.Second, CheckOrigin: func(*http.Request) bool { return true }}
	c, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer c.Close()
	c.SetReadLimit(64)
	name, _ := os.Hostname()
	hello := append([]byte{0x0A}, []byte("Veyra Together · "+name)...)
	c.SetWriteDeadline(time.Now().Add(time.Second))
	if c.WriteMessage(websocket.BinaryMessage, hello) != nil {
		return
	}
	polling := false
	defer func() {
		if !polling {
			return
		}
		o.mu.Lock()
		mine := o.conn == c
		if mine {
			o.conn, o.peer = nil, ""
		}
		o.mu.Unlock()
		if mine {
			b.Lock()
			if _, ok := b.pad.(*oberonPad); ok {
				b.stop()
			}
			b.Unlock()
		}
	}()
	for {
		c.SetReadDeadline(time.Now().Add(5 * time.Second))
		kind, msg, err := c.ReadMessage()
		if err != nil {
			return
		}
		if kind != websocket.BinaryMessage || len(msg) == 0 || msg[0] != 0xFA {
			continue
		}
		now := time.Now()
		if !polling {
			// The newest console that polls owns the link.
			polling = true
			o.mu.Lock()
			old := o.conn
			o.conn, o.peer = c, host
			o.hzAt, o.polls = now, 0
			o.mu.Unlock()
			if old != nil {
				old.Close()
			}
		}
		o.mu.Lock()
		mine := o.conn == c
		o.mu.Unlock()
		if !mine {
			return
		}
		if fb, ok := o.rumble(msg, now); ok {
			b.Lock()
			b.feedback(fb)
			b.Unlock()
		}
		c.SetWriteDeadline(now.Add(250 * time.Millisecond))
		if c.WriteMessage(websocket.BinaryMessage, o.packet(now)) != nil {
			return
		}
	}
}

// oberonOn starts the LAN listener. Windows asks once whether Veyra may accept
// connections on private networks.
func (b *bridge) oberonOn() string {
	if b.oberon != nil {
		return ""
	}
	l, err := net.Listen("tcp4", net.JoinHostPort("0.0.0.0", strconv.Itoa(oberonPort)))
	if err != nil {
		return "Порт 26401 занят. Закрой другой пульт Oberon на этом ПК и попробуй снова."
	}
	o := &oberonLink{curAt: time.Now(), hzAt: time.Now(), slot: b.slot}
	o.srv = &http.Server{ReadHeaderTimeout: 3 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer guard("oberon")
		b.oberonServe(o, w, r)
	})}
	b.oberon = o
	go func() { _ = o.srv.Serve(l) }()
	return ""
}

// oberonOff closes the listener and the console link. Caller holds b.
func (b *bridge) oberonOff() {
	o := b.oberon
	if o == nil {
		return
	}
	if _, ok := b.pad.(*oberonPad); ok {
		b.stop()
	}
	b.oberon = nil
	go o.srv.Close()
	o.mu.Lock()
	if o.conn != nil {
		o.conn.Close()
	}
	o.mu.Unlock()
}

// lanAddresses lists this PC's private IPv4 addresses for the Oberon app.
func lanAddresses() []string {
	var out []string
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
				out = append(out, n.IP.String())
			}
		}
	}
	return out
}

type oberonState struct {
	On        bool     `json:"on"`
	Via       string   `json:"via"`
	Connected bool     `json:"connected"`
	Ready     bool     `json:"ready"`
	Peer      string   `json:"peer"`
	Hz        int      `json:"hz"`
	Slot      int      `json:"slot"`
	Addresses []string `json:"addresses"`
	Port      int      `json:"port"`
	Error     string   `json:"error,omitempty"`
}

// oberonAPI: POST /oberon with {"on":bool,"slot":0-3} or {} to read. Caller holds b.
func (b *bridge) oberonAPI(body []byte) oberonState {
	var req struct {
		On   *bool `json:"on"`
		Slot *int  `json:"slot"`
	}
	_ = json.Unmarshal(body, &req)
	st := oberonState{Port: oberonPort, Via: "v2"}
	if req.On != nil {
		if *req.On {
			st.Error = b.oberonOn()
		} else {
			b.oberonOff()
		}
	}
	if req.Slot != nil && *req.Slot >= 0 && *req.Slot <= 3 {
		b.setSlot(*req.Slot)
	}
	st.Slot = b.slot // 13.4.1: Xbox V2 has the choice too
	if o := b.oberon; o != nil {
		st.On, st.Via = true, "oberon"
		st.Ready = o.ready()
		o.mu.Lock()
		st.Connected, st.Peer, st.Slot = o.conn != nil, o.peer, o.slot
		if st.Ready {
			st.Hz = o.hz
		}
		o.mu.Unlock()
		st.Addresses = lanAddresses()
	}
	return st
}

// oberonPad is the inputBackend over the Oberon link.
type oberonPad struct{ link *oberonLink }

func (d *oberonPad) name() string { return "Oberon" }
func (d *oberonPad) ready() bool  { return d.link.ready() }
func (d *oberonPad) write(p report) bool {
	if !d.link.ready() {
		return false
	}
	d.link.push(p)
	return true
}
func (d *oberonPad) neutral() { d.link.release() }
func (d *oberonPad) close()   { d.link.release() }

// setSlot picks the console gamepad for the guest. The old one is released at
// once; without control given yet, Xbox V2 takes it in give(). Caller holds b.
func (b *bridge) setSlot(slot int) {
	if _, v2 := b.pad.(*xboxV2); v2 && b.armed && b.client != nil && b.slot != slot {
		b.client.sendSlot(slot)
	}
	b.slot = slot
	if o := b.oberon; o != nil {
		o.mu.Lock()
		if o.slot != slot {
			o.slot = slot
			o.fifo = append(o.fifo[:0], report{})
		}
		o.mu.Unlock()
	}
}
