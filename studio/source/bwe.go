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
	"math"
	"sync"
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
)

type bweSent struct {
	at   int64 // unix nanoseconds; 0 = never sent
	size uint32
}

type bweGroup struct {
	first, last int64 // send times, ns
	arrival     int64 // latest arrival, µs on the friend's clock
}

type bweRecv struct {
	at   int64 // arrival, µs
	size uint32
}

type bweWatch struct {
	interceptor.NoOp
	mu   sync.Mutex
	sent [1 << 16]bweSent // by transport sequence number

	// feedback
	feedbackAt time.Time
	ref        int64 // reference time, 64 ms units, unwrapped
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
	overCount          int
	usage              int // -1 under, 0 normal, 1 over

	// received rate and loss
	recv       []bweRecv
	lost, got  int
	lossEMA    float64
	est        float64 // bit/s
	lastUpdate time.Time
	lastDrop   time.Time
	fellAt     time.Time
}

func newBWE(mbps int) *bweWatch {
	return &bweWatch{est: float64(max(3, mbps)) * 1e6, gamma: 12.5, recv: make([]bweRecv, 0, 4096)}
}

// register adds the TWCC header extension, the feedback type and the
// recorder to the owner's video connection. Call it after NACK and the RTCP
// reports and before the FEC, the pacer and the stamper: the first
// interceptor added is the one nearest the network, so a packet is recorded
// with its transport sequence number when it really leaves.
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
	return interceptor.RTPWriterFunc(func(h *rtp.Header, payload []byte, a interceptor.Attributes) (int, error) {
		if raw := h.GetExtension(id); len(raw) >= 2 {
			seq := uint16(raw[0])<<8 | uint16(raw[1])
			w.mu.Lock()
			w.sent[seq] = bweSent{at: time.Now().UnixNano(), size: uint32(h.MarshalSize() + len(payload))}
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
	status := func(sym uint16) {
		if remaining <= 0 {
			return
		}
		remaining--
		p := w.sent[seq]
		seq++
		fresh := p.at > oldest
		if sym == rtcp.TypeTCCPacketReceivedSmallDelta || sym == rtcp.TypeTCCPacketReceivedLargeDelta {
			if len(deltas) == 0 {
				return
			}
			arrival += deltas[0].Delta
			deltas = deltas[1:]
			if fresh {
				w.got++
				w.received(p, arrival)
			}
		} else if fresh {
			w.lost++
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
	w.control(now)
}

// received groups packets by send time and feeds the trendline.
func (w *bweWatch) received(p bweSent, arrival int64) {
	if len(w.recv) < cap(w.recv) {
		w.recv = append(w.recv, bweRecv{at: arrival, size: p.size})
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
// 10 ms and two groups and still grows; underuse below the negative one.
func (w *bweWatch) detect(dtMs float64) {
	t := math.Abs(w.trend)
	switch {
	case w.trend > w.gamma:
		w.overMs += dtMs
		w.overCount++
		if w.overMs > bweOveruseMs && w.overCount > 1 && w.trend >= w.prevTrend {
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
	rate := 0.0 // received over the last half second of arrivals, bit/s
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
		}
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
	before := w.est
	switch {
	case w.usage == 1 && rate > 0 && now.Sub(w.lastDrop) >= 200*time.Millisecond:
		w.est = min(w.est, 0.85*rate)
		w.lastDrop = now
	case w.lossEMA > 0.1 && now.Sub(w.lastDrop) >= 300*time.Millisecond:
		w.est *= 1 - 0.5*w.lossEMA
		w.lastDrop = now
	case w.usage == 0 && w.lossEMA < 0.02:
		next := w.est * math.Pow(1.08, dt)
		if rate > 0 {
			next = min(next, max(w.est, 1.5*rate+1e6))
		}
		w.est = next
	}
	w.est = min(bweMaxBits, max(bweMinBits, w.est))
	if w.est < before {
		w.fellAt = now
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
	return max(1, int(w.est/1e6)), since < bweFell, since < bweTight
}
