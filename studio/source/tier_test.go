// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"testing"
	"time"
)

func TestTierControl(t *testing.T) {
	now := time.Now()
	tc := newTierControl(1080, 60, now)
	at := func(d time.Duration) time.Time { return now.Add(d) }
	if tc.step(6, at(time.Second)) {
		t.Fatal("no step right after the start")
	}
	if !tc.step(6, at(5*time.Second)) || tc.current() != (videoTier{720, 60, 4, 7}) {
		t.Fatal("1080p60 below 8 Mbit/s goes to 720p60", tc.current())
	}
	if !tc.step(3, at(10*time.Second)) || tc.current().fps != 30 {
		t.Fatal("720p60 below 4 Mbit/s goes to 720p30", tc.current())
	}
	if tc.step(3, at(20*time.Second)) {
		t.Fatal("no tier below 720p30")
	}
	if tc.step(9, at(30*time.Second)) {
		t.Fatal("up only after 30 quiet seconds")
	}
	if !tc.step(9, at(41*time.Second)) || tc.current().fps != 60 || tc.current().height != 720 {
		t.Fatal("back to 720p60 at 7+ Mbit/s", tc.current())
	}
	if tc.step(11, at(80*time.Second)) {
		t.Fatal("1080p60 needs 12 Mbit/s")
	}
	if !tc.step(12, at(80*time.Second)) || tc.current().height != 1080 || tc.note() != " · 1080p60" {
		t.Fatal("back to 1080p60", tc.current(), tc.note())
	}
	if s := newTierControl(720, 60, now); len(s.tiers) != 2 || s.current().height != 720 {
		t.Fatal("a 720p start never goes up to 1080p")
	}
}
