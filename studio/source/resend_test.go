// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"sync"
	"testing"
	"time"

	"github.com/pion/rtp"
	"github.com/pion/webrtc/v4/pkg/media"
)

// TestResendAccepted (13.2): at 35 Mbit/s with 2% loss the friend receives
// the packets it asked for again. With SRTP's default window of 64 packets
// none of them got through.
func TestResendAccepted(t *testing.T) {
	if testing.Short() {
		t.Skip("virtual network")
	}
	var mu sync.Mutex
	var top uint16
	started, lost, back := false, 0, 0
	l := newNetLink(t, netOpts{loss: 0.02, onPacket: func(p *rtp.Packet, _ time.Time) {
		mu.Lock()
		defer mu.Unlock()
		if !started {
			started, top = true, p.SequenceNumber
			return
		}
		if d := int16(p.SequenceNumber - top); d < 0 {
			back++
		} else {
			lost += int(d - 1)
			top = p.SequenceNumber
		}
	}})
	defer l.done()
	l.pace.setTarget(35, "p2p", false)
	f := make([]byte, 35_000_000/480)
	copy(f, []byte{0, 0, 0, 1, 0x41})
	for i := 5; i < len(f); i++ {
		f[i] = byte(i%250 + 1)
	}
	tick := time.NewTicker(time.Second / 60)
	defer tick.Stop()
	for range 120 {
		if err := l.track.WriteSample(media.Sample{Data: f, Duration: time.Second / 60}); err != nil {
			t.Fatal(err)
		}
		<-tick.C
	}
	time.Sleep(200 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	t.Logf("lost %d, resent and accepted %d", lost, back)
	if lost < 50 || back*10 < lost*8 {
		t.Fatalf("of %d lost packets only %d came back", lost, back)
	}
}
