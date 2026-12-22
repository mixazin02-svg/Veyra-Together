// SPDX-License-Identifier: GPL-3.0-only
package main

// 13.3: a stronger parity for friends of 13.3 and newer. The XOR parity of
// 10.2 (fec.go) rebuilds one packet of a group; a second loss in it waits for
// a resend, and from a friend 100 ms away every frame after it waits too.
// Here a group carries several parity packets, and any losses up to their
// number are rebuilt: a Reed–Solomon code over GF(2^8) with a Cauchy matrix,
// every square part of which can be inverted. For the same share of parity a
// larger group with more of them is far safer: at 2% loss one frame in
// thirty lost two packets of an XOR group of three; four parities for
// sixteen packets fail about once in ten thousand frames.
//
// The message also fits one network packet. The XOR message repeats every
// packet's timestamp and length and is always a little longer than SCTP
// sends in one piece, so it left as two packets and either loss spoiled it.
// Here the length is part of what is protected, and the group never spans
// two frames, so one timestamp serves it; the video's packets are 40 bytes
// smaller (rsPayloader).
//
//	0xFD, k, row | 0x80 when the last packet ends the frame, base sequence
//	number (u16 BE), timestamp (u32 BE), then the row: Σ c(row, j)·(length j
//	as u16 BE, payload j), padded to the longest packet.

import (
	"encoding/binary"
	"strings"
	"time"

	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
	rtc "github.com/pion/webrtc/v4"
)

const (
	rsMagic   = 0xfd
	rsHead    = 9
	rsMaxK    = wideK // of a group that comes; 24 and 8 before 13.4
	rsMaxRows = wideRows
	rsTrim    = 40 // bytes less in a video packet, so that its parity fits SCTP
	rsPending = 32 // groups waiting for more packets
	rsWait    = 250 * time.Millisecond
	rsFar     = 45 * time.Millisecond // from this round trip a resend comes too late
)

// gfMul is the multiplication table of GF(2^8), polynomial 0x11d.
var gfMul = func() (t [256][256]byte) {
	for a := 1; a < 256; a++ {
		for b := 1; b < 256; b++ {
			x, y, r := a, b, 0
			for ; y > 0; y >>= 1 {
				if y&1 != 0 {
					r ^= x
				}
				if x <<= 1; x > 255 {
					x ^= 0x11d
				}
			}
			t[a][b] = byte(r)
		}
	}
	return
}()

var gfInv = func() (t [256]byte) {
	for a := 1; a < 256; a++ {
		for b := 1; b < 256; b++ {
			if gfMul[a][b] == 1 {
				t[a] = byte(b)
			}
		}
	}
	return
}()

// rsCoef is the Cauchy matrix 1/(x + y) with x = 255 - row and y = packet.
func rsCoef(row, packet int) byte { return gfInv[byte(255-row)^byte(packet)] }

// gfAdd adds c·src to dst; dst is at least as long.
func gfAdd(dst, src []byte, c byte) {
	t := &gfMul[c]
	dst = dst[:len(src)]
	for i, b := range src {
		dst[i] ^= t[b]
	}
}

// rsAdd adds one packet, with its length in front, to a row.
func rsAdd(row, payload []byte, c byte) {
	gfAdd(row, []byte{byte(len(payload) >> 8), byte(len(payload))}, c)
	gfAdd(row[2:], payload, c)
}

// rsPlan picks the packets of a group and its parities by the loss in 1/256.
// Near friends get a lost packet back by a resend in time, and parity only
// saves them the wait; for a far one it has to cover nearly everything.
func rsPlan(loss uint8, far bool) (k, rows int) {
	switch {
	case far && loss < 1:
		return 14, 2 // the first losses come before the first report of them
	case far && loss < 4:
		return 14, 3
	case loss < 2: // under 0.8%
		return 12, 1
	case far && loss < 7: // up to 2.7%
		return 12, 4
	case far && loss < 13: // 5%
		return 12, 5
	case far:
		return 10, 5
	case loss < 5:
		return 14, 2
	case loss < 13:
		return 12, 3
	}
	return 12, 4
}

// rsRows is how many parities a group of n of k packets sends: a short one at
// the end of a frame needs fewer, but two still save it from a lost parity.
func rsRows(n, k, rows int) int {
	return max((n*rows+k-1)/k, min(rows, 2))
}

type rsEncoder struct {
	base    uint16
	ts      uint32
	n, k, m int
	rows    [rsMaxRows][]byte
}

// addRS is add (fec.go) for the stronger parity; the caller holds the lock.
func (e *fecEncoder) addRS(seq uint16, ts uint32, marker bool, payload []byte) {
	r := &e.rsGroup
	if r.n > 0 && (seq != r.base+uint16(r.n) || ts != r.ts) {
		e.flushRS(false)
	}
	if r.n == 0 {
		plan := e.plan.Load()
		r.base, r.ts, r.k, r.m = seq, ts, int(plan>>8), int(plan&0xff)
		for i := range r.rows {
			r.rows[i] = r.rows[i][:0]
		}
	}
	for i := range r.m {
		for len(r.rows[i]) < len(payload)+2 {
			r.rows[i] = append(r.rows[i], 0)
		}
		rsAdd(r.rows[i], payload, rsCoef(i, r.n))
	}
	if r.n++; marker || r.n >= r.k {
		e.flushRS(marker)
	}
}

func (e *fecEncoder) flushRS(marker bool) {
	r := &e.rsGroup
	n := r.n
	r.n = 0
	send := e.send.Load()
	if send == nil || n == 0 || n < 2 && r.m == 1 {
		return // without loss a single packet is not worth a second copy
	}
	for i := range rsRows(n, r.k, r.m) {
		(*send)(rsMessage(n, i, marker, r.base, r.ts, r.rows[i]))
		e.sent.Add(1)
	}
}

func rsMessage(k, row int, marker bool, base uint16, ts uint32, data []byte) []byte {
	if marker {
		row |= 0x80
	}
	msg := make([]byte, 0, rsHead+len(data))
	msg = append(msg, rsMagic, byte(k), byte(row))
	msg = binary.BigEndian.AppendUint16(msg, base)
	msg = binary.BigEndian.AppendUint32(msg, ts)
	return append(msg, data...)
}

type rsRow struct {
	index int
	data  []byte
}

type rsGroup struct {
	base   uint16
	k      int
	ts     uint32
	marker bool
	rows   []rsRow
	at     time.Time
}

// parityRS takes one parity message; the caller holds the lock.
func (d *fecDecoder) parityRS(msg []byte, now time.Time) []*rtp.Packet {
	if len(msg) < rsHead+3 || msg[1] < 1 || msg[1] > rsMaxK || msg[2]&0x7f >= rsMaxRows {
		return nil
	}
	d.parities.Add(1)
	if !d.seen {
		return nil
	}
	k, row := int(msg[1]), int(msg[2]&0x7f)
	base, ts := binary.BigEndian.Uint16(msg[3:]), binary.BigEndian.Uint32(msg[5:])
	at := -1
	for i, g := range d.groups {
		if g.base == base && g.ts == ts && g.k == k {
			at = i
		}
	}
	if at < 0 {
		if len(d.groups) >= rsPending {
			d.groups = append(d.groups[:0], d.groups[1:]...)
		}
		d.groups = append(d.groups, &rsGroup{base: base, k: k, ts: ts, marker: msg[2]&0x80 != 0, at: now})
		at = len(d.groups) - 1
	}
	g := d.groups[at]
	for _, r := range g.rows {
		if r.index == row || len(r.data) != len(msg)-rsHead {
			return nil // twice, or not of this group
		}
	}
	g.rows = append(g.rows, rsRow{row, append([]byte(nil), msg[rsHead:]...)})
	out, done := d.tryRS(g)
	if done {
		d.groups = append(d.groups[:at], d.groups[at+1:]...)
	}
	return out
}

// mediaRS looks whether a packet that came completes a waiting group.
func (d *fecDecoder) mediaRS(now time.Time) []*rtp.Packet {
	var out []*rtp.Packet
	keep := d.groups[:0]
	for _, g := range d.groups {
		r, done := d.tryRS(g)
		out = append(out, r...)
		if !done && now.Sub(g.at) < rsWait {
			keep = append(keep, g)
		}
	}
	d.groups = keep
	return out
}

// tryRS rebuilds the missing packets of a group once it has as many parities.
// done: nothing more to do (rebuilt, complete, too old or not valid).
func (d *fecDecoder) tryRS(g *rsGroup) ([]*rtp.Packet, bool) {
	if int16(d.latest-g.base) >= fecKeep/2 {
		return nil, true
	}
	var missing []int
	for j := range g.k {
		if d.have(g.base+uint16(j)) == nil {
			missing = append(missing, j)
		}
	}
	e := len(missing)
	if e == 0 {
		return nil, true
	}
	if e > len(g.rows) {
		return nil, false
	}
	// Each row less the packets that came leaves the missing ones; solve.
	size := len(g.rows[0].data)
	buf := make([][]byte, e)
	var a [rsMaxRows][rsMaxRows]byte
	for i := range e {
		r := g.rows[i]
		buf[i] = append([]byte(nil), r.data...)
		for j := range g.k {
			if p := d.have(g.base + uint16(j)); p != nil {
				if len(p)+2 > size {
					return nil, true
				}
				rsAdd(buf[i], p, rsCoef(r.index, j))
			}
		}
		for c, j := range missing {
			a[i][c] = rsCoef(r.index, j)
		}
	}
	for c := range e {
		pivot := c
		for pivot < e && a[pivot][c] == 0 {
			pivot++
		}
		if pivot == e {
			return nil, true
		}
		a[c], a[pivot] = a[pivot], a[c]
		buf[c], buf[pivot] = buf[pivot], buf[c]
		inv := &gfMul[gfInv[a[c][c]]]
		for x := range e {
			a[c][x] = inv[a[c][x]]
		}
		for x, b := range buf[c] {
			buf[c][x] = inv[b]
		}
		for r := range e {
			if f := a[r][c]; r != c && f != 0 {
				gfAdd(a[r][:e], a[c][:e], f)
				gfAdd(buf[r], buf[c], f)
			}
		}
	}
	out := make([]*rtp.Packet, 0, e)
	for i, j := range missing {
		n := int(binary.BigEndian.Uint16(buf[i]))
		if n == 0 || n+2 > size {
			return nil, true
		}
		seq := g.base + uint16(j)
		out = append(out, &rtp.Packet{Header: rtp.Header{Version: 2, PayloadType: d.pt, SequenceNumber: seq, Timestamp: g.ts, Marker: g.marker && j == g.k-1, SSRC: d.ssrc}, Payload: buf[i][2 : 2+n]})
	}
	for _, p := range out {
		d.store(p.SequenceNumber, p.Payload)
	}
	d.recovered.Add(uint64(e))
	return out, true
}

// rsPayloader makes video packets rsTrim bytes smaller than Pion's.
type rsPayloader struct{ rtp.Payloader }

func (p rsPayloader) Payload(mtu uint16, data []byte) [][]byte {
	return p.Payloader.Payload(mtu-rsTrim, data)
}

// trackOptions are the owner's track settings for this parity.
func (e *fecEncoder) trackOptions() []func(*rtc.TrackLocalStaticRTP) {
	if e == nil || !e.strong {
		return nil
	}
	return []func(*rtc.TrackLocalStaticRTP){rtc.WithPayloader(func(c rtc.RTPCodecCapability) (rtp.Payloader, error) {
		switch strings.ToLower(c.MimeType) {
		case strings.ToLower(rtc.MimeTypeH264):
			return rsPayloader{&codecs.H264Payloader{}}, nil
		case strings.ToLower(rtc.MimeTypeH265):
			return rsPayloader{&codecs.H265Payloader{}}, nil
		case strings.ToLower(rtc.MimeTypeAV1):
			return rsPayloader{&codecs.AV1Payloader{}}, nil
		}
		return nil, rtc.ErrNoPayloaderForCodec
	})}
}
