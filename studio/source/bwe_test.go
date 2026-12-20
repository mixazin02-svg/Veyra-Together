// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"testing"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/logging"
	"github.com/pion/rtcp"
	"github.com/pion/transport/v5/vnet"
	rtc "github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

// bweRun feeds w with synthetic TWCC: 1200-byte packets sent at send Mbit/s
// for d through a link of link Mbit/s (0 = unlimited) with 20 ms delay,
// dropping every lossEvery-th packet (0 = none), feedback every 100 ms.
func bweRun(w *bweWatch, start time.Time, d time.Duration, send, link float64, lossEvery int) time.Time {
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
		if link > 0 {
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
	if f.fast(16, true, now) || f.fast(10, false, now) {
		t.Fatal("fast on a mild or old fall")
	}
	if !f.fast(10, true, now) || f.rate != 9 {
		t.Fatal("fast", f.rate)
	}
	if f.fast(4, true, now.Add(500*time.Millisecond)) {
		t.Fatal("twice within a second")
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

// bweVnet streams 20 Mbit/s for up to d through a virtual path with 15 ms
// delay and, when linkBits > 0, a bottleneck of linkBits with a 120 KB
// buffer. It returns the first estimate at or below stop (0 if none), the
// last estimate and the time it took.
func bweVnet(t *testing.T, linkBits int, d time.Duration, stop int) (int, int, time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	wan, err := vnet.NewRouter(&vnet.RouterConfig{CIDR: "10.0.0.0/24", MinDelay: 15 * time.Millisecond, LoggerFactory: logging.NewDefaultLoggerFactory()})
	if err != nil {
		t.Fatal(err)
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
	if linkBits > 0 {
		// The friend's downlink with a 120 KB buffer.
		link, err := vnet.NewQueue(guestNet, vnet.NewTBFQueue(linkBits, 16_000, 120_000))
		if err != nil {
			t.Fatal(err)
		}
		defer link.Close()
		if err := wan.AddNet(link); err != nil {
			t.Fatal(err)
		}
	} else if err := wan.AddNet(guestNet); err != nil {
		t.Fatal(err)
	}
	if err := wan.Start(); err != nil {
		t.Fatal(err)
	}
	defer wan.Stop()

	me := &rtc.MediaEngine{}
	if err := me.RegisterCodec(rtc.RTPCodecParameters{RTPCodecCapability: rtpCapability(codecH264), PayloadType: 105}, rtc.RTPCodecTypeVideo); err != nil {
		t.Fatal(err)
	}
	ir := &interceptor.Registry{}
	if err := rtc.ConfigureNack(me, ir); err != nil {
		t.Fatal(err)
	}
	if err := rtc.ConfigureRTCPReports(ir); err != nil {
		t.Fatal(err)
	}
	bwe := newBWE(20)
	if err := bwe.register(me, ir); err != nil {
		t.Fatal(err)
	}
	pace := newPacer()
	pace.setTarget(20, "p2p", false)
	ir.Add(pace)
	se := rtc.SettingEngine{}
	se.SetNet(ownerNet)
	se.SetNetworkTypes([]rtc.NetworkType{rtc.NetworkTypeUDP4})
	owner, err := rtc.NewAPI(rtc.WithMediaEngine(me), rtc.WithInterceptorRegistry(ir), rtc.WithSettingEngine(se)).NewPeerConnection(rtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	track, err := rtc.NewTrackLocalStaticSample(rtpCapability(codecH264), "render", "veyra")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := owner.AddTransceiverFromTrack(track, rtc.RTPTransceiverInit{Direction: rtc.RTPTransceiverDirectionSendonly})
	if err != nil {
		t.Fatal(err)
	}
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
			}
		}
	}()

	rtpGuestSettings = func(se *rtc.SettingEngine) {
		se.SetNet(guestNet)
		se.SetNetworkTypes([]rtc.NetworkType{rtc.NetworkTypeUDP4})
	}
	defer func() { rtpGuestSettings = nil }()
	guest, err := rtpGuestWithConfig(false, rtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	defer guest.Close()
	guest.OnTrack(func(tr *rtc.TrackRemote, _ *rtc.RTPReceiver) {
		buf := make([]byte, 1500)
		for {
			if _, _, err := tr.Read(buf); err != nil {
				return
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
