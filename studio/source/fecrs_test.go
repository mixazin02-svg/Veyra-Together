// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"math/rand"
	"testing"

	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
)

func rsTestEncoder(k, m int) (*fecEncoder, *[][]byte) {
	e := newFECEncoder()
	e.strong = true
	e.plan.Store(uint32(k<<8 | m))
	out := &[][]byte{}
	send := func(b []byte) { *out = append(*out, append([]byte(nil), b...)) }
	e.send.Store(&send)
	return e, out
}

// 13.3: any losses up to the number of parities come back, whatever the
// order, and the parities may be lost too.
func TestFECStrongRebuilds(t *testing.T) {
	rnd := rand.New(rand.NewSource(3))
	for round := range 400 {
		k, m := 1+rnd.Intn(rsMaxK), 2+rnd.Intn(rsMaxRows-1)
		e, parity := rsTestEncoder(k, m)
		d := newFECDecoder()
		d.media(&rtp.Packet{Header: rtp.Header{SequenceNumber: 65519, PayloadType: 105, SSRC: 7}, Payload: []byte("before")})
		var sent []*rtp.Packet
		for i := range k {
			p := &rtp.Packet{Header: rtp.Header{SequenceNumber: uint16(65520 + i), Timestamp: 900, Marker: i == k-1, PayloadType: 105, SSRC: 7}, Payload: make([]byte, 1+rnd.Intn(1140))}
			rnd.Read(p.Payload)
			sent = append(sent, p)
			e.add(p.SequenceNumber, p.Timestamp, p.Marker, p.Payload)
		}
		if len(*parity) != m {
			t.Fatalf("%d parities, want %d", len(*parity), m)
		}
		lost := map[int]bool{}
		for _, i := range rnd.Perm(k + m)[:m] {
			lost[i] = true
		}
		var got []*rtp.Packet
		for _, i := range rnd.Perm(k + m) {
			switch {
			case lost[i]:
			case i < k:
				got = append(got, d.media(sent[i])...)
			default:
				got = append(got, d.parity((*parity)[i-k])...)
			}
		}
		rebuilt := map[uint16]*rtp.Packet{}
		for _, p := range got {
			rebuilt[p.SequenceNumber] = p
		}
		for i := range k {
			w := sent[i]
			r := rebuilt[w.SequenceNumber]
			if r == nil && lost[i] {
				t.Fatalf("round %d: packet %d of %d+%d not rebuilt", round, i, k, m)
			}
			if r != nil && (!bytes.Equal(r.Payload, w.Payload) || r.Timestamp != 900 || r.Marker != w.Marker || r.SSRC != 7 || r.PayloadType != 105) {
				t.Fatalf("round %d: packet %d rebuilt wrong", round, i)
			}
		}
		if len(d.groups) != 0 && len(lost) == m {
			// parities after the group was whole must not pile up
			t.Fatalf("%d groups left", len(d.groups))
		}
	}
}

// Broken and foreign messages neither panic nor give packets.
func TestFECStrongGarbage(t *testing.T) {
	rnd := rand.New(rand.NewSource(4))
	d := newFECDecoder()
	for i := range 40 {
		d.media(&rtp.Packet{Header: rtp.Header{SequenceNumber: uint16(i * 2)}, Payload: bytes.Repeat([]byte{1}, 1+rnd.Intn(300))})
	}
	for range 50_000 {
		b := make([]byte, rnd.Intn(60))
		rnd.Read(b)
		if len(b) > 5 {
			b[0], b[1], b[2], b[3], b[4] = rsMagic, b[1]%30, b[2]%12, 0, b[4]%100
		}
		for _, p := range d.parity(b) {
			if len(p.Payload) == 0 || len(p.Payload) > 60 {
				t.Fatal("packet of", len(p.Payload))
			}
		}
	}
	if len(d.groups) > rsPending {
		t.Fatal("groups", len(d.groups))
	}
}

// One parity leaves as one network packet: SCTP sends up to 1160 bytes whole.
func TestFECStrongFits(t *testing.T) {
	const whole = 1191 - 12 - 16 - (1191-12-16)%4 // Pion's initial MTU less its headers
	data := append([]byte{0, 0, 0, 1, 0x41}, bytes.Repeat([]byte{7}, 9000)...)
	e, parity := rsTestEncoder(12, 2)
	for i, p := range (rsPayloader{&codecs.H264Payloader{}}).Payload(1188, data) {
		e.add(uint16(i), 1, false, p)
	}
	e.add(100, 2, true, []byte{1})
	if len(*parity) == 0 {
		t.Fatal("no parity")
	}
	for _, m := range *parity {
		if len(m) > whole {
			t.Fatalf("parity of %d bytes, %d fit", len(m), whole)
		}
	}
}

// A lone parity follows a quiet network; loss adds more, distance more yet.
func TestFECStrongPlan(t *testing.T) {
	e, parity := rsTestEncoder(12, 1)
	e.add(1, 1, true, []byte("alone"))
	if len(*parity) != 0 {
		t.Fatal("parity for a single packet without loss")
	}
	rows := func() int { return int(e.plan.Load() & 0xff) }
	e.adapt(5, false)
	near := rows()
	e.adapt(5, true)
	if near < 2 || rows() <= near {
		t.Fatal("near", near, "far", rows())
	}
	e.adapt(0, false)
	if rows() != 1 {
		t.Fatal("full path", rows())
	}
	for loss := range 256 {
		for _, far := range []bool{false, true} {
			if k, m := rsPlan(uint8(loss), far); k > rsMaxK || m > rsMaxRows || m < 1 {
				t.Fatal(k, m)
			}
		}
	}
}

func BenchmarkFECStrong(b *testing.B) {
	e, out := rsTestEncoder(12, 5)
	p := bytes.Repeat([]byte{9}, 1148)
	b.SetBytes(int64(len(p)))
	for i := range b.N {
		e.add(uint16(i), 1, false, p)
		*out = (*out)[:0]
	}
}
