package main

import (
	"strings"
	"testing"
	"time"
)

func TestRoundTrip(t *testing.T) {
	now := time.Unix(1_800_000_000, 123_000_000)
	lsr := compactNTP(now.Add(-50 * time.Millisecond))
	dlsr := uint32(10 * 65536 / 1000) // 10 ms held by the receiver
	got := roundTrip(now, lsr, dlsr)
	if got < 39*time.Millisecond || got > 41*time.Millisecond {
		t.Fatalf("rtt %v", got)
	}
	if roundTrip(now, 0, 0) != 0 || roundTrip(now, compactNTP(now.Add(time.Second)), 0) != 0 {
		t.Fatal("invalid reports must not give a round trip")
	}
}

func TestNetControl(t *testing.T) {
	now := time.Now()
	step := func(n *netControl, s netSample, count int) (changes int) {
		for i := 0; i < count; i++ {
			now = now.Add(time.Second)
			if n.feedback(s, now) {
				changes++
			}
		}
		return
	}
	quiet := netSample{rtt: 20 * time.Millisecond, jitter: 2 * time.Millisecond}
	n := &netControl{rate: 10, limit: 20}
	// 11.4: at 3/4 of the limit or lower the rate climbs after 8 quiet reports
	if step(n, quiet, 7) != 0 || step(n, quiet, 1) != 1 || n.rate != 12 {
		t.Fatalf("quiet network must raise a deep cut after 8 reports: %d", n.rate)
	}
	n.rate = 10
	n.limit = 13
	if step(n, quiet, 14) != 0 || step(n, quiet, 1) != 1 || n.rate != 12 {
		t.Fatalf("quiet network must raise the rate after 15 reports: %d", n.rate)
	}
	n.limit = 20
	// A filling queue: RTT 20 -> 90 ms without loss lowers the rate after 2 reports.
	queued := netSample{rtt: 90 * time.Millisecond, jitter: 5 * time.Millisecond}
	if step(n, queued, 1) != 0 || step(n, queued, 1) != 1 || n.rate != 10 {
		t.Fatalf("queueing must lower the rate: %d", n.rate)
	}
	// Loss lowers faster.
	lossy := netSample{loss: 30, rtt: 20 * time.Millisecond}
	if step(n, lossy, 2) != 1 || n.rate != 7 {
		t.Fatalf("loss must lower the rate: %d", n.rate)
	}
	// High jitter holds increases back.
	shaky := netSample{rtt: 20 * time.Millisecond, jitter: 45 * time.Millisecond}
	if step(n, shaky, 40) != 0 || n.rate != 7 {
		t.Fatalf("jitter must hold the rate: %d", n.rate)
	}
	// Never below 3 Mbps, never above the limit.
	for i := 0; i < 20; i++ {
		step(n, lossy, 2)
	}
	if n.rate != 3 {
		t.Fatalf("floor %d", n.rate)
	}
	for i := 0; i < 40; i++ {
		step(n, quiet, 15)
	}
	if n.rate != 20 {
		t.Fatalf("limit %d", n.rate)
	}
	if s := n.summary(); !strings.Contains(s, "RTT 20 мс") {
		t.Fatalf("summary %q", s)
	}
}

// A simple bottleneck: a queue drains at capacity, the sender adds rate. The
// controller must settle under the capacity with a bounded queue, and climb
// back when capacity returns. Reports once a second, as browsers send them.
func TestNetControlBottleneck(t *testing.T) {
	type phase struct {
		capacity float64
		seconds  int
	}
	n := &netControl{rate: 20, limit: 20}
	now := time.Now()
	var queue float64 // megabits waiting at the bottleneck
	var worst time.Duration
	var settled, recovered int
	phases := []phase{{25, 30}, {8, 90}, {25, 150}}
	elapsed := 0
	for p, ph := range phases {
		for s := 0; s < ph.seconds; s++ {
			elapsed++
			queue = max(0, queue+float64(n.rate)-ph.capacity)
			loss := uint8(0)
			if limit := ph.capacity * 0.5; queue > limit { // a 500 ms buffer overflows
				loss = uint8(min(255, (queue-limit)/float64(n.rate)*256))
				queue = limit
			}
			delay := time.Duration(queue / ph.capacity * float64(time.Second))
			if p == 1 && delay > worst && s > 20 {
				worst = delay
			}
			now = now.Add(time.Second)
			n.feedback(netSample{loss: loss, rtt: 20*time.Millisecond + delay, jitter: 3 * time.Millisecond}, now)
			if p == 1 && settled == 0 && float64(n.rate) <= ph.capacity {
				settled = s + 1
			}
			if p == 2 && recovered == 0 && n.rate >= 18 {
				recovered = s + 1
			}
		}
		_ = elapsed
	}
	t.Logf("8 Mbps bottleneck: rate under capacity after %d s, worst queue after settling %v; back to 18+ Mbps %d s after recovery", settled, worst, recovered)
	if settled == 0 || settled > 12 {
		t.Fatalf("too slow to back off: %d", settled)
	}
	if worst > 150*time.Millisecond {
		t.Fatalf("standing queue %v", worst)
	}
	if recovered == 0 || recovered > 120 {
		t.Fatalf("no recovery: %d", recovered)
	}
}

func TestPlayerStatus(t *testing.T) {
	got, ok := playerStatus("VT9 stat path=gpu decoded=120 shown=118 superseded=2 fallbacks=0 p50=0.41 p95=0.90 p99=1.20")
	if !ok || got != "плеер GPU · вывод P50/P95/P99 0.41/0.90/1.20 мс · пропущено 2" {
		t.Fatalf("%q", got)
	}
	got, _ = playerStatus("VT9 stat path=cpu decoded=1 shown=1 superseded=0 fallbacks=1 p50=3 p95=4 p99=5")
	if !strings.HasSuffix(got, "откат на CPU") {
		t.Fatalf("%q", got)
	}
	if _, ok := playerStatus("GPU presentation failed"); ok {
		t.Fatal("other lines are ignored")
	}
}

// 13.0: the counters of VTPlay become per-second rates for F3 and the owner
func TestPlayerView(t *testing.T) {
	a, ok := parsePlayerNums("VT9 stat path=gpu decoded=100 shown=90 superseded=10 fallbacks=0 p50=0.4 p95=2.5 p99=3 dec50=1.20 dec95=3.40 gap50=16.70 gap95=33.10")
	if !ok || a.Shown != 90 || a.Dec50 != 1.2 || a.Gap95 != 33.1 || a.Present95 != 2.5 {
		t.Fatal(a)
	}
	b := a
	b.At = a.At.Add(time.Second)
	b.Shown, b.Superseded = 148, 12
	v, ok := b.view(&a)
	if !ok || v.Shown != 58 || v.Dropped != 2 || v.DecodeMs != 1.2 || v.Gap50 != 16.7 {
		t.Fatal(v)
	}
	if _, ok := parsePlayerNums("VT9 end path=gpu"); ok {
		t.Fatal("only stat lines")
	}
	// an older VTPlay without the new fields still gives the counts
	c, ok := parsePlayerNums("VT9 stat path=cpu decoded=5 shown=5 superseded=0 fallbacks=0 p50=1 p95=2 p99=3")
	if !ok || c.Shown != 5 || c.Dec50 != 0 || c.Paced {
		t.Fatal(c)
	}
	// 13.0: «Плавный показ» reaches the report.
	p, _ := parsePlayerNums("VT9 stat path=gpu pace=1 decoded=5 shown=5 superseded=0")
	if pv, ok := p.view(nil); !p.Paced || !ok || !pv.Paced {
		t.Fatal(p, pv)
	}
}

func TestSlowDecoder(t *testing.T) {
	now := time.Now()
	var d slowDecoder
	slow := &viewReport{Shown: 55, Dropped: 5, DecodeMs: 15} // 60 frames: 16.7 ms each
	fine := &viewReport{Shown: 60, DecodeMs: 4}
	for i := 0; i < 4; i++ {
		if d.report(slow, now) {
			t.Fatalf("stepped after %d reports", i+1)
		}
	}
	if d.report(fine, now) || d.run != 0 {
		t.Fatal("a fast second must restart the count")
	}
	for i := 0; i < 4; i++ {
		d.report(slow, now)
	}
	if !d.report(slow, now) {
		t.Fatal("five slow seconds in a row must step down")
	}
	for i := 0; i < 5; i++ {
		if d.report(slow, now.Add(30*time.Second)) {
			t.Fatal("a second step within a minute")
		}
	}
	// Still slow all along: the next step comes as soon as the minute is up.
	if !d.report(slow, now.Add(61*time.Second)) {
		t.Fatal("no step after a minute")
	}
	// No report, a stalled stream or no decode time: never a step.
	for _, v := range []*viewReport{nil, {Shown: 5, DecodeMs: 80}, {Shown: 60}} {
		for i := 0; i < 6; i++ {
			if d.report(v, now.Add(5*time.Minute)) {
				t.Fatalf("stepped on %+v", v)
			}
		}
	}
}
