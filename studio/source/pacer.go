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
)

type pacedPacket struct {
	h  rtp.Header
	p  []byte
	w  interceptor.RTPWriter
	at time.Time
}

type pacer struct {
	interceptor.NoOp

	rate  atomic.Int64 // pacing rate, bit/s
	burst atomic.Int64 // bucket size, bytes

	mu     sync.Mutex
	q      []pacedPacket
	closed bool
	start  sync.Once
	wake   chan struct{}
	done   chan struct{}

	peak    atomic.Int64  // longest wait since the last summary, µs
	forced  atomic.Uint64 // packets sent past the pace (waited paceMaxWait)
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
		pkt := pacedPacket{h: h.Clone(), p: append([]byte(nil), payload...), w: writer, at: p.now()}
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return 0, io.ErrClosedPipe
		}
		p.q = append(p.q, pkt)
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
		empty := len(p.q) == 0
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
			p.mu.Lock()
			if len(p.q) == 0 {
				p.mu.Unlock()
				break
			}
			head := p.q[0]
			size := float64(len(head.p) + head.h.MarshalSize())
			waited := now.Sub(head.at)
			late := waited >= paceMaxWait
			if tokens < size && !late {
				p.mu.Unlock()
				break
			}
			p.q[0] = pacedPacket{}
			p.q = p.q[1:]
			if len(p.q) == 0 {
				p.q = nil
			}
			p.mu.Unlock()
			if late {
				p.forced.Add(1)
				tokens = max(0, tokens-size)
			} else {
				tokens -= size
			}
			if us := waited.Microseconds(); us > p.peak.Load() {
				p.peak.Store(us)
			}
			head.w.Write(&head.h, head.p, nil)
			sent = true
		}
		if !sent {
			p.sleep(paceTick)
		}
	}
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
