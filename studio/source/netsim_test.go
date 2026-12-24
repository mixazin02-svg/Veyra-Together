// SPDX-License-Identifier: GPL-3.0-only
package main

// 13.1: the owner's rate control on bad virtual networks. 13.2: the friend's
// half is the real one (pumpRTP with the frame assembler, NACK, FEC and
// keyframe requests), and a frame's delay is measured from WriteSample at
// the owner to the bytes handed to the player.
//
// The full comparison runs one case per process, a few at a time:
//
//	go test -mod=mod -c -o /tmp/netsim . && VT_NETSIM=1 /tmp/netsim -test.run 'TestNetSim/<case>' -test.v
//
// The normal run keeps short cases.

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"sort"
	"sync"
	"testing"
	"time"

	rtc "github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

type netSimLinkStep struct {
	at   time.Duration
	bits int
}

type netSimResult struct {
	rate          float64 // Mbit/s of picture shown over the measured part
	p50, p95      float64 // ms from the owner's encoder to the friend's player
	freeze        float64 // ms, the longest pause between frames shown
	target        int     // the controller's last target
	low           int     // and its lowest
	sent, shown   int     // frames
	keys          int     // keyframes asked for
	rebuilt, sims uint64  // packets rebuilt by FEC, parities received
	made          uint64  // and made
	net           netCounts
	recovered     float64 // s from the last link step to 90% of the limit
}

func (r netSimResult) String() string {
	s := fmt.Sprintf("%5.1f Мбит/с · задержка P50 %4.0f P95 %4.0f мс · пауза %4.0f мс · цель %2d (мин %2d) · кадров %d/%d · запросов ключа %d · FEC %d, чётность %d из %d", r.rate, r.p50, r.p95, r.freeze, r.target, r.low, r.shown, r.sent, r.keys, r.rebuilt, r.sims, r.made)
	if n := r.net; n.total > 0 {
		s += fmt.Sprintf(" · потеряно %.1f%%: повтором %d, чётностью %d", 100*float64(n.lost)/float64(n.total), n.resent, n.rebuilt)
	}
	if r.recovered > 0 {
		s += fmt.Sprintf(" · восстановление %.0f с", r.recovered)
	}
	return s
}

// frameStamp puts the send time into the frame without zero bytes.
func frameStamp(b []byte, at time.Time) {
	v := uint64(at.UnixMicro())
	for i := range 9 {
		b[i] = byte(v>>(7*i))&0x7f | 0x80
	}
}

func frameTime(b []byte) time.Time {
	var v uint64
	for i := range 9 {
		v |= uint64(b[i]&0x7f) << (7 * i)
	}
	return time.UnixMicro(int64(v))
}

// playerTap stands for VTPlay's stdin.
type playerTap func(frame []byte)

func (p playerTap) Write(b []byte) (int, error) { p(b); return len(b), nil }

// netSimRun streams for d and measures from the time `from`.
func netSimRun(t *testing.T, o netOpts, d, from time.Duration, steps ...netSimLinkStep) netSimResult {
	t.Helper()
	type shown struct {
		at, sent time.Time
		bytes    int
	}
	var mu sync.Mutex
	var got []shown
	var dec *fecDecoder
	stats := &rtpStats{}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	guestRTT.Store(int64(max(30*time.Millisecond, 2*o.delay)))
	defer guestRTT.Store(0)
	ownerRTT.Store(guestRTT.Load())
	defer ownerRTT.Store(0)
	o.fec = true
	o.onTrack = func(tr *rtc.TrackRemote, pli func(), f *fecDecoder) {
		mu.Lock()
		dec = f
		mu.Unlock()
		pumpRTP(ctx, tr, playerTap(func(b []byte) {
			at := time.Now()
			i := bytes.IndexAny(b[:min(len(b), 16)], "\x41\x65")
			if i < 0 || len(b) < i+10 {
				return
			}
			mu.Lock()
			got = append(got, shown{at, frameTime(b[i+1:]), len(b)})
			mu.Unlock()
		}), pli, stats, f)
	}
	l := newNetLink(t, o)
	defer l.done()
	if o.limit == 0 {
		o.limit = 20
	}
	if o.fps == 0 {
		o.fps = 60
	}
	rate := netControl{rate: o.limit, limit: o.limit}
	broken := false
	now := time.Now()
	if l.bwe.on() {
		want := rate.rate
		g, lost := l.bwe.probe(ctx, l.track.GeneratePadding, want+want/4)
		if s := probeStart(want, g, lost); s < want {
			rate.cut(s, int(g), now)
		}
	}
	if !l.bwe.on() {
		rate.feelOut()
	}
	l.pace.setTarget(rate.rate, "p2p", false)
	start := time.Now()
	res := netSimResult{low: rate.rate}
	tick := time.NewTicker(time.Second / 60)
	defer tick.Stop()
	fast := time.NewTicker(250 * time.Millisecond)
	defer fast.Stop()
	frame := make([]byte, 0, 1<<20)
	key := true
	var stepAt time.Time
	n60 := 0
	budget := &frameBudget{}
	budget.start(60)
	for time.Since(start) < d {
		if len(steps) > 0 && time.Since(start) >= steps[0].at {
			l.link.SetRate(steps[0].bits)
			steps, stepAt, res.recovered = steps[1:], time.Now(), 0
		}
		select {
		case <-l.pli:
			key, broken = true, true
			res.keys++
		case r := <-l.rr:
			now = time.Now()
			s := l.bwe.sample(now)
			s.loss, s.jitter, s.broken, broken = l.bwe.loss(r.FractionLost), time.Duration(r.Jitter)*time.Second/90000, broken, false
			if s.rtt == 0 {
				s.rtt = roundTrip(now, r.LastSenderReport, r.Delay)
			}
			l.fec.runs.Store(rate.run(s, now, l.bwe.lossRun(now)))
			l.fec.adapt(rate.parity(s, now))
			before := rate.rate
			if now.Sub(start) <= 5*time.Second || !rate.ready(s, now) {
				rate.note(s, now)
			} else {
				rate.feedback(s, now)
			}
			if netSimLog && rate.rate != before {
				t.Logf("%4.1fs RR got %d ceil %d loss %d rtt %v jitter %v bwe %d fell %v tight %v: %d → %d", now.Sub(start).Seconds(), s.got, rate.ceil, s.loss, s.rtt, s.jitter, s.bwe, s.fell, s.tight, before, rate.rate)
			}
			if rate.queued > 0 || rate.bad > 0 {
				l.pace.setTarget(rate.rate, "p2p", true)
			} else {
				l.pace.setTarget(paceRate(rate.rate, budget.boost(), o.limit), "p2p", false)
			}
		case now = <-fast.C:
			est := l.bwe.sample(now)
			if now.Sub(start) > 2*time.Second && rate.comeBack(est, now) {
				if netSimLog {
					t.Logf("%4.1fs back: estimate %d goal %d → rate %d", now.Sub(start).Seconds(), est.bwe, est.heal, rate.rate)
				}
				l.pace.setTarget(paceRate(rate.rate, budget.boost(), o.limit), "p2p", false)
			}
			if now.Sub(start) > 2*time.Second && rate.fast(est, now) {
				if netSimLog {
					t.Logf("%4.1fs fast: estimate %d → rate %d", now.Sub(start).Seconds(), est.bwe, rate.rate)
				}
				l.pace.setTarget(rate.rate, "p2p", true)
			}
		case <-tick.C:
			if n60++; n60%(60/o.fps) != 0 {
				continue
			}
			budget.seen(time.Now())
			n := encoderRate(rate.rate, budget.boost(), o.limit) * 1_000_000 / 8 / 60
			nal := byte(0x41)
			if key {
				key, nal, n = false, 0x65, n*4 // NVENC's VBV keeps keyframes to a few frames' size
			}
			frame = frame[:n]
			copy(frame, []byte{0, 0, 0, 1, nal})
			frameStamp(frame[5:], time.Now())
			for i := 14; i < n; i++ {
				frame[i] = byte(i%250 + 1)
			}
			if err := l.track.WriteSample(media.Sample{Data: frame, Duration: time.Second / 60}); err != nil {
				t.Fatal(err)
			}
			if time.Since(start) >= from {
				res.sent++
			}
		}
		if res.low = min(res.low, rate.rate); !stepAt.IsZero() && res.recovered == 0 && rate.rate >= rate.limit*9/10 {
			res.recovered = time.Since(stepAt).Seconds()
		}
	}
	time.Sleep(300 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	res.target, res.net = rate.rate, stats.counts(time.Now())
	if dec != nil {
		res.rebuilt, res.sims, res.made = dec.recovered.Load(), dec.parities.Load(), l.fec.sent.Load()
	}
	var delays []float64
	total := 0
	for i, a := range got {
		if a.sent.Before(start.Add(from)) {
			continue
		}
		delays = append(delays, float64(a.at.Sub(a.sent).Microseconds())/1000)
		total += a.bytes
		if i > 0 {
			res.freeze = max(res.freeze, float64(a.at.Sub(got[i-1].at).Microseconds())/1000)
		}
	}
	res.shown = len(delays)
	if len(delays) < 2 {
		return res
	}
	sort.Float64s(delays)
	res.p50, res.p95 = delays[len(delays)/2], delays[len(delays)*95/100]
	res.rate = float64(total) * 8 / (d - from).Seconds() / 1e6
	return res
}

var netSimLog = os.Getenv("VT_NETSIM_LOG") != ""

type netSimCase struct {
	name    string
	opts    netOpts
	d, from time.Duration
	steps   []netSimLinkStep
	short   bool // part of the normal run
	// what must hold: the share of frames shown, P95 ms, the last target
	frames, p95 float64
	target      [2]int
}

func netSimCases() []netSimCase {
	const s = time.Second
	return []netSimCase{
		{name: "far-loss2", opts: netOpts{loss: 0.02, delay: 50 * time.Millisecond}, d: 30 * s, from: 4 * s, frames: 0.97, p95: 90, target: [2]int{18, 20}},
		{name: "far-link10", opts: netOpts{link: 10_000_000, delay: 50 * time.Millisecond}, d: 30 * s, from: 4 * s, frames: 0.97, p95: 120, target: [2]int{5, 10}},
		{name: "far-loss1", opts: netOpts{loss: 0.01, delay: 50 * time.Millisecond}, d: 30 * s, from: 4 * s, frames: 0.97, p95: 90, target: [2]int{18, 20}},
		{name: "far-link12loss1", opts: netOpts{link: 12_000_000, loss: 0.01, delay: 50 * time.Millisecond}, d: 30 * s, from: 4 * s, frames: 0.95, p95: 150, target: [2]int{5, 12}},
		// one side not updated yet
		{name: "oldfriend-link5loss1", opts: netOpts{link: 5_000_000, loss: 0.01, oldFriend: true}, d: 30 * s, from: 4 * s, frames: 0.95, p95: 80, target: [2]int{3, 5}},
		{name: "oldfriend-loss3", opts: netOpts{loss: 0.03, oldFriend: true}, d: 30 * s, from: 4 * s, frames: 0.85, p95: 120, target: [2]int{8, 20}},
		{name: "oldfriend-link8", opts: netOpts{link: 8_000_000, oldFriend: true}, d: 20 * s, from: 4 * s, frames: 0.95, p95: 150, target: [2]int{4, 8}},
		// 13.3: a friend before 13.1 starts low
		{name: "notwcc-link8", opts: netOpts{link: 8_000_000, noTWCC: true}, d: 30 * s, from: 1 * s, frames: 0.9, p95: 200, target: [2]int{3, 8}},
		{name: "notwcc-clean", opts: netOpts{noTWCC: true}, d: 32 * s, from: 1 * s, frames: 0.97, p95: 60, target: [2]int{20, 20}},
		{name: "far-burst", opts: netOpts{loss: 0.007, burst: 3, delay: 50 * time.Millisecond}, d: 30 * s, from: 4 * s, frames: 0.95, p95: 150, target: [2]int{18, 20}},
		// 13.4: Wi-Fi and mobile links lose packets in a row
		{name: "far-burst5", opts: netOpts{loss: 0.004, burst: 5, delay: 50 * time.Millisecond}, d: 30 * s, from: 4 * s, frames: 0.95, p95: 90, target: [2]int{18, 20}},
		{name: "burst4", opts: netOpts{loss: 0.005, burst: 4}, d: 30 * s, from: 4 * s, frames: 0.97, p95: 60, target: [2]int{18, 20}},
		{name: "far-burst10mbit", opts: netOpts{link: 10_000_000, loss: 0.005, burst: 3, delay: 50 * time.Millisecond}, d: 30 * s, from: 4 * s, frames: 0.9, p95: 150, target: [2]int{4, 10}},
		{name: "friend133-far-burst", opts: netOpts{loss: 0.007, burst: 3, delay: 50 * time.Millisecond, friend133: true}, d: 30 * s, from: 4 * s, frames: 0.95, p95: 150, target: [2]int{18, 20}},
		{name: "notwcc-loss3", opts: netOpts{loss: 0.03, noTWCC: true}, d: 30 * s, from: 4 * s, frames: 0.75, p95: 120, target: [2]int{8, 20}},
		{name: "link8", opts: netOpts{link: 8_000_000}, d: 20 * s, from: 4 * s, short: true, frames: 0.95, p95: 150, target: [2]int{4, 8}},
		{name: "link5loss1", opts: netOpts{link: 5_000_000, loss: 0.01}, d: 30 * s, from: 4 * s, frames: 0.95, p95: 80, target: [2]int{3, 5}},
		{name: "loss1", opts: netOpts{loss: 0.01}, d: 20 * s, from: 4 * s, frames: 0.97, p95: 60, target: [2]int{18, 20}},
		{name: "loss3", opts: netOpts{loss: 0.03}, d: 30 * s, from: 4 * s, short: true, frames: 0.95, p95: 90, target: [2]int{18, 20}},
		{name: "loss6", opts: netOpts{loss: 0.06}, d: 30 * s, from: 4 * s, frames: 0.9, p95: 120, target: [2]int{10, 20}},
		{name: "jitter20", opts: netOpts{jitter: 20 * time.Millisecond}, d: 16 * s, from: 4 * s, short: true, frames: 0.97, p95: 150, target: [2]int{18, 20}},
		{name: "link12jitter10", opts: netOpts{link: 12_000_000, jitter: 10 * time.Millisecond}, d: 20 * s, from: 4 * s, frames: 0.95, p95: 120, target: [2]int{6, 12}},
		{name: "drop", opts: netOpts{link: 40_000_000}, d: 60 * s, from: 4 * s, steps: []netSimLinkStep{{8 * s, 5_000_000}, {16 * s, 40_000_000}}, frames: 0.9, p95: 120, target: [2]int{18, 20}},
		// 16.2: two real PCs: the game gives 30 frames, the path carries much and
		// stalls for a moment once a minute
		{name: "hiccup30", opts: netOpts{link: 60_000_000, limit: 32, fps: 30, delay: 25 * time.Millisecond}, d: 60 * s, from: 4 * s, steps: []netSimLinkStep{{20 * s, 2_000_000}, {21 * s, 60_000_000}}, frames: 0.9, p95: 90, target: [2]int{14, 32}},
		{name: "hiccup60", opts: netOpts{link: 60_000_000, limit: 32, delay: 25 * time.Millisecond}, d: 60 * s, from: 4 * s, steps: []netSimLinkStep{{20 * s, 2_000_000}, {21 * s, 60_000_000}}, frames: 0.9, p95: 90, target: [2]int{25, 32}},
		{name: "narrow30", opts: netOpts{link: 8_000_000, limit: 32, fps: 30, delay: 25 * time.Millisecond}, d: 40 * s, from: 6 * s, frames: 0.9, p95: 150, target: [2]int{4, 8}},
		{name: "policer10", opts: netOpts{link: 10_000_000, buffer: 4_000}, d: 30 * s, from: 8 * s, frames: 0.8, p95: 60, target: [2]int{3, 9}},
	}
}

func TestNetSim(t *testing.T) {
	if testing.Short() {
		t.Skip("virtual network")
	}
	full := os.Getenv("VT_NETSIM") != ""
	for _, c := range netSimCases() {
		if !full && !c.short {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			d, from := c.d, c.from
			if !full {
				d, from = min(d, 10*time.Second), 3*time.Second
			}
			r := netSimRun(t, c.opts, d, from, c.steps...)
			t.Logf("%-15s %s", c.name, r)
			if got := float64(r.shown) / float64(r.sent); got < c.frames {
				t.Errorf("%.0f%% of the frames shown, want %.0f%%", got*100, c.frames*100)
			}
			if c.p95 > 0 && r.p95 > c.p95 {
				t.Errorf("P95 %.0f ms, want %.0f at most", r.p95, c.p95)
			}
			if r.target < c.target[0] || r.target > c.target[1] {
				t.Errorf("target %d, want %v", r.target, c.target)
			}
		})
	}
}
