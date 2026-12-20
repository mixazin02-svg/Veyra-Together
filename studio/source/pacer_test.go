// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"sync"
	"testing"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
)

type pacedSink struct {
	mu   sync.Mutex
	seqs []uint16
	at   []time.Time
	data [][]byte
	ext  [][]byte
}

func (s *pacedSink) Write(h *rtp.Header, p []byte, _ interceptor.Attributes) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seqs = append(s.seqs, h.SequenceNumber)
	s.at = append(s.at, time.Now())
	// 13.1: the pacer reuses its buffers once Write returns, as every
	// writer after it may assume: keep a copy.
	s.data = append(s.data, append([]byte(nil), p...))
	if ext := h.GetExtension(3); ext != nil {
		s.ext = append(s.ext, append([]byte(nil), ext...))
	}
	return len(p), nil
}

func (s *pacedSink) wait(t *testing.T, n int) (first, last time.Time) {
	t.Helper()
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		s.mu.Lock()
		if len(s.seqs) >= n {
			first, last = s.at[0], s.at[n-1]
			s.mu.Unlock()
			return
		}
		s.mu.Unlock()
	}
	t.Fatalf("only %d of %d packets left the pacer", len(s.seqs), n)
	return
}

// sendFrame writes one frame of n packets of 1200 bytes, as WriteSample does.
func sendFrame(t *testing.T, w interceptor.RTPWriter, seq *uint16, n int) time.Time {
	t.Helper()
	buf := make([]byte, 1200)
	start := time.Now()
	for i := 0; i < n; i++ {
		buf[0] = byte(*seq)
		h := &rtp.Header{Version: 2, SequenceNumber: *seq, Marker: i == n-1}
		if _, err := w.Write(h, buf, nil); err != nil {
			t.Fatal(err)
		}
		*seq++
	}
	if d := time.Since(start); d > 20*time.Millisecond {
		t.Fatalf("the track waited %v for the pacer", d)
	}
	return start
}

func TestPacerRates(t *testing.T) {
	r, b := pacing(20, "p2p", false)
	if r != 35e6 || b != 10<<10 && b < int64(35e6/8/1000*4) {
		t.Fatal(r, b)
	}
	if r, b := pacing(20, "lan", false); r != 50e6 || b != 256<<10 {
		t.Fatal("lan", r, b)
	}
	if r, _ := pacing(20, "turn", true); r != 28e6 {
		t.Fatal("congested", r)
	}
	if r, _ := pacing(1, "p2p", false); r != 1.8e6 {
		t.Fatal("floor", r)
	}
	// The bucket holds at least four milliseconds of the rate.
	for _, m := range []int{3, 10, 35, 50} {
		for _, path := range []string{"lan", "p2p", "turn"} {
			for _, c := range []bool{false, true} {
				r, b := pacing(m, path, c)
				if float64(b) < float64(r)/8/1000*4-1 || r < int64(m)*1e6 {
					t.Fatal(m, path, c, r, b)
				}
			}
		}
	}
}

func TestPacerSpreadsFrame(t *testing.T) {
	p := newPacer()
	defer p.Close()
	p.setTarget(20, "p2p", false) // 35 Mbit/s
	sink := &pacedSink{}
	w := p.BindLocalStream(&interceptor.StreamInfo{}, sink)
	var seq uint16 = 65500 // wraps
	// 60 × 1212 bytes ≈ 72.7 KB: about 17 ms at 35 Mbit/s.
	start := sendFrame(t, w, &seq, 60)
	first, last := sink.wait(t, 60)
	if d := last.Sub(first); d < 10*time.Millisecond || last.Sub(start) > paceMaxWait+15*time.Millisecond {
		t.Fatalf("frame left over %v (%v after the write)", d, last.Sub(start))
	}
	for i, s := range sink.seqs {
		if s != uint16(65500+i) || sink.data[i][0] != byte(s) {
			t.Fatal("order or payload", i, s)
		}
	}
	if p.summary() == "" {
		t.Fatal("no wait shown")
	}
}

func TestPacerLANBurst(t *testing.T) {
	p := newPacer()
	defer p.Close()
	p.setTarget(20, "lan", false)
	sink := &pacedSink{}
	w := p.BindLocalStream(&interceptor.StreamInfo{}, sink)
	var seq uint16
	start := sendFrame(t, w, &seq, 60)
	_, last := sink.wait(t, 60)
	if d := last.Sub(start); d > 8*time.Millisecond {
		t.Fatalf("a frame inside the LAN bucket waited %v", d)
	}
}

func TestPacerMaxWait(t *testing.T) {
	p := newPacer()
	defer p.Close()
	p.setTarget(1, "turn", true) // 1.2 Mbit/s: a 360 KB keyframe would take 2.4 s
	sink := &pacedSink{}
	w := p.BindLocalStream(&interceptor.StreamInfo{}, sink)
	var seq uint16
	start := sendFrame(t, w, &seq, 300)
	_, last := sink.wait(t, 300)
	if d := last.Sub(start); d > paceMaxWait+30*time.Millisecond {
		t.Fatalf("the backlog waited %v", d)
	}
	if p.forced.Load() == 0 {
		t.Fatal("no packet counted as forced")
	}
}

func TestPacerClose(t *testing.T) {
	p := newPacer()
	sink := &pacedSink{}
	w := p.BindLocalStream(&interceptor.StreamInfo{}, sink)
	var seq uint16
	sendFrame(t, w, &seq, 3)
	sink.wait(t, 3)
	done := make(chan struct{})
	go func() { p.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Close hangs")
	}
	if _, err := w.Write(&rtp.Header{}, []byte{1}, nil); err == nil {
		t.Fatal("write after Close accepted")
	}
	p.Close() // twice is fine
}

// TestPacerRingKeepsPackets (13.1): through the preallocated ring, past its
// size several times, every packet leaves whole: header extension and
// payload as written, in order.
func TestPacerRingKeepsPackets(t *testing.T) {
	p := newPacer()
	defer p.Close()
	p.setTarget(400, "lan", false)
	sink := &pacedSink{}
	w := p.BindLocalStream(&interceptor.StreamInfo{}, sink)
	const n = 3 * paceSlots
	for i := 0; i < n; i++ {
		size := 200 + i%1000
		buf := make([]byte, size)
		for j := range buf {
			buf[j] = byte(i + j)
		}
		h := &rtp.Header{Version: 2, SequenceNumber: uint16(i)}
		if err := h.SetExtension(3, []byte{byte(i), byte(i >> 8), 7}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(h, buf, nil); err != nil {
			t.Fatal(err)
		}
		if i%200 == 199 {
			time.Sleep(2 * time.Millisecond)
		}
	}
	sink.wait(t, n)
	sink.mu.Lock()
	defer sink.mu.Unlock()
	for i := 0; i < n; i++ {
		if sink.seqs[i] != uint16(i) {
			t.Fatalf("packet %d has sequence %d", i, sink.seqs[i])
		}
		d := sink.data[i]
		if len(d) != 200+i%1000 || d[0] != byte(i) || d[len(d)-1] != byte(i+len(d)-1) {
			t.Fatalf("packet %d payload changed", i)
		}
		if e := sink.ext[i]; len(e) != 3 || e[0] != byte(i) || e[1] != byte(i>>8) || e[2] != 7 {
			t.Fatalf("packet %d extension %v", i, e)
		}
	}
	// every packet went through the ring and its wait was counted (a fast
	// machine may wait 0 µs for all of them)
	if q := p.waitN.Load(); q != n {
		t.Fatalf("%d of %d packets counted", q, n)
	}
	if avg, peak := p.waits(); avg < 0 || peak < avg {
		t.Fatalf("waits %v / %v", avg, peak)
	}
}

// TestPacerSlotNoAlloc (13.1): a slot that held a packet takes the next one
// without allocating.
func TestPacerSlotNoAlloc(t *testing.T) {
	var s paceSlot
	h := &rtp.Header{Version: 2, SequenceNumber: 1}
	h.SetExtension(3, []byte{1, 2, 3})
	h.SetExtension(5, []byte{4, 5})
	payload := make([]byte, 1200)
	s.put(h, payload, nil, time.Time{})
	if a := testing.AllocsPerRun(100, func() { s.put(h, payload, nil, time.Time{}) }); a != 0 {
		t.Fatalf("%v allocations per packet", a)
	}
	if string(s.h.GetExtension(5)) != "\x04\x05" || len(s.p) != 1200 {
		t.Fatal("slot content")
	}
}
