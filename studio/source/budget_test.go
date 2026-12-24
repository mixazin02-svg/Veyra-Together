// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"testing"
	"time"
)

// 16.2: what the encoder is told when the game gives fewer frames than chosen.
func TestFrameBudget(t *testing.T) {
	now := time.Now()
	b := &frameBudget{}
	b.start(60)
	play := func(d time.Duration, fps float64, jitter time.Duration) (woke time.Duration) {
		woke = -1
		gap := time.Duration(float64(time.Second) / fps)
		for i, end := 0, now.Add(d); now.Before(end); i++ {
			now = now.Add(gap)
			at := now
			if i%2 == 1 {
				at = at.Add(jitter)
			}
			if b.seen(at) && woke < 0 {
				woke = d - end.Sub(now)
			}
		}
		return woke
	}
	play(3*time.Second, 60, 0)
	if b.boost() != 1 {
		t.Fatal("60 of 60", b.boost())
	}
	play(1500*time.Millisecond, 30, 0)
	if b.boost() != 1 {
		t.Fatal("too early", b.boost())
	}
	play(time.Second, 30, 0)
	if b.boost() != 2 {
		t.Fatal("30 of 60 is twice the bits a frame", b.boost())
	}
	play(5*time.Second, 30, 9*time.Millisecond) // uneven frames change nothing
	if b.boost() != 2 {
		t.Fatal("uneven", b.boost())
	}
	b.start(60) // the encoder starts again: the game is the same
	if play(200*time.Millisecond, 30, 0) >= 0 || b.boost() != 2 {
		t.Fatal("a new encoder", b.boost())
	}
	// back to 60: the encoder hears within a fifth of a second
	if d := play(time.Second, 60, 0); d < 0 || d > 200*time.Millisecond || b.boost() > 1.3 {
		t.Fatal("60 again", d, b.boost())
	}
	if play(5*time.Second, 60, 0); b.boost() != 1 {
		t.Fatal("60 again", b.boost())
	}
	play(5*time.Second, 40, 0)
	if b.boost() != 1.5 {
		t.Fatal("40 of 60", b.boost())
	}
	// a pause is not a frame rate
	play(5*time.Second, 60, 0)
	play(4*time.Second, 2, 0)
	if b.boost() != 1 {
		t.Fatal("a pause", b.boost())
	}
	b.start(120)
	play(5*time.Second, 60, 0)
	if b.boost() != 2 {
		t.Fatal("60 of 120", b.boost())
	}
	b.start(30)
	play(5*time.Second, 24, 0)
	if b.boost() != 1 {
		t.Fatal("30 chosen", b.boost())
	}
}

func TestEncoderRate(t *testing.T) {
	for _, c := range []struct {
		rate, limit int
		boost       float64
		enc, pace   int
	}{
		{32, 32, 1, 32, 32},
		{32, 32, 2, 32, 32}, // at the limit nothing changes: no larger frame than before
		{16, 32, 2, 32, 24},
		{8, 32, 2, 16, 12},
		{8, 32, 1.5, 12, 10},
		{8, 32, 0, 8, 8},
		{40, 32, 2, 40, 40}, // the limit was just lowered
	} {
		if got := encoderRate(c.rate, c.boost, c.limit); got != c.enc {
			t.Errorf("encoder %+v: %d", c, got)
		}
		if got := paceRate(c.rate, c.boost, c.limit); got != c.pace {
			t.Errorf("pace %+v: %d", c, got)
		}
	}
}

// Bits a frame decide the picture size: 6 Mbit/s for 30 frames are 12 for 60.
func TestTierBoost(t *testing.T) {
	now := time.Now()
	tc := newTierControl(1080, 60, codecHEVC, now)
	tc.boost = 2
	if tc.step(5, now.Add(5*time.Second)) {
		t.Fatal("1080p at 30 frames and 5 Mbit/s stays")
	}
	if !tc.step(4, now.Add(6*time.Second)) || tc.current().height != 720 {
		t.Fatal("4 Mbit/s is too little", tc.current())
	}
	if !tc.step(6, now.Add(40*time.Second)) || tc.current().height != 1080 {
		t.Fatal("back at 6", tc.current())
	}
	// a stall that just began changes no picture
	n := &netControl{rate: 3, limit: 32}
	if _, tier := tc.adapt(n, netSample{bwe: 3, heal: 14}, now.Add(80*time.Second)); tier {
		t.Fatal("a smaller picture for a stall")
	}
	if _, tier := tc.adapt(n, netSample{bwe: 3}, now.Add(81*time.Second)); !tier {
		t.Fatal("a narrow path gets one")
	}
}
