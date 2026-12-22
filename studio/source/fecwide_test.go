// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"math/rand"
	"testing"
	"time"

	"github.com/pion/rtp"
)

// 13.4: a group is the whole frame: any losses up to the number of parities
// come back, runs of them included.
func TestFECWideRebuilds(t *testing.T) {
	rnd := rand.New(rand.NewSource(5))
	for round := range 300 {
		e, parity := rsTestEncoder(12, 1)
		e.protect(true, true)
		e.runs.Store(int32(1 + rnd.Intn(5)))
		e.adapt(uint8(rnd.Intn(20)), round%2 == 0)
		n := 1 + rnd.Intn(110)
		d := newFECDecoder()
		d.media(&rtp.Packet{Header: rtp.Header{SequenceNumber: 65499, PayloadType: 105, SSRC: 7}, Payload: []byte("before")})
		var sent []*rtp.Packet
		for i := range n {
			p := &rtp.Packet{Header: rtp.Header{SequenceNumber: uint16(65500 + i), Timestamp: 900, Marker: i == n-1, PayloadType: 105, SSRC: 7}, Payload: make([]byte, 1+rnd.Intn(1140))}
			rnd.Read(p.Payload)
			sent = append(sent, p)
			e.add(p.SequenceNumber, p.Timestamp, p.Marker, p.Payload)
		}
		groups := (n + wideK - 1) / wideK
		table := e.table.Load()
		want := 0
		for g := range groups {
			want += int(table[min(wideK, n-g*wideK)])
		}
		if len(*parity) != want {
			t.Fatalf("%d parities for %d packets, want %d", len(*parity), n, want)
		}
		// a run of losses in the first group as long as it has parities
		first := min(n, wideK)
		run := min(int(table[first]), first)
		at := rnd.Intn(first - run + 1)
		got := map[uint16]*rtp.Packet{}
		for i, p := range sent {
			if i >= at && i < at+run {
				continue
			}
			for _, r := range d.media(p) {
				got[r.SequenceNumber] = r
			}
		}
		for _, m := range *parity {
			for _, r := range d.parity(m) {
				got[r.SequenceNumber] = r
			}
		}
		for i := at; i < at+run; i++ {
			r := got[sent[i].SequenceNumber]
			if r == nil || !bytes.Equal(r.Payload, sent[i].Payload) || r.Marker != sent[i].Marker || r.Timestamp != 900 {
				t.Fatalf("round %d: packet %d of %d not rebuilt (run of %d at %d)", round, i, n, run, at)
			}
		}
	}
}

// The parities follow the loss, its runs and the distance.
func TestFECWidePlan(t *testing.T) {
	share := func(loss float64, run int, broken float64, n int) int {
		return int(widePlan(loss, run, broken, false)[n])
	}
	if clean := share(0.0045, 1, wideNear, 37); clean < 1 || clean > 3 {
		t.Fatal("quiet near path", clean)
	}
	near, far, runs := share(0.03, 1, wideNear, 37), share(0.03, 1, wideFar, 37), share(0.03, 4, wideFar, 37)
	if near < 3 || far < near || runs <= far || runs > wideRows {
		t.Fatal(near, far, runs)
	}
	for _, loss := range []float64{0.001, 0.03, 0.2, 0.5} {
		tab := widePlan(loss, 3, wideFar, loss == 0.03)
		for n := 1; n <= wideK; n++ {
			if tab[n] < 1 || tab[n] > wideRows || tab[n] < tab[n-1] {
				t.Fatal(loss, n, tab[n])
			}
		}
	}
	var r lossRuns
	now := time.Now()
	if r.length(now) != 1 {
		t.Fatal("no losses")
	}
	for range 20 {
		for i := range 20 {
			r.packet(i < 3, now)
		}
	}
	if r.length(now) != 3 {
		t.Fatal("runs of 3:", r.length(now))
	}
	for i := range 100 { // an overflow is not a run
		r.packet(i < 99, now)
	}
	if r.length(now) != 3 || r.length(now.Add(time.Minute)) != 1 {
		t.Fatal(r.length(now))
	}
}

func BenchmarkFECWide(b *testing.B) {
	e, out := rsTestEncoder(12, 1)
	e.protect(true, true)
	e.adapt(6, true)
	p := bytes.Repeat([]byte{9}, 1148)
	b.SetBytes(int64(len(p)))
	for i := range b.N {
		e.add(uint16(i), uint32(i/37), i%37 == 36, p)
		*out = (*out)[:0]
	}
}
