package main

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// hostSink carries asynchronous notices from the bridge to the owner panel:
// status changes, rumble and a low-rate copy of the last delivered state for
// the UI. Only the newest value of each kind is kept; nothing blocks the input path.
type hostSink struct {
	mu     sync.Mutex
	status string
	rumble *[4]byte
	last   *report
	wake   chan struct{}
}

func newSink() *hostSink { return &hostSink{wake: make(chan struct{}, 1)} }
func (s *hostSink) poke() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}
func (s *hostSink) state(v string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.status = v
	s.mu.Unlock()
	s.poke()
}
func (s *hostSink) buzz(v [4]byte) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.rumble = &v
	s.mu.Unlock()
	s.poke()
}
func (s *hostSink) show(r report) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.last = &r
	s.mu.Unlock()
	s.poke()
}
func (s *hostSink) take() (status string, rumble *[4]byte, last *report) {
	s.mu.Lock()
	defer s.mu.Unlock()
	status, rumble, last = s.status, s.rumble, s.last
	s.status, s.rumble, s.last = "", nil, nil
	return
}

// The owner panel's single loopback channel for one control grant. Guest
// packets are pipelined: nothing waits for an acknowledgement. The bridge
// answers asynchronously with "ok"/"wait" on change, "lost", 4-byte rumble
// and 13-byte UI samples (0x55 + report). A socket of an earlier grant closes.
func (b *bridge) inputSocket(w http.ResponseWriter, r *http.Request, origin, secret string) {
	up := websocket.Upgrader{HandshakeTimeout: 2 * time.Second, CheckOrigin: func(r *http.Request) bool { return r.Header.Get("Origin") == origin }}
	c, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer c.Close()
	c.SetReadLimit(128)
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	kind, msg, err := c.ReadMessage()
	if err != nil || kind != websocket.TextMessage || string(msg) != secret {
		return
	}
	sink := newSink()
	b.Lock()
	if !b.armed || b.ended || b.pad == nil {
		b.Unlock()
		return
	}
	grant := b.grant
	b.sink = sink
	if b.status8 != "" {
		sink.state(b.status8) // packets may have arrived before the panel connected
	}
	b.Unlock()
	done := make(chan struct{})
	defer func() {
		close(done)
		b.Lock()
		if b.sink == sink {
			b.sink = nil
		}
		b.Unlock()
	}()
	write := func(typ int, data []byte) error {
		c.SetWriteDeadline(time.Now().Add(400 * time.Millisecond))
		return c.WriteMessage(typ, data)
	}
	if write(websocket.TextMessage, []byte("ready")) != nil {
		return
	}
	go func() {
		for {
			select {
			case <-done:
				return
			case <-sink.wake:
			}
			status, rumble, last := sink.take()
			if rumble != nil && write(websocket.BinaryMessage, rumble[:]) != nil {
				c.Close()
				return
			}
			if last != nil && write(websocket.BinaryMessage, append([]byte{0x55}, last[:]...)) != nil {
				c.Close()
				return
			}
			if status != "" && write(websocket.TextMessage, []byte(status)) != nil || status == "lost" {
				c.Close()
				return
			}
		}
	}()
	for {
		c.SetReadDeadline(time.Now().Add(5 * time.Second))
		kind, msg, err = c.ReadMessage()
		if err != nil || kind != websocket.BinaryMessage {
			return
		}
		src := srcPanel
		if len(msg) == len(report{}) {
			src = srcLegacy
		}
		b.Lock()
		if grant != b.grant || !b.armed || b.ended || b.pad == nil {
			b.Unlock()
			return
		}
		_, ok := b.feed(src, msg)
		b.Unlock()
		if !ok {
			return
		}
	}
}

func (b *bridge) apply(p report) string {
	p[1] &= 0xf3 // no Guide or reserved buttons
	if !b.armed || b.pad == nil || !b.focusOK() {
		b.neutral()
		return "wait"
	}
	if !b.pad.write(p) {
		b.stop()
		return "lost"
	}
	b.active = true
	b.last = time.Now()
	return "ok"
}

func inputStatsAPI(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 16))
	if string(body) == "reset" {
		stats.reset()
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats.snapshot())
}
