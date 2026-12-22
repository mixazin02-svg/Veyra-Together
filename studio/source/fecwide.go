// SPDX-License-Identifier: GPL-3.0-only
package main

// 13.4: the parity of 13.3 (fecrs.go) over whole frames. A group of 14
// packets with 3 parities survives any 3 losses in it, but Wi-Fi and mobile
// links lose packets in a row, and 4 of them, or 3 with the next one, broke
// the frame although its other groups had parities to spare. Here a group is
// the whole frame, up to wideK packets, so every parity helps every packet;
// the picture needs all of the frame anyway, so nothing waits longer. The
// message is the same as in 13.3, only the limits are larger (a friend of
// 13.4 says "fec3").
//
// How many parities: as many as leave a frame broken once in a few hundred
// or thousand frames (wideNear, wideFar) at the loss measured and with
// losses coming in runs as long as those measured. That is less than the
// fixed shares of 13.3 for steady losses and more for runs.

import (
	"math"
	"slices"
	"time"
)

const (
	wideK    = 48 // packets
	wideRows = 16 // parities
	wideRuns = 8  // a longer run is an overflow or a break: no parity helps

	wideNear = 2e-3 // frames broken: a near friend gets a resend in time
	wideFar  = 3e-4
)

// wideTable is the number of parities by the number of packets.
type wideTable [wideK + 1]uint8

// widePlan fills the table. loss is a share, run the length of the losses.
func widePlan(loss float64, run int, broken float64, narrow bool) *wideTable {
	run = min(max(run, 1), wideRuns)
	q := min(loss/float64(run), 0.5)
	t := &wideTable{}
	for n := 1; n <= wideK; n++ {
		p := 1
		most := max(2, (n+1)/2) // a small frame is not worth more than half as much again
		if narrow {
			most = (n + 2) / 3
		}
		// runs that start among n+p packets, each taking `run` of them
		for ; p < min(most, wideRows) && tail(n+p, q, p/run) > broken; p++ {
		}
		t[n] = uint8(max(p, int(t[n-1])))
	}
	return t
}

// tail is the chance of more than k events in n trials of chance q.
func tail(n int, q float64, k int) float64 {
	term := math.Pow(1-q, float64(n))
	sum := term
	for i := 1; i <= k; i++ {
		term *= float64(n-i+1) / float64(i) * q / (1 - q)
		sum += term
	}
	return 1 - sum
}

// adaptWide follows adapt (fec.go) for whole frames; hold is set there.
func (e *fecEncoder) adaptWide(far bool) {
	run := int(e.runs.Load())
	key := uint32(e.hold)<<16 | uint32(run)<<8
	loss, broken := 0.003, wideNear
	if far {
		key |= 1
		loss, broken = 0.005, wideFar
	}
	narrow := run == 0 // no room to spare: a near friend's resend is cheaper than parity
	if narrow {
		broken *= 5
	}
	if far {
		run = max(run, 2)
	}
	if e.table.Load() != nil && key == e.tableKey {
		return
	}
	// half as much again: the loss of the last second is a guess at the next
	loss = 1.5 * max(loss, float64(e.hold)/256)
	e.tableKey = key
	e.table.Store(widePlan(loss, run, broken, narrow))
}

type wideEncoder struct {
	base   uint16
	ts     uint32
	n      int
	packet [wideK][]byte
	row    []byte
}

// addWide is add (fec.go) for whole frames; the caller holds the lock. The
// packets are kept until the group is whole: only then is the number of
// parities known.
func (e *fecEncoder) addWide(seq uint16, ts uint32, marker bool, payload []byte) {
	w := &e.wideGroup
	if w.n > 0 && (seq != w.base+uint16(w.n) || ts != w.ts) {
		e.flushWide(false)
	}
	if w.n == 0 {
		w.base, w.ts = seq, ts
	}
	w.packet[w.n] = append(w.packet[w.n][:0], payload...)
	if w.n++; marker || w.n == wideK {
		e.flushWide(marker)
	}
}

func (e *fecEncoder) flushWide(marker bool) {
	w := &e.wideGroup
	n := w.n
	w.n = 0
	send, t := e.send.Load(), e.table.Load()
	if send == nil || t == nil || n == 0 {
		return
	}
	size := 0
	for _, p := range w.packet[:n] {
		size = max(size, len(p)+2)
	}
	rows := int(t[n])
	e.last.Store(uint32(n<<8 | rows))
	for i := range rows {
		w.row = slices.Grow(w.row[:0], size)[:size]
		clear(w.row)
		for j, p := range w.packet[:n] {
			rsAdd(w.row, p, rsCoef(i, j))
		}
		(*send)(rsMessage(n, i, marker, w.base, w.ts, w.row))
		e.sent.Add(1)
	}
}

// lossRuns measures how many packets are lost in a row, by the friend's TWCC
// reports (bwe.go).
type lossRuns struct {
	now  int // the run being counted
	last [32]struct {
		n  int
		at time.Time
	}
	i int
}

const lossRunKeep = 30 * time.Second

func (r *lossRuns) packet(lost bool, at time.Time) {
	if lost {
		r.now++
		return
	}
	if r.now > 0 && r.now <= wideRuns {
		r.last[r.i%len(r.last)] = struct {
			n  int
			at time.Time
		}{r.now, at}
		r.i++
	}
	r.now = 0
}

// length is the run that nine of ten do not exceed; 1 without runs.
func (r *lossRuns) length(now time.Time) int {
	var all []int
	for _, l := range r.last {
		if l.n > 0 && now.Sub(l.at) < lossRunKeep {
			all = append(all, l.n)
		}
	}
	if len(all) == 0 {
		return 1
	}
	slices.Sort(all)
	return all[(len(all)*9-1)/10]
}
