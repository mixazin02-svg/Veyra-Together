// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"fmt"
	"io"
	"math/rand"
	"sync"
	"testing"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/logging"
	"github.com/pion/rtcp"
	"github.com/pion/rtp"
	"github.com/pion/transport/v5/vnet"
	rtc "github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

// bweRun feeds w with synthetic TWCC: 1200-byte packets sent at send Mbit/s
// for d through a link of link Mbit/s (0 = unlimited) with 20 ms delay,
// dropping every lossEvery-th packet (0 = none), feedback every 100 ms.
func bweRun(w *bweWatch, start time.Time, d time.Duration, send, link float64, lossEvery int) time.Time {
	return bweRunLink(w, start, d, send, func(time.Duration) float64 { return link }, lossEvery)
}

// bweRunLink is bweRun over a link that changes with time.
func bweRunLink(w *bweWatch, start time.Time, d time.Duration, send float64, linkAt func(time.Duration) float64, lossEvery int) time.Time {
	const size = 1200
	gap := time.Duration(size * 8 / send * 1000) // ns per packet at send Mbit/s
	var seq uint16
	var lastArrival int64 // µs
	type rx struct {
		seq     uint16
		arrival int64
		lost    bool
	}
	var batch []rx
	flush := func(now time.Time) {
		if len(batch) == 0 {
			return
		}
		fb := &rtcp.TransportLayerCC{BaseSequenceNumber: batch[0].seq, PacketStatusCount: uint16(len(batch))}
		first := int64(-1)
		for _, r := range batch {
			if !r.lost && first < 0 {
				first = r.arrival
			}
		}
		ref := max(0, first) / 64000
		fb.ReferenceTime = uint32(ref)
		at := ref * 64000
		for _, r := range batch {
			sym := uint16(rtcp.TypeTCCPacketNotReceived)
			if !r.lost {
				sym = rtcp.TypeTCCPacketReceivedSmallDelta
				fb.RecvDeltas = append(fb.RecvDeltas, &rtcp.RecvDelta{Type: sym, Delta: r.arrival - at})
				at = r.arrival
			}
			fb.PacketChunks = append(fb.PacketChunks, &rtcp.RunLengthChunk{PacketStatusSymbol: sym, RunLength: 1})
		}
		w.feedback(fb, now)
		batch = batch[:0]
	}
	base := start.UnixNano()
	nextFeedback := start.Add(100 * time.Millisecond)
	now := start
	for i := 0; now.Sub(start) < d; i++ {
		now = start.Add(time.Duration(i) * gap)
		for !now.Before(nextFeedback) {
			flush(nextFeedback)
			nextFeedback = nextFeedback.Add(100 * time.Millisecond)
		}
		w.sent[seq] = bweSent{at: now.UnixNano(), size: size}
		arrival := (now.UnixNano()-base)/1000 + 20_000
		if link := linkAt(now.Sub(start)); link > 0 {
			arrival = max(arrival, lastArrival+int64(size*8/link))
		}
		lost := lossEvery > 0 && i%lossEvery == 0
		if !lost {
			lastArrival = arrival
		}
		batch = append(batch, rx{seq: seq, arrival: arrival + 64000*100, lost: lost})
		seq++
	}
	flush(now)
	return now
}

func TestBWEWatch(t *testing.T) {
	now := time.Now()
	w := newBWE(10)
	if b, _, _ := w.take(now); b != 0 {
		t.Fatal("an estimate without TWCC feedback (a friend before 13.1)")
	}
	// A clean wide path at 10 Mbit/s: the estimate must not fall.
	end := bweRun(w, now, 3*time.Second, 10, 0, 0)
	if b, fell, _ := w.take(end); b < 10 || fell {
		t.Fatal("a false alarm on a clean path", b, fell)
	}
	// A clean path sending little (a quiet scene): no fall either.
	q := newBWE(20)
	end = bweRun(q, now, 3*time.Second, 2, 0, 0)
	if b, fell, _ := q.take(end); b < 20 || fell {
		t.Fatal("a quiet scene pulled the estimate down", b, fell)
	}
	// 20 Mbit/s into an 8 Mbit/s link: the queue grows, the estimate falls.
	s := newBWE(20)
	end = bweRun(s, now, time.Second, 20, 8, 0)
	b, fell, _ := s.take(end)
	if b > 9 || !fell {
		t.Fatal("no fall on a bottleneck", b, fell)
	}
	t.Logf("bottleneck estimate %d Mbit/s", b)
	// Heavy loss without a queue lowers it too.
	l := newBWE(20)
	end = bweRun(l, now, 3*time.Second, 20, 0, 5)
	if b, _, _ := l.take(end); b >= 20 {
		t.Fatal("no fall on 20% loss", b)
	}
	if _, fell, _ := s.take(end.Add(2 * time.Second)); fell {
		t.Fatal("a fall counts only for a moment")
	}
	if b, _, _ := s.take(end.Add(5 * time.Second)); b != 0 {
		t.Fatal("stale feedback must not count")
	}
	if b, _, _ := (*bweWatch)(nil).take(end); b != 0 {
		t.Fatal("nil")
	}
}

// 13.1: the estimate lowers the rate before the receiver reports show loss,
// and keeps it from climbing past the path.
// TestBWEQuietHiccup (14.1): a scene sends 4 Mbit/s where 12 are allowed and
// the Wi-Fi stalls for a moment. Two real PCs went from 12 to 3 Mbit/s that
// way. A path that really gets narrow must still be followed.
func TestBWEQuietHiccup(t *testing.T) {
	now := time.Now()
	w := newBWE(12)
	end := bweRunLink(w, now, 4*time.Second, 4, func(at time.Duration) float64 {
		if at > 2*time.Second && at < 2300*time.Millisecond {
			return 1.5
		}
		return 0
	}, 0)
	b, _, tight := w.take(end)
	if !tight {
		t.Fatal("the stall went unnoticed: the test proves nothing")
	}
	if b < 8 {
		t.Fatal("one hiccup of a quiet stream took the estimate down to", b)
	}
	if s := w.sample(end); !s.light {
		t.Fatal("the fall came while little was sent")
	}
	n := newBWE(12)
	end = bweRunLink(n, now, 4*time.Second, 4, func(at time.Duration) float64 {
		if at > time.Second {
			return 2
		}
		return 0
	}, 0)
	if b, _, _ := n.take(end); b > 3 {
		t.Fatal("a path of 2 Mbit/s was not followed", b)
	}
}

func TestNetControlEstimate(t *testing.T) {
	now := time.Now()
	quiet := netSample{rtt: 20 * time.Millisecond}
	n := &netControl{rate: 20, limit: 30}
	// A falling estimate of 12 Mbit/s with a clean report: down to 12.
	s := quiet
	s.bwe, s.fell, s.tight = 12, true, true
	if !n.feedback(s, now) || n.rate != 12 {
		t.Fatal("squeezed", n.rate)
	}
	// A steady estimate at the rate: quiet reports do not climb past it.
	s.fell = false
	for i := 0; i < 20; i++ {
		if n.feedback(s, now.Add(time.Duration(i+1)*time.Second)) {
			t.Fatal("climbed past the estimate to", n.rate)
		}
	}
	// Room on the path: it climbs again.
	s.bwe = 30
	climbed := false
	for i := 0; i < 20 && !climbed; i++ {
		climbed = n.feedback(s, now.Add(time.Duration(30+i)*time.Second))
	}
	if !climbed || n.rate <= 12 {
		t.Fatal("no climb with room", n.rate)
	}
	// A quiet scene with no recent fall: the estimate cannot grow past what
	// is sent, so it must not hold the climb back.
	z := &netControl{rate: 10, limit: 20}
	idle := netSample{rtt: 20 * time.Millisecond, bwe: 10}
	climbed = false
	for i := 0; i < 15 && !climbed; i++ {
		climbed = z.feedback(idle, now.Add(time.Duration(i)*time.Second))
	}
	if !climbed {
		t.Fatal("an untested estimate held the climb back", z.rate)
	}
	// Without TWCC (bwe 0) the old rules apply unchanged.
	o := &netControl{rate: 10, limit: 20}
	for i := 0; i < 15; i++ {
		o.feedback(quiet, now.Add(time.Duration(i)*time.Second))
	}
	if o.rate <= 10 {
		t.Fatal("without TWCC the rate must still climb", o.rate)
	}
	// The fast path: a sharp fall acts at once, at most once a second.
	f := &netControl{rate: 20, limit: 20}
	if f.fast(netSample{bwe: 19, fell: true}, now) || f.fast(netSample{bwe: 10}, now) {
		t.Fatal("fast on a mild or old fall")
	}
	if !f.fast(netSample{bwe: 10, got: 12, fell: true}, now) || f.rate != 9 {
		t.Fatal("fast", f.rate)
	}
	if f.fast(netSample{bwe: 4, got: 5, fell: true}, now.Add(400*time.Millisecond)) {
		t.Fatal("twice within a second")
	}
}

// 13.2: random loss keeps the rate while the friend's picture is whole; loss
// with congestion, right after a step up, or a tenth and more does not.
func TestNetControlRandomLoss(t *testing.T) {
	now := time.Now()
	s := netSample{rtt: 30 * time.Millisecond, bwe: 25, got: 20, loss: 10}
	n := &netControl{rate: 20, limit: 20}
	for range 30 {
		now = now.Add(time.Second)
		n.feedback(s, now)
	}
	if l, far := n.parity(s, now); n.rate != 20 || l != 10 || far {
		t.Fatal("random loss moved the rate or thinned the parity", n.rate, l, far)
	}
	// and it still climbs back after a cut
	n.rate, n.raisedAt = 10, time.Time{}
	for range 60 {
		now = now.Add(time.Second)
		n.feedback(s, now)
	}
	if n.rate != 20 {
		t.Fatal("random loss kept the rate down", n.rate)
	}
	now = now.Add(10 * time.Second)
	// frames still lost: down, but not below half the limit
	s.broken = true
	for range 60 {
		now = now.Add(time.Second)
		n.feedback(s, now)
	}
	if n.rate != 10 {
		t.Fatal("broken frames", n.rate)
	}
	// a tenth lost is not the radio
	s.loss = 40
	for range 4 {
		now = now.Add(time.Second)
		n.feedback(s, now)
	}
	if l, _ := n.parity(s, now); n.rate >= 10 || l != 0 {
		t.Fatal("heavy loss", n.rate, l)
	}
	// far away a resend is late: denser parity
	far := &netControl{rate: 20, limit: 20}
	q := netSample{rtt: 100 * time.Millisecond, bwe: 25, got: 20, loss: 5}
	far.feedback(q, now)
	if l, ok := far.parity(q, now); l != q.loss || !ok {
		t.Fatal("far", l, ok)
	}
}

// 13.2: after a cut the rate returns in quick steps up to the limit the path
// showed, and tries past it more and more rarely while that fails.
func TestNetControlClimb(t *testing.T) {
	now := time.Now()
	n := &netControl{rate: 20, limit: 20, bwe: 20}
	n.fast(netSample{bwe: 4, got: 5, fell: true}, now)
	if n.rate != 4 || n.ceil != 5 {
		t.Fatal("cut", n.rate, n.ceil)
	}
	// the path is back at once: how long until 18?
	run := func(path int) int {
		for i := 1; i < 200; i++ {
			now = now.Add(time.Second)
			s := netSample{rtt: 30 * time.Millisecond, bwe: n.rate * 3 / 2, got: n.rate, tight: true}
			if n.rate > path {
				n.fast(netSample{bwe: path * 85 / 100, got: path, fell: true}, now)
				continue
			}
			if n.ready(s, now) {
				n.feedback(s, now)
			}
			if n.rate >= 18 {
				return i
			}
		}
		return 0
	}
	if took := run(100); took == 0 || took > 45 {
		t.Fatal("recovery took", took)
	}
	// a path of 10 Mbit/s: count the tries past it in five minutes
	n = &netControl{rate: 20, limit: 20, bwe: 20}
	n.fast(netSample{bwe: 9, got: 10, fell: true}, now)
	past := 0
	for range 290 {
		now = now.Add(time.Second)
		if n.rate > 10 {
			past++
			n.fast(netSample{bwe: 9, got: 10, fell: true}, now)
			continue
		}
		s := netSample{rtt: 30 * time.Millisecond, bwe: 15, got: n.rate, tight: true}
		if n.ready(s, now) {
			n.feedback(s, now)
		}
	}
	if past == 0 || past > 9 {
		t.Fatal("tries past the path in five minutes:", past)
	}
}

// 13.2: a request repeated within a round trip, or for a packet of a frame
// long given up, is not answered.
func TestResendOnce(t *testing.T) {
	f := &padFilter{rtt: func() time.Duration { return 100 * time.Millisecond }}
	w := f.BindLocalStream(nil, interceptor.RTPWriterFunc(func(*rtp.Header, []byte, interceptor.Attributes) (int, error) { return 0, nil }))
	for seq := uint16(1); seq <= 3; seq++ {
		w.Write(&rtp.Header{SequenceNumber: seq}, []byte{1}, nil)
	}
	f.sent[3] -= int64(time.Second)
	ask := func() int {
		b := make([]byte, 1500)
		raw, _ := rtcp.Marshal([]rtcp.Packet{&rtcp.TransportLayerNack{Nacks: rtcp.NackPairsFromSequenceNumbers([]uint16{1, 2, 3})}})
		n := f.filter(b, copy(b, raw))
		if n == 0 {
			return 0
		}
		p, err := rtcp.Unmarshal(b[:n])
		if err != nil {
			t.Fatal(err)
		}
		got := 0
		for _, x := range p[0].(*rtcp.TransportLayerNack).Nacks {
			got += len(x.PacketList())
		}
		return got
	}
	if n := ask(); n != 2 {
		t.Fatal("first request", n)
	}
	if n := ask(); n != 0 {
		t.Fatal("repeated at once", n)
	}
	f.resent[1] -= int64(120 * time.Millisecond)
	if n := ask(); n != 1 {
		t.Fatal("a round trip later", n)
	}
}

// TestBWEBottleneck sends 20 Mbit/s through a virtual 8 Mbit/s link: the
// friend's TWCC feedback must bring the estimate well below 20.
func TestBWEBottleneck(t *testing.T) {
	if testing.Short() {
		t.Skip("a few seconds of virtual network")
	}
	low, b, took := bweVnet(t, 8_000_000, 6*time.Second, 14)
	t.Logf("estimate %d Mbit/s after %v (link 8, sent 20)", b, took)
	if low == 0 {
		t.Fatalf("the estimate never fell below 14 Mbit/s: %d", b)
	}
}

// TestBWECleanLink: 20 Mbit/s through a wide virtual link must not raise a
// false alarm (scheduling jitter of the virtual network included).
func TestBWECleanLink(t *testing.T) {
	if testing.Short() {
		t.Skip("a few seconds of virtual network")
	}
	low, b, _ := bweVnet(t, 0, 3*time.Second, 17)
	t.Logf("estimate %d Mbit/s on a clean link", b)
	if low != 0 {
		t.Fatalf("a false alarm: the estimate fell to %d on a clean link", low)
	}
}

// TestBWEProbe: the start probe through a virtual 8 Mbit/s link finds the
// path and starts below it; through a wide path it keeps the chosen rate.
func TestBWEProbe(t *testing.T) {
	if testing.Short() {
		t.Skip("virtual network")
	}
	for _, c := range []struct {
		link     int
		min, max int
	}{{8_000_000, 4, 8}, {0, 20, 20}} {
		bwe, track, done := bweLink(t, c.link)
		if !bwe.on() {
			done()
			t.Fatal("TWCC not negotiated")
		}
		got, lost := bwe.probe(context.Background(), track.GeneratePadding, 25)
		start := probeStart(20, got, lost)
		done()
		t.Logf("link %d: probe %.1f Mbit/s arrived, %.0f%% lost, start %d", c.link, got, lost*100, start)
		if start < c.min || start > c.max {
			t.Fatalf("link %d: start %d, want %d..%d", c.link, start, c.min, c.max)
		}
	}
}

func TestProbeStart(t *testing.T) {
	for _, c := range []struct {
		want      int
		got, lost float64
		start     int
	}{
		{20, 0, 0, 15},    // no answer: a careful start
		{45, 0, 0, 22},    //
		{10, 0, 0, 10},    //
		{45, 9, 1, 22},    // half an answer: what arrived says little
		{45, 28, 1, 23},   //
		{20, 24.5, 0, 20}, // carried the probe
		{20, 8, 0, 6},     // an 8 Mbit/s path
		{20, 8, 0.55, 6},  // the probe's own overflow
		{20, 2, 0, 3},     // never below 3
		{40, 29, 0, 40},   // the probe tops out at 30
		{45, 29, 0, 40},   // and says nothing about more than a third above
		{100, 29, 0, 80},  //
	} {
		if got := probeStart(c.want, c.got, c.lost); got != c.start {
			t.Errorf("probeStart(%d, %v, %v) = %d, want %d", c.want, c.got, c.lost, got, c.start)
		}
	}
}

// bweVnet streams 20 Mbit/s for up to d through a virtual path with 15 ms
// delay and, when linkBits > 0, a bottleneck of linkBits with a 120 KB
// buffer. It returns the first estimate at or below stop (0 if none), the
// last estimate and the time it took.
func bweVnet(t *testing.T, linkBits int, d time.Duration, stop int) (int, int, time.Duration) {
	bwe, track, done := bweLink(t, linkBits)
	defer done()
	// 20 Mbit/s at 60 frames a second: about 41 KB a frame.
	frame := make([]byte, 41_000)
	copy(frame, []byte{0, 0, 0, 1, 0x41})
	for i := 5; i < len(frame); i++ {
		frame[i] = byte(i%250 + 1)
	}
	start := time.Now()
	tick := time.NewTicker(time.Second / 60)
	defer tick.Stop()
	low := 0
	for time.Since(start) < d && low == 0 {
		<-tick.C
		if err := track.WriteSample(media.Sample{Data: frame, Duration: time.Second / 60}); err != nil {
			t.Fatal(err)
		}
		if b, _, _ := bwe.take(time.Now()); b > 0 && b <= stop {
			low = b
		}
	}
	b, _, _ := bwe.take(time.Now())
	return low, b, time.Since(start).Round(100 * time.Millisecond)
}

// bweLink connects an owner and a 13.1 guest over a virtual path with 15 ms
// delay and, when linkBits > 0, a bottleneck of linkBits with a 120 KB
// buffer. It returns the owner's estimator and track and a cleanup.
func bweLink(t *testing.T, linkBits int) (*bweWatch, *rtc.TrackLocalStaticSample, func()) {
	l := newNetLink(t, netOpts{link: linkBits})
	return l.bwe, l.track, l.done
}

// netOpts describes a virtual path from the owner to the friend (13.1).
type netOpts struct {
	link      int                                                    // bottleneck, bit/s, with a 120 KB buffer; 0 = none
	delay     time.Duration                                          // one way; 0 = 15 ms
	loss      float64                                                // random loss owner → friend, 0..1
	noTWCC    bool                                                   // 13.3: a friend before 13.1
	burst     int                                                    // 13.3: every loss takes this many packets in a row
	jitter    time.Duration                                          // extra random delay per packet, up to
	buffer    int64                                                  // the bottleneck buffer, bytes; 0 = 120 KB
	legacy    bool                                                   // an owner before 13.1: no TWCC, no estimator
	friend133 bool                                                   // 13.4: a 13.3 friend: parity of groups, not of whole frames
	oldFriend bool                                                   // a 13.1 friend: SRTP window of 64, the owner's RTCP unread
	fps       int                                                    // 16.2: frames the game gives, for an encoder set to 60; 0 = 60
	limit     int                                                    // 16.2: the chosen bitrate, Mbit/s; 0 = 20
	fec       bool                                                   // 13.2: parity (fec.go), as with a real friend
	onTrack   func(tr *rtc.TrackRemote, pli func(), fec *fecDecoder) // 13.2: instead of onPacket
	onPacket  func(p *rtp.Packet, at time.Time)
}

type netLink struct {
	bwe   *bweWatch // nil when legacy
	track *rtc.TrackLocalStaticSample
	pace  *pacer
	rr    chan rtcp.ReceptionReport
	pli   chan struct{}
	fec   *fecEncoder
	link  *vnet.TBFQueue
	done  func()
}

func newNetLink(t *testing.T, o netOpts) *netLink {
	t.Helper()
	linkBits := o.link
	if o.delay == 0 {
		o.delay = 15 * time.Millisecond
	}
	var cleanup []func()
	done := func() {
		for i := len(cleanup) - 1; i >= 0; i-- {
			cleanup[i]()
		}
	}
	ok := false
	defer func() {
		if !ok {
			done()
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	cleanup = append(cleanup, func() { cancel() })
	wan, err := vnet.NewRouter(&vnet.RouterConfig{CIDR: "10.0.0.0/24", MinDelay: o.delay, MaxJitter: o.jitter, LoggerFactory: logging.NewDefaultLoggerFactory()})
	if err != nil {
		t.Fatal(err)
	}
	if o.loss > 0 {
		var mu sync.Mutex
		rnd := rand.New(rand.NewSource(7))
		tail := 0
		wan.AddChunkFilter(func(c vnet.Chunk) bool {
			if c.DestinationAddr().String()[:9] != "10.0.0.2:" {
				return true
			}
			mu.Lock()
			defer mu.Unlock()
			if tail > 0 {
				tail--
				return false
			}
			if rnd.Float64() >= o.loss {
				return true
			}
			tail = max(o.burst-1, 0)
			return false
		})
	}
	ownerNet, err := vnet.NewNet(&vnet.NetConfig{StaticIPs: []string{"10.0.0.1"}})
	if err != nil {
		t.Fatal(err)
	}
	guestNet, err := vnet.NewNet(&vnet.NetConfig{StaticIPs: []string{"10.0.0.2"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := wan.AddNet(ownerNet); err != nil {
		t.Fatal(err)
	}
	var tbf *vnet.TBFQueue
	if linkBits > 0 {
		// The friend's downlink with a 120 KB buffer.
		if o.buffer == 0 {
			o.buffer = 120_000
		}
		tbf = vnet.NewTBFQueue(linkBits, 16_000, o.buffer)
		link, err := vnet.NewQueue(guestNet, tbf)
		if err != nil {
			t.Fatal(err)
		}
		cleanup = append(cleanup, func() { link.Close() })
		if err := wan.AddNet(link); err != nil {
			t.Fatal(err)
		}
	} else if err := wan.AddNet(guestNet); err != nil {
		t.Fatal(err)
	}
	if err := wan.Start(); err != nil {
		t.Fatal(err)
	}
	cleanup = append(cleanup, func() { wan.Stop() })

	me := &rtc.MediaEngine{}
	if err := me.RegisterCodec(rtc.RTPCodecParameters{RTPCodecCapability: rtpCapability(codecH264), PayloadType: 105}, rtc.RTPCodecTypeVideo); err != nil {
		t.Fatal(err)
	}
	ir := &interceptor.Registry{}
	var bwe *bweWatch
	if !o.legacy {
		bwe = newBWE(20)
		ir.Add(&padFilter{rtt: bwe.roundTrip})
		if err := bwe.register(me, ir); err != nil {
			t.Fatal(err)
		}
	}
	if err := rtc.ConfigureNack(me, ir); err != nil {
		t.Fatal(err)
	}
	if err := rtc.ConfigureRTCPReports(ir); err != nil {
		t.Fatal(err)
	}
	pace := newPacer()
	pace.setTarget(20, "p2p", false)
	var fec *fecEncoder
	if o.fec {
		fec = newFECEncoder()
		strong := !o.oldFriend && !o.legacy && !o.noTWCC
		fec.protect(strong, strong && !o.friend133)
		ir.Add(fec)
	}
	ir.Add(pace)
	se := rtc.SettingEngine{}
	se.SetNet(ownerNet)
	se.SetSCTPMinCwnd(fecWindow)
	se.SetNetworkTypes([]rtc.NetworkType{rtc.NetworkTypeUDP4})
	owner, err := rtc.NewAPI(rtc.WithMediaEngine(me), rtc.WithInterceptorRegistry(ir), rtc.WithSettingEngine(se)).NewPeerConnection(rtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	cleanup = append(cleanup, func() { owner.Close() })
	track, err := rtc.NewTrackLocalStaticSample(rtpCapability(codecH264), "render", "veyra", fec.trackOptions()...)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := owner.AddTransceiverFromTrack(track, rtc.RTPTransceiverInit{Direction: rtc.RTPTransceiverDirectionSendonly})
	if err != nil {
		t.Fatal(err)
	}
	if fec != nil {
		if err := fec.attach(owner); err != nil {
			t.Fatal(err)
		}
	}
	rr := make(chan rtcp.ReceptionReport, 4)
	pli := make(chan struct{}, 1)
	go func() {
		for {
			pkts, _, err := tr.Sender().ReadRTCP()
			if err != nil {
				return
			}
			for _, p := range pkts {
				if fb, ok := p.(*rtcp.TransportLayerCC); ok {
					bwe.feedback(fb, time.Now())
				}
				if _, ok := p.(*rtcp.PictureLossIndication); ok {
					select {
					case pli <- struct{}{}:
					default:
					}
				}
				if r, ok := p.(*rtcp.ReceiverReport); ok && len(r.Reports) > 0 {
					select {
					case rr <- r.Reports[0]:
					default:
					}
				}
			}
		}
	}()

	rtpGuestSettings = func(se *rtc.SettingEngine) {
		se.SetNet(guestNet)
		if o.oldFriend || o.noTWCC {
			se.SetSRTPReplayProtectionWindow(64)
		}
		se.SetNetworkTypes([]rtc.NetworkType{rtc.NetworkTypeUDP4})
	}
	cleanup = append(cleanup, func() { rtpGuestSettings = nil })
	rtpGuestNoTWCC = o.noTWCC
	guest, err := rtpGuestWithConfig(false, false, rtc.Configuration{})
	rtpGuestNoTWCC = false
	if err != nil {
		t.Fatal(err)
	}
	cleanup = append(cleanup, func() { guest.Close() })
	var dec *fecDecoder
	if fec != nil {
		dec = newFECDecoder()
		dc, err := fecChannel(guest)
		if err != nil {
			t.Fatal(err)
		}
		dc.OnMessage(func(m rtc.DataChannelMessage) { dec.push(dec.parity(m.Data)) })
	}
	guest.OnTrack(func(tr *rtc.TrackRemote, rr *rtc.RTPReceiver) {
		if !o.oldFriend && !o.noTWCC {
			go drainRTCP(rr)
		}
		if o.onTrack != nil {
			o.onTrack(tr, func() {
				guest.WriteRTCP([]rtcp.Packet{&rtcp.PictureLossIndication{MediaSSRC: uint32(tr.SSRC())}})
			}, dec)
			return
		}
		for {
			p, _, err := tr.ReadRTP()
			if err != nil {
				return
			}
			if o.onPacket != nil {
				o.onPacket(p, time.Now())
			}
		}
	})
	offer, err := videoDescription(ctx, owner, true)
	if err != nil {
		t.Fatal(err)
	}
	if applyRTPOffer(guest, offer) != nil {
		t.Fatal("offer rejected")
	}
	answer, err := videoDescription(ctx, guest, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeAnswer, SDP: answer}); err != nil {
		t.Fatal(err)
	}
	for owner.ConnectionState() != rtc.PeerConnectionStateConnected {
		select {
		case <-ctx.Done():
			t.Fatal("not connected")
		case <-time.After(20 * time.Millisecond):
		}
	}
	ok = true
	return &netLink{bwe: bwe, track: track, pace: pace, rr: rr, pli: pli, fec: fec, link: tbf, done: done}
}

// TestPadFilter: NACKs for probe padding are dropped, media NACKs and other
// RTCP pass.
func TestPadFilter(t *testing.T) {
	f := &padFilter{}
	w := f.BindLocalStream(nil, interceptor.RTPWriterFunc(func(*rtp.Header, []byte, interceptor.Attributes) (int, error) { return 0, nil }))
	for seq := uint16(5); seq < 25; seq++ {
		h := &rtp.Header{SequenceNumber: seq}
		var payload []byte
		if seq >= 10 && seq < 20 {
			h.Padding, h.PaddingSize = true, 255
		} else {
			payload = []byte{1, 2, 3}
		}
		w.Write(h, payload, nil)
	}
	rr := &rtcp.ReceiverReport{SSRC: 1}
	nack := &rtcp.TransportLayerNack{MediaSSRC: 7, Nacks: rtcp.NackPairsFromSequenceNumbers([]uint16{8, 9, 12, 15, 20})}
	raw, _ := rtcp.Marshal([]rtcp.Packet{rr, nack})
	read := func(raw []byte) []rtcp.Packet {
		src := [][]byte{raw, raw}
		r := f.BindRTCPReader(interceptor.RTCPReaderFunc(func(b []byte, a interceptor.Attributes) (int, interceptor.Attributes, error) {
			if len(src) == 0 {
				return 0, nil, io.EOF
			}
			n := copy(b, src[0])
			src = src[1:]
			return n, a, nil
		}))
		b := make([]byte, 1500)
		n, _, err := r.Read(b, nil)
		if err != nil {
			t.Fatal(err)
		}
		pkts, err := rtcp.Unmarshal(b[:n])
		if err != nil {
			t.Fatal(err)
		}
		return pkts
	}
	pkts := read(raw)
	if len(pkts) != 2 {
		t.Fatal("packets", pkts)
	}
	var seqs []uint16
	for _, p := range pkts[1].(*rtcp.TransportLayerNack).Nacks {
		seqs = append(seqs, p.PacketList()...)
	}
	if fmt.Sprint(seqs) != "[8 9 20]" {
		t.Fatal("kept", seqs)
	}
	// A NACK only for padding disappears; the receiver report stays.
	raw, _ = rtcp.Marshal([]rtcp.Packet{rr, &rtcp.TransportLayerNack{MediaSSRC: 7, Nacks: rtcp.NackPairsFromSequenceNumbers([]uint16{11, 13})}})
	if pkts := read(raw); len(pkts) != 1 {
		t.Fatal("padding NACK kept", pkts)
	}
	// A lone NACK for padding: the reader moves on to the next packet.
	raw, _ = rtcp.Marshal([]rtcp.Packet{&rtcp.TransportLayerNack{MediaSSRC: 7, Nacks: rtcp.NackPairsFromSequenceNumbers([]uint16{11})}})
	f2 := f.BindRTCPReader(interceptor.RTCPReaderFunc(func() func([]byte, interceptor.Attributes) (int, interceptor.Attributes, error) {
		calls := 0
		rrRaw, _ := rtcp.Marshal([]rtcp.Packet{rr})
		return func(b []byte, a interceptor.Attributes) (int, interceptor.Attributes, error) {
			calls++
			if calls == 1 {
				return copy(b, raw), a, nil
			}
			return copy(b, rrRaw), a, nil
		}
	}()))
	b := make([]byte, 1500)
	n, _, err := f2.Read(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	if p, err := rtcp.Unmarshal(b[:n]); err != nil || len(p) != 1 {
		t.Fatal("next packet", p, err)
	}
}

// 13.2: a packet reported twice counts once, in the rate received and in the
// loss.
func TestBWECountsOnce(t *testing.T) {
	now := time.Now()
	w := newBWE(20)
	for i := range 100 {
		w.sent[i] = bweSent{at: now.Add(time.Duration(i) * time.Millisecond).UnixNano(), size: 1250}
	}
	report := func() {
		fb := &rtcp.TransportLayerCC{BaseSequenceNumber: 0, PacketStatusCount: 100, ReferenceTime: 1}
		for i := range 100 {
			sym := uint16(rtcp.TypeTCCPacketNotReceived)
			if i%10 != 0 {
				sym = rtcp.TypeTCCPacketReceivedSmallDelta
				fb.RecvDeltas = append(fb.RecvDeltas, &rtcp.RecvDelta{Type: sym, Delta: 1000})
			}
			fb.PacketChunks = append(fb.PacketChunks, &rtcp.RunLengthChunk{PacketStatusSymbol: sym, RunLength: 1})
		}
		w.feedback(fb, now.Add(120*time.Millisecond))
	}
	report()
	report()
	if len(w.recv) != 90 {
		t.Fatal("arrivals", len(w.recv))
	}
	if l := w.loss(0); l != 25 { // 10 of 100
		t.Fatal("loss", l)
	}
	if g := w.arriving(); g < 9 || g > 11 {
		t.Fatal("arriving", g)
	}
}

// 16.2: a second's stall must not be taken for a narrow path. steps is the
// link over time; the estimate has to be back at want within a few seconds.
func TestBWEStall(t *testing.T) {
	now := time.Now()
	stall := func(at time.Duration) float64 {
		if at > 8*time.Second && at < 9*time.Second {
			return 2
		}
		return 40
	}
	w := newBWE(20)
	end := bweRunLink(w, now, 8900*time.Millisecond, 16, stall, 0)
	low := w.sample(end)
	if low.bwe > 8 || low.heal < 13 || low.healed {
		t.Fatalf("in the stall: %+v", low)
	}
	// What the owner sends then follows the estimate; here it stays low, and
	// the estimate may still grow past it only as far as arrivals show.
	c := newBWE(20)
	bweRunLink(c, now, 7*time.Second, 16, func(time.Duration) float64 { return 40 }, 0)
	c.mu.Lock()
	c.est, c.lastDrop = 3e6, now.Add(7*time.Second)
	c.stalled(16e6, now.Add(7*time.Second))
	c.calmAt = now.Add(7 * time.Second)
	c.mu.Unlock()
	if s := c.sample(now.Add(7 * time.Second)); s.heal < 13 {
		t.Fatalf("no goal after a stall: %+v", s)
	}
	at := now.Add(7 * time.Second)
	est := 3.0
	for i := 0; i < 40 && est < 13; i++ { // 100 ms each, sending what the estimate allows
		at = at.Add(100 * time.Millisecond)
		c.mu.Lock()
		c.recv = append(c.recv[:0], bweRecv{at: 0, sent: 0, size: uint32(est * 1e6 / 8 / 5)}, bweRecv{at: 200_000, sent: 200e6})
		c.control(at)
		est = c.est / 1e6
		c.mu.Unlock()
	}
	if est < 13 {
		t.Fatal("four seconds after the stall the estimate is still", est)
	}
	// Two tries that fail: the path is narrow now, and no more tries.
	n := newBWE(20)
	n.steady, n.proof, n.est = 16e6, healProof, 3e6
	n.stalled(16e6, now)
	for i := range 2 {
		n.est = 3e6
		n.stalled(5e6, now.Add(time.Duration(i+1)*2*time.Second))
	}
	if n.goal != 0 || !n.blockedTo.After(now.Add(time.Minute)) {
		t.Fatal("still trying", n.goal, n.setbacks)
	}
	n.proof = healProof
	if n.stalled(16e6, now.Add(30*time.Second)); n.goal != 0 {
		t.Fatal("a try while blocked")
	}
	if n.stalled(16e6, now.Add(3*time.Minute)); n.goal == 0 {
		t.Fatal("blocked for good")
	}
}

// 16.2: the rate comes back in a few steps, led by the estimate.
func TestNetControlComeBack(t *testing.T) {
	now := time.Now()
	n := &netControl{rate: 4, limit: 32, ceil: 5, tries: 3, cutAt: now}
	at := func(ms int) time.Time { return now.Add(time.Duration(ms) * time.Millisecond) }
	if n.comeBack(netSample{bwe: 20, heal: 14, healed: true}, at(500)) {
		t.Fatal("too soon after the cut")
	}
	if n.comeBack(netSample{bwe: 20, heal: 14}, at(1500)) {
		t.Fatal("the stall is not over")
	}
	if n.comeBack(netSample{bwe: 5, heal: 14, healed: true}, at(1500)) {
		t.Fatal("the estimate allows nothing yet")
	}
	if !n.comeBack(netSample{bwe: 8, heal: 14, healed: true}, at(2000)) || n.rate != 7 || n.ceil != 0 || n.tries != 0 {
		t.Fatal("first step", n.rate, n.ceil)
	}
	if n.comeBack(netSample{bwe: 30, heal: 14, healed: true}, at(2300)) {
		t.Fatal("steps too close")
	}
	if !n.comeBack(netSample{bwe: 30, heal: 14, healed: true}, at(2700)) || n.rate != 14 {
		t.Fatal("the goal", n.rate)
	}
	if n.comeBack(netSample{bwe: 30, heal: 14, healed: true}, at(4000)) {
		t.Fatal("past the goal")
	}
}
