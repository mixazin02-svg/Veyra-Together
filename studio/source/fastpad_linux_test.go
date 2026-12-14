package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// Two Pion peers in one process: the guest's SDL sample reaches the owner's
// backend over the native channel, and the echo yields an RTT sample.
func TestNativeInputPath(t *testing.T) {
	fastLoopback = true
	padLoop.Store(true) // the test plays the SDL3 thread
	defer func() { fastLoopback = false; padLoop.Store(false) }()
	stats.reset()
	const origin = "http://127.0.0.1:1"
	rec := &recorder{}
	owner := &bridge{pad: rec, armed: true}
	guest := &bridge{}
	serve := func(b *bridge) *websocket.Conn {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { b.fastSocket(w, r, origin, "k") }))
		t.Cleanup(srv.Close)
		c, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), http.Header{"Origin": {origin}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		c.WriteMessage(websocket.TextMessage, []byte("k"))
		return c
	}
	read := func(c *websocket.Conn, key string) string {
		c.SetReadDeadline(time.Now().Add(15 * time.Second))
		for {
			var m map[string]any
			if err := c.ReadJSON(&m); err != nil {
				t.Fatal(key, err)
			}
			if v, ok := m[key]; ok {
				if s, ok := v.(string); ok {
					return s
				}
				return "present"
			}
		}
	}
	h, g := serve(owner), serve(guest)
	h.WriteJSON(map[string]any{"op": "host"})
	offer := read(h, "sdp")
	g.WriteJSON(map[string]any{"op": "guest", "sdp": offer})
	answer := read(g, "sdp")
	h.WriteJSON(map[string]any{"op": "answer", "sdp": answer})
	if read(h, "state") != "open" || read(g, "state") != "open" {
		t.Fatal("channel did not open")
	}
	g.WriteJSON(map[string]any{"op": "gate", "on": true, "slot": 3, "rate": 1000})
	g.WriteMessage(websocket.BinaryMessage, state(8192, 0).slice()) // keyboard B
	wait := func(cond func() bool, what string) {
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
			if cond() {
				return
			}
		}
		t.Fatal(what)
	}
	wait(func() bool { return sender.period() == time.Millisecond }, "gate")
	last := func() report {
		rec.mu.Lock()
		defer rec.mu.Unlock()
		if len(rec.all) == 0 {
			return report{}
		}
		return rec.all[len(rec.all)-1]
	}
	press := sdlState{Slot: 3, Buttons: 1}
	wait(func() bool {
		sender.step([]sdlState{press}, true, time.Now())
		return buttonsOf(last()) == 4096|8192
	}, "press over native channel")
	g.WriteMessage(websocket.BinaryMessage, report{}.slice())
	wait(func() bool {
		sender.step([]sdlState{{Slot: 3}}, true, time.Now())
		return buttonsOf(last()) == 0
	}, "release over native channel")
	wait(func() bool {
		sender.step([]sdlState{{Slot: 3}}, true, time.Now())
		stats.Lock()
		defer stats.Unlock()
		return stats.rtt.n > 0
	}, "echo RTT")
	g.Close()
	if read(h, "state") != "closed" {
		t.Fatal("owner did not see the guest leave")
	}
	if sender.active() {
		t.Fatal("sender still attached")
	}
	t.Log(stats.snapshot())
}
