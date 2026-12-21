package main

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/interceptor/pkg/nack"
	"github.com/pion/rtcp"
	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
	rtc "github.com/pion/webrtc/v4"
)

// Native RTP for the guest (9.3.1): the owner keeps its RTP path (serveRTP,
// H.264 with NACK, PLI and adaptive bitrate). Instead of the browser's
// <video> element the guest bridge receives the track itself and hands raw
// H.264 Annex-B to VTPlay, which decodes and presents the newest frame.
//
// Frames are assembled on the RTP marker bit, not on the next frame's first
// packet, so a complete frame leaves at once. An access unit delimiter is
// appended after every frame: the decoder's H.264 parser closes the frame
// when it sees it instead of waiting for the next one. After any loss the
// sink waits for an IDR and asks the owner for one with PLI.

var audNAL = []byte{0, 0, 0, 1, 9, 0xf0}

// 11.9: H.265 (HEVC) as well. Its access unit delimiter is NAL type 35
// (header 0x46 0x01, pic_type 2: any slice type), and its keyframes are the
// IRAP pictures, types 16 to 21: NVENC sends IDR (19 or 20) on request.
var hevcAUD = []byte{0, 0, 0, 1, 0x46, 0x01, 0x50}

const (
	codecH264 = "h264"
	codecHEVC = "hevc"
	codecAV1  = "av1"
)

// codecOfMime names the codec of a negotiated track ("" for anything else).
func codecOfMime(mime string) string {
	switch strings.ToLower(mime) {
	case strings.ToLower(rtc.MimeTypeH264):
		return codecH264
	case strings.ToLower(rtc.MimeTypeAV1):
		return codecAV1
	case strings.ToLower(rtc.MimeTypeH265):
		return codecHEVC
	}
	return ""
}

// codecLabel is the name the screens use: H.264, H.265, AV1.
func codecLabel(codec string) string {
	switch codec {
	case codecH264:
		return "H.264"
	case codecHEVC:
		return "H.265"
	}
	return strings.ToUpper(codec)
}

// rtpCapability is the RTP format of a Native RTP video track.
func rtpCapability(codec string) rtc.RTPCodecCapability {
	if codec == codecAV1 {
		return rtc.RTPCodecCapability{MimeType: rtc.MimeTypeAV1, ClockRate: 90000, SDPFmtpLine: "profile=0", RTCPFeedback: []rtc.RTCPFeedback{{Type: "nack"}, {Type: "nack", Parameter: "pli"}}}
	}
	if codec == codecHEVC {
		return rtc.RTPCodecCapability{MimeType: rtc.MimeTypeH265, ClockRate: 90000, RTCPFeedback: []rtc.RTCPFeedback{{Type: "nack"}, {Type: "nack", Parameter: "pli"}}}
	}
	return h264Capability()
}

const (
	rtpLossWait   = 100 * time.Millisecond // time a gap may wait for NACK retransmission
	rtpMaxPending = 2048                   // packets held while a gap waits
	// 13.2: how far behind the newest packet a resent one is still accepted.
	// SRTP's own default is 64 packets: 30 ms at 20 Mbit/s, less than a NACK
	// needs to come back, so on faster streams resends arrived and were
	// thrown away as replays before anything here saw them.
	rtpReplayWindow = 2048
	pliEvery        = 300 * time.Millisecond
	nackEvery       = 10 * time.Millisecond // 13.2: was 20
)

func videoDescription(ctx context.Context, pc *rtc.PeerConnection, offer bool) (string, error) {
	var s rtc.SessionDescription
	var err error
	if offer {
		s, err = pc.CreateOffer(nil)
	} else {
		s, err = pc.CreateAnswer(nil)
	}
	if err != nil {
		return "", err
	}
	gathered := rtc.GatheringCompletePromise(pc)
	if err = pc.SetLocalDescription(s); err != nil {
		return "", err
	}
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-gathered:
	case <-time.After(5 * time.Second):
	}
	return pc.LocalDescription().SDP, nil
}

func h264Capability() rtc.RTPCodecCapability {
	return rtc.RTPCodecCapability{MimeType: rtc.MimeTypeH264, ClockRate: 90000, SDPFmtpLine: "level-asymmetry-allowed=1;packetization-mode=1;profile-level-id=42e01f", RTCPFeedback: []rtc.RTCPFeedback{{Type: "nack"}, {Type: "nack", Parameter: "pli"}}}
}

// rtpGuestPC receives one H.264 or (11.9) H.265 track: the owner offers the
// one it encodes. NACKs go out every nackEvery so a lost packet usually returns
// well inside rtpLossWait.
func rtpGuestPC(local bool, relay ...rtc.ICEServer) (*rtc.PeerConnection, error) {
	return rtpGuestWithConfig(local, false, mediaConfig(local, relay))
}
func rtpGuestWithConfig(local, tailscale bool, cfg rtc.Configuration) (*rtc.PeerConnection, error) {
	me := &rtc.MediaEngine{}
	if e := me.RegisterCodec(rtc.RTPCodecParameters{RTPCodecCapability: h264Capability(), PayloadType: 105}, rtc.RTPCodecTypeVideo); e != nil {
		return nil, e
	}
	if e := me.RegisterCodec(rtc.RTPCodecParameters{RTPCodecCapability: rtpCapability(codecAV1), PayloadType: 107}, rtc.RTPCodecTypeVideo); e != nil {
		return nil, e
	}
	if e := me.RegisterCodec(rtc.RTPCodecParameters{RTPCodecCapability: rtpCapability(codecHEVC), PayloadType: 106}, rtc.RTPCodecTypeVideo); e != nil {
		return nil, e
	}
	if e := registerHostExt(me); e != nil {
		return nil, e
	}
	ir := &interceptor.Registry{}
	if e := rtc.ConfigureNackWithOptions(me, ir, []nack.GeneratorOption{nack.GeneratorInterval(nackEvery), nack.GeneratorSize(1024)}); e != nil {
		return nil, e
	}
	if e := rtc.ConfigureRTCPReports(ir); e != nil {
		return nil, e
	}
	// 13.1: tell a 13.1 owner when each packet arrived (TWCC, bwe.go); an
	// older owner offers no transport-cc extension and gets none.
	if !rtpGuestNoTWCC {
		if e := rtc.ConfigureTWCCSender(me, ir); e != nil {
			return nil, e
		}
	}
	se := rtc.SettingEngine{}
	se.SetIncludeLoopbackCandidate(local)
	applyRoute(&se, tailscale) // the «Tailscale» choice (tailscale.go)
	se.SetSRTPReplayProtectionWindow(rtpReplayWindow)
	if rtpGuestSettings != nil {
		rtpGuestSettings(&se)
	}
	return rtc.NewAPI(rtc.WithMediaEngine(me), rtc.WithSettingEngine(se), rtc.WithInterceptorRegistry(ir)).NewPeerConnection(cfg)
}

// rtpGuestSettings (13.1) lets a test put the guest on a virtual network.
var rtpGuestSettings func(*rtc.SettingEngine)

// rtpGuestNoTWCC (13.3) makes the guest of a test one from before 13.1.
var rtpGuestNoTWCC bool

// mediaConfig is the ICE setup of the Native RTP connection. 10.5: with TURN
// the video goes through the relay only, like the session, so the address
// stays hidden here too.
func mediaConfig(local bool, relay []rtc.ICEServer) rtc.Configuration {
	switch {
	case len(relay) > 0:
		return rtc.Configuration{ICEServers: relay, ICETransportPolicy: rtc.ICETransportPolicyRelay}
	case local:
		return rtc.Configuration{}
	}
	return rtc.Configuration{ICEServers: []rtc.ICEServer{{URLs: []string{"stun:stun.cloudflare.com:3478", "stun:stun.l.google.com:19302"}}}}
}

// drainRTCP reads the owner's RTCP. 13.2: Pion passes it to the interceptors
// only when somebody reads it. Without the owner's sender reports the friend's
// receiver reports carried no reference for the round trip, so the owner saw
// RTT 0: it never noticed a queue by the round trip and resent a lost packet
// on every request, up to every 20 ms, while the first copy was on its way.
func drainRTCP(r *rtc.RTPReceiver) {
	defer guard("guest-rtcp")
	b := make([]byte, 1500)
	for {
		if _, _, err := r.Read(b); err != nil {
			return
		}
	}
}

// applyRTPOffer accepts only the owner's single video section, and since
// 10.2 one data section for the FEC parity channel.
func applyRTPOffer(pc *rtc.PeerConnection, sdp string) error {
	if len(sdp) > 32768 || strings.Count(sdp, "m=video ") != 1 || strings.Contains(sdp, "m=audio ") || strings.Count(sdp, "m=application ") > 1 || !strings.Contains(strings.ToLower(sdp), "h264/90000") && !strings.Contains(strings.ToLower(sdp), "h265/90000") && !strings.Contains(strings.ToLower(sdp), "av1/90000") {
		return errors.New("Неверное приглашение RTP")
	}
	return pc.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeOffer, SDP: sdp})
}

// frameAssembler orders packets by sequence number and returns whole frames
// (first packet after the previous marker up to the next marker).
type frameAssembler struct {
	started bool
	next    uint16
	pending map[uint16]pendingPacket
	stalled time.Time     // when the gap at the front was noticed; zero = no gap
	lost    bool          // a frame was skipped since the last call to takeLoss
	wait    time.Duration // 11.0: how long a gap may wait (0 = rtpLossWait)
	stats   *rtpStats     // 11.0: gaps, healed gaps and skipped frames
}

// pendingPacket is a packet waiting for its frame. 13.2: with its arrival, so
// a gap is as old as the first packet that came after it.
type pendingPacket struct {
	*rtp.Packet
	at time.Time
}

// lossWait (11.0) is how long a gap waits for its NACK retransmission. The
// packet comes back one round trip after the request, and requests go out
// every nackEvery. 13.2: long enough for a second request, since a resend can
// be lost too: giving the frame up costs a new keyframe and every frame until
// it comes, about as long. Unknown RTT keeps the 10.x value (100 ms). The
// "latency" profile caps the wait at 60 ms, "weak" lets it reach 200 ms.
func lossWait(rtt time.Duration, profile string) time.Duration {
	if rtt <= 0 {
		return rtpLossWait
	}
	w := 2*rtt + rtt/4 + 2*nackEvery + 5*time.Millisecond
	lo, hi := 30*time.Millisecond, 150*time.Millisecond
	switch profile {
	case "latency":
		hi = 60 * time.Millisecond
	case "weak":
		hi = 200 * time.Millisecond
	}
	if w < lo {
		w = lo
	}
	if w > hi {
		w = hi
	}
	return w
}

// guestRTT and guestProfile feed lossWait from the session (guest.go).
var guestRTT atomic.Int64 // nanoseconds, 0 unknown
var guestProfile atomic.Value

func currentLossWait() time.Duration {
	p, _ := guestProfile.Load().(string)
	return lossWait(time.Duration(guestRTT.Load()), p)
}

func newFrameAssembler() *frameAssembler {
	return &frameAssembler{pending: map[uint16]pendingPacket{}}
}

func (a *frameAssembler) takeLoss() bool {
	l := a.lost
	a.lost = false
	return l
}

// push stores a packet and returns the frames it completed, each as its
// packets in order.
func (a *frameAssembler) push(p *rtp.Packet, now time.Time) [][]*rtp.Packet {
	if !a.started {
		// The first packets may start mid-frame: begin after the first marker.
		if p.Marker {
			a.started = true
			a.next = p.SequenceNumber + 1
		}
		return nil
	}
	d := int16(p.SequenceNumber - a.next)
	if d < 0 {
		return nil // late duplicate or retransmission of a skipped frame
	}
	if d > 1500 {
		// Sequence jump (sender restart): start over at the next marker.
		a.reset()
		a.lost = true
		return a.push(p, now)
	}
	if _, ok := a.pending[p.SequenceNumber]; !ok { // a rebuilt packet may come twice
		a.pending[p.SequenceNumber] = pendingPacket{p, now}
	}
	wait := a.wait
	if wait <= 0 {
		wait = rtpLossWait
	}
	var out [][]*rtp.Packet
	for {
		for {
			frame := a.complete()
			if frame == nil {
				break
			}
			out = append(out, frame)
		}
		since := a.gap()
		if since.IsZero() {
			a.stalled = since
			return out
		}
		if !since.Equal(a.stalled) {
			a.stalled = since
			if a.stats != nil {
				a.stats.gaps.Add(1)
			}
		}
		// 13.2: every frame whose gap is too old goes at once. One frame per
		// wait let the picture fall behind when several in a row were broken.
		if now.Sub(since) <= wait && len(a.pending) <= rtpMaxPending || !a.skip() {
			return out
		}
		if a.stats != nil {
			a.stats.gapSkips.Add(1)
		}
		a.lost = true
	}
}

// gap returns when the first missing packet was noticed: the earliest arrival
// among the packets after it. Zero when nothing is missing, only the rest of
// the newest frame has not come yet.
func (a *frameAssembler) gap() time.Time {
	have := 0
	for {
		if _, ok := a.pending[a.next+uint16(have)]; !ok {
			break
		}
		have++
	}
	var first time.Time
	if have == len(a.pending) {
		return first
	}
	for s, p := range a.pending {
		if int(uint16(s-a.next)) > have && (first.IsZero() || p.at.Before(first)) {
			first = p.at
		}
	}
	return first
}

func (a *frameAssembler) reset() {
	a.started = false
	a.pending = map[uint16]pendingPacket{}
	a.stalled = time.Time{}
}

// complete returns the frame starting at next if all its packets are here.
func (a *frameAssembler) complete() []*rtp.Packet {
	var frame []*rtp.Packet
	for s := a.next; ; s++ {
		p, ok := a.pending[s]
		if !ok {
			return nil
		}
		frame = append(frame, p.Packet)
		if p.Marker {
			for i := a.next; i != s+1; i++ {
				delete(a.pending, i)
			}
			a.next = s + 1
			return frame
		}
		if len(frame) > rtpMaxPending {
			return nil
		}
	}
}

// skip abandons the frame with the gap: everything up to the first marker
// after next. Without a marker yet the whole buffer goes and the assembler
// starts over.
func (a *frameAssembler) skip() bool {
	best := -1
	for s, p := range a.pending {
		if p.Marker {
			if d := int(uint16(s - a.next)); best < 0 || d < best {
				best = d
			}
		}
	}
	if best < 0 {
		if len(a.pending) <= rtpMaxPending {
			return false
		}
		a.reset()
		return true
	}
	end := a.next + uint16(best)
	for i := a.next; i != end+1; i++ {
		delete(a.pending, i)
	}
	a.next = end + 1
	return true
}

// annexBCodec depacketizes one frame, drops access unit delimiters and
// reports whether it holds a keyframe: an IDR slice for H.264, since 11.9
// an IRAP picture for H.265.
func annexBCodec(frame []*rtp.Packet, codec string) ([]byte, bool, error) {
	if codec == codecAV1 {
		// AV1 RTP: Pion restores OBU size fields. N starts a new coded sequence.
		if len(frame) == 0 || len(frame[0].Payload) < 2 || frame[0].Payload[0]&0x80 != 0 {
			return nil, false, errors.New("AV1: incomplete start")
		}
		var d codecs.AV1Depacketizer
		var data []byte
		var fragmented bool
		for _, p := range frame {
			if len(p.Payload) < 2 || (p.Payload[0]&0x80 != 0) != fragmented {
				return nil, false, errors.New("AV1: discontinuity")
			}
			fragmented = p.Payload[0]&0x40 != 0
			b, err := d.Unmarshal(p.Payload)
			if err != nil {
				return nil, false, err
			}
			data = append(data, b...)
		}
		if fragmented {
			return nil, false, errors.New("AV1: truncated frame")
		}
		return data, frame[0].Payload[0]&8 != 0, nil
	}
	var dep rtp.Depacketizer = &codecs.H264Packet{}
	if codec == codecHEVC {
		dep = &codecs.H265Depacketizer{}
	}
	var raw []byte
	for _, p := range frame {
		if len(p.Payload) == 0 {
			continue
		}
		b, err := dep.Unmarshal(p.Payload)
		if err != nil {
			return nil, false, err
		}
		raw = append(raw, b...)
	}
	out := make([]byte, 0, len(raw)+len(hevcAUD))
	idr := false
	for _, n := range splitNAL(raw) {
		if codec == codecHEVC {
			if len(n) < 2 {
				continue
			}
			switch t := n[0] >> 1 & 0x3f; {
			case t == 35:
				continue
			case t >= 16 && t <= 21:
				idr = true
			}
		} else {
			switch n[0] & 0x1f {
			case 9:
				continue
			case 5:
				idr = true
			}
		}
		out = append(out, 0, 0, 0, 1)
		out = append(out, n...)
	}
	return out, idr, nil
}

// splitNAL returns the NAL units of an Annex-B buffer without start codes.
func splitNAL(b []byte) [][]byte {
	var out [][]byte
	start := -1
	for i := 0; i+2 < len(b); {
		if b[i] == 0 && b[i+1] == 0 && b[i+2] == 1 {
			if start >= 0 {
				end := i
				for end > start && b[end-1] == 0 {
					end--
				}
				if end > start {
					out = append(out, b[start:end])
				}
			}
			i += 3
			start = i
			continue
		}
		i++
	}
	if start >= 0 && start < len(b) {
		out = append(out, b[start:])
	}
	return out
}

type rtpStats struct {
	bytes, frames, skipped, plis atomic.Uint64
	gaps, gapSkips               atomic.Uint64 // 11.0: gaps that waited, and those given up
	waitMs                       atomic.Int64  // 11.0: the current loss wait
	jitterUs                     atomic.Int64  // 11.0: RFC 3550 interarrival jitter, microseconds
	waiting                      atomic.Bool
	hostID                       atomic.Uint32 // negotiated owner-time extension (hostext.go)
	timing                       frameTiming
	total, lost, resent, rebuilt atomic.Uint64 // 13.3: packets (nethealth.go)
}

// counts (13.3) for the network report.
func (s *rtpStats) counts(now time.Time) netCounts {
	return netCounts{at: now, total: s.total.Load(), lost: s.lost.Load(), resent: s.resent.Load(), rebuilt: s.rebuilt.Load(), broken: s.gapSkips.Load()}
}

// h264Sink turns assembled frames into the byte stream VTPlay reads; since
// 11.9 also for H.265 (codec codecHEVC).
type h264Sink struct {
	waitKey bool
	stats   *rtpStats
	codec   string
}

// frame returns the bytes to write for one frame, or nil while the stream
// waits for a keyframe. need reports that a PLI should be sent.
func (s *h264Sink) frame(packets []*rtp.Packet, lost bool) (data []byte, need bool) {
	if lost {
		s.waitKey = true
	}
	b, idr, err := annexBCodec(packets, s.codec)
	if err != nil || len(b) == 0 {
		s.waitKey = true
		s.stats.skipped.Add(1)
		s.stats.waiting.Store(true)
		return nil, true
	}
	if s.waitKey && !idr {
		s.stats.skipped.Add(1)
		s.stats.waiting.Store(true)
		return nil, true
	}
	s.waitKey = false
	s.stats.waiting.Store(false)
	s.stats.frames.Add(1)
	if s.codec == codecAV1 {
		return append([]byte{0x12, 0}, b...), false
	} // temporal delimiter, low-overhead OBU stream
	if s.codec == codecHEVC {
		return append(b, hevcAUD...), false
	}
	return append(b, audNAL...), false
}

// pumpRTP reads the track until it ends and writes frames to w. pli asks
// the owner for a keyframe; it is called at most every pliEvery.
func pumpRTP(ctx context.Context, track *rtc.TrackRemote, w io.Writer, pli func(), stats *rtpStats, fec *fecDecoder) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	frames := make(chan []byte, 8)
	failed := make(chan error, 1)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case b, ok := <-frames:
				if !ok {
					return
				}
				if _, err := w.Write(b); err != nil {
					failed <- err
					return
				}
				stats.bytes.Add(uint64(len(b)))
			}
		}
	}()
	defer close(frames)
	asm := newFrameAssembler()
	asm.stats = stats
	sink := &h264Sink{waitKey: true, stats: stats, codec: codecOfMime(track.Codec().MimeType)}
	var lastPLI time.Time
	var curTS uint32
	var firstAt time.Time
	var jit jitterMeter
	var meter lossMeter // 13.3
	ask := func(now time.Time) {
		if now.Sub(lastPLI) >= pliEvery {
			lastPLI = now
			stats.plis.Add(1)
			pli()
		}
	}
	// 10.2: packets come from the track and, rebuilt by FEC (fec.go), from
	// the parity channel; one goroutine reads the track so both can wait here.
	packets := make(chan *rtp.Packet, 64)
	readErr := make(chan error, 1)
	go func() {
		for {
			p, _, err := track.ReadRTP()
			if err != nil {
				readErr <- err
				return
			}
			select {
			case packets <- p:
			case <-ctx.Done():
				return
			}
		}
	}()
	var rebuilt chan *rtp.Packet
	if fec != nil {
		rebuilt = fec.out
	}
	for {
		var p *rtp.Packet
		real := true
		select {
		case err := <-failed:
			return err
		case err := <-readErr:
			return err
		case <-ctx.Done():
			return ctx.Err()
		case p = <-packets:
		case p = <-rebuilt:
			real = false
		}
		if len(p.Payload) == 0 && p.Padding {
			// 13.1: the owner's start probe (bwe.go): padding before the
			// first frame, there only to be timed by TWCC.
			continue
		}
		now := time.Now()
		asm.wait = currentLossWait()
		stats.waitMs.Store(asm.wait.Milliseconds())
		meter.add(p.SequenceNumber, now, time.Duration(guestRTT.Load()), !real)
		stats.total.Store(meter.total)
		stats.lost.Store(meter.lost)
		stats.resent.Store(meter.resent)
		stats.rebuilt.Store(meter.rebuilt)
		if real {
			stats.jitterUs.Store(jit.add(now, p.Timestamp).Microseconds())
			if firstAt.IsZero() || p.Timestamp != curTS && newerTS(p.Timestamp, curTS) {
				curTS, firstAt = p.Timestamp, now
			}
			if p.Marker && p.Timestamp == curTS {
				stats.timing.add(hostStamp(p, stats.hostID.Load()), ms(now.Sub(firstAt)))
			}
			if fec != nil {
				fec.push(fec.media(p))
			}
		}
		for _, f := range asm.push(p, now) {
			data, need := sink.frame(f, asm.takeLoss())
			if need {
				ask(now)
			}
			if data == nil {
				continue
			}
			select {
			case frames <- data:
			default:
				// Decoder behind: drop and restart from a keyframe.
				sink.waitKey = true
				stats.skipped.Add(1)
				ask(now)
			}
		}
		if asm.lost {
			// A gap skipped without completing a frame yet.
			sink.waitKey = true
			stats.waiting.Store(true)
		}
	}
}

// jitterMeter (11.0) is the interarrival jitter of RFC 3550 6.4.1 for a
// 90 kHz video clock: J += (|D| - J) / 16.
type jitterMeter struct {
	start  time.Time
	last   int64 // transit of the previous packet, 90 kHz units
	j      float64
	primed bool
	lastTS uint32
}

func (m *jitterMeter) add(now time.Time, ts uint32) time.Duration {
	if m.start.IsZero() {
		m.start = now
	}
	arrival := now.Sub(m.start).Nanoseconds() * 90 / 1e6
	if m.primed && ts == m.lastTS {
		// packets of one frame share the timestamp: only the first counts
		return time.Duration(m.j / 90 * float64(time.Millisecond))
	}
	transit := arrival - int64(ts)
	if m.primed {
		d := transit - m.last
		if d < 0 {
			d = -d
		}
		m.j += (float64(d) - m.j) / 16
	}
	m.last, m.lastTS, m.primed = transit, ts, true
	return time.Duration(m.j / 90 * float64(time.Millisecond))
}

// icePath (11.0) names the route of a connection from its selected ICE pair:
// "turn" through a relay, "lan" between two private addresses, else "p2p".
// "" while no pair is selected.
func icePath(pc *rtc.PeerConnection) string {
	if pc == nil {
		return ""
	}
	var dtls []*rtc.DTLSTransport
	if s := pc.SCTP(); s != nil {
		dtls = append(dtls, s.Transport()) // data channels only (the session)
	}
	for _, t := range pc.GetTransceivers() {
		if r := t.Receiver(); r != nil {
			dtls = append(dtls, r.Transport())
		}
		if s := t.Sender(); s != nil {
			dtls = append(dtls, s.Transport())
		}
	}
	for _, d := range dtls {
		if d == nil || d.ICETransport() == nil {
			continue
		}
		pair, err := d.ICETransport().GetSelectedCandidatePair()
		if err != nil || pair == nil || pair.Local == nil || pair.Remote == nil {
			continue
		}
		return pathOf(pair.Local.Typ, pair.Local.Address, pair.Remote.Typ, pair.Remote.Address)
	}
	return ""
}

func pathOf(lt rtc.ICECandidateType, la string, rt rtc.ICECandidateType, ra string) string {
	if lt == rtc.ICECandidateTypeRelay || rt == rtc.ICECandidateTypeRelay {
		return "turn"
	}
	if isTailscaleAddr(la) && isTailscaleAddr(ra) {
		return "tailscale" // 13.1: through the tailnet (tailscale.go)
	}
	private := func(a string) bool {
		ip := net.ParseIP(a)
		return ip != nil && (ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast())
	}
	if lt == rtc.ICECandidateTypeHost && rt == rtc.ICECandidateTypeHost && private(la) && private(ra) {
		return "lan"
	}
	return "p2p"
}

// sendPLI asks the sender of track for a keyframe.
func sendPLI(pc *rtc.PeerConnection, track *rtc.TrackRemote) {
	pc.WriteRTCP([]rtcp.Packet{&rtcp.PictureLossIndication{MediaSSRC: uint32(track.SSRC())}})
}

// newerTS compares RTP timestamps with wraparound.
func newerTS(a, b uint32) bool { return int32(a-b) > 0 }
