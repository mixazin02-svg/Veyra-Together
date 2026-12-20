// SPDX-License-Identifier: GPL-3.0-only
package main

// 13.1: the owner's rate control on bad virtual networks, before and after
// TWCC. Each run streams frames sized by the controller (as serveRTP does:
// receiver reports every second, the path estimate and its fast path four
// times a second, the start probe) through a Pion virtual network with a
// bottleneck, random loss or jitter, and measures at the friend how long
// frames queued on the path (arrival against the RTP clock, above the
// fastest frame) and what arrived.
//
// The full comparison takes about two minutes:
//
//	VT_NETSIM=1 go test -mod=mod -run TestNetSim -v .
//
// The normal run keeps one short case of each kind.

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pion/rtp"
	"github.com/pion/webrtc/v4/pkg/media"
)

type netSimCase struct {
	name   string
	opts   netOpts
	expect func(t *testing.T, old, now netSimResult)
}

type netSimResult struct {
	rate     float64 // Mbit/s that arrived over the measured part
	p50, p95 float64 // ms frames queued on the path
	target   int     // the controller's last target
	frames   int     // frames whose last packet arrived
}

func (r netSimResult) String() string {
	return fmt.Sprintf("%5.1f Мбит/с · очередь P50 %4.0f мс · P95 %4.0f мс · цель %2d · кадров %d", r.rate, r.p50, r.p95, r.target, r.frames)
}

// netSimRun streams for d and measures over its second half.
func netSimRun(t *testing.T, o netOpts, d time.Duration) netSimResult {
	t.Helper()
	type arrival struct {
		at    time.Time
		ts    uint32
		bytes int
	}
	var mu sync.Mutex
	var got []arrival
	bytes := 0
	o.onPacket = func(p *rtp.Packet, at time.Time) {
		if len(p.Payload) == 0 {
			return // the start probe
		}
		mu.Lock()
		bytes += len(p.Payload) + 12
		if p.Marker {
			got = append(got, arrival{at, p.Timestamp, bytes})
		}
		mu.Unlock()
	}
	l := newNetLink(t, o)
	defer l.done()
	rate := netControl{rate: 20, limit: 20}
	now := time.Now()
	if l.bwe.on() {
		want := rate.rate
		g, lost := l.bwe.probe(t.Context(), l.track.GeneratePadding, want+want/4)
		rate.rate = probeStart(want, g, lost)
	}
	l.pace.setTarget(rate.rate, "p2p", false)
	start := time.Now()
	changed := start
	tick := time.NewTicker(time.Second / 60)
	defer tick.Stop()
	fast := time.NewTicker(250 * time.Millisecond)
	defer fast.Stop()
	frame := make([]byte, 0, 1<<20)
	for time.Since(start) < d {
		select {
		case r := <-l.rr:
			now = time.Now()
			s := netSample{loss: r.FractionLost, rtt: roundTrip(now, r.LastSenderReport, r.Delay), jitter: time.Duration(r.Jitter) * time.Second / 90000}
			s.bwe, s.fell, s.tight = l.bwe.take(now)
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
			frame = frame[:n]
			copy(frame, []byte{0, 0, 0, 1, 0x41})
			for i := 5; i < n; i++ {
				frame[i] = byte(i%250 + 1)
			}
			if err := l.track.WriteSample(media.Sample{Data: frame, Duration: time.Second / 60}); err != nil {
				t.Fatal(err)
			}
		}
	}
	time.Sleep(300 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	from := start.Add(d / 2)
	var delays []float64
	base := 1e18
	var first, last *arrival
	for i := range got {
		a := &got[i]
		// one-way delay against the RTP clock, up to a constant
		dl := float64(a.at.UnixNano())/1e6 - float64(a.ts)/90
		base = min(base, dl)
		if a.at.Before(from) {
			continue
		}
		if first == nil {
			first = a
		}
		last = a
		delays = append(delays, dl)
	}
	res := netSimResult{target: rate.rate, frames: len(delays)}
	if len(delays) < 2 {
		return res
	}
	for i := range delays {
		delays[i] -= base
	}
	sort.Float64s(delays)
	res.p50 = delays[len(delays)/2]
	res.p95 = delays[len(delays)*95/100]
	res.rate = float64(last.bytes-first.bytes) * 8 / last.at.Sub(first.at).Seconds() / 1e6
	return res
}

var netSimLog = os.Getenv("VT_NETSIM_LOG") != ""

func TestNetSim(t *testing.T) {
	if testing.Short() {
		t.Skip("virtual network")
	}
	full := os.Getenv("VT_NETSIM") != ""
	d := 8 * time.Second
	if full {
		d = 16 * time.Second
	}
	cases := []netSimCase{
		{"узкий канал 8 Мбит/с", netOpts{link: 8_000_000}, func(t *testing.T, old, now netSimResult) {
			// 13.1 starts from the probe: the queue stays short at once.
			if now.p95 > 120 || now.p95 > old.p95+20 {
				t.Errorf("queue P95 %.0f ms (13.0: %.0f)", now.p95, old.p95)
			}
			if now.target > 8 {
				t.Errorf("target %d above the path", now.target)
			}
		}},
		{"потери 2%", netOpts{loss: 0.02}, func(t *testing.T, old, now netSimResult) {
			// Random loss is not congestion: the path estimate must not pull
			// the rate down. The receiver-report rule (2% twice → a step
			// down) is the same in 13.0 and 13.1, so allow one such step.
			if now.target < 15 || now.rate < old.rate*0.7 {
				t.Errorf("rate %.1f target %d vs 13.0 %.1f / %d", now.rate, now.target, old.rate, old.target)
			}
		}},
		{"джиттер до 20 мс", netOpts{jitter: 20 * time.Millisecond}, func(t *testing.T, old, now netSimResult) {
			if now.target < 18 {
				t.Errorf("a false alarm on jitter: target %d", now.target)
			}
		}},
	}
	if full {
		cases = append(cases,
			netSimCase{"узкий канал 5 Мбит/с + потери 1%", netOpts{link: 5_000_000, loss: 0.01}, func(t *testing.T, old, now netSimResult) {
				// with loss P95 is the frames waiting for a resend: compare P50
				if now.p50 > old.p50+20 || now.frames < old.frames {
					t.Errorf("queue P50 %.0f ms, %d frames (13.0: %.0f, %d)", now.p50, now.frames, old.p50, old.frames)
				}
			}},
			netSimCase{"узкий канал 12 Мбит/с + джиттер 10 мс", netOpts{link: 12_000_000, jitter: 10 * time.Millisecond}, func(t *testing.T, old, now netSimResult) {
				if now.p95 > old.p95+20 {
					t.Errorf("queue P95 %.0f ms (13.0: %.0f)", now.p95, old.p95)
				}
			}},
		)
	}
	var report []string
	for _, c := range cases {
		legacy := c.opts
		legacy.legacy = true
		old := netSimRun(t, legacy, d)
		now := netSimRun(t, c.opts, d)
		report = append(report, fmt.Sprintf("%-38s 13.0: %s\n%-38s 13.1: %s", c.name, old, "", now))
		c.expect(t, old, now)
	}
	t.Log("\n" + strings.Join(report, "\n"))
}
