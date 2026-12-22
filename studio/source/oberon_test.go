// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/binary"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestOberonFrame(t *testing.T) {
	var r report
	binary.LittleEndian.PutUint16(r[:2], 4096|512|16|32|64|1|8) // A RB Menu View LS Up Right
	r[2], r[3] = 255, 0
	binary.LittleEndian.PutUint16(r[4:], uint16(0x8000)) // LX = -32768
	binary.LittleEndian.PutUint16(r[6:], 1000)           // LY down
	out := make([]byte, 25)
	oberonFrame(r, out)
	if out[0] != 0xFF || int16(binary.LittleEndian.Uint16(out[1:])) != -32767 || int16(binary.LittleEndian.Uint16(out[3:])) != 1000 {
		t.Fatalf("axes %v", out[:5])
	}
	if int16(binary.LittleEndian.Uint16(out[9:])) != 32767 || binary.LittleEndian.Uint16(out[11:]) != 0 {
		t.Fatal("triggers")
	}
	// A (bit 7), RB (bit 2), Menu (bit 1); View dropped because Menu+View is Guide
	if out[13] != 0x80|0x04|0x02 {
		t.Fatalf("group 1 %08b", out[13])
	}
	// LS (bit 6), Up (bit 4), Right (bit 1), never Guide
	if out[14] != 0x40|0x10|0x02 {
		t.Fatalf("group 2 %08b", out[14])
	}
}

func TestOberonLink(t *testing.T) {
	b := &bridge{beat: time.Now()}
	b.Lock()
	if e := b.oberonOn(); e != "" {
		b.Unlock()
		t.Skip(e)
	}
	b.Unlock()
	defer func() { b.Lock(); b.oberonOff(); b.Unlock() }()
	c, _, err := websocket.DefaultDialer.Dial("ws://127.0.0.1:26401/", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, hello, err := c.ReadMessage()
	if err != nil || hello[0] != 0x0A || len(hello) < 5 {
		t.Fatalf("handshake %q %v", hello, err)
	}
	poll := func(motors ...byte) []byte {
		req := make([]byte, 17)
		req[0] = 0xFA
		copy(req[1:], motors)
		if err := c.WriteMessage(websocket.BinaryMessage, req); err != nil {
			t.Fatal(err)
		}
		_, msg, err := c.ReadMessage()
		if err != nil || len(msg) != oberonPacket || msg[0] != 0xFF {
			t.Fatalf("poll %v %d", err, len(msg))
		}
		return msg
	}
	if st := poll(); st[13] != 0 {
		t.Fatal("idle state not neutral")
	}
	b.Lock()
	st := b.oberonAPI(nil)
	b.Unlock()
	if !st.On || !st.Ready || !st.Connected || st.Peer != "127.0.0.1" {
		t.Fatalf("state %+v", st)
	}
	pad := &oberonPad{b.oberon}
	// a short A press is visible for minHold before its release
	var a report
	binary.LittleEndian.PutUint16(a[:2], 4096)
	pad.write(a)
	pad.write(report{})
	start := time.Now()
	if poll()[13] != 0x80 {
		t.Fatal("press not delivered")
	}
	for poll()[13] != 0 {
		if time.Since(start) > time.Second {
			t.Fatal("release never delivered")
		}
	}
	if time.Since(start) < minHold {
		t.Fatalf("release after %v", time.Since(start))
	}
	// slot 2 gets the state, slot 0 stays neutral
	b.Lock()
	b.oberonAPI([]byte(`{"slot":2}`))
	b.Unlock()
	pad.write(a)
	msg := poll()
	if msg[50] != 0xFF || msg[50+13] != 0x80 || msg[13] != 0 {
		t.Fatalf("slot 2: %v", msg[:64])
	}
	// motor levels for our slot turn into panel feedback
	fb, ok := b.oberon.rumble(append([]byte{0xFA, 0, 0, 0, 0, 0, 0, 0, 0}, 200, 100, 0, 0, 0, 0, 0, 0), time.Now())
	if !ok || fb[0] != 200 || fb[1] != 100 || binary.LittleEndian.Uint16(fb[2:]) == 0 {
		t.Fatalf("rumble %v %v", fb, ok)
	}
}

// 13.4.1: the friend's player number works over Xbox V2 too: kept before
// control is given, sent with it, and changed at once during the game.
func TestSlotXboxV2(t *testing.T) {
	got := make(chan string, 8)
	up := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close()
		for {
			_, m, err := c.ReadMessage()
			if err != nil {
				return
			}
			got <- string(m)
		}
	}))
	defer srv.Close()
	c, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	want := func(s string) {
		t.Helper()
		select {
		case m := <-got:
			if m != s {
				t.Fatalf("%q, want %q", m, s)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("no %q", s)
		}
	}
	b := &bridge{client: &player{conn: c, ready: true}}
	b.pad = &xboxV2{b.client}
	if st := b.oberonAPI([]byte(`{"slot":1}`)); st.On || st.Slot != 1 {
		t.Fatalf("%+v", st)
	}
	b.client.sendSlot(b.slot) // as give() does
	want("slot 1")
	b.armed = true
	if st := b.oberonAPI([]byte(`{"slot":2}`)); st.Slot != 2 {
		t.Fatalf("%+v", st)
	}
	want("slot 2")
	b.oberonAPI([]byte(`{"slot":2}`))
	b.oberonAPI([]byte(`{"slot":0}`))
	want("slot 0")
}

func TestOberonRejectsPublicPeers(t *testing.T) {
	for _, ip := range []string{"8.8.8.8", "100.64.1.1"} {
		if privatePeer(net.ParseIP(ip)) {
			t.Fatal(ip)
		}
	}
	for _, ip := range []string{"192.168.1.20", "10.0.0.5", "127.0.0.1", "169.254.3.3"} {
		if !privatePeer(net.ParseIP(ip)) {
			t.Fatal(ip)
		}
	}
}
