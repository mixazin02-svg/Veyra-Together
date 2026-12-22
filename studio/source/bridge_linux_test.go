package main

import (
	"encoding/json"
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

// friend sends states the way the session does: numbered packets through feed.
func friend(b *bridge, second byte) func() string {
	seq := uint32(0)
	return func() string {
		seq++
		var p report
		p[1] = second
		status, _ := b.feed(srcPanel, encodePacket(seq, p, nil))
		return status
	}
}

func TestSafety(t *testing.T) {
	s := &spy{}
	b := &bridge{pad: s}
	press := friend(b, 0xff)
	press()
	if b.active || s.last != (report{}) {
		t.Fatal("input before consent")
	}
	b.give()
	if _, ok := b.feed(srcPanel, make([]byte, 11)); ok {
		t.Fatal("size validation")
	}
	press()
	if !b.active || s.last[1] != 0xf3 {
		t.Fatal("reserved buttons")
	}
	b.tick(b.last.Add(310 * time.Millisecond))
	if b.active || s.last != (report{}) {
		t.Fatal("watchdog")
	}
	b.beat = time.Now()
	press()
	focus = false
	b.tick(time.Now())
	if b.active || s.last != (report{}) {
		t.Fatal("focus lost")
	}
	press()
	if b.active {
		t.Fatal("other window")
	}
	focus = true
	press()
	b.takeBack()
	press()
	if b.active || s.last != (report{}) {
		t.Fatal("revocation")
	}
	b.give()
	press()
	b.stop()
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
	b := &bridge{pad: s, client: &player{ready: true}, beat: time.Now()}
	press := friend(b, 0x10)
	if b.setBackground(true) || b.background {
		t.Fatal("without permission")
	}
	b.give()
	if press() != "wait" {
		t.Fatal("inactive by default")
	}
	if !b.setBackground(true) || press() != "ok" || s.last[1] != 0x10 {
		t.Fatal("explicit background")
	}
	b.tick(b.last.Add(320 * time.Millisecond))
	if b.active || s.last != (report{}) {
		t.Fatal("watchdog in background")
	}
	press()
	b.setBackground(false)
	if b.active || s.last != (report{}) || press() != "wait" {
		t.Fatal("revoke background")
	}
	b.setBackground(true)
	press()
	b.takeBack()
	if b.background || b.armed || s.last != (report{}) {
		t.Fatal("pause")
	}
	b.give()
	if press() != "wait" {
		t.Fatal("permission reused")
	}
	b.setBackground(true)
	press()
	b.stop()
	if b.background || b.active || b.armed || !s.closed {
		t.Fatal("stop")
	}
}

// 13.4: the bridge's 40 ms tick used to forget the friend's last state, and
// the owner's «Геймпад друга» said that nothing had come.
func TestOwnerSeesFriendPad(t *testing.T) {
	old, wasFocus := current, focus
	defer func() { current, focus = old, wasFocus }()
	focus = true
	b := &bridge{pad: &spy{}, beat: time.Now()}
	current = b
	view := func() (v struct {
		Age int64  `json:"ageMs"`
		B   uint32 `json:"b"`
	}) {
		json.Unmarshal(ownerPadJSON(), &v)
		return
	}
	press := friend(b, 0x10) // A
	b.give()
	if v := view(); v.Age != -1 {
		t.Fatal("state before any packet", v)
	}
	press()
	b.tick(time.Now())
	b.tick(time.Now())
	if v := view(); v.Age < 0 || v.Age > 1000 || v.B == 0 {
		t.Fatal("lost by the tick", v)
	}
	b.takeBack()
	b.give()
	if v := view(); v.Age != -1 {
		t.Fatal("state of an earlier grant", v)
	}
}
