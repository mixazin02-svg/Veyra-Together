// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"math"
	"math/rand/v2"
	"strings"
	"sync/atomic"
	"testing"
)

const testPoints = 480 * 270 // of a 1080p picture

// fakeConsole answers to a press with a changed frame some time later.
type fakeConsole struct {
	delay  float64 // ms from the press to the frame that shows it
	jitter float64
	fps    float64
	list   int  // lines of its menu
	side   bool // the menu lies on its side
	still  int  // points that change by themselves
	blink  int  // every so many frames a cursor blinks
	big    int  // and this many points with it
	moves  int  // frames of the animation of an answer
	at     int
	was    uint16
	queue  []float64 // when the answers are due
	left   int       // frames of the animation still to come
	count  int
	rnd    *rand.Rand
}

func (c *fakeConsole) input(ms float64, b uint16) {
	next, prev := uint16(padDown), uint16(padUp)
	if c.side {
		next, prev = padRight, padLeft
	}
	edge := b &^ c.was
	c.was = b
	to := c.at
	if edge&next != 0 {
		to++
	}
	if edge&prev != 0 {
		to--
	}
	if to = min(max(to, 0), c.list-1); to != c.at {
		c.at = to
		c.queue = append(c.queue, ms+c.delay+c.jitter*c.rnd.Float64())
	}
}

func (c *fakeConsole) frame(ms float64) eyeFrame {
	c.count++
	f := eyeFrame{at: int64(ms * 1000), of: testPoints}
	if c.still > 0 {
		f.changed = c.still/2 + c.rnd.IntN(c.still)
	}
	if c.blink > 0 && c.count%c.blink == 0 {
		f.changed += c.big
	}
	if len(c.queue) > 0 && ms >= c.queue[0] {
		c.queue = c.queue[1:]
		c.left = max(1, c.moves)
	}
	if c.left > 0 {
		c.left--
		f.changed += 1500
	}
	return f
}

// play runs the whole test against the console, on a clock of its own.
func play(t *testing.T, c *fakeConsole) (*respTest, float64) {
	t.Helper()
	c.rnd = rand.New(rand.NewPCG(1, 2))
	r := &respTest{random: c.rnd.Int64N, least: 28000}
	var got []eyeFrame
	nextFrame := 1000.0
	for ms := 1000.0; ms < 61000; ms++ {
		if c.fps > 0 && ms >= nextFrame {
			nextFrame += 1000 / c.fps
			got = append(got, c.frame(ms))
		}
		b, end := r.step(int64(ms*1000), got)
		got = got[:0]
		if end {
			if b != 0 {
				t.Fatal("a button is still held at the end")
			}
			return r, (ms - 1000) / 1000
		}
		c.input(ms, b)
	}
	t.Fatal("the test never ends")
	return nil, 0
}

func TestResponseMeasures(t *testing.T) {
	for name, c := range map[string]*fakeConsole{
		"60 fps":             {delay: 96, jitter: 12, fps: 60, list: 6, moves: 8},
		"30 fps, long way":   {delay: 210, jitter: 30, fps: 30, list: 3, moves: 5},
		"noise of the video": {delay: 120, fps: 60, list: 5, still: 300, moves: 10},
		"a blinking cursor":  {delay: 90, fps: 60, list: 5, blink: 31, big: 400, moves: 4},
		"left and right":     {delay: 80, fps: 60, list: 4, side: true, moves: 4},
		"starts at the end":  {delay: 80, fps: 60, list: 4, at: 3, moves: 4},
		"over 120 fps":       {delay: 55, fps: 120, list: 4, moves: 6},
	} {
		r, sec := play(t, c)
		if r.why != "" {
			t.Errorf("%s: %s", name, r.why)
			continue
		}
		got := r.result(40, 6, 10, c.fps)
		// a frame shows the answer up to one frame later
		want := c.delay + c.jitter/2 + 500/c.fps
		if math.Abs(float64(got.Ms)-want) > 4+400/c.fps || got.Low < 28 || got.N < respEnough || !got.sane() {
			t.Errorf("%s: %d ms (%d–%d, %d answers), wanted about %.0f", name, got.Ms, got.Low, got.High, got.N, want)
		}
		if got.Rest != got.Ms-56 {
			t.Errorf("%s: the parts do not add up: %+v", name, got)
		}
		if sec > 20 {
			t.Errorf("%s took %.1f s", name, sec)
		}
		t.Logf("%s: %d ms (%d–%d), %d answers, %.1f s", name, got.Ms, got.Low, got.High, got.N, sec)
	}
}

func TestResponseSaysWhy(t *testing.T) {
	for name, c := range map[string]struct {
		c   fakeConsole
		why string
	}{
		"a game that runs":  {fakeConsole{delay: 90, fps: 60, list: 5, still: 20000}, respMoving},
		"always a surprise": {fakeConsole{delay: 90, fps: 60, list: 5, blink: 8, big: 4000}, respMoving},
		"often a surprise":  {fakeConsole{delay: 90, fps: 60, list: 5, blink: 5, big: 3000}, respMoving},
		"no menu":           {fakeConsole{delay: 90, fps: 60, list: 1}, respSilent},
		"no frames":         {fakeConsole{fps: 0, list: 5}, respNoEye},
	} {
		r, sec := play(t, &c.c)
		if r.why != c.why || sec > 15 {
			t.Errorf("%s: %q after %.1f s", name, r.why, sec)
		}
	}
}

func TestResponseEyeLine(t *testing.T) {
	if f, ok := parseEye("VT9E 123456789 42 129600"); !ok || f != (eyeFrame{123456789, 42, 129600}) {
		t.Fatal(f, ok)
	}
	for _, s := range []string{"", "VT9 stat path=gpu", "VT9E", "VT9E 1 2", "VT9E 1 -2 5", "VT9E 1 2 0", "VT9E a b c"} {
		if _, ok := parseEye(s); ok {
			t.Error("took", s)
		}
	}
	// watchPlayer hands them on and keeps the statistics
	c := make(chan eyeFrame, 4)
	eyeTo.Store(&c)
	defer eyeTo.Store(nil)
	playerNow.Store(nil)
	defer playerNow.Store(nil)
	var line atomic.Value
	watchPlayer(strings.NewReader("VT9E 5 6 7\nVT9 stat path=gpu decoded=5 shown=5 superseded=0 fallbacks=0 p50=1.5 p95=2 p99=3 dec50=0.5\n"), &line)
	if f := <-c; f.changed != 6 {
		t.Fatal(f)
	}
	if n := playerNow.Load(); n == nil || n.Present50 != 1.5 || n.Dec50 != 0.5 {
		t.Fatal(n)
	}
}

func TestResponseKept(t *testing.T) {
	home := t.TempDir()
	t.Setenv("LOCALAPPDATA", home)
	t.Setenv("XDG_CACHE_HOME", home)
	if lastResponses() != nil {
		t.Fatal("a result out of nothing")
	}
	for i := range 12 {
		keepResponse(respResult{Ms: 100 + i, N: 10})
	}
	all, s := readResponses(), lastResponses()
	if len(all) != respKept || s.Now.Ms != 111 || s.Prev.Ms != 110 || s.State != "" {
		t.Fatal(all, s)
	}
	if responseTold([]byte(`{"ms":90,"n":9,"rest":40}`)) == nil {
		t.Fatal("a good result refused")
	}
	for _, bad := range []string{`{}`, `{"ms":-4,"n":9}`, `{"ms":90000,"n":9}`, `{"ms":90,"n":9,"rest":-1}`, `"x"`} {
		if responseTold([]byte(bad)) != nil {
			t.Error("took", bad)
		}
	}
	for v, want := range map[string]bool{"": false, "16.0.0-alpha.1": false, "16.1.0-alpha.1": true, "17.0.0": true} {
		if knowsResponse(v) != want {
			t.Error(v)
		}
	}
}
