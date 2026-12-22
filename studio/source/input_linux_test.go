package main

import (
	"encoding/binary"
	"math/rand"
	"sync"
	"testing"
	"time"
)

func state(buttons uint16, lx int16) report {
	var r report
	binary.LittleEndian.PutUint16(r[:2], buttons)
	binary.LittleEndian.PutUint16(r[4:], uint16(lx))
	return r
}
func buttonsOf(r report) uint16 { return binary.LittleEndian.Uint16(r[:2]) }

func TestPacketFormat(t *testing.T) {
	r := state(4096, -1200)
	edges := []edge{{1, 4096, 0, 255, 12}, {2, 0, 0, 0, 3}}
	seq, got, h, ok := parsePacket(encodePacket(0xfffffffe, r, edges))
	if !ok || seq != 0xfffffffe || got != r || len(h) != 2 || h[0] != edges[0] || h[1] != edges[1] {
		t.Fatal("round trip", seq, got, h)
	}
	if _, _, _, ok := parsePacket(encodePacket(5, r, nil)[:15]); ok {
		t.Fatal("short packet")
	}
	bad := encodePacket(5, r, edges)
	bad[16] = 3
	if _, _, _, ok := parsePacket(bad); ok {
		t.Fatal("edge count")
	}
	if len(encodePacket(1, r, make([]edge, 9))) != 16+1+maxEdges*edgeSize {
		t.Fatal("history bound")
	}
}

func TestEngineOrdering(t *testing.T) {
	stats.reset()
	var e inputEngine
	now := time.Now()
	feed := func(seq uint32, b uint16, edges ...edge) []report {
		now = now.Add(4 * time.Millisecond)
		out, ok := e.accept(srcPanel, encodePacket(seq, state(b, 0), edges), now)
		if !ok {
			t.Fatal("rejected")
		}
		return out
	}
	// Sequence wraps around without a reset.
	if len(feed(0xffffffff, 0)) != 1 || len(feed(0, 0)) != 1 || len(feed(1, 0)) != 1 {
		t.Fatal("wraparound")
	}
	if feed(1, 0) != nil || feed(0, 0) != nil {
		t.Fatal("duplicate or late packet delivered")
	}
	// Packet 2 (A pressed) is lost; packet 3 releases A and remembers the edge.
	out := feed(3, 0, edge{seq: 2, buttons: 4096, age: 4})
	if len(out) != 2 || buttonsOf(out[0]) != 4096 || buttonsOf(out[1]) != 0 {
		t.Fatal("lost press not replayed", out)
	}
	// Late packet 2 must not press A again.
	if feed(2, 4096) != nil {
		t.Fatal("reordered press replayed twice")
	}
	// An edge the owner already applied is not replayed.
	if out := feed(4, 0, edge{seq: 2, buttons: 4096, age: 8}); len(out) != 1 {
		t.Fatal("duplicate edge", out)
	}
	// Too old: dropped rather than pressing late.
	if out := feed(6, 0, edge{seq: 5, buttons: 8192, age: edgeMaxAge + 1}); len(out) != 1 {
		t.Fatal("stale edge replayed")
	}
	s := stats.snapshot()
	if s["duplicate"].(uint64) != 1 || s["late"].(uint64) != 2 || s["replayedEdges"].(uint64) != 1 || s["staleEdges"].(uint64) != 1 || s["lost"].(uint64) != 2 {
		t.Fatal("stats", s)
	}
}

func TestEngineSources(t *testing.T) {
	var e inputEngine
	now := time.Now()
	e.accept(srcPanel, encodePacket(900, report{}, nil), now)
	if out, _ := e.accept(srcNative, encodePacket(1, report{}, nil), now.Add(10*time.Millisecond)); out != nil {
		t.Fatal("two senders interleaved")
	}
	if out, _ := e.accept(srcNative, encodePacket(1, report{}, nil), now.Add(100*time.Millisecond)); len(out) != 1 {
		t.Fatal("switch to native after the panel went quiet")
	}
}

func TestQueueKeepsTransitions(t *testing.T) {
	q := newPadQueue()
	now := time.Now()
	for i := range 5 {
		q.push(state(0, int16(i*100)).slice(), now) // analog only: coalesced
	}
	q.push(state(4096, 500).slice(), now)
	q.push(state(0, 600).slice(), now)
	q.push(state(0, 700).slice(), now)
	var got []report
	var times []time.Time
	done := make(chan struct{})
	var mu sync.Mutex
	go q.drain(done, func(b []byte) error {
		mu.Lock()
		var r report
		copy(r[:], b)
		got = append(got, r)
		times = append(times, time.Now())
		mu.Unlock()
		return nil
	})
	time.Sleep(60 * time.Millisecond)
	mu.Lock()
	if len(got) != 3 || buttonsOf(got[1]) != 4096 || buttonsOf(got[2]) != 0 || int16(binary.LittleEndian.Uint16(got[2][4:])) != 700 {
		t.Fatal("order", got)
	}
	if held := times[2].Sub(times[1]); held < minHold-time.Millisecond {
		t.Fatal("press too short", held)
	}
	got = nil
	mu.Unlock()
	// Neutral overtakes everything queued.
	for i := range 40 {
		q.push(state(uint16(1<<(i%16)), 0).slice(), now)
	}
	q.push(nil, now)
	time.Sleep(60 * time.Millisecond)
	close(done)
	mu.Lock()
	defer mu.Unlock()
	if len(got) == 0 || got[len(got)-1] != (report{}) {
		t.Fatal("release not last", len(got))
	}
}

func (r report) slice() []byte { return append([]byte(nil), r[:]...) }

// recorder is a backend that remembers every delivered state.
type recorder struct {
	mu  sync.Mutex
	all []report
}

func (r *recorder) name() string { return "recorder" }
func (r *recorder) ready() bool  { return true }
func (r *recorder) neutral()     { r.write(report{}) }
func (r *recorder) close()       { r.write(report{}) }
func (r *recorder) write(p report) bool {
	r.mu.Lock()
	r.all = append(r.all, p)
	r.mu.Unlock()
	return true
}
func (r *recorder) presses() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, down := 0, false
	for _, p := range r.all {
		if d := buttonsOf(p)&4096 != 0; d && !down {
			n++
			down = true
		} else if !d {
			down = false
		}
	}
	return n
}

// Short presses over a lossy link: each 12 ms press, 30 % packet loss.
func TestShortPressesUnderLoss(t *testing.T) {
	run := func(history bool) (int, int) {
		rec := &recorder{}
		b := &bridge{pad: rec, armed: true}
		rng := rand.New(rand.NewSource(7))
		s := &padSender{slot: 1, gate: true}
		send := func(pkt []byte) {
			if rng.Float64() < 0.30 {
				return
			}
			if !history {
				pkt = pkt[:packetV1]
			}
			b.Lock()
			b.feed(srcNative, pkt)
			b.Unlock()
		}
		now := time.Now()
		const presses = 300
		for i := 0; i < presses; i++ {
			for tick := 0; tick < 15; tick++ { // 60 ms per cycle at 250 Hz
				var st sdlState
				st.Slot = 1
				if tick < 3 {
					st.Buttons = 1 // A, held for 12 ms
				}
				s.build([]sdlState{st}, true, now, func(p []byte) bool { send(p); return true })
				now = now.Add(4 * time.Millisecond)
			}
		}
		return rec.presses(), presses
	}
	gotOld, total := run(false)
	gotNew, _ := run(true)
	t.Logf("delivered presses at 30%% loss: without history %d/%d, with history %d/%d", gotOld, total, gotNew, total)
	if gotNew < total*99/100 || gotNew <= gotOld {
		t.Fatal("short presses lost")
	}
}

func TestNoStuckButtons(t *testing.T) {
	rec := &recorder{}
	b := &bridge{pad: rec, armed: true}
	b.Lock()
	b.feed(srcPanel, encodePacket(1, state(4096, 9000), nil))
	b.Unlock()
	b.tick(b.last.Add(310 * time.Millisecond)) // link stalls
	if last := rec.all[len(rec.all)-1]; last != (report{}) {
		t.Fatal("watchdog did not release")
	}
	b.Lock()
	b.feed(srcPanel, encodePacket(2, state(4096, 9000), nil))
	b.stop() // revocation
	b.armed = true
	b.pad = rec
	// After a new grant, an old sequence must not replay an earlier press.
	out, _ := b.engine.accept(srcPanel, encodePacket(3, report{}, []edge{{seq: 2, buttons: 4096}}), time.Now())
	b.Unlock()
	if len(out) != 1 || rec.all[len(rec.all)-1] != (report{}) {
		t.Fatal("stale input after revocation")
	}
}

func TestSDLMapping(t *testing.T) {
	var st sdlState
	st.Buttons = 1 | 1<<12 | 1<<9 // A, DPadUp, Menu
	st.Axes = [6]int16{32767, -32768, 1000, 0, 32767, 16384}
	r := sdlReport(st, defaultZone)
	if buttonsOf(r) != 4096|1|16 || r[2] != 255 || r[3] != 128 {
		t.Fatal("buttons/triggers", r)
	}
	if int16(binary.LittleEndian.Uint16(r[4:])) != 32767 || int16(binary.LittleEndian.Uint16(r[6:])) != 32767 || binary.LittleEndian.Uint16(r[8:]) != 0 {
		t.Fatal("axes/deadzone", r)
	}
	k := state(8192, -32767)
	m := merge(r, k)
	if buttonsOf(m) != 4096|1|16|8192 || int16(binary.LittleEndian.Uint16(m[4:])) != -32767 {
		t.Fatal("keyboard overlay")
	}
}
