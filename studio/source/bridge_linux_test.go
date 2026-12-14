package main

import (
	"bytes"
	"net/http/httptest"
	"testing"
	"time"
)

type spy struct {
	last   report
	closed bool
}

func (s *spy) name() string        { return "spy" }
func (s *spy) ready() bool         { return true }
func (s *spy) write(p report) bool { s.last = p; return true }
func (s *spy) neutral()            { s.last = report{} }
func (s *spy) close()              { s.closed = true; s.last = report{} }
func TestSafety(t *testing.T) {
	s := &spy{}
	b := &bridge{pad: s}
	cmd := func(path string, data []byte) int {
		r := httptest.NewRequest("POST", "/"+path, bytes.NewReader(data))
		w := httptest.NewRecorder()
		b.api(w, r)
		return w.Code
	}
	p := make([]byte, 12)
	p[1] = 0xff
	cmd("pad", p)
	if b.active || s.last != (report{}) {
		t.Fatal("input before consent")
	}
	cmd("arm", nil)
	if cmd("pad", p[:11]) != 400 || cmd("pad", append(p, 0)) != 400 {
		t.Fatal("size validation")
	}
	cmd("pad", p)
	if !b.active || s.last[1] != 0xf3 {
		t.Fatal("reserved buttons")
	}
	b.tick(b.last.Add(310 * time.Millisecond))
	if b.active || s.last != (report{}) {
		t.Fatal("watchdog")
	}
	cmd("pad", p)
	focus = false
	b.tick(time.Now())
	if b.active || s.last != (report{}) {
		t.Fatal("focus lost")
	}
	cmd("pad", p)
	if b.active {
		t.Fatal("other window")
	}
	focus = true
	cmd("pad", p)
	cmd("pause", nil)
	cmd("pad", p)
	if b.active || s.last != (report{}) {
		t.Fatal("revocation")
	}
	cmd("arm", nil)
	cmd("pad", p)
	cmd("stop", nil)
	if !s.closed || s.last != (report{}) || b.armed {
		t.Fatal("device cleanup")
	}
}

func TestFocusPolicy(t *testing.T) {
	for _, c := range []struct {
		pid  uint32
		want bool
	}{{0, false}, {5, true}, {9, true}, {10, false}} {
		if acceptsWindow(c.pid, 5, 9) != c.want {
			t.Fatal("window", c.pid)
		}
	}
	if acceptsWindow(0, 0, 0) {
		t.Fatal("null window")
	}
}
func TestBackground(t *testing.T) {
	before := focus
	defer func() { focus = before }()
	focus = false
	s := &spy{}
	b := &bridge{pad: s, client: &player{ready: true}}
	cmd := func(path string) string {
		w := httptest.NewRecorder()
		p := make([]byte, 12)
		p[1] = 0x10
		b.api(w, httptest.NewRequest("POST", "/"+path, bytes.NewReader(p)))
		return w.Body.String()
	}
	if cmd("background-on") == "ok" || b.background {
		t.Fatal("without permission")
	}
	cmd("arm")
	if cmd("pad") != "wait" {
		t.Fatal("inactive by default")
	}
	if cmd("background-on") != "ok" || cmd("pad") != "ok" || s.last[1] != 0x10 {
		t.Fatal("explicit background")
	}
	b.tick(b.last.Add(320 * time.Millisecond))
	if b.active || s.last != (report{}) {
		t.Fatal("watchdog in background")
	}
	cmd("pad")
	cmd("background-off")
	if b.active || s.last != (report{}) || cmd("pad") != "wait" {
		t.Fatal("revoke background")
	}
	cmd("background-on")
	cmd("pad")
	cmd("pause")
	if b.background || b.armed || s.last != (report{}) {
		t.Fatal("pause")
	}
	cmd("arm")
	if cmd("pad") != "wait" {
		t.Fatal("permission reused")
	}
	cmd("background-on")
	cmd("pad")
	cmd("stop")
	if b.background || b.active || b.armed || !s.closed {
		t.Fatal("stop")
	}
}
