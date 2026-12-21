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
	recovered     float64 // s from the last link step to 90% of the limit
}

func (r netSimResult) String() string {
	s := fmt.Sprintf("%5.1f Мбит/с · задержка P50 %4.0f P95 %4.0f мс · пауза %4.0f мс · цель %2d (мин %2d) · кадров %d/%d · запросов ключа %d · FEC %d из %d", r.rate, r.p50, r.p95, r.freeze, r.target, r.low, r.shown, r.sent, r.keys, r.rebuilt, r.sims)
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
	guestRTT.Store(int64(30 * time.Millisecond))
	defer guestRTT.Store(0)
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
	rate := netControl{rate: 20, limit: 20}
	now := time.Now()
	if l.bwe.on() {
		want := rate.rate
		g, lost := l.bwe.probe(ctx, l.track.GeneratePadding, want+want/4)
		rate.rate = probeStart(want, g, lost)
	}
	l.pace.setTarget(rate.rate, "p2p", false)
	start := time.Now()
	res := netSimResult{low: rate.rate}
	changed := start
	tick := time.NewTicker(time.Second / 60)
	defer tick.Stop()
	fast := time.NewTicker(250 * time.Millisecond)
	defer fast.Stop()
	frame := make([]byte, 0, 1<<20)
	key := true
	var stepAt time.Time
	for time.Since(start) < d {
		if len(steps) > 0 && time.Since(start) >= steps[0].at {
			l.link.SetRate(steps[0].bits)
			steps, stepAt, res.recovered = steps[1:], time.Now(), 0
		}
		select {
		case <-l.pli:
			key = true
			res.keys++
		case r := <-l.rr:
			now = time.Now()
			s := netSample{loss: r.FractionLost, rtt: roundTrip(now, r.LastSenderReport, r.Delay), jitter: time.Duration(r.Jitter) * time.Second / 90000}
			s.bwe, s.fell, s.tight = l.bwe.take(now)
			l.fec.adapt(s.loss)
			before := rate.rate
			if now.Sub(changed) <= 5*time.Second {
				rate.note(s, now)
			} else if rate.feedback(s, now) {
				changed = now
			}
			if netSimLog && rate.rate != before {
				t.Logf("%4.1fs RR loss %d rtt %v jitter %v bwe %d fell %v tight %v: %d → %d", now.Sub(start).Seconds(), s.loss, s.rtt, s.jitter, s.bwe, s.fell, s.tight, before, rate.rate)
			}
			l.pace.setTarget(rate.rate, "p2p", rate.queued > 0 || rate.bad > 0)
		case now = <-fast.C:
			if est, fell, _ := l.bwe.take(now); now.Sub(changed) > 2*time.Second && rate.fast(est, fell, now) {
				if netSimLog {
					t.Logf("%4.1fs fast: estimate %d → rate %d", now.Sub(start).Seconds(), est, rate.rate)
				}
				changed = now
				l.pace.setTarget(rate.rate, "p2p", true)
			}
		case <-tick.C:
			n := rate.rate * 1_000_000 / 8 / 60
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
	res.target = rate.rate
	if dec != nil {
		res.rebuilt, res.sims = dec.recovered.Load(), dec.parities.Load()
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
	expect  func(t *testing.T, r netSimResult)
}

func netSimCases() []netSimCase {
	const s = time.Second
	return []netSimCase{
		{name: "link8", opts: netOpts{link: 8_000_000}, d: 20 * s, from: 4 * s, short: true},
		{name: "link5loss1", opts: netOpts{link: 5_000_000, loss: 0.01}, d: 30 * s, from: 4 * s},
		{name: "loss1", opts: netOpts{loss: 0.01}, d: 20 * s, from: 4 * s},
		{name: "loss3", opts: netOpts{loss: 0.03}, d: 30 * s, from: 4 * s, short: true},
		{name: "loss6", opts: netOpts{loss: 0.06}, d: 30 * s, from: 4 * s},
		{name: "jitter20", opts: netOpts{jitter: 20 * time.Millisecond}, d: 16 * s, from: 4 * s, short: true},
		{name: "link12jitter10", opts: netOpts{link: 12_000_000, jitter: 10 * time.Millisecond}, d: 20 * s, from: 4 * s},
		{name: "drop", opts: netOpts{link: 40_000_000}, d: 60 * s, from: 4 * s, steps: []netSimLinkStep{{8 * s, 5_000_000}, {16 * s, 40_000_000}}},
		{name: "policer10", opts: netOpts{link: 10_000_000, buffer: 4_000}, d: 30 * s, from: 8 * s},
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
			if c.expect != nil {
				c.expect(t, r)
			}
		})
	}
}
