// SPDX-License-Identifier: GPL-3.0-only
package main

// 11.1: the owner's video leaves at an even pace instead of a burst per frame.
// WriteSample packetizes a whole frame at once: at 35 Mbit/s a frame is
// ~70 KB and a keyframe several hundred, all handed to the network in well
// under a millisecond. A home router or the provider's shaper with a short
// buffer drops the tail of such a burst, the guest waits for a NACK or a
// keyframe and the picture breaks into blocks. The pacer releases the packets
// at a little above the target bitrate with a small burst allowance (a token
// bucket), so a frame takes a few milliseconds to leave instead of none.
//
// The idea follows TailRemote's TailRTC pacer (target × 1.75 on the internet,
// × 2.5 on a clean LAN, × 1.4 under congestion); the code is our own.
//
// Place in the interceptor chain (video7_windows.go): inside the owner-time
// stamper, which needs the synchronous write, and outside the FEC encoder and
// NACK. NACK retransmissions are written further in and skip the queue: they
// are late already. FEC parity is built from the packets as they leave.

import (
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
)

const (
	// A packet never waits longer than this: when the encoder outruns the
	// pacing rate, adding delay would only build a queue in our own process.
	paceMaxWait = 40 * time.Millisecond
	paceTick    = time.Millisecond
	// 13.1: the queue is a ring of slots allocated once, each keeping its
	// buffer between packets: no allocation per packet. 1024 slots hold a
	// few hundred milliseconds even at 60 Mbit/s; a packet that finds the
	// ring full leaves at once (counted as forced).
	paceSlots = 1024
)

// paceSlot holds one queued packet. The header is marshalled into the
// slot's buffer and read back, so its extensions point into that buffer
// too; the buffer and the header's slices are kept for the next packet.
type paceSlot struct {
	h   rtp.Header
	buf []byte
	p   []byte
	w   interceptor.RTPWriter
	at  time.Time
}

// put copies a packet into the slot.
func (s *paceSlot) put(h *rtp.Header, payload []byte, w interceptor.RTPWriter, at time.Time) error {
	hl := h.MarshalSize()
	if cap(s.buf) < hl+len(payload) {
		s.buf = make([]byte, max(hl+len(payload), 1600))
	}
	buf := s.buf[:cap(s.buf)]
	if _, err := h.MarshalTo(buf[:hl]); err != nil {
		return err
	}
	if _, err := s.h.Unmarshal(buf[:hl]); err != nil {
		return err
	}
	s.h.PaddingSize = h.PaddingSize
	s.p = buf[hl : hl+copy(buf[hl:], payload)]
	s.w, s.at = w, at
	return nil
}

type pacer struct {
	interceptor.NoOp

	rate  atomic.Int64 // pacing rate, bit/s
	burst atomic.Int64 // bucket size, bytes

	mu         sync.Mutex
	ring       [paceSlots]paceSlot // 13.1
	head, size int                 // size counts the slot being written too
	closed     bool
	start      sync.Once
	wake       chan struct{}
	done       chan struct{}

	peak    atomic.Int64  // longest wait since the last summary, µs
	waitSum atomic.Int64  // 13.1: total wait since the last stats, µs
	waitN   atomic.Int64  // and the packets it covers
	forced  atomic.Uint64 // packets sent past the pace (waited paceMaxWait or ring full)
	now     func() time.Time
	sleep   func(time.Duration)
	running sync.WaitGroup
}

func newPacer() *pacer {
	p := &pacer{wake: make(chan struct{}, 1), done: make(chan struct{}), now: time.Now, sleep: time.Sleep}
	p.setTarget(20, "", false)
	return p
}

func (p *pacer) NewInterceptor(string) (interceptor.Interceptor, error) { return p, nil }

// pacing returns the rate and burst for a target bitrate. path is icePath's
// "lan", "p2p" or "turn"; congested means the network reports queueing or loss.
func pacing(mbps int, path string, congested bool) (bps, burst int64) {
	target := float64(max(mbps, 1)) * 1e6
	mult, floor := 1.75, 1.8e6
	switch {
	case congested:
		mult, floor = 1.4, 1.2e6
	case path == "lan":
		mult, floor = 2.5, 2.5e6
	}
	rate := max(target*mult, floor)
	perMs := rate / 8 / 1000 // bytes per millisecond
	var b float64
	switch {
	case path == "lan" && !congested:
		b = max(perMs*40, 256<<10)
	case congested:
		b = min(max(perMs*10, 4<<10), 8<<10)
	default:
		b = min(max(perMs*12, 6<<10), 10<<10)
	}
	// Go timers on Windows wake about every millisecond, sometimes two: the
	// bucket must hold a few ticks or the rate falls below the target.
	b = max(b, perMs*4, 1500)
	return int64(rate), int64(b)
}

func (p *pacer) setTarget(mbps int, path string, congested bool) {
	r, b := pacing(mbps, path, congested)
	p.rate.Store(r)
	p.burst.Store(b)
}

func (p *pacer) BindLocalStream(_ *interceptor.StreamInfo, writer interceptor.RTPWriter) interceptor.RTPWriter {
	p.start.Do(func() {
		p.running.Add(1)
		go p.run()
	})
	return interceptor.RTPWriterFunc(func(h *rtp.Header, payload []byte, a interceptor.Attributes) (int, error) {
		if h.Padding && len(payload) == 0 {
			// 13.1: the start probe (bwe.go) measures the path at its own
			// rate, before any picture: it is not paced.
			return writer.Write(h, payload, a)
		}
		now := p.now()
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return 0, io.ErrClosedPipe
		}
		if p.size == paceSlots || p.ring[(p.head+p.size)%paceSlots].put(h, payload, writer, now) != nil {
			p.mu.Unlock()
			p.forced.Add(1)
			return writer.Write(h, payload, a)
		}
		p.size++
		p.mu.Unlock()
		select {
		case p.wake <- struct{}{}:
		default:
		}
		return len(payload), nil
	})
}

func (p *pacer) Close() error {
	p.mu.Lock()
	if !p.closed {
		p.closed = true
		close(p.done)
	}
	p.mu.Unlock()
	p.running.Wait()
	return nil
}

func (p *pacer) run() {
	defer p.running.Done()
	tokens := float64(p.burst.Load())
	last := p.now()
	for {
		p.mu.Lock()
		empty := p.size == 0
		p.mu.Unlock()
		if empty {
			select {
			case <-p.done:
				return
			case <-p.wake:
			}
			continue
		}
		select {
		case <-p.done:
			return
		default:
		}
		now := p.now()
		burst := float64(p.burst.Load())
		tokens = min(burst, tokens+float64(p.rate.Load())/8*now.Sub(last).Seconds())
		last = now
		sent := false
		for {
			// Only this goroutine takes from the ring, and the slot stays
			// counted while it is written, so no put can reuse it meanwhile.
			p.mu.Lock()
			if p.size == 0 {
				p.mu.Unlock()
				break
			}
			head := &p.ring[p.head]
			p.mu.Unlock()
			size := float64(len(head.p) + head.h.MarshalSize())
			waited := max(0, now.Sub(head.at)) // queued after now was read: no wait
			late := waited >= paceMaxWait
			if tokens < size && !late {
				break
			}
			if late {
				p.forced.Add(1)
				tokens = max(0, tokens-size)
			} else {
				tokens -= size
			}
			us := waited.Microseconds()
			if us > p.peak.Load() {
				p.peak.Store(us)
			}
			p.waitSum.Add(us)
			p.waitN.Add(1)
			head.w.Write(&head.h, head.p, nil)
			head.w = nil
			p.mu.Lock()
			p.head = (p.head + 1) % paceSlots
			p.size--
			p.mu.Unlock()
			sent = true
		}
		if !sent {
			p.sleep(paceTick)
		}
	}
}

// waits (13.1) is the average and the longest time a packet waited in the
// queue since the last call, in milliseconds, for the owner's Diagnostics.
func (p *pacer) waits() (avg, peak float64) {
	n, sum := p.waitN.Swap(0), p.waitSum.Swap(0)
	if n > 0 {
		avg = float64(sum) / float64(n) / 1000
	}
	return avg, float64(p.peak.Load()) / 1000
}

// summary is the owner's status line part: the longest time a packet waited
// for its turn during the last second.
func (p *pacer) summary() string {
	us := p.peak.Swap(0)
	if us < 1000 {
		return ""
	}
	return " · выравнивание " + millis(time.Duration(us)*time.Microsecond)
}
