package main

import (
	"bytes"
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
	rtc "github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

func pkt(seq uint16, ts uint32, marker bool, payload ...byte) *rtp.Packet {
	return &rtp.Packet{Header: rtp.Header{SequenceNumber: seq, Timestamp: ts, Marker: marker}, Payload: payload}
}

func TestRTPAssemblerOrderAndGaps(t *testing.T) {
	a := newFrameAssembler()
	now := time.Now()
	// Mid-frame start: ignored up to the first marker.
	if f := a.push(pkt(10, 0, false, 1), now); f != nil {
		t.Fatal("frame before marker")
	}
	a.push(pkt(11, 0, true, 1), now)
	// Frame 12..14 arrives out of order.
	if f := a.push(pkt(13, 1, false, 0x41), now); len(f) != 0 {
		t.Fatal("incomplete frame returned")
	}
	if f := a.push(pkt(14, 1, true, 0x41), now); len(f) != 0 {
		t.Fatal("frame with a hole returned")
	}
	f := a.push(pkt(12, 1, false, 0x41), now)
	if len(f) != 1 || len(f[0]) != 3 || f[0][0].SequenceNumber != 12 || f[0][2].SequenceNumber != 14 {
		t.Fatalf("reordered frame: %v", f)
	}
	if a.takeLoss() {
		t.Fatal("loss without loss")
	}
	// Packet 15 is lost; 16 ends that frame, 17 is the next whole frame.
	a.push(pkt(16, 2, true, 0x41), now)
	if f := a.push(pkt(17, 3, true, 0x41), now.Add(20*time.Millisecond)); len(f) != 0 {
		t.Fatal("frame passed a gap before the wait")
	}
	// A retransmission inside the wait repairs the gap.
	f = a.push(pkt(15, 2, false, 0x41), now.Add(40*time.Millisecond))
	if len(f) != 2 || a.takeLoss() {
		t.Fatalf("repaired frames: %d", len(f))
	}
	// Now 18 is lost for good: after the wait the frame is skipped.
	a.push(pkt(19, 4, true, 0x41), now)
	a.push(pkt(20, 5, true, 0x41), now)
	f = a.push(pkt(21, 6, true, 0x41), now.Add(rtpLossWait+time.Millisecond))
	if len(f) != 2 || f[0][0].SequenceNumber != 20 || !a.takeLoss() {
		t.Fatalf("skip: %v", f)
	}
	// Late copy of a skipped packet is ignored.
	if f := a.push(pkt(18, 4, false, 0x41), now); f != nil {
		t.Fatal("late packet")
	}
}

func TestRTPAssemblerWrap(t *testing.T) {
	a := newFrameAssembler()
	now := time.Now()
	a.push(pkt(65533, 0, true, 1), now)
	a.push(pkt(65534, 1, false, 1), now)
	a.push(pkt(65535, 1, false, 1), now)
	f := a.push(pkt(0, 1, true, 1), now)
	if len(f) != 1 || len(f[0]) != 3 {
		t.Fatalf("wrap: %v", f)
	}
}

func TestRTPSinkWaitsForKeyframe(t *testing.T) {
	st := &rtpStats{}
	s := &h264Sink{waitKey: true, stats: st}
	p := pkt(1, 0, true, 0x41, 1, 2)
	if d, need := s.frame([]*rtp.Packet{p}, false); d != nil || !need {
		t.Fatal("P frame before IDR")
	}
	// STAP-A with AUD, SPS, IDR.
	stap := []byte{24, 0, 2, 9, 0xf0, 0, 2, 0x67, 1, 0, 3, 0x65, 8, 9}
	d, need := s.frame([]*rtp.Packet{pkt(2, 1, true, stap...)}, false)
	want := []byte{0, 0, 0, 1, 0x67, 1, 0, 0, 0, 1, 0x65, 8, 9, 0, 0, 0, 1, 9, 0xf0}
	if need || !bytes.Equal(d, want) {
		t.Fatalf("IDR frame: % x", d)
	}
	if d, _ := s.frame([]*rtp.Packet{p}, false); d == nil {
		t.Fatal("P frame after IDR")
	}
	if d, need := s.frame([]*rtp.Packet{p}, true); d != nil || !need {
		t.Fatal("P frame after loss")
	}
	if st.frames.Load() != 2 || st.skipped.Load() != 2 || !st.waiting.Load() {
		t.Fatalf("stats %d %d", st.frames.Load(), st.skipped.Load())
	}
}

// 11.9: H.265 frames: aggregation and fragmentation units, AUDs dropped, a
// keyframe (IRAP) found, the H.265 AUD appended.
func TestRTPSinkHEVC(t *testing.T) {
	st := &rtpStats{}
	s := &h264Sink{waitKey: true, stats: st, codec: codecHEVC}
	trail := pkt(1, 0, true, 2, 1, 7, 8)
	if d, need := s.frame([]*rtp.Packet{trail}, false); d != nil || !need {
		t.Fatal("P frame before IDR")
	}
	// AP (type 48) with AUD and VPS, then IDR_W_RADL in two FUs (type 49).
	ap := []byte{0x60, 1, 0, 3, 0x46, 1, 0x50, 0, 3, 0x40, 1, 0xc}
	fu1 := []byte{0x62, 1, 0x80 | 19, 0xaa, 0xbb}
	fu2 := []byte{0x62, 1, 0x40 | 19, 0xcc}
	d, need := s.frame([]*rtp.Packet{pkt(2, 1, false, ap...), pkt(3, 1, false, fu1...), pkt(4, 1, true, fu2...)}, false)
	want := []byte{0, 0, 0, 1, 0x40, 1, 0xc, 0, 0, 0, 1, 0x26, 1, 0xaa, 0xbb, 0xcc, 0, 0, 0, 1, 0x46, 1, 0x50}
	if need || !bytes.Equal(d, want) {
		t.Fatalf("IDR frame: % x", d)
	}
	if d, _ := s.frame([]*rtp.Packet{trail}, false); d == nil || !bytes.HasSuffix(d, hevcAUD) {
		t.Fatal("P frame after IDR")
	}
	if codecOfMime("video/H265") != codecHEVC || codecOfMime("video/h264") != codecH264 || codecOfMime("video/VP8") != "" {
		t.Fatal("codecOfMime")
	}
	if a := playerArgs8("gpu", 0, codecHEVC); a[1] != "hevc" || playerArgs8("cpu", 0, "")[1] != "h264" {
		t.Fatal("playerArgs8", a)
	}
}

func TestSplitNAL(t *testing.T) {
	n := splitNAL([]byte{0, 0, 0, 1, 0x67, 5, 0, 0, 1, 0x68, 0, 0, 0, 1, 0x65, 1})
	if len(n) != 3 || n[0][0] != 0x67 || len(n[0]) != 2 || n[1][0] != 0x68 || len(n[1]) != 1 || n[2][0] != 0x65 {
		t.Fatalf("% x", n)
	}
}

// accessUnits splits an Annex-B stream written with AUDs into access units.
func accessUnits(b []byte) [][]byte {
	var out [][]byte
	var cur []byte
	for _, n := range splitNAL(b) {
		if n[0]&0x1f == 9 && len(cur) > 0 {
			out = append(out, cur)
			cur = nil
		}
		cur = append(cur, 0, 0, 0, 1)
		cur = append(cur, n...)
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

type lockedBuffer struct {
	sync.Mutex
	bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.Lock()
	defer b.Unlock()
	return b.Buffer.Write(p)
}

// TestRTPGuestLoopback sends H.264 through a real Pion pair and checks that
// the guest writes every frame. VT_RTP_H264 may name a real stream written
// with AUDs (x264 aud=1); VT_RTP_OUT then receives the guest's output.
func TestRTPGuestLoopback(t *testing.T) {
	var units [][]byte
	if f := os.Getenv("VT_RTP_H264"); f != "" {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		units = accessUnits(data)
	} else {
		big := make([]byte, 5000) // spans several FU-A packets
		for i := range big {
			big[i] = byte(i%250 + 1)
		}
		units = append(units, append([]byte{0, 0, 0, 1, 0x67, 0x42, 0, 0x1f, 0, 0, 0, 1, 0x68, 0xce, 0, 0, 0, 1, 0x65}, big...))
		for i := 0; i < 59; i++ {
			units = append(units, []byte{0, 0, 0, 1, 0x41, byte(i), 2, 3})
		}
	}
	rtpLoopback(t, codecH264, units)
}

// TestRTPGuestLoopbackHEVC (11.9): the same with H.265: parameter sets in an
// aggregation packet, a keyframe in fragmentation units, the guest closes
// every frame with an H.265 AUD.
func TestRTPGuestLoopbackHEVC(t *testing.T) {
	if f := os.Getenv("VT_RTP_H265"); f != "" { // a real stream with AUDs (x265 aud=1)
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var units [][]byte
		var cur []byte
		for _, n := range splitNAL(data) {
			if n[0]>>1&0x3f == 35 && len(cur) > 0 {
				units, cur = append(units, cur), nil
			}
			cur = append(append(cur, 0, 0, 0, 1), n...)
		}
		rtpLoopback(t, codecHEVC, append(units, cur))
		return
	}
	big := make([]byte, 5000)
	for i := range big {
		big[i] = byte(i%250 + 1)
	}
	units := [][]byte{append([]byte{0, 0, 0, 1, 0x40, 1, 0xc, 0, 0, 0, 1, 0x42, 1, 1, 0, 0, 0, 1, 0x44, 1, 0xc1, 0, 0, 0, 1, 0x26, 1}, big...)}
	for i := 0; i < 59; i++ {
		units = append(units, []byte{0, 0, 0, 1, 2, 1, byte(i), 2, 3})
	}
	rtpLoopback(t, codecHEVC, units)
}

func rtpLoopback(t *testing.T, codec string, units [][]byte) {
	aud, kind := audNAL, func(n []byte) int { return int(n[0] & 0x1f) }
	audType := 9
	if codec == codecHEVC {
		aud, kind, audType = hevcAUD, func(n []byte) int { return int(n[0] >> 1 & 0x3f) }, 35
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	me := &rtc.MediaEngine{}
	if err := me.RegisterCodec(rtc.RTPCodecParameters{RTPCodecCapability: rtpCapability(codec), PayloadType: 105}, rtc.RTPCodecTypeVideo); err != nil {
		t.Fatal(err)
	}
	ir := &interceptor.Registry{}
	if err := rtc.ConfigureNack(me, ir); err != nil {
		t.Fatal(err)
	}
	// 10.1: the owner stamps its own time on each frame (hostext.go)
	stamp := &hostStamper{}
	if err := registerHostExt(me); err != nil {
		t.Fatal(err)
	}
	ir.Add(stamp)
	se := rtc.SettingEngine{}
	se.SetIncludeLoopbackCandidate(true)
	owner, err := rtc.NewAPI(rtc.WithMediaEngine(me), rtc.WithInterceptorRegistry(ir), rtc.WithSettingEngine(se)).NewPeerConnection(rtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	track, err := rtc.NewTrackLocalStaticSample(rtpCapability(codec), "render", "veyra")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := owner.AddTransceiverFromTrack(track, rtc.RTPTransceiverInit{Direction: rtc.RTPTransceiverDirectionSendonly})
	if err != nil {
		t.Fatal(err)
	}
	keyAsked := make(chan struct{}, 16)
	go func() {
		for {
			pkts, _, err := tr.Sender().ReadRTCP()
			if err != nil {
				return
			}
			for range pkts {
				select {
				case keyAsked <- struct{}{}:
				default:
				}
			}
		}
	}()
	guest, err := rtpGuestWithConfig(true, false, mediaConfig(true, nil))
	if err != nil {
		t.Fatal(err)
	}
	defer guest.Close()
	out := &lockedBuffer{}
	stats := &rtpStats{}
	done := make(chan error, 1)
	guest.OnTrack(func(tr *rtc.TrackRemote, rr *rtc.RTPReceiver) {
		stats.hostID.Store(hostExtID(rr))
		done <- pumpRTP(ctx, tr, out, func() { sendPLI(guest, tr) }, stats, nil)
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
	// The guest starts after the first marker, so the IDR comes twice: the
	// first may be cut, the second must arrive whole.
	send := append([][]byte{units[0]}, units...)
	// 13.1: a start probe (bwe.go) goes first: padding the guest skips.
	if err := track.GeneratePadding(40); err != nil {
		t.Fatal(err)
	}
	stamp.set(4500)
	for _, u := range send {
		if err := track.WriteSample(media.Sample{Data: u, Duration: time.Second / 60}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(4 * time.Millisecond)
	}
	want := len(units)
	for stats.frames.Load() < uint64(want) {
		select {
		case <-ctx.Done():
			t.Fatalf("frames %d of %d, skipped %d", stats.frames.Load(), want, stats.skipped.Load())
		case err := <-done:
			t.Fatalf("pump ended: %v", err)
		case <-time.After(20 * time.Millisecond):
		}
	}
	time.Sleep(100 * time.Millisecond)
	out.Lock()
	got := append([]byte(nil), out.Bytes()...)
	out.Unlock()
	if n := uint64(len(got)); n != stats.bytes.Load() {
		t.Fatalf("bytes %d vs %d", n, stats.bytes.Load())
	}
	// Every frame ends with an AUD and carries no other AUD.
	frames := bytes.Split(got, aud)
	if len(frames) < want+1 || len(frames[len(frames)-1]) != 0 {
		t.Fatalf("frames in output %d", len(frames)-1)
	}
	last := frames[len(frames)-1-want:]
	for i, u := range units {
		var clean []byte
		for _, n := range splitNAL(u) {
			if kind(n) != audType {
				clean = append(clean, 0, 0, 0, 1)
				clean = append(clean, n...)
			}
		}
		if !bytes.Equal(last[i], clean) {
			t.Fatalf("frame %d differs: %d vs %d bytes", i, len(last[i]), len(clean))
		}
	}
	if o := os.Getenv("VT_RTP_OUT"); o != "" {
		os.WriteFile(o, got, 0o644)
	}
	if stats.hostID.Load() == 0 {
		t.Fatal("owner-time extension not negotiated")
	}
	if owner, spread, ok := stats.timing.p50(); owner != 4.5 || !ok || spread < 0 {
		t.Fatalf("timing owner %v spread %v %v", owner, spread, ok)
	}
	t.Logf("frames %d skipped %d PLI %d bytes %d", stats.frames.Load(), stats.skipped.Load(), stats.plis.Load(), len(got))
}

// 11.0: the gap wait follows the RTT within the profile's bounds.
func TestLossWait(t *testing.T) {
	ms := time.Millisecond
	cases := []struct {
		rtt     time.Duration
		profile string
		want    time.Duration
	}{
		{0, "", rtpLossWait},
		{1 * ms, "", 30 * ms},
		{20 * ms, "", 70 * ms},
		{40 * ms, "", 115 * ms},
		{80 * ms, "", 150 * ms},
		{200 * ms, "", 150 * ms},
		{60 * ms, "latency", 60 * ms},
		{200 * ms, "weak", 200 * ms},
	}
	for _, c := range cases {
		if got := lossWait(c.rtt, c.profile); got != c.want {
			t.Errorf("lossWait(%v, %q) = %v, want %v", c.rtt, c.profile, got, c.want)
		}
	}
	// a gap counts once; a gap given up after the wait is counted as skipped
	st := &rtpStats{}
	a := newFrameAssembler()
	a.stats, a.wait = st, 30*ms
	now := time.Now()
	a.push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 1, Marker: true}}, now)
	a.push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 3}}, now)
	a.push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 4, Marker: true}}, now.Add(10*ms))
	if st.gaps.Load() != 1 || st.gapSkips.Load() != 0 {
		t.Fatal("one gap waiting", st.gaps.Load(), st.gapSkips.Load())
	}
	out := a.push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 5}}, now.Add(40*ms))
	if st.gapSkips.Load() != 1 || len(out) != 0 || !a.takeLoss() {
		t.Fatal("the gap is given up after the wait", st.gapSkips.Load(), len(out))
	}
}

// 13.2: several broken frames in a row go together once their gaps are old, and
// a frame that is only still arriving is not a gap.
func TestAssemblerDropsBrokenRun(t *testing.T) {
	const ms = time.Millisecond
	st := &rtpStats{}
	a := newFrameAssembler()
	a.stats, a.wait = st, 60*ms
	now := time.Now()
	push := func(seq uint16, marker bool, at time.Duration) [][]*rtp.Packet {
		return a.push(&rtp.Packet{Header: rtp.Header{SequenceNumber: seq, Marker: marker}}, now.Add(at))
	}
	push(1, true, 0)
	push(2, false, 0)
	push(3, false, 80*ms) // a slow frame, nothing missing
	if st.gaps.Load() != 0 {
		t.Fatal("a frame still arriving counted as a gap")
	}
	if len(push(4, true, 90*ms)) != 1 {
		t.Fatal("the slow frame is whole")
	}
	// frames 5-6, 7-8, 9-10 each lose their first packet, 17 ms apart
	push(6, true, 100*ms)
	push(8, true, 117*ms)
	push(10, true, 134*ms)
	if out := push(11, true, 200*ms); len(out) != 1 || out[0][0].SequenceNumber != 11 || st.gapSkips.Load() != 3 {
		t.Fatal("broken frames left waiting one by one", len(out), st.gapSkips.Load())
	}
	// a gap is as old as the packet after it, not as the frame it is in
	push(12, false, 210*ms)
	push(14, true, 265*ms)
	push(13, false, 290*ms)
	if st.gapSkips.Load() != 3 || a.next != 15 {
		t.Fatal("a resend 25 ms after the gap came too late?", st.gapSkips.Load(), a.next)
	}
}

// TestProfiles (11.0): only known profiles pass, and owner-set carries them.
func TestProfiles(t *testing.T) {
	for _, p := range []string{"latency", "balanced", "quality", "weak", "custom"} {
		if validProfile(p) != p {
			t.Fatalf("%s rejected", p)
		}
		if v := videoChoice(ownerCommand{Profile: p}); v.Profile != p {
			t.Fatalf("videoChoice dropped %s", p)
		}
	}
	for _, p := range []string{"", "fast", "LATENCY", "weak "} {
		if validProfile(p) != "" {
			t.Fatalf("%q accepted", p)
		}
	}
	if lossWait(10*time.Millisecond, "latency") > 60*time.Millisecond || lossWait(400*time.Millisecond, "weak") > 200*time.Millisecond {
		t.Fatal("profile caps")
	}
}

// TestJitterAndPath (11.0): steady frames have no jitter, uneven ones do;
// the route name follows the selected ICE pair.
func TestJitterAndPath(t *testing.T) {
	var m jitterMeter
	t0 := time.Unix(100, 0)
	var j time.Duration
	for i := 0; i < 60; i++ {
		at := t0.Add(time.Duration(i) * 16667 * time.Microsecond)
		j = m.add(at, uint32(i*1500))
		m.add(at.Add(time.Millisecond), uint32(i*1500)) // same frame: ignored
	}
	if j > time.Millisecond {
		t.Fatalf("steady stream jitter %v", j)
	}
	var u jitterMeter
	for i := 0; i < 200; i++ {
		late := time.Duration(i%2) * 8 * time.Millisecond
		j = u.add(t0.Add(time.Duration(i)*16667*time.Microsecond+late), uint32(i*1500))
	}
	if j < 4*time.Millisecond || j > 9*time.Millisecond {
		t.Fatalf("uneven stream jitter %v", j)
	}
	host, srflx, relay := rtc.ICECandidateTypeHost, rtc.ICECandidateTypeSrflx, rtc.ICECandidateTypeRelay
	cases := []struct {
		lt   rtc.ICECandidateType
		la   string
		rt   rtc.ICECandidateType
		ra   string
		want string
	}{
		{host, "192.168.1.5", host, "192.168.1.9", "lan"},
		{host, "10.0.0.2", relay, "203.0.113.7", "turn"},
		{relay, "203.0.113.7", srflx, "198.51.100.2", "turn"},
		{srflx, "198.51.100.1", srflx, "198.51.100.2", "p2p"},
		{host, "192.168.1.5", host, "198.51.100.2", "p2p"},
		{host, "100.101.7.3", host, "100.88.12.40", "tailscale"},
		{rtc.ICECandidateTypePrflx, "fd7a:115c:a1e0::12", host, "fd7a:115c:a1e0::9", "tailscale"},
		{host, "100.101.7.3", srflx, "198.51.100.2", "p2p"},
	}
	for _, c := range cases {
		if got := pathOf(c.lt, c.la, c.rt, c.ra); got != c.want {
			t.Fatalf("%v %s → %v %s: %s, want %s", c.lt, c.la, c.rt, c.ra, got, c.want)
		}
	}
	if icePath(nil) != "" {
		t.Fatal("nil pc")
	}
}
