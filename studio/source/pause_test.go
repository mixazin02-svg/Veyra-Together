// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"testing"
	"time"
)

// TestFramePause (14.1): a short break of Veyra's frames is waited out, one
// that never ends is not, and a video that never started is an error.
func TestFramePause(t *testing.T) {
	now := time.Now()
	var p framePause
	if p.on() || p.begin(0, now) {
		t.Fatal("no picture yet: an error, not a pause")
	}
	if !p.begin(100, now) || !p.on() || p.over(103) || p.expired(now.Add(time.Minute)) {
		t.Fatal("pause", p)
	}
	// The encoder started on an old frame and ended again: still one pause.
	if !p.begin(103, now.Add(10*time.Second)) || p.over(107) || !p.expired(now.Add(pauseMax+time.Second)) {
		t.Fatal("second start", p)
	}
	if !p.over(108) || p.end(now.Add(12*time.Second)) != 12*time.Second || p.on() {
		t.Fatal("end", p)
	}
}

func TestPauseVerdicts(t *testing.T) {
	defer ownerPaused.Store(false)
	ownerPaused.Store(true)
	if v := guestVerdict(nil, nil, 20, 0); v != pcPaused {
		t.Fatal(v)
	}
	ownerPaused.Store(false)
	if v := ownerVerdict(nil, nil, &ownerState{Paused: true}, 0, 0); v != pcOwnPaused {
		t.Fatal(v)
	}
	// 14.1: 8 of 60 frames on the screen (a real report) is this PC's fault.
	few := &viewReport{Shown: 8, Dropped: 52, DecodeMs: 0.3}
	if v := guestVerdict(&netReport{}, few, 50, 60); v != pcScreen {
		t.Fatal(v)
	}
	if v := ownerVerdict(&netReport{}, few, &ownerState{}, 0, 60); v != pcScreenFriend {
		t.Fatal(v)
	}
	// A 30 Hz television shows half of 60 frames: as good as it gets.
	if v := guestVerdict(&netReport{}, &viewReport{Shown: 30, Dropped: 30, DecodeMs: 0.3}, 50, 60); v != netFine {
		t.Fatal(v)
	}
	var h verdictHold
	h.take(netFine)
	if h.take(pcPaused) != pcPaused {
		t.Fatal("a pause shows at once")
	}
}
