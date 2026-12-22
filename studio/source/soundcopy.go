// SPDX-License-Identifier: GPL-3.0-only
package main

// 13.4: the owner's half of the sound. The game sound is Opus made for the
// shortest delay, and that kind has no repair data of its own (in-band FEC
// belongs to the speech half of Opus). Every packet therefore goes out twice,
// the second time soundCopyGap packets later, with the same number: whichever
// comes first is played (soundbox.go), and SRTP throws the other away. It
// costs about 0.2 Mbit/s. A friend before 13.4 gets one copy, as before: his
// player would put a late packet out of order.

import (
	"encoding/binary"
	"sync/atomic"

	"github.com/pion/rtp"
)

const (
	soundCopyGap  = 2 // packets, 20 ms: longer than most bursts of loss
	soundCopyLoss = 3 // % of the video lost: a third copy, twice as far
)

type soundCopyKey struct{}

// soundCopies says how many copies follow the first one: 0, 1 or 2.
type soundCopies struct{ n atomic.Int32 }

// follow sets the copies by what the friend can take and loses.
func (c *soundCopies) follow(able bool, loss float64) {
	switch {
	case !able:
		c.n.Store(0)
	case loss >= soundCopyLoss:
		c.n.Store(2)
	default:
		c.n.Store(1)
	}
}

type soundSender struct {
	copies *soundCopies
	write  func(*rtp.Packet) error
	past   [2*soundCopyGap + 1]*rtp.Packet
	n      int
}

func (s *soundSender) send(p *rtp.Packet) {
	s.write(p.Clone()) // the interceptors may touch the header
	s.past[s.n%len(s.past)] = p
	s.n++
	for i := 1; i <= int(s.copies.n.Load()); i++ {
		at := s.n - 1 - i*soundCopyGap
		if at >= 0 {
			s.write(s.past[at%len(s.past)].Clone())
		}
	}
}

// pcmHeader opens an endless WAV: ffmpeg cuts raw PCM into pieces of its own
// choice, which made the packets leave four at a time, every 40 ms. For WAV
// the piece can be set (-max_size): 10 ms, one packet.
func pcmHeader() []byte {
	h := []byte("RIFF\xff\xff\xff\xffWAVEfmt ")
	h = binary.LittleEndian.AppendUint32(h, 16)
	h = binary.LittleEndian.AppendUint16(h, 1)
	h = binary.LittleEndian.AppendUint16(h, 2)
	h = binary.LittleEndian.AppendUint32(h, 48000)
	h = binary.LittleEndian.AppendUint32(h, 192000)
	h = binary.LittleEndian.AppendUint16(h, 4)
	h = binary.LittleEndian.AppendUint16(h, 16)
	return append(h, "data\xff\xff\xff\xff"...)
}

// opusArgs are ffmpeg's: the sound on stdin after pcmHeader, Opus over RTP to
// a local port.
func opusArgs(to string) []string {
	return []string{"-hide_banner", "-loglevel", "error", "-ignore_length", "1", "-max_size", "1920", "-f", "wav", "-i", "pipe:0",
		"-c:a", "libopus", "-b:a", "128k", "-application", "lowdelay", "-frame_duration", "10",
		"-f", "rtp", "-payload_type", "111", to}
}
