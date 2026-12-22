// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/gorilla/websocket"
	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStudio12AV1(t *testing.T) {
	for _, mtu := range []uint16{14, 1000} {
		var pay codecs.AV1Payloader
		raw := append([]byte{0x0a, 0x02, 0x11, 0x22, 0x32, 0x43}, bytes.Repeat([]byte{0x88}, 67)...)
		var packets []*rtp.Packet
		for _, chunk := range pay.Payload(mtu, raw) {
			packets = append(packets, &rtp.Packet{Payload: chunk})
		}
		sink := &h264Sink{codec: codecAV1, waitKey: true, stats: &rtpStats{}}
		b, need := sink.frame(packets, false)
		if need || !bytes.Equal(b, append([]byte{0x12, 0}, raw...)) {
			t.Fatalf("mtu %d: %x", mtu, b)
		}
		if len(packets) > 1 {
			if _, need := sink.frame(packets[1:], true); !need {
				t.Fatal("accepted fragment")
			}
		}
	}
	if codecOfMime(rtpCapability(codecAV1).MimeType) != codecAV1 || playerArgs8("gpu", 0, codecAV1)[1] != "av1" {
		t.Fatal("wrong decoder")
	}
}
func TestStudio12Profiles(t *testing.T) {
	ts := time.Now()
	for _, fps := range []int{30, 60} {
		v := videoChoice(ownerCommand{Height: 1440, Rate: 45, FPS: fps, Codec: "av1"})
		c := newTierControl(v.Height, v.FPS, v.Codec, ts)
		if c.current().height != 1440 || c.current().fps != fps || v.Codec != "av1" {
			t.Fatal(v)
		}
		for i := range 5 {
			c.step(1, ts.Add(time.Duration(i+1)*20*time.Second))
		}
		if c.current().height != 720 || c.current().fps != 30 {
			t.Fatal(c.current())
		}
		for i := range 5 {
			c.step(45, ts.Add(time.Duration(i+6)*20*time.Second))
		}
		if c.current().height != 1440 || c.current().fps != fps {
			t.Fatal(c.current())
		}
	}
}
func TestStudio12Signal(t *testing.T) {
	var m soundMeter
	ts := time.Now()
	m.sample([]byte{0, 128, 0}, ts)
	if state, n := m.read(ts); state != "signal" || n != 100 {
		t.Fatal(state, n)
	}
	m.sample([]byte{0, 0}, ts.Add(2*time.Second))
	if state, n := m.read(ts.Add(2 * time.Second)); state != "silent" || n != 0 {
		t.Fatal(state, n)
	}
	if state, _ := m.read(ts.Add(6 * time.Second)); state != "waiting" {
		t.Fatal(state)
	}
}
func TestStudio12Settings(t *testing.T) {
	old := prefs12.Swap(nil)
	defer prefs12.Store(old)
	home := t.TempDir()
	t.Setenv("LOCALAPPDATA", home)
	t.Setenv("XDG_CACHE_HOME", home)
	st := sdlState{Slot: 2, Key: "device 42", Buttons: 1}
	g := &nativeGuest{pads: []sdlState{st}}
	p := neutralTuning()
	p.Map[0], p.Map[1] = 1, 0
	p.Trigger = 15
	x, z := p.apply(st)
	if x.Buttons != 2 || z.trigger != 0.15 {
		t.Fatal(x, z)
	}
	cmd := func(p padTuning) bool {
		b, _ := json.Marshal(map[string]any{"op": "pad-tune", "slot": 2, "tuning": p})
		return string(g.command(b)) == `{"ok":true}`
	}
	if !cmd(p) {
		t.Fatal("write")
	}
	prefs12.Store(nil)
	if r, ok := tuningFor(st); !ok || r != p {
		t.Fatal("restore", r)
	}
	p.Map[1] = 1
	if cmd(p) {
		t.Fatal("bad permutation accepted")
	}
	g.command([]byte(`{"op":"pad-reset","slot":2}`))
	if _, ok := tuningFor(st); ok {
		t.Fatal("reset")
	}
	// 13.0: «Плавный показ» is kept and reaches VTPlay with GPU output only.
	if hasArg(playerArgs8("gpu", 0, codecH264), "pace") {
		t.Fatal("pace before it was asked for")
	}
	if string(g.command([]byte(`{"op":"smooth-save","smooth":true}`))) != `{"ok":true}` {
		t.Fatal("smooth-save")
	}
	prefs12.Store(nil)
	if !loadStudio().Smooth || !hasArg(playerArgs8("gpu", 0, codecH264), "pace") || hasArg(playerArgs8("cpu", 0, codecH264), "pace") {
		t.Fatal("smooth not kept", playerArgs8("gpu", 0, codecH264))
	}
	var read struct{ Smooth bool }
	if json.Unmarshal(g.command([]byte(`{"op":"studio-read"}`)), &read) != nil || !read.Smooth {
		t.Fatal("studio-read smooth")
	}
	g.command([]byte(`{"op":"smooth-save","smooth":false}`))
	if loadStudio().Smooth {
		t.Fatal("smooth off")
	}
	if !validServer("wss://host:123/a/") || validServer("ws://host/") || validServer("wss://user@host/") || validServer("wss://host/?x") {
		t.Fatal("server validation")
	}
}
func TestStudio12PeerBackup(t *testing.T) {
	up := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/peerjs" || r.URL.Query().Get("id") != "test" {
			w.WriteHeader(404)
			return
		}
		ws, e := up.Upgrade(w, r, nil)
		if e != nil {
			return
		}
		defer ws.Close()
		ws.WriteJSON(map[string]string{"type": "OPEN"})
		ws.ReadMessage()
	}))
	defer good.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	base := "ws" + strings.TrimPrefix(good.URL, "http") + "/"
	t.Setenv("VT_PEERJS", base+"bad/")
	old := loadStudio()
	prefs12.Store(&studioPrefs{Backup: base})
	defer prefs12.Store(old)
	peer, e := dialMeeting(ctx, "test")
	if e != nil {
		t.Fatal(e)
	}
	defer peer.close()
	if w := peer.ways(); w != "свой сервер" {
		t.Fatal("expected second server", w)
	}
}

func TestStudio12TierAtCeiling(t *testing.T) {
	start := time.Now()
	c := newTierControl(1440, 60, codecHEVC, start)
	if !c.step(12, start.Add(5*time.Second)) {
		t.Fatal("did not reduce resolution")
	}
	n := netControl{rate: 45, limit: 45}
	for i := range 31 {
		c.adapt(&n, netSample{}, start.Add(time.Duration(i+6)*time.Second))
	}
	if c.current().height != 1440 {
		t.Fatal("stuck at lower resolution")
	}
}

func hasArg(args []string, a string) bool {
	for _, x := range args {
		if x == a {
			return true
		}
	}
	return false
}
