// SPDX-License-Identifier: GPL-3.0-only
package main

// 16.2: the encoder gets the whole bitrate when the game gives fewer frames
// than were chosen. NVENC plans its bits for the chosen frame rate: set to 60
// and given 30 it spends half. On two real PCs that hid in every number: 25
// Mbit/s allowed, 12 sent, and after each stall of the network a picture with
// half the bits the path carried.
//
// Never more than the chosen limit goes to the encoder, so a single frame is
// never larger than it was at the limit, and takes no longer to arrive.

import (
	"sync"
	"time"
)

const (
	budgetSpan = 16                     // frames the rate is measured over
	budgetGap  = 100 * time.Millisecond // a longer pause is a pause, not a frame rate
	budgetHold = 2 * time.Second        // more bits a frame only after this long at the lower rate
)

type frameBudget struct {
	mu     sync.Mutex
	fps    int // chosen
	last   time.Time
	gaps   [budgetSpan]time.Duration
	n, i   int
	factor float64 // 1 = the chosen frame rate arrives
	riseTo float64
	riseAt time.Time
}

// start: an encoder starts for this many frames a second. What the game gives
// does not change with the encoder, so the factor stays.
func (b *frameBudget) start(fps int) {
	b.mu.Lock()
	if b.fps != fps || b.factor == 0 {
		b.fps, b.factor = fps, 1
	}
	b.last, b.n, b.i, b.riseAt = time.Time{}, 0, 0, time.Time{}
	b.mu.Unlock()
}

// seen takes a frame leaving the encoder. true: the game gives more frames
// again, and the encoder must hear about it before it sends twice too much.
func (b *frameBudget) seen(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	gap := now.Sub(b.last)
	first := b.last.IsZero()
	b.last = now
	if first || gap > budgetGap || b.fps <= 30 {
		b.riseAt = time.Time{}
		return false
	}
	b.gaps[b.i%budgetSpan] = gap
	b.i++
	b.n = min(b.n+1, budgetSpan)
	if b.n < budgetSpan/2 {
		return false
	}
	var sum time.Duration
	for _, g := range b.gaps[:b.n] {
		sum += g
	}
	raw := min(max(sum.Seconds()/float64(b.n)*float64(b.fps), 1), float64(b.fps)/30)
	step := float64(int((raw+0.08)*4)) / 4
	switch {
	case raw < b.factor-0.3 || raw < 1.05 && b.factor > 1:
		b.factor, b.riseAt = step, time.Time{}
		return true
	case step <= b.factor:
		b.riseAt = time.Time{}
	case b.riseAt.IsZero():
		b.riseAt, b.riseTo = now, step
	case now.Sub(b.riseAt) < budgetHold/2:
		b.riseTo = step // the span still holds frames of the old rate
	case now.Sub(b.riseAt) < budgetHold:
		b.riseTo = min(b.riseTo, step)
	default:
		b.factor, b.riseAt = b.riseTo, time.Time{}
	}
	return false
}

// boost is how many times the bits a frame may grow, 1 or more.
func (b *frameBudget) boost() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return max(b.factor, 1)
}

// encoderRate is what the encoder is told for a target: more a frame when the
// frames are fewer, never above the limit it started with.
func encoderRate(rate int, boost float64, limit int) int {
	return max(rate, min(limit, int(float64(rate)*max(boost, 1)+0.5)))
}

// paceRate is the pace of the packets for a target: larger frames of a low frame
// rate leave somewhat faster than the target alone would let them, half way. At
// the old pace a frame twice the size would arrive twice as late.
func paceRate(rate int, boost float64, limit int) int {
	return max(rate, min(limit, int(float64(rate)*(1+max(boost, 1))/2+0.5)))
}
