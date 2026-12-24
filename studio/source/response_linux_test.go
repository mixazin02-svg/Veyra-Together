// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"math/rand/v2"
	"testing"
	"time"
)

// The test through the real sender: its presses leave as packets, a person's
// button stops it, and without control it does not start.
func TestResponseThroughSender(t *testing.T) {
	home := t.TempDir()
	t.Setenv("LOCALAPPDATA", home)
	t.Setenv("XDG_CACHE_HOME", home)
	watch := eyeWatch
	eyes := false
	eyeWatch = func(on bool) bool { eyes = on; return true }
	defer func() { eyeWatch = watch }()

	g := &nativeGuest{outbox: make(chan any, 4), st: guestState{Phase: "playing"}}
	g.respond(true)
	if g.st.Resp == nil || g.st.Resp.State != "fail" || g.st.Resp.Why != respNoPad || respRunning.Load() != nil {
		t.Fatal(g.st.Resp)
	}

	s := &padSender{slot: 3, interval: 4 * time.Millisecond, zone: defaultZone, gate: true}
	var last report
	look := func(st sdlState) {
		st.Slot = 3
		s.build([]sdlState{st}, true, time.Now(), func(p []byte) bool { _, last, _, _ = parsePacket(p); return true })
	}
	s.tap(padDown, true)
	look(sdlState{})
	if buttonsOf(last) != padDown {
		t.Fatal("the press did not leave", buttonsOf(last))
	}
	if _, touched := s.tap(0, true); touched {
		t.Fatal("took its own press for a person's")
	}
	look(sdlState{})
	if buttonsOf(last) != 0 {
		t.Fatal("the release did not leave")
	}
	look(sdlState{Buttons: 1})
	if _, touched := s.tap(0, true); !touched {
		t.Fatal("did not notice the person")
	}
	s.tap(0, false)
	s.tapped[0] = padDown // nothing of it outside of a test
	look(sdlState{})
	if buttonsOf(last) != 0 {
		t.Fatal("presses without a test")
	}

	// A whole run: this PC loses the control in the middle.
	old := sender.gate
	defer func() { sender.gate = old }()
	r := &respTest{random: rand.Int64N}
	if why := g.responseRun(0, r, make(chan struct{})); why != respLost {
		t.Fatal(why)
	}
	if eyes || eyeTo.Load() != nil || sender.tapping {
		t.Fatal("something is left behind")
	}
}
