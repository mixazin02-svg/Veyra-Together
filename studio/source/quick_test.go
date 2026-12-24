// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"testing"
	"time"
)

// 16.1: with the automatic rate the gamepads are looked at every millisecond
// while this PC plays. A button leaves with the look that saw it, a stick at
// the send rate, and nothing gets lost in between.
func TestQuickInput(t *testing.T) {
	s := &padSender{slot: -1, interval: 4 * time.Millisecond, zone: defaultZone}
	s.quickly(nil, true)
	s.gateFor(nil, false, 3, 250, nil)
	if s.period() != 4*time.Millisecond {
		t.Fatal("looks fast without control")
	}
	s.gateFor(nil, true, 3, 250, nil)
	if s.period() != time.Millisecond {
		t.Fatal("does not look fast with control")
	}
	type out struct {
		at time.Duration
		r  report
	}
	var sent []out
	start := time.Now()
	at := time.Duration(0)
	look := func(st sdlState) {
		st.Slot = 3
		s.build([]sdlState{st}, true, start.Add(at), func(p []byte) bool {
			_, r, _, ok := parsePacket(p)
			if !ok {
				t.Fatal("bad packet")
			}
			sent = append(sent, out{at, r})
			return true
		})
		at += time.Millisecond
	}
	look(sdlState{})
	// The stick moves with every look for 100 ms.
	sent = nil
	var st sdlState
	for i := range 100 {
		st.Axes[0] = int16(20000 + i*50)
		look(st)
	}
	if len(sent) < 24 || len(sent) > 27 {
		t.Fatalf("%d packets for 100 ms of a stick at 250 Hz", len(sent))
	}
	// It stops: its last place arrives within the send interval.
	for range 5 {
		look(st)
	}
	want := s.last
	if sent[len(sent)-1].r != want || want == (report{}) {
		t.Fatal("the last place of the stick did not leave")
	}
	// A button in the middle of a moving stick does not wait for its turn.
	for i := range 40 {
		sent = nil
		st.Axes[0]--
		look(st)
		st.Buttons ^= 1
		sent = nil
		before := at
		look(st)
		if len(sent) != 1 || sent[0].at != before {
			t.Fatalf("press %d waited", i)
		}
	}
	// A chosen rate keeps the old pace.
	s.quickly(nil, false)
	if s.period() != 4*time.Millisecond {
		t.Fatal("a chosen rate looks fast")
	}
}

// A driver that needs most of a millisecond for one look gets the old pace back.
func TestQuickInputHeavy(t *testing.T) {
	s := &padSender{slot: -1, interval: 4 * time.Millisecond, zone: defaultZone}
	s.quickly(nil, true)
	s.gateFor(nil, true, 3, 250, nil)
	for i := range 1000 { // now and then is fine
		s.cost(map[bool]time.Duration{true: time.Millisecond, false: 0}[i%10 == 0])
	}
	if s.period() != time.Millisecond {
		t.Fatal("gave up too early")
	}
	for range 1000 {
		s.cost(time.Millisecond)
	}
	if s.period() != 4*time.Millisecond {
		t.Fatal("still looks every millisecond")
	}
}
