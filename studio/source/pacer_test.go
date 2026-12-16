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
}

func (s *pacedSink) Write(h *rtp.Header, p []byte, _ interceptor.Attributes) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seqs = append(s.seqs, h.SequenceNumber)
	s.at = append(s.at, time.Now())
	s.data = append(s.data, p)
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
