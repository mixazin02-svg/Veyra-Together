// SPDX-License-Identifier: GPL-3.0-only
package main

// 13.4: the friend's sound. Until 13.3 the Opus packets went into ffplay,
// which plays everything it is given: after a pause in the network the late
// packets were all played, and the sound stayed behind the picture until the
// end of the session (measured: a pause of 1 s left it 1 s behind); a lost
// packet was a click; the volume restarted the player.
//
// Now the bridge plays the sound itself. The speakers pull, so the time is
// theirs, and the box keeps the wait for packets as short as the network
// allows:
//
//   - packets are put in order, a second copy (owner side, soundcopy.go)
//     fills the place of a lost one, and a packet that never came is made up
//     by the decoder from the sound before it;
//   - the wait grows with the spread of the arrivals and shrinks back: the
//     box cuts out or repeats one period of the sound at a time, which is
//     not heard as a change of pitch;
//   - sound that is far behind is dropped at once.

import (
	"math"
	"slices"
	"sync"
	"time"

	"github.com/pion/opus"
)

const (
	soundRate = 48000
	soundMS   = soundRate / 1000

	soundCalm   = 25 * soundMS  // the shortest wait on a quiet network
	soundLossy  = 40 * soundMS  // and while packets are lost: a second copy is soundCopyGap behind
	soundRoof   = 160 * soundMS // the longest
	soundMargin = 15 * soundMS  // of the wait, what the speakers take in one go
	soundJump   = 200 * soundMS // this far over the wait is dropped, not hurried
	soundRest   = 40 * soundMS  // between two splices

	soundFade   = 5 * soundMS // crossfade of a splice
	soundLagMin = 120         // 2.5 ms: the shortest period cut out or repeated
	soundLagMax = 600         // 12.5 ms

	soundDry = 5 // packets made up in a row before the silence
)

type soundCounts struct {
	packets, lost, saved, made, late, dropped uint64
}

type soundBox struct {
	mu   sync.Mutex
	dec  opus.Decoder
	tmp  []int16
	pkts map[int64][]byte
	on   bool
	next int64 // the packet to decode next
	top  int64 // the newest one that came
	size int   // samples in one packet

	pcm    []float32 // decoded, not yet played, stereo
	fill   bool      // silence until the wait is built up
	rise   int       // samples left of the fade in
	dry    int       // packets made up in a row because nothing came
	owed   int       // samples made up for packets that may still come
	want   int       // the wait aimed at, samples
	low    [2]int    // the shortest wait after a pull: this quarter second and the one before
	lowAt  int
	rested int // samples since the last splice

	seen   []float64 // arrival time against the packet's own time, ms
	seenAt int
	last   time.Time
	lossAt time.Time

	gain   float32
	n      soundCounts
	played uint64 // packets heard: muted ones do not count
}

// soundLevel is what the box plays at: 0–1, 0 when muted.
type soundLevel float32

func newSoundBox() *soundBox {
	d, _ := opus.NewDecoderWithOutput(soundRate, 2)
	return &soundBox{dec: d, tmp: make([]int16, 2*5760), pkts: map[int64][]byte{}, want: soundCalm, gain: -1}
}

// opusSamples is the length of a packet by its first bytes (RFC 6716, 3.1–3.2).
func opusSamples(p []byte) int {
	if len(p) == 0 {
		return 0
	}
	c := int(p[0] >> 3)
	var frame int
	switch {
	case c < 12:
		frame = [4]int{480, 960, 1920, 2880}[c&3]
	case c < 16:
		frame = [2]int{480, 960}[c&1]
	default:
		frame = [4]int{120, 240, 480, 960}[c&3]
	}
	n := 1
	switch p[0] & 3 {
	case 1, 2:
		n = 2
	case 3:
		if len(p) < 2 {
			return 0
		}
		n = int(p[1] & 63)
	}
	if n *= frame; n > 5760 {
		return 0
	}
	return n
}

// push takes a packet from the network.
func (b *soundBox) push(seq uint16, payload []byte, now time.Time) {
	n := opusSamples(payload)
	if n == 0 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	d := int16(seq - uint16(b.top))
	if b.on && (d > 500 || d < -500) { // the owner started again
		b.on = false
		clear(b.pkts)
	}
	if !b.on {
		b.on, b.fill = true, true
		b.top = int64(seq) + 1<<16
		b.next, d = b.top, 0
		b.pcm, b.owed, b.dry = b.pcm[:0], 0, 0
		b.seen, b.seenAt = b.seen[:0], 0
	}
	e := b.top + int64(d)
	b.size = n
	b.n.packets++
	if e < b.next {
		b.n.late++ // its place is played already
		return
	}
	if _, ok := b.pkts[e]; ok {
		return
	}
	switch {
	case d > 1:
		b.lossAt = now
	case d < 0:
		b.n.saved++
	}
	b.top = max(b.top, e)
	b.pkts[e] = slices.Clone(payload)
	b.arrived(e, now)
	// The speakers do not pull (no device): keep the newest second.
	for keep := int64(soundRate / n); b.top-b.next > keep; b.next++ {
		delete(b.pkts, b.next)
		b.n.dropped++
	}
}

// arrived measures how unevenly the packets come and sets the wait.
func (b *soundBox) arrived(e int64, now time.Time) {
	if now.Sub(b.last) > 500*time.Millisecond {
		b.seen, b.seenAt = b.seen[:0], 0 // after a pause the times start anew
	}
	b.last = now
	at := float64(now.UnixMicro())/1000 - float64(e)*float64(b.size)/soundMS
	if len(b.seen) < 400 {
		b.seen = append(b.seen, at)
	} else {
		b.seen[b.seenAt%len(b.seen)] = at
	}
	if b.seenAt++; b.seenAt%20 != 0 && b.seenAt > 40 {
		return
	}
	s := slices.Clone(b.seen)
	slices.Sort(s)
	spread := int((s[len(s)*97/100] - s[0]) * soundMS)
	floor := soundCalm
	if now.Sub(b.lossAt) < 20*time.Second {
		floor = soundLossy
	}
	b.want = min(max(spread+soundMargin, floor), soundRoof)
}

// level is how much sound waits, samples; lost packets count as time too.
func (b *soundBox) level() int {
	return len(b.pcm)/2 + int(b.top-b.next+1)*b.size
}

// ready tells that the next packet is here.
func (b *soundBox) ready() bool { _, ok := b.pkts[b.next]; return ok }

// more decodes the next packet, or makes it up when newer ones came without
// it. false: nothing newer has come.
func (b *soundBox) more() bool {
	for {
		if p, ok := b.pkts[b.next]; ok {
			delete(b.pkts, b.next)
			b.next++
			b.owed, b.dry = 0, 0
			n, err := b.dec.DecodeToInt16(p, b.tmp)
			if err != nil || n <= 0 {
				b.makeUp()
				return true
			}
			b.take(b.tmp[:2*n])
			if b.gain > 0 {
				b.played++
			}
			return true
		}
		if b.next > b.top {
			return false
		}
		b.next++
		b.n.lost++
		if b.owed >= b.size { // its time is filled already
			b.owed -= b.size
			continue
		}
		b.makeUp()
		return true
	}
}

func (b *soundBox) take(v []int16) {
	for _, s := range v {
		b.pcm = append(b.pcm, float32(s)/32768)
	}
}

// makeUp adds one packet of sound that never came.
func (b *soundBox) makeUp() {
	b.n.made++
	for left := b.size; left > 0; {
		n := min(left, 960)
		if err := b.dec.DecodePLC(b.tmp[:2*n]); err != nil {
			clear(b.tmp[:2*n])
		}
		b.take(b.tmp[:2*n])
		left -= n
	}
}

// pull fills the speakers' buffer: stereo, 48 kHz.
func (b *soundBox) pull(out []float32, vol soundLevel) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.gain < 0 {
		b.gain = float32(vol)
	}
	n := len(out) / 2
	clear(out)
	if !b.on || n == 0 {
		b.gain = float32(vol)
		return
	}
	if b.fill {
		if b.level() < b.want {
			b.gain = float32(vol)
			return
		}
		b.fill = false
		b.rise = soundFade
		b.low, b.lowAt = [2]int{math.MaxInt32, math.MaxInt32}, 0
	}
	b.jump()
	for len(b.pcm)/2 < n {
		if b.more() {
			continue
		}
		if b.dry++; b.dry > soundDry {
			b.fill = true // the made-up sound has faded: wait in silence
			break
		}
		b.makeUp()
		b.owed += b.size
	}
	if !b.fill {
		b.splice(n)
	}
	k := min(n, len(b.pcm)/2)
	copy(out, b.pcm[:2*k])
	b.pcm = b.pcm[:copy(b.pcm, b.pcm[2*k:])]
	if b.fill {
		ramp(out[:2*k], 1, 0)
	}
	if b.rise > 0 {
		r := min(b.rise, k)
		from := 1 - float32(b.rise)/soundFade
		ramp(out[:2*r], from, from+float32(r)/soundFade)
		b.rise -= r
	}
	b.rested += n
	b.low[0] = min(b.low[0], b.level())
	if b.lowAt += n; b.lowAt >= soundRate/4 {
		b.low[1], b.low[0], b.lowAt = b.low[0], math.MaxInt32, 0
	}
	ramp(out, b.gain, float32(vol))
	b.gain = float32(vol)
}

// ramp multiplies stereo sound by a gain that moves from a to b.
func ramp(v []float32, a, b float32) {
	if a == 1 && b == 1 {
		return
	}
	n := float32(len(v) / 2)
	for i := range len(v) / 2 {
		g := a + (b-a)*float32(i)/n
		v[2*i] *= g
		v[2*i+1] *= g
	}
}

// jump drops the sound that is far behind.
func (b *soundBox) jump() {
	drop := b.level() - b.want
	if drop < soundJump {
		return
	}
	// The decoder follows the last packets only: enough to be in step again.
	for int(b.top-b.next)*b.size > b.want+100*soundMS {
		delete(b.pkts, b.next)
		b.next++
		b.n.dropped++
	}
	for b.level() > len(b.pcm)/2 && b.more() {
	}
	drop = len(b.pcm)/2 - b.want
	if drop <= soundFade {
		return
	}
	b.cut(drop)
	b.low, b.lowAt = [2]int{math.MaxInt32, math.MaxInt32}, 0
}

// cut removes lag samples from the head: the head fades over into what
// follows the removed part.
func (b *soundBox) cut(lag int) {
	fade := min(soundFade, len(b.pcm)/2-lag)
	for i := range 2 * fade {
		f := float32(i/2) / float32(fade)
		b.pcm[2*lag+i] = b.pcm[i]*(1-f) + b.pcm[2*lag+i]*f
	}
	b.pcm = b.pcm[:copy(b.pcm, b.pcm[2*lag:])]
}

// repeat plays lag samples of the head twice.
func (b *soundBox) repeat(lag int) {
	head := slices.Clone(b.pcm[:2*lag])
	joint := make([]float32, 2*soundFade)
	for i := range joint {
		f := float32(i/2) / soundFade
		joint[i] = b.pcm[2*lag+i]*(1-f) + b.pcm[i]*f
	}
	rest := slices.Clone(b.pcm[2*soundFade:])
	b.pcm = append(append(append(b.pcm[:0], head...), joint...), rest...)
}

// splice moves the wait toward the one aimed at, one period at a time.
func (b *soundBox) splice(n int) {
	low := min(b.low[0], b.low[1])
	if b.rested < soundRest || low == math.MaxInt32 || b.low[1] == math.MaxInt32 {
		return
	}
	goal := b.want - soundMargin
	over := low - goal
	if over > -5*soundMS && over < 10*soundMS {
		return
	}
	for len(b.pcm)/2 < max(n, soundLagMax+soundFade) && b.ready() {
		b.more()
	}
	have := len(b.pcm)/2 - soundFade
	if over > 0 {
		have = min(have, over)
	}
	lag, like := b.period(min(have, soundLagMax))
	if lag == 0 || like < 0.5 && over < 40*soundMS && over > -8*soundMS {
		return
	}
	if over > 0 {
		if len(b.pcm)/2-lag < n {
			return
		}
		b.cut(lag)
		lag = -lag
	} else {
		b.repeat(lag)
	}
	for i := range b.low {
		if b.low[i] != math.MaxInt32 {
			b.low[i] += lag
		}
	}
	b.rested = 0
}

// period finds the lag at which the sound repeats itself best, and how well
// (1: exactly). Quiet sound repeats well at any lag.
func (b *soundBox) period(most int) (lag int, like float64) {
	if most < soundLagMin {
		return 0, 0
	}
	const step = 3
	at := func(i int) float64 { return float64(b.pcm[2*i] + b.pcm[2*i+1]) }
	var own float64
	for i := 0; i < soundFade; i += step {
		own += at(i) * at(i)
	}
	if own/float64(soundFade/step) < 1e-5 {
		return most, 1
	}
	like = -1
	for l := soundLagMin; l <= most; l += step {
		var c, e float64
		for i := 0; i < soundFade; i += step {
			v := at(l + i)
			c += at(i) * v
			e += v * v
		}
		if r := c / math.Sqrt(own*e+1e-9); r > like {
			lag, like = l, r
		}
	}
	return lag, like
}

// soundReport is the sound's line for the screens.
type soundReport struct {
	Wait   int     `json:"wait"`   // ms of sound waiting to be played
	Lost   float64 `json:"lost"`   // % of the packets that never came
	Saved  float64 `json:"saved"`  // of them, a second: replaced by the second copy
	Device string  `json:"device"` // own (this file) or ffplay
}

// read returns the counters and the wait in ms.
func (b *soundBox) read() (soundCounts, int, uint64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	wait := 0
	if b.on && !b.fill {
		wait = b.level() / soundMS
	}
	return b.n, wait, b.played
}
