// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"strings"
	"testing"
	"time"
)

func TestTierControl(t *testing.T) {
	now := time.Now()
	tc := newTierControl(1080, 60, codecH264, now)
	at := func(d time.Duration) time.Time { return now.Add(d) }
	if tc.step(6, at(time.Second)) {
		t.Fatal("no step right after the start")
	}
	if !tc.step(6, at(5*time.Second)) || tc.current() != (videoTier{720, 60, 4, 7}) {
		t.Fatal("1080p60 below 14 Mbit/s goes to 720p60", tc.current())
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
	if tc.step(17, at(80*time.Second)) {
		t.Fatal("1080p60 needs 18 Mbit/s")
	}
	if !tc.step(18, at(80*time.Second)) || tc.current().height != 1080 || tc.note() != " · 1080p60" {
		t.Fatal("back to 1080p60", tc.current(), tc.note())
	}
	if s := newTierControl(720, 60, codecH264, now); len(s.tiers) != 2 || s.current().height != 720 {
		t.Fatal("a 720p start never goes up to 1080p")
	}
	// 11.9: H.265 keeps 1080p60 down to 9 Mbit/s and comes back at 12
	h := newTierControl(1080, 60, codecHEVC, now)
	if h.step(10, at(5*time.Second)) || h.current().height != 1080 {
		t.Fatal("H.265 1080p60 at 10 Mbit/s stays", h.current())
	}
	if !h.step(8, at(10*time.Second)) || h.current().height != 720 {
		t.Fatal("H.265 1080p60 below 9 Mbit/s goes to 720p60", h.current())
	}
	if !h.step(12, at(41*time.Second)) || h.current().height != 1080 {
		t.Fatal("H.265 back to 1080p60 at 12 Mbit/s", h.current())
	}
}

// 10.5: settings during the stream and the friend's requests.
func TestTierLive(t *testing.T) {
	now := time.Now()
	rate := netControl{rate: 20, limit: 20}
	l := &liveState{height: 1080, fps: 60, render: true, auto: true, cap: 20, encLimit: 20, rate: &rate, tier: newTierControl(1080, 60, codecH264, now)}
	if a := l.apply(vidRequest{Op: "set", Height: 1080, FPS: 60, Rate: 10, Render: true, Adaptive: true}, now); a != liveRate || rate.rate != 10 || rate.limit != 10 {
		t.Fatal("a lower bitrate goes to the running encoder", a, rate.rate)
	}
	if a := l.apply(vidRequest{Op: "set", Height: 1080, FPS: 60, Rate: 35, Render: true, Adaptive: false}, now); a != liveRestart || l.auto || l.cap != 35 {
		t.Fatal("above the encoder's limit the encoder restarts", a)
	}
	l.encLimit = 35
	if a := l.apply(vidRequest{Op: "set", Height: 720, FPS: 30, Rate: 35, Render: false, Adaptive: true}, now); a != liveRestart || l.height != 720 || l.fps != 30 || l.render || l.tier.current().fps != 30 {
		t.Fatal("a new picture or source restarts", a, l.tier.current())
	}
	if a := l.apply(vidRequest{Op: "set", Height: 900, FPS: 60, Rate: 20}, now); a != liveNone || l.height != 720 {
		t.Fatal("a bad request changes nothing")
	}
	// 13.0: the friend's decoder is behind: one tier smaller with automatic
	// quality, the limit unchanged; nothing in manual mode.
	{
		r := netControl{rate: 20, limit: 20}
		m := &liveState{height: 1080, fps: 60, auto: true, cap: 20, rate: &r, tier: newTierControl(1080, 60, codecH264, now)}
		if a := m.apply(vidRequest{Op: "slow"}, now); a != liveRestart || m.height != 720 || m.fps != 60 || r.limit != 20 {
			t.Fatalf("slow: %v %dp%d limit %d", a, m.height, m.fps, r.limit)
		}
		if m.tier.step(40, now.Add(5*time.Minute)) || !m.tier.step(40, now.Add(11*time.Minute)) {
			t.Fatal("after a slow decoder: no step up for ten minutes, then one")
		}
		m.tier.force(1, now)
		m.auto = false
		if a := m.apply(vidRequest{Op: "slow"}, now); a != liveNone || m.height != 720 {
			t.Fatalf("slow in manual mode: %v %dp", a, m.height)
		}
	}
	l.apply(vidRequest{Op: "set", Height: 1080, FPS: 60, Rate: 35, Adaptive: true}, now)
	if a := l.apply(vidRequest{Op: "down"}, now); a != liveRestart || l.height != 720 || l.fps != 60 || rate.limit != 21 {
		t.Fatal("down: a smaller picture and 60% of the limit", a, l.height, rate.limit)
	}
	if l.tier.step(30, now.Add(40*time.Second)) {
		t.Fatal("automatic step up waits a minute after the friend's request")
	}
	if a := l.apply(vidRequest{Op: "up"}, now.Add(5*time.Second)); a != liveRestart || l.height != 1080 || rate.limit != 35 {
		t.Fatal("up: back to the larger picture, up to the owner's limit", a, l.height, rate.limit)
	}
	if a := l.apply(vidRequest{Op: "up"}, now.Add(6*time.Second)); a != liveRate || rate.limit != 35 {
		t.Fatal("up stays within the owner's limit", a, rate.limit)
	}
	l.tier = newTierControl(720, 30, codecH264, now)
	if a := l.apply(vidRequest{Op: "down"}, now); a != liveRate || rate.limit != 21 {
		t.Fatal("at the last tier down only lowers the bitrate", a, rate.limit)
	}
	l.encLimit = 0
	if a := l.apply(vidRequest{Op: "down"}, now); a != liveRestart {
		t.Fatal("FFmpeg encoders restart for a new bitrate", a)
	}
}

func TestEncoderChoice(t *testing.T) {
	if e := chooseEncoder(func(n string) bool { return n == "h264_qsv" || n == "h264_amf" }); e != encAMF {
		t.Fatal("AMF before Quick Sync", e)
	}
	if e := chooseEncoder(func(string) bool { return false }); e != encX264 || startHeight(e, 1080) != 720 || startHeight(encNVENC, 1080) != 1080 {
		t.Fatal("x264 when no GPU encoder works, 720p at first", e)
	}
	a := strings.Join(h264Args(encX264, 10, 30), " ")
	if !strings.Contains(a, "libx264") || !strings.Contains(a, "-threads 1") || !strings.Contains(a, "-g 15") || !strings.Contains(a, "-b:v 10M") {
		t.Fatal(a)
	}
	if a := strings.Join(h264Args(encAMF, 20, 60), " "); !strings.Contains(a, "constrained_baseline") || !strings.Contains(a, "ultralowlatency") {
		t.Fatal(a)
	}
}
