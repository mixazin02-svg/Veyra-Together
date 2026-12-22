// SPDX-License-Identifier: GPL-3.0-only
package main

// 10.2: forward error correction for Native RTP video. The owner XORs every
// group of up to fecGroupMax consecutive video packets (a group also ends
// with each frame) and sends the parity on an unordered, non-retransmitted
// DataChannel of the same encrypted connection. When exactly one packet of a
// group is missing, the guest rebuilds it at once instead of waiting a round
// trip for the NACK retransmission; NACK still covers the rest. Pion cannot
// receive FlexFEC, so the scheme is our own and both ends are Veyra.
//
// Parity message: 0xFE, count k, base sequence number (u16 BE), then for each
// packet its timestamp (u32 BE) and payload length (u16 BE, top bit = RTP
// marker), then the XOR of the k payloads padded to the longest one.

import (
	"encoding/binary"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
	rtc "github.com/pion/webrtc/v4"
)

const (
	fecLabel             = "vt-fec"
	fecID         uint16 = 9
	fecMagic             = 0xfe
	fecGroupMax          = 12 // ≈ 8% extra at low loss
	fecGroupMin          = 5  // ≈ 20% extra when the guest reports loss
	fecGroupHeavy        = 3  // 13.2: ≈ 33% at 8% loss and more
	fecMeta              = 6
	fecBacklog           = 128 << 10 // parity waiting to leave; past this it is too late to help
	// 13.2: SCTP halves its window on every lost packet, down to a few packets
	// a round trip: parity came late exactly when it was needed. It is a fixed
	// share of the video and is never resent, so it keeps this much.
	fecWindow = 256 << 10
	fecKeep   = 1024 // packets kept by the guest for rebuilding
)

// fecChannel is the parity channel; both ends create it the same way.
func fecChannel(pc *rtc.PeerConnection) (*rtc.DataChannel, error) {
	ordered, negotiated, retransmits, id := false, true, uint16(0), fecID
	return pc.CreateDataChannel(fecLabel, &rtc.DataChannelInit{Ordered: &ordered, Negotiated: &negotiated, MaxRetransmits: &retransmits, ID: &id})
}

// ---- owner --------------------------------------------------------------------

// attach opens the parity channel on the owner's connection.
func (e *fecEncoder) attach(pc *rtc.PeerConnection) error {
	dc, err := fecChannel(pc)
	if err != nil {
		return err
	}
	dc.OnOpen(func() {
		send := func(b []byte) {
			// Parity is only worth it while it is fresh: drop it behind a queue.
			if dc.BufferedAmount() < fecBacklog {
				dc.Send(b)
			}
		}
		e.send.Store(&send)
	})
	dc.OnClose(func() { e.send.Store(nil) })
	return nil
}

type fecEncoder struct {
	interceptor.NoOp
	group atomic.Int32 // packets per group, follows the reported loss
	send  atomic.Pointer[func([]byte)]
	sent  atomic.Uint64

	mu   sync.Mutex
	base uint16
	n    int
	meta []byte
	xor  []byte

	// 13.3: the stronger parity (fecrs.go), for a friend that takes it
	strong  bool
	plan    atomic.Uint32 // packets of a group << 8 | parities
	rsGroup rsEncoder
	hold    uint8 // the loss it is ready for

	// 13.4: over whole frames (fecwide.go), for a friend that takes it
	wide      bool
	table     atomic.Pointer[wideTable]
	tableKey  uint32
	runs      atomic.Int32  // losses in a row, 0 on a narrow path (netControl.run)
	last      atomic.Uint32 // the last group: packets << 8 | parities
	wideGroup wideEncoder
}

func newFECEncoder() *fecEncoder {
	e := &fecEncoder{}
	e.group.Store(fecGroupMax)
	k, m := rsPlan(0, false)
	e.plan.Store(uint32(k<<8 | m))
	return e
}

func (e *fecEncoder) NewInterceptor(string) (interceptor.Interceptor, error) { return e, nil }

// BindLocalStream sees each video packet once, as numbered by the track;
// NACK retransmissions are written further in and do not pass here.
func (e *fecEncoder) BindLocalStream(_ *interceptor.StreamInfo, writer interceptor.RTPWriter) interceptor.RTPWriter {
	return interceptor.RTPWriterFunc(func(h *rtp.Header, payload []byte, a interceptor.Attributes) (int, error) {
		n, err := writer.Write(h, payload, a)
		if err == nil && len(payload) > 0 { // 13.1: probe padding is not protected
			e.add(h.SequenceNumber, h.Timestamp, h.Marker, payload)
		}
		return n, err
	})
}

// adapt picks the group size from the fraction lost, for a far friend with
// more in reserve (netControl.parity).
func (e *fecEncoder) adapt(fractionLost uint8, far bool) {
	// 13.3: one quiet report does not end a lossy spell.
	if fractionLost == 0 {
		e.hold = 0 // a full path (parity) or a clean one
	} else {
		e.hold = max(fractionLost, e.hold-min(e.hold, 1))
	}
	if e.wide {
		e.adaptWide(far)
	}
	n, m := rsPlan(e.hold, far)
	e.plan.Store(uint32(n<<8 | m))
	if far && fractionLost >= 2 && fractionLost < 64 {
		// A resend from far away takes longer than the picture can wait:
		// parity has to cover nearly everything.
		fractionLost *= 4
	}
	k := int32(fecGroupMax)
	if fractionLost >= 20 { // ≥ 8%
		k = fecGroupHeavy
	} else if fractionLost >= 8 { // ≥ 3%
		k = fecGroupMin
	} else if fractionLost >= 3 { // ≥ 1%
		k = 8
	}
	e.group.Store(k)
}

func (e *fecEncoder) add(seq uint16, ts uint32, marker bool, payload []byte) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.wide {
		e.addWide(seq, ts, marker, payload)
		return
	}
	if e.strong {
		e.addRS(seq, ts, marker, payload)
		return
	}
	if e.n > 0 && seq != e.base+uint16(e.n) {
		e.flush()
	}
	if e.n == 0 {
		e.base = seq
		e.meta = e.meta[:0]
		e.xor = e.xor[:0]
	}
	l := uint16(len(payload))
	if marker {
		l |= 0x8000
	}
	e.meta = binary.BigEndian.AppendUint32(e.meta, ts)
	e.meta = binary.BigEndian.AppendUint16(e.meta, l)
	for len(e.xor) < len(payload) {
		e.xor = append(e.xor, 0)
	}
	for i, b := range payload {
		e.xor[i] ^= b
	}
	e.n++
	if marker || e.n >= int(e.group.Load()) {
		e.flush()
	}
}

func (e *fecEncoder) flush() {
	if e.n == 0 {
		return
	}
	n := e.n
	e.n = 0
	send := e.send.Load()
	if send == nil || n < 2 && e.group.Load() == fecGroupMax {
		return // without loss a single packet is not worth a second copy
	}
	// 13.2: with loss it is: one packet left alone at the end of a frame had
	// no parity, and a frame waiting for it holds back all that follow. A
	// friend before 13.2 ignores a group of one.
	msg := make([]byte, 0, 4+len(e.meta)+len(e.xor))
	msg = append(msg, fecMagic, byte(n))
	msg = binary.BigEndian.AppendUint16(msg, e.base)
	msg = append(msg, e.meta...)
	msg = append(msg, e.xor...)
	(*send)(msg)
	e.sent.Add(1)
}

// fecLine is the owner's status addition: parity messages sent and group size.
func fecLine(e *fecEncoder) string {
	if e == nil {
		return ""
	}
	if e.strong {
		plan := e.plan.Load()
		if e.wide {
			plan = e.last.Load() // the last frame's
		}
		return " · FEC " + strconv.Itoa(int(plan&0xff)) + "/" + strconv.Itoa(int(plan>>8)) + " · чётность " + strconv.FormatUint(e.sent.Load(), 10)
	}
	return " · FEC 1/" + strconv.Itoa(int(e.group.Load())) + " · чётность " + strconv.FormatUint(e.sent.Load(), 10)
}

// ---- guest --------------------------------------------------------------------

type fecSlot struct {
	seq     uint16
	ok      bool
	payload []byte
}

type fecGroup struct {
	msg []byte
	at  time.Time
}

type fecDecoder struct {
	mu        sync.Mutex
	ring      [fecKeep]fecSlot
	latest    uint16
	seen      bool
	pt        uint8
	ssrc      uint32
	pending   []fecGroup
	groups    []*rsGroup // 13.3 (fecrs.go)
	out       chan *rtp.Packet
	recovered atomic.Uint64
	parities  atomic.Uint64
}

// protect picks the parity by what the friend takes.
func (e *fecEncoder) protect(strong, wide bool) {
	e.strong, e.wide = strong, strong && wide
	if e.wide {
		e.runs.Store(1)
		e.adaptWide(false)
	}
}

func newFECDecoder() *fecDecoder { return &fecDecoder{out: make(chan *rtp.Packet, 64)} }

// media records a received packet and returns packets it lets us rebuild.
func (d *fecDecoder) media(p *rtp.Packet) []*rtp.Packet {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.pt, d.ssrc = p.PayloadType, p.SSRC
	d.store(p.SequenceNumber, p.Payload)
	now := time.Now()
	var out []*rtp.Packet
	if len(d.groups) > 0 {
		out = d.mediaRS(now)
	}
	if len(d.pending) == 0 {
		return out
	}
	keep := d.pending[:0]
	for _, g := range d.pending {
		r, done := d.try(g.msg)
		out = append(out, r...)
		if !done && now.Sub(g.at) < 250*time.Millisecond {
			keep = append(keep, g)
		}
	}
	d.pending = keep
	return out
}

// parity takes one parity message and returns rebuilt packets, if any.
func (d *fecDecoder) parity(msg []byte) []*rtp.Packet {
	if len(msg) > 0 && msg[0] == rsMagic {
		d.mu.Lock()
		defer d.mu.Unlock()
		return d.parityRS(msg, time.Now())
	}
	if len(msg) < 4 || msg[0] != fecMagic || msg[1] < 1 || len(msg) < 4+int(msg[1])*fecMeta {
		return nil
	}
	d.parities.Add(1)
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.seen {
		return nil
	}
	r, done := d.try(msg)
	if !done {
		if len(d.pending) >= 32 {
			d.pending = d.pending[1:]
		}
		d.pending = append(d.pending, fecGroup{append([]byte(nil), msg...), time.Now()})
	}
	return r
}

func (d *fecDecoder) store(seq uint16, payload []byte) {
	if !d.seen || int16(seq-d.latest) > 0 {
		d.latest, d.seen = seq, true
	}
	s := &d.ring[seq%fecKeep]
	s.seq, s.ok, s.payload = seq, true, payload
}

func (d *fecDecoder) have(seq uint16) []byte {
	s := &d.ring[seq%fecKeep]
	if s.ok && s.seq == seq && int16(d.latest-seq) < fecKeep {
		return s.payload
	}
	return nil
}

// try rebuilds the one missing packet of a group. done: nothing more to do
// (rebuilt, complete or too old); false while two or more are missing.
func (d *fecDecoder) try(msg []byte) ([]*rtp.Packet, bool) {
	k := int(msg[1])
	base := binary.BigEndian.Uint16(msg[2:])
	if int16(d.latest-base) >= fecKeep/2 {
		return nil, true
	}
	xor := msg[4+k*fecMeta:]
	missing := -1
	for i := range k {
		if d.have(base+uint16(i)) == nil {
			if missing >= 0 {
				return nil, false
			}
			missing = i
		}
	}
	if missing < 0 {
		return nil, true
	}
	meta := msg[4+missing*fecMeta:]
	ts := binary.BigEndian.Uint32(meta)
	l := binary.BigEndian.Uint16(meta[4:])
	size := int(l & 0x7fff)
	if size > len(xor) {
		return nil, true
	}
	payload := append([]byte(nil), xor[:size]...)
	for i := range k {
		if i == missing {
			continue
		}
		for j, b := range d.have(base + uint16(i)) {
			if j < size {
				payload[j] ^= b
			}
		}
	}
	seq := base + uint16(missing)
	d.store(seq, payload)
	d.recovered.Add(1)
	return []*rtp.Packet{{Header: rtp.Header{Version: 2, PayloadType: d.pt, SequenceNumber: seq, Timestamp: ts, Marker: l&0x8000 != 0, SSRC: d.ssrc}, Payload: payload}}, true
}

// push hands rebuilt packets to the RTP pump without blocking the channel.
func (d *fecDecoder) push(ps []*rtp.Packet) {
	for _, p := range ps {
		select {
		case d.out <- p:
		default:
		}
	}
}
