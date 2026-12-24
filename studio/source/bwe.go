// SPDX-License-Identifier: GPL-3.0-only
package main

// 13.1: the owner's video learns the friend's path from transport-wide
// congestion control (TWCC). The friend reports when every packet arrived;
// a delay between packets that keeps growing means a queue is filling on
// the path, often a second before the first loss shows in a receiver report.
//
// The estimator follows the delay-based part of Google Congestion Control
// (draft-ietf-rmcat-gcc-02 and the trendline filter of libwebrtc): packets
// sent within 5 ms form a group, the change of the one-way delay between
// groups is accumulated and smoothed, a least-squares slope over the last
// 20 groups is compared with an adaptive threshold, and the estimate falls
// to 85% of the received rate on overuse and grows by 8% a second
// otherwise. It is our own code; TailRemote's TailRTC (AGPL) only showed the
// idea. Pion's pkg/gcc was tried first: its history of 250 sent packets
// covers ~150 ms at 20 Mbit/s, so its feedback found nothing to match.
//
// The estimate is one more input of netControl (video9.go), not a
// replacement: our pacer still paces and our rules still decide. It never
// falls without overuse or loss, so a quiet scene that sends little does not
// pull it down. Sent packets are kept in a ring preallocated for every
// transport sequence number: no allocation per packet.

import (
	"context"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/interceptor/pkg/twcc"
	"github.com/pion/rtcp"
	"github.com/pion/rtp"
	rtc "github.com/pion/webrtc/v4"
)

const transportCCURI = "http://www.ietf.org/id/draft-holmer-rmcat-transport-wide-cc-extensions-01"

const (
	bweFresh     = 3 * time.Second // without TWCC feedback this long, no estimate
	bweFell      = 1500 * time.Millisecond
	bweTight     = 30 * time.Second     // after a fall, the estimate caps the climb this long
	bweBurst     = 5 * time.Millisecond // packets sent within this form a group
	bweWindow    = 20                   // groups in the trendline
	bweRateSpan  = 500 * time.Millisecond
	bweMinBits   = 1_000_000
	bweMaxBits   = 400_000_000
	bweMaxAge    = 5 * time.Second // a feedback about an older packet is ignored
	bweOveruseMs = 10.0
	bweQueueMs   = 20.0 // overuse also needs this much queue built up
)

type bweSent struct {
	at    int64 // unix nanoseconds; 0 = never sent
	size  uint32
	probe bool // padding of the start probe
	lost  bool // 13.2: already counted as lost
}

type bweGroup struct {
	first, last int64 // send times, ns
	arrival     int64 // latest arrival, µs on the friend's clock
}

type bweRecv struct {
	at   int64 // arrival, µs
	sent int64 // 14.1: when it left, ns
	size uint32
}

type bweWatch struct {
	interceptor.NoOp
	mu   sync.Mutex
	sent [1 << 16]bweSent // by transport sequence number
	twcc atomic.Bool      // the friend asked for TWCC (13.1 or newer)

	// the start probe (probe): what arrived of the padding
	probeBytes            uint64
	probeFirst, probeLast int64 // arrival, µs
	probeGot, probeLost   int

	// feedback
	feedbackAt time.Time
	rttAvg     time.Duration // 13.2: round trip, from the newest packet each feedback covers
	ref        int64         // reference time, 64 ms units, unwrapped
	refInit    bool

	// grouping and trendline
	group, prev        bweGroup
	groupOn, prevOn    bool
	firstArrival       int64
	acc, smooth        float64
	points             [bweWindow][2]float64
	nPoints, numDeltas int
	trend, prevTrend   float64
	gamma              float64
	overMs             float64
	minCur, minPrev    float64 // lowest smoothed delay this and the last second
	minAt              float64 // when this second began, ms of arrival
	queueMs            float64 // smoothed delay above that lowest: the queue
	overCount          int
	usage              int // -1 under, 0 normal, 1 over

	// received rate and loss
	recv       []bweRecv
	lost, got  int
	lossEMA    float64
	runs       lossRuns // 13.4 (fecwide.go)
	first, dry int      // 13.2: packets reported and lost since the last loss()
	est        float64  // bit/s
	rate       float64  // 13.2: received lately, bit/s
	lastUpdate time.Time
	lastDrop   time.Time
	fellAt     time.Time
	light      bool // 14.1: the last fall came while little was being sent

	// 16.2: a stall that passes (watchStall)
	steady    float64   // bit/s the path carried lately without a queue
	proof     float64   // seconds of calm behind that number, up to healProof
	calmAt    time.Time // no queue and no loss since then
	goal      float64   // bit/s to come back to after a stall; 0 = none
	goalAt    time.Time // when that stall began
	low       float64   // the estimate at its lowest since
	setbacks  int       // tries to come back that failed
	blockedTo time.Time // the path did get narrower: no tries before this
}

func newBWE(mbps int) *bweWatch {
	return &bweWatch{est: float64(max(3, mbps)) * 1e6, gamma: 12.5, recv: make([]bweRecv, 0, 4096)}
}

// register adds the TWCC header extension, the feedback type and the
// recorder to the owner's video connection. Call it before NACK and the rest:
// the first interceptor added is the one nearest the network, so a packet is
// recorded with its transport sequence number when it really leaves. 13.2: a
// resend passes here too and gets a number of its own; under NACK it kept the
// old one and looked like a packet very late.
func (w *bweWatch) register(me *rtc.MediaEngine, ir *interceptor.Registry) error {
	me.RegisterFeedback(rtc.RTCPFeedback{Type: "transport-cc"}, rtc.RTPCodecTypeVideo)
	if e := me.RegisterHeaderExtension(rtc.RTPHeaderExtensionCapability{URI: transportCCURI}, rtc.RTPCodecTypeVideo); e != nil {
		return e
	}
	ir.Add(w)
	h, e := twcc.NewHeaderExtensionInterceptor()
	if e != nil {
		return e
	}
	ir.Add(h)
	return nil
}

func (w *bweWatch) NewInterceptor(string) (interceptor.Interceptor, error) { return w, nil }

// BindLocalStream records each packet's send time and size under its
// transport sequence number.
func (w *bweWatch) BindLocalStream(info *interceptor.StreamInfo, writer interceptor.RTPWriter) interceptor.RTPWriter {
	var id uint8
	for _, x := range info.RTPHeaderExtensions {
		if x.URI == transportCCURI {
			id = uint8(x.ID)
		}
	}
	if id == 0 {
		return writer // a friend before 13.1: no TWCC
	}
	w.twcc.Store(true)
	return interceptor.RTPWriterFunc(func(h *rtp.Header, payload []byte, a interceptor.Attributes) (int, error) {
		if raw := h.GetExtension(id); len(raw) >= 2 {
			seq := uint16(raw[0])<<8 | uint16(raw[1])
			size := h.MarshalSize() + len(payload)
			if h.Padding {
				size += int(h.PaddingSize)
			}
			w.mu.Lock()
			w.sent[seq] = bweSent{at: time.Now().UnixNano(), size: uint32(size), probe: h.Padding && len(payload) == 0}
			w.mu.Unlock()
		}
		return writer.Write(h, payload, a)
	})
}

// feedback reads one TWCC report from the friend.
func (w *bweWatch) feedback(fb *rtcp.TransportLayerCC, now time.Time) {
	if w == nil || fb == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.feedbackAt = now
	ref := int64(fb.ReferenceTime & 0xffffff)
	if w.refInit {
		ref = w.ref + (ref-w.ref+(1<<23))&0xffffff - (1 << 23)
	}
	w.ref, w.refInit = ref, true
	arrival := ref * 64000 // µs
	seq := fb.BaseSequenceNumber
	remaining := int(fb.PacketStatusCount)
	deltas := fb.RecvDeltas
	oldest := now.Add(-bweMaxAge).UnixNano()
	newest := int64(0)
	status := func(sym uint16) {
		if remaining <= 0 {
			return
		}
		remaining--
		// 13.2: count a packet once. After a late packet the friend reports
		// everything since it again, and the rate received came out several
		// times too high.
		slot := &w.sent[seq]
		p := *slot
		seq++
		fresh := p.at > oldest
		if sym == rtcp.TypeTCCPacketReceivedSmallDelta || sym == rtcp.TypeTCCPacketReceivedLargeDelta {
			if len(deltas) == 0 {
				return
			}
			arrival += deltas[0].Delta
			deltas = deltas[1:]
			slot.at = 0
			if fresh && !p.lost {
				w.runs.packet(false, now)
				newest = max(newest, p.at)
				w.got++
				w.first++
				w.received(p, arrival)
				if p.probe {
					w.probeArrived(p, arrival)
				}
			}
		} else if fresh && !p.lost {
			slot.lost = true
			if !p.probe {
				w.runs.packet(true, now)
			}
			w.lost++
			w.first++
			w.dry++
			if p.probe {
				w.probeLost++
			}
		}
	}
	for _, c := range fb.PacketChunks {
		switch c := c.(type) {
		case *rtcp.RunLengthChunk:
			for i := 0; i < int(c.RunLength) && remaining > 0; i++ {
				status(c.PacketStatusSymbol)
			}
		case *rtcp.StatusVectorChunk:
			for _, s := range c.SymbolList {
				status(s)
			}
		}
	}
	if newest > 0 {
		// The friend reports every 100 ms, right after the newest packet came:
		// send to feedback is one round trip, queues on the way included.
		if s := now.Sub(time.Unix(0, newest)); w.rttAvg == 0 {
			w.rttAvg = s
		} else {
			w.rttAvg += (s - w.rttAvg) * 3 / 10
		}
	}
	w.control(now)
}

// lossRun (13.4) is how many packets are lost in a row (fecwide.go).
func (w *bweWatch) lossRun(now time.Time) int {
	if w == nil {
		return 1
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.runs.length(now)
}

// roundTrip (13.2) is the current round trip by TWCC, 0 without feedback.
func (w *bweWatch) roundTrip() time.Duration {
	if w == nil {
		return 0
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.feedbackAt.IsZero() || time.Since(w.feedbackAt) > bweFresh {
		return 0
	}
	return w.rttAvg
}

// received groups packets by send time and feeds the trendline.
func (w *bweWatch) received(p bweSent, arrival int64) {
	if len(w.recv) < cap(w.recv) {
		w.recv = append(w.recv, bweRecv{at: arrival, sent: p.at, size: p.size})
	}
	if !w.groupOn {
		w.group, w.groupOn = bweGroup{first: p.at, last: p.at, arrival: arrival}, true
		return
	}
	if p.at < w.group.first {
		return // reordered: belongs to an earlier group
	}
	if p.at-w.group.first <= int64(bweBurst) {
		w.group.last = max(w.group.last, p.at)
		w.group.arrival = max(w.group.arrival, arrival)
		return
	}
	if w.prevOn {
		send := float64(w.group.last-w.prev.last) / 1e6       // ms
		recv := float64(w.group.arrival-w.prev.arrival) / 1e3 // ms
		w.trendline(recv-send, w.group.arrival, recv)
	} else {
		w.firstArrival = w.group.arrival
	}
	w.prev, w.prevOn = w.group, true
	w.group = bweGroup{first: p.at, last: p.at, arrival: arrival}
}

// trendline: the slope of the smoothed accumulated delay over the last
// groups, compared with an adaptive threshold.
func (w *bweWatch) trendline(delta float64, arrival int64, recvMs float64) {
	w.numDeltas = min(w.numDeltas+1, 1000)
	w.acc += delta
	w.smooth = 0.9*w.smooth + 0.1*w.acc
	x := float64(arrival-w.firstArrival) / 1e3
	// The queue on the path: how far the smoothed delay is above its lowest
	// of the last one to two seconds. Random jitter only swings it a few
	// milliseconds; congestion builds it up by tens.
	switch {
	case w.numDeltas == 1:
		w.minCur, w.minPrev, w.minAt = w.smooth, w.smooth, x
	case x-w.minAt >= 1000:
		w.minPrev, w.minCur, w.minAt = w.minCur, w.smooth, x
	default:
		w.minCur = min(w.minCur, w.smooth)
	}
	w.queueMs = w.smooth - min(w.minCur, w.minPrev)
	if w.nPoints < bweWindow {
		w.points[w.nPoints] = [2]float64{x, w.smooth}
		w.nPoints++
	} else {
		copy(w.points[:], w.points[1:])
		w.points[bweWindow-1] = [2]float64{x, w.smooth}
	}
	if w.nPoints < bweWindow {
		return
	}
	var mx, my float64
	for _, p := range w.points {
		mx += p[0]
		my += p[1]
	}
	mx /= bweWindow
	my /= bweWindow
	var num, den float64
	for _, p := range w.points {
		num += (p[0] - mx) * (p[1] - my)
		den += (p[0] - mx) * (p[0] - mx)
	}
	slope := 0.0
	if den > 0 {
		slope = num / den
	}
	w.prevTrend = w.trend
	w.trend = float64(min(w.numDeltas, 60)) * slope * 4
	w.detect(recvMs)
}

// detect: overuse when the trend stays above the threshold for more than
// 10 ms and two groups and still grows, and a queue of 20 ms or more has
// built up (13.1, after the bad-network test: random jitter alone tipped
// the trend over the threshold now and then, and swung the smoothed delay
// by up to 11 ms); underuse below the negative
// threshold.
func (w *bweWatch) detect(dtMs float64) {
	t := math.Abs(w.trend)
	switch {
	case w.trend > w.gamma:
		w.overMs += dtMs
		w.overCount++
		if w.overMs > bweOveruseMs && w.overCount > 1 && w.trend >= w.prevTrend && w.queueMs >= bweQueueMs {
			w.usage = 1
		}
	case w.trend < -w.gamma:
		w.overMs, w.overCount, w.usage = 0, 0, -1
	default:
		w.overMs, w.overCount, w.usage = 0, 0, 0
	}
	if t-w.gamma <= 15 {
		k := 0.0087
		if t < w.gamma {
			k = 0.039
		}
		w.gamma = min(600, max(6, w.gamma+k*(t-w.gamma)*min(dtMs, 100)))
	}
}

// control moves the estimate after a feedback: 85% of the received rate on
// overuse (at most every 200 ms), hold on underuse, +8% a second otherwise,
// never more than 1.5 times what arrived; heavy loss lowers it too.
func (w *bweWatch) control(now time.Time) {
	rate, left := 0.0, 0.0 // received over the last half second of arrivals, bit/s, and how fast that was sent
	if n := len(w.recv); n > 1 {
		end := w.recv[n-1].at
		i := 0
		for i < n && end-w.recv[i].at > int64(bweRateSpan/time.Microsecond) {
			i++
		}
		w.recv = append(w.recv[:0], w.recv[i:]...)
		if span := end - w.recv[0].at; span > 50_000 {
			var bytes uint64
			for _, r := range w.recv {
				bytes += uint64(r.size)
			}
			rate = float64(bytes*8) / (float64(span) / 1e6)
			first, last := w.recv[0].sent, w.recv[0].sent
			for _, r := range w.recv {
				first, last = min(first, r.sent), max(last, r.sent)
			}
			left = float64(bytes*8) / (max(float64(last-first)/1e9, 0.05))
		}
	}
	if rate > 0 {
		w.rate = rate
	}
	if w.got+w.lost >= 20 {
		w.lossEMA = 0.7*w.lossEMA + 0.3*float64(w.lost)/float64(w.got+w.lost)
		w.got, w.lost = 0, 0
	}
	dt := 0.0
	if !w.lastUpdate.IsZero() {
		dt = min(1, now.Sub(w.lastUpdate).Seconds())
	}
	w.lastUpdate = now
	w.watchStall(rate, dt, now)
	before := w.est
	// 13.2: what the path carries for the picture: resends take part of what
	// arrives while packets are being lost. Cut to the full rate, the resends
	// and new keyframes kept a full path full, for seconds without a picture.
	carried := 0.85 * rate * (1 - min(w.lossEMA, 0.5))
	switch {
	case w.usage == 1 && rate > 0 && now.Sub(w.lastDrop) >= 200*time.Millisecond:
		// 14.1: a quiet scene, 30 frames where 60 were chosen, or an encoder
		// starting again sends far less than the estimate. What arrived then
		// says nothing about the path, and one hiccup of the Wi-Fi took
		// 12 Mbit/s down to 3. A step at a time instead: a path that did get
		// narrower is still followed within a second.
		w.light = left < 0.7*w.est && w.lossEMA < 0.02
		if w.light {
			carried = max(carried, 0.85*w.est)
		}
		w.est = min(w.est, carried)
		w.lastDrop = now
	case w.lossEMA > 0.1 && now.Sub(w.lastDrop) >= 300*time.Millisecond:
		// 13.2: not below what demonstrably arrives. Loss kept multiplying the
		// estimate down to 1 Mbit/s on a path that carried 5.
		w.light = false
		w.est = max(w.est*(1-0.5*w.lossEMA), min(w.est, carried))
		w.lastDrop = now
	case w.usage == 0 && w.lossEMA < 0.02:
		grow := 1.08
		if w.goal > w.est && w.healed(now) {
			grow = healGrow // 16.2: the path carried this a moment ago
		}
		next := w.est * math.Pow(grow, dt)
		if rate > 0 {
			next = min(next, max(w.est, 1.5*rate+1e6))
		}
		w.est = next
	}
	w.est = min(bweMaxBits, max(bweMinBits, w.est))
	if w.est < before {
		w.fellAt = now
		w.stalled(before, now)
	}
}

// 16.2: a stall is not a narrow path. Once a minute, for a second, the
// network between two real PCs stood still. The estimate took what trickled
// through for all the path had, 32 Mbit/s became 3 to 9, and climbing back at
// 8% a second under a wrong ceiling took until the next stall. So the rate the
// path carried just before is kept, and once the queue and the loss are gone
// the estimate returns to nine tenths of it within seconds. A path that really
// got narrower shows it at once: the try fails, and after two of them the old
// slow climb is all there is for a while.
const (
	healCalm    = 700 * time.Millisecond
	healGrow    = 4.0              // times a second; what arrives caps it (1.5 times)
	healProof   = 5.0              // seconds of calm before what the path carried counts
	healGiveUp  = 8 * time.Second  // a stall longer than this is a new path
	healTimeout = 25 * time.Second // the way back takes a few seconds, not this
	healBlock   = 90 * time.Second
)

// healed: the queue and the loss are gone for long enough to try, longer after
// a try that failed.
func (w *bweWatch) healed(now time.Time) bool {
	return now.Sub(w.calmAt) >= healCalm*time.Duration(1+2*w.setbacks)
}

// watchStall keeps the rate the path carries while nothing is wrong.
func (w *bweWatch) watchStall(rate, dt float64, now time.Time) {
	if w.calmAt.IsZero() || w.usage == 1 || w.lossEMA >= 0.02 || w.queueMs >= bweQueueMs {
		w.calmAt = now
	}
	calm := now.Sub(w.calmAt)
	if w.goal > 0 && (w.est >= w.goal && calm >= 2*time.Second || calm < healCalm && now.Sub(w.goalAt) > healGiveUp || now.Sub(w.goalAt) > healTimeout) {
		w.goal, w.setbacks = 0, 0
	}
	if calm > 0 && rate > 0 && w.goal == 0 {
		// Down slowly: a menu sends little for a minute and proves nothing.
		span := 2.0
		if rate < w.steady {
			span = 30
		}
		w.steady += (rate - w.steady) * min(1, dt/span)
		w.proof = min(healProof, w.proof+dt)
	}
}

// stalled notes a fall of the estimate: the first of a stall sets the goal, one
// on the way back is a try that failed.
func (w *bweWatch) stalled(before float64, now time.Time) {
	if w.goal > 0 {
		if before > w.low*1.3 {
			if w.setbacks++; w.setbacks >= 2 {
				w.goal, w.setbacks, w.blockedTo = 0, 0, now.Add(healBlock)
			}
		}
		w.low = w.est
		return
	}
	if goal := 0.9 * w.steady; w.proof >= healProof && goal > w.est && !now.Before(w.blockedTo) {
		w.goal, w.goalAt, w.low, w.proof, w.setbacks = goal, now, w.est, 0, 0
	}
}

// take returns the estimate in Mbit/s (0 without fresh feedback), whether
// it fell within the last moment, and whether it fell within the last 30
// seconds: only then is the path's limit known. A quiet scene sends little
// and the estimate cannot grow past what is sent, so without a recent fall
// it must not hold the rate back.
func (w *bweWatch) take(now time.Time) (mbps int, fell, tight bool) {
	if w == nil {
		return 0, false, false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.feedbackAt.IsZero() || now.Sub(w.feedbackAt) > bweFresh {
		return 0, false, false
	}
	since := now.Sub(w.fellAt)
	if w.fellAt.IsZero() {
		since = bweTight
	}
	return max(1, int(w.est/1e6+0.5)), since < bweFell, since < bweTight
}

// loss (13.2) is the share of packets lost on their first way since the last
// call, in 1/256; the receiver report's own figure without TWCC. That one
// counts a packet that came back as received, so once resends worked it hid
// the loss that parity has to match.
func (w *bweWatch) loss(reported uint8) uint8 {
	if w == nil {
		return reported
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	n, l := w.first, w.dry
	if n < 20 {
		return reported
	}
	w.first, w.dry = 0, 0
	return max(reported, uint8(min(255, l*256/n)))
}

// sample (13.2) is everything the estimator knows for the rate control.
func (w *bweWatch) sample(now time.Time) netSample {
	var s netSample
	if s.bwe, s.fell, s.tight = w.take(now); s.bwe > 0 {
		s.got, s.rtt = w.arriving(), w.roundTrip()
		w.mu.Lock()
		s.dropping = w.lossEMA > 0.03
		s.light = w.light
		s.heal, s.healed = int(w.goal/1e6+0.5), w.goal > 0 && w.healed(now)
		w.mu.Unlock()
	}
	return s
}

// arriving (13.2) is the rate the friend received lately, Mbit/s.
func (w *bweWatch) arriving() int {
	if w == nil {
		return 0
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return int(w.rate/1e6 + 0.5)
}

// 13.1: the start probe. Before the first frame the owner sends padding-only
// RTP packets at the rate it wants to start with; the friend's TWCC tells
// how fast they arrived. A path that cannot carry the rate shows it here, so
// the picture starts at what the path holds instead of stuttering until the
// receiver reports catch up. Padding carries no picture: a 13.1 friend skips
// it, and only a friend that asked for TWCC gets a probe.

const (
	bweProbeTime = 300 * time.Millisecond
	bweProbeWait = 600 * time.Millisecond // for the last feedback
	bweProbeMax  = 30                     // Mbit/s: padding is small, 14000 packets a second already (14.1: was 60)
	bwePadding   = 255

	// 13.2: the friend waits for a resend up to 200 ms (lossWait).
	nackAge = 200 * time.Millisecond
)

func (w *bweWatch) probeArrived(p bweSent, arrival int64) {
	if w.probeGot == 0 || arrival < w.probeFirst {
		w.probeFirst = arrival
	} else {
		w.probeBytes += uint64(p.size) // the first packet only starts the clock
	}
	w.probeLast = max(w.probeLast, arrival)
	w.probeGot++
}

// on: the friend asked for TWCC, so feedback and probes work.
func (w *bweWatch) on() bool { return w != nil && w.twcc.Load() }

// probe sends padding at mbps for bweProbeTime through pad (a track's
// GeneratePadding) and returns the rate that arrived, Mbit/s, and the share
// lost; 0 when no feedback came back. 14.1: a share of 1 says that much of it
// went unreported, so the rate is only what surely arrived.
func (w *bweWatch) probe(ctx context.Context, pad func(uint32) error, mbps int) (float64, float64) {
	mbps = min(max(mbps, 1), bweProbeMax)
	w.mu.Lock()
	w.probeBytes, w.probeFirst, w.probeLast, w.probeGot, w.probeLost = 0, 0, 0, 0, 0
	w.mu.Unlock()
	// Packets owed follow the clock, not the ticks: a late tick sends more.
	const step = 5 * time.Millisecond
	perSec := float64(mbps) * 1e6 / 8 / (bwePadding + 20)
	sent := 0
	tick := time.NewTicker(step)
	defer tick.Stop()
	begin := time.Now()
	for {
		elapsed := min(time.Since(begin), bweProbeTime)
		if n := int(perSec*elapsed.Seconds()) - sent; n > 0 {
			if pad(uint32(n)) != nil {
				return 0, 0
			}
			sent += n
		}
		if elapsed >= bweProbeTime {
			break
		}
		select {
		case <-ctx.Done():
			return 0, 0
		case <-tick.C:
		}
	}
	wait := time.Now().Add(bweProbeWait)
	for time.Now().Before(wait) {
		w.mu.Lock()
		seen := w.probeGot + w.probeLost
		w.mu.Unlock()
		if seen*10 >= sent*9 {
			break
		}
		select {
		case <-ctx.Done():
			return 0, 0
		case <-time.After(20 * time.Millisecond):
		}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	span := w.probeLast - w.probeFirst
	if w.probeGot < 20 || span < 20_000 {
		return 0, 0
	}
	// Feedback that left out much of the probe (packets reordered by heavy
	// jitter, or the end of it lost) understates the path. 14.1: that used to
	// count as no answer, and the picture started at the full rate on a path
	// that had just choked on it.
	if (w.probeGot+w.probeLost)*10 < sent*9 {
		got := float64(w.probeBytes*8) / float64(span)
		w.lossEMA, w.got, w.lost, w.first, w.dry = 0, 0, 0, 0, 0
		w.usage, w.overMs, w.overCount, w.nPoints = 0, 0, 0, 0
		w.fellAt = time.Time{}
		return got, 1
	}
	// 13.2: the probe measured the path better than the estimate, which only
	// saw the probe's own overflow and lowered the rate two seconds later.
	got := float64(w.probeBytes*8) / float64(span)
	if got < 0.9*float64(mbps) {
		w.est = max(bweMinBits, got*1e6)
	}
	w.lossEMA, w.got, w.lost, w.first, w.dry = 0, 0, 0, 0, 0
	w.usage, w.overMs, w.overCount, w.nPoints = 0, 0, 0, 0
	w.fellAt = time.Time{}
	return got, float64(w.probeLost) / float64(w.probeGot+w.probeLost)
}

// probeStart picks the starting rate from a probe at want Mbit/s: the path
// carried less than 90% of it (or lost more than 10%) → 85% of what arrived,
// never below 3; otherwise want, at most a third above the probe (the rate
// climbs from there within seconds). 14.1: without an answer, or with half of
// one (lost 1), half of want but not below 15 or what arrived. The share
// lost does not lower it further: a probe above the path overflows the
// bottleneck's buffer, so its loss says how far above, not that the path is
// lossy (the receiver reports judge that).
func probeStart(want int, got, lost float64) int {
	if got <= 0 || lost >= 1 {
		return min(want, max(want/2, 15, int(got*0.85)))
	}
	probe := float64(min(max(want+want/4, 1), bweProbeMax))
	if got >= 0.9*probe && lost <= 0.1 {
		return min(want, max(int(probe*4/3), want*4/5))
	}
	return min(want, max(3, int(got*0.85)))
}

// padFilter keeps the start probe from coming back as retransmissions: a
// probe above the path loses padding at the bottleneck, the friend asks for
// it again (NACK), and resending it would queue on that same path just as
// the picture starts. Registered before NACK, it sees packets last on the
// way out and the friend's RTCP first on the way in.
//
// 13.2: it also drops a request for a packet that was resent less than one
// round trip ago: the copy is still on its way. The friend asks every 20 ms,
// and on a full link answering every time multiplied the very traffic that
// filled it. Pion's responder has the same rule, but with the average round
// trip of the whole session, and with 0 for a friend before 13.2 (drainRTCP).
// A request for a packet of a frame the friend has given up by now (nackAge)
// is dropped as well: after a burst of loss those were up to a thousand old
// packets, resent ahead of the new keyframe.
// ownerRTT is the ping of the owner's session, ns, 0 unknown.
var ownerRTT atomic.Int64

type padFilter struct {
	interceptor.NoOp
	rtt    func() time.Duration // the current round trip, 0 = unknown
	resent [1 << 16]int64       // when a request last passed, ns
	sent   [1 << 16]int64       // when the packet first left, ns
	mu     sync.Mutex
	pad    [1 << 16]bool // by RTP sequence number: padding only
	any    atomic.Bool
}

func (f *padFilter) NewInterceptor(string) (interceptor.Interceptor, error) { return f, nil }

func (f *padFilter) BindLocalStream(_ *interceptor.StreamInfo, writer interceptor.RTPWriter) interceptor.RTPWriter {
	return interceptor.RTPWriterFunc(func(h *rtp.Header, payload []byte, a interceptor.Attributes) (int, error) {
		pad := h.Padding && len(payload) == 0
		f.mu.Lock()
		f.pad[h.SequenceNumber] = pad
		if now := time.Now().UnixNano(); now-f.sent[h.SequenceNumber] > int64(5*time.Second) {
			// new, not a resend: the numbers come round after half a minute
			f.sent[h.SequenceNumber], f.resent[h.SequenceNumber] = now, 0
		}
		f.mu.Unlock()
		if pad {
			f.any.Store(true)
		}
		return writer.Write(h, payload, a)
	})
}

func (f *padFilter) BindRTCPReader(reader interceptor.RTCPReader) interceptor.RTCPReader {
	return interceptor.RTCPReaderFunc(func(b []byte, a interceptor.Attributes) (int, interceptor.Attributes, error) {
		for {
			n, got, err := reader.Read(b, a)
			if err != nil || !f.any.Load() && f.rtt == nil {
				return n, got, err
			}
			m := f.filter(b, n)
			if m == n {
				return n, got, nil
			}
			if m > 0 {
				// changed: no parse of the old bytes may be cached
				return m, interceptor.Attributes{}, nil
			}
			// nothing left to answer: read the next
		}
	})
}

// filter drops padding and repeated requests from the NACKs in b[:n] and returns the new length;
// a compound packet without NACKs, or one that does not parse, is left as is.
func (f *padFilter) filter(b []byte, n int) int {
	pkts, err := rtcp.Unmarshal(b[:n])
	if err != nil {
		return n
	}
	changed := false
	out := pkts[:0]
	now := time.Now().UnixNano()
	again, old := int64(0), int64(nackAge)
	if f.rtt != nil {
		rtt := f.rtt()
		if rtt == 0 {
			// 13.3: a friend before 13.1 measures nothing here; the session's
			// ping knows (owner.go).
			rtt = time.Duration(ownerRTT.Load())
		}
		if rtt > 0 {
			again = int64(rtt + 5*time.Millisecond)
			old += int64(rtt + rtt/2)
		}
	}
	f.mu.Lock()
	for _, p := range pkts {
		nack, ok := p.(*rtcp.TransportLayerNack)
		if !ok {
			out = append(out, p)
			continue
		}
		var keep []rtcp.NackPair
		for _, pair := range nack.Nacks {
			var media []uint16
			for _, seq := range pair.PacketList() {
				if f.pad[seq] || now-f.resent[seq] < again || now-f.sent[seq] > old {
					continue
				}
				f.resent[seq] = now
				media = append(media, seq)
			}
			if len(media) == len(pair.PacketList()) {
				keep = append(keep, pair)
				continue
			}
			changed = true
			keep = append(keep, rtcp.NackPairsFromSequenceNumbers(media)...)
		}
		if len(keep) > 0 {
			nack.Nacks = keep
			out = append(out, nack)
		} else {
			changed = true
		}
	}
	f.mu.Unlock()
	if !changed {
		return n
	}
	if len(out) == 0 {
		return 0
	}
	raw, err := rtcp.Marshal(out)
	if err != nil || len(raw) > len(b) {
		return n
	}
	return copy(b, raw)
}
