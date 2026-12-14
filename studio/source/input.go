// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/binary"
	"math"
	"slices"
	"sync"
	"time"
)

// Guest → owner input packets.
//
//	v1: seq u32 BE | report[12]                                   (16 bytes)
//	v2: v1 | count u8 | count × edge                               (17 + 10·count)
//	edge: seq u32 BE | buttons u16 LE | LT u8 | RT u8 | age u16 LE ms
//
// The edge history lists the most recent button/trigger transitions the guest
// already sent. When the packet that carried a transition is lost or arrives
// late, the owner replays it before the newer state, so a short press is never
// replaced by its own release. Axes are always "latest state wins".
const (
	packetV1      = 16
	edgeSize      = 10
	maxEdges      = 4
	edgeMaxAge    = 150 // ms; older transitions are not replayed
	sourceQuiet   = 60 * time.Millisecond
	triggerDigits = 64 // trigger level treated as "pressed" for edge tracking
)

type edge struct {
	seq     uint32
	buttons uint16
	lt, rt  uint8
	age     uint16
}

const (
	srcPanel  uint8 = iota // owner panel: WebRTC DataChannel → JavaScript → /input
	srcNative              // owner Go: native Pion DataChannel
	srcLegacy              // 12-byte reports without a sequence number
)

func newer(a, b uint32) bool { return int32(a-b) > 0 }

func digital(r report) uint32 {
	v := uint32(binary.LittleEndian.Uint16(r[:2]))
	if r[2] >= triggerDigits {
		v |= 1 << 16
	}
	if r[3] >= triggerDigits {
		v |= 1 << 17
	}
	return v
}

func parsePacket(b []byte) (seq uint32, r report, edges []edge, ok bool) {
	if len(b) < packetV1 {
		return
	}
	if len(b) > packetV1 {
		n := int(b[packetV1])
		if n > maxEdges || len(b) != packetV1+1+n*edgeSize {
			return
		}
		edges = make([]edge, n)
		for i := range edges {
			e := b[packetV1+1+i*edgeSize:]
			edges[i] = edge{binary.BigEndian.Uint32(e), binary.LittleEndian.Uint16(e[4:]), e[6], e[7], binary.LittleEndian.Uint16(e[8:])}
		}
	}
	seq = binary.BigEndian.Uint32(b)
	copy(r[:], b[4:packetV1])
	return seq, r, edges, true
}

func encodePacket(seq uint32, r report, edges []edge) []byte {
	if len(edges) > maxEdges {
		edges = edges[len(edges)-maxEdges:]
	}
	size := packetV1
	if len(edges) > 0 {
		size += 1 + len(edges)*edgeSize
	}
	b := make([]byte, size)
	binary.BigEndian.PutUint32(b, seq)
	copy(b[4:], r[:])
	if len(edges) > 0 {
		b[packetV1] = byte(len(edges))
		for i, e := range edges {
			o := b[packetV1+1+i*edgeSize:]
			binary.BigEndian.PutUint32(o, e.seq)
			binary.LittleEndian.PutUint16(o[4:], e.buttons)
			o[6], o[7] = e.lt, e.rt
			binary.LittleEndian.PutUint16(o[8:], e.age)
		}
	}
	return b
}

// inputEngine orders packets from one guest, drops duplicates and stale
// reordering, and reconstructs button transitions lost in between.
type inputEngine struct {
	has     bool
	last    uint32
	source  uint8
	lastAt  time.Time
	applied report
}

func (e *inputEngine) reset() { *e = inputEngine{} }

// accept returns the states to deliver, oldest first. ok is false for a malformed packet.
func (e *inputEngine) accept(src uint8, pkt []byte, now time.Time) (out []report, ok bool) {
	seq, r, edges, ok := parsePacket(pkt)
	if !ok {
		return nil, false
	}
	stats.Lock()
	defer stats.Unlock()
	stats.received++
	stats.path = [...]string{"panel", "native", "legacy"}[src]
	if e.has && src != e.source {
		if now.Sub(e.lastAt) < sourceQuiet {
			stats.foreign++
			return nil, true
		}
		e.has = false
	}
	e.source = src
	if e.has {
		switch {
		case seq == e.last:
			stats.duplicate++
			return nil, true
		case !newer(seq, e.last):
			stats.late++
			return nil, true
		}
		if gap := seq - e.last - 1; gap < 1<<20 {
			stats.lost += uint64(gap)
		}
		stats.arrival.add(ms(now.Sub(e.lastAt)))
		slices.SortFunc(edges, func(a, b edge) int {
			if newer(a.seq, b.seq) {
				return 1
			}
			if a.seq == b.seq {
				return 0
			}
			return -1
		})
		prev := digital(e.applied)
		for _, h := range edges {
			if !newer(h.seq, e.last) || !newer(seq, h.seq) {
				continue // already delivered, or not older than the current state
			}
			if h.age > edgeMaxAge {
				stats.stale++
				continue
			}
			s := r
			binary.LittleEndian.PutUint16(s[:2], h.buttons)
			s[2], s[3] = h.lt, h.rt
			if d := digital(s); d != prev {
				out = append(out, s)
				prev = d
				stats.replayed++
			}
		}
	}
	out = append(out, r)
	e.has, e.last, e.lastAt, e.applied = true, seq, now, r
	return out, true
}

// Percentile window over the most recent samples. Monotonic clock only.
type window struct {
	buf  [2048]float64
	n, i int
}

func (w *window) add(v float64) {
	w.buf[w.i] = v
	w.i = (w.i + 1) % len(w.buf)
	w.n = min(w.n+1, len(w.buf))
}
func (w *window) summary() map[string]any {
	if w.n == 0 {
		return map[string]any{"n": 0}
	}
	s := slices.Clone(w.buf[:w.n])
	slices.Sort(s)
	at := func(p float64) float64 {
		return math.Round(s[min(w.n-1, int(math.Ceil(p*float64(w.n)))-1)]*100) / 100
	}
	return map[string]any{"n": w.n, "p50": at(.5), "p95": at(.95), "p99": at(.99), "max": math.Round(s[w.n-1]*100) / 100}
}
func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }

// Process-wide input diagnostics. The owner fills the receive side, the guest the send side.
var stats inputStats

type inputStats struct {
	sync.Mutex
	counters
}
type counters struct {
	since                                                     time.Time
	received, duplicate, late, lost, replayed, stale, foreign uint64
	queued, coalesced, overflow, delivered, held, neutral     uint64
	sent, polls                                               uint64
	arrival, queue, rtt, poll, cpu                            window
	maxQueue                                                  int
	path                                                      string
}

func (s *inputStats) snapshot() map[string]any {
	s.Lock()
	defer s.Unlock()
	return map[string]any{
		"seconds": math.Round(time.Since(s.since).Seconds()), "path": s.path,
		"received": s.received, "duplicate": s.duplicate, "late": s.late, "lost": s.lost,
		"replayedEdges": s.replayed, "staleEdges": s.stale, "otherSource": s.foreign,
		"queued": s.queued, "coalesced": s.coalesced, "overflow": s.overflow, "delivered": s.delivered,
		"heldRelease": s.held, "neutral": s.neutral, "maxQueue": s.maxQueue,
		"sent": s.sent, "polls": s.polls,
		"arrivalMs": s.arrival.summary(), "toXboxMs": s.queue.summary(), "rttMs": s.rtt.summary(),
		"pollMs": s.poll.summary(), "cpuPercent": s.cpu.summary(),
	}
}
func (s *inputStats) reset() {
	s.Lock()
	defer s.Unlock()
	s.counters = counters{since: time.Now(), path: s.path}
}

func init() { stats.since = time.Now() }
