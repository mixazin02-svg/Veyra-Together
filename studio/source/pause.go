// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"sync/atomic"
	"time"
)

// 14.1: Veyra stops giving frames for a few seconds whenever it builds its
// picture anew: another frame generation, another upscaler, a new capture
// device. Until now the encoder gave up after three of them and the game
// ended on both PCs. The video now waits for the frames to come back and goes
// on by itself; the friend keeps the last picture and is told why.

const (
	pauseMax   = 2 * time.Minute
	pauseProof = 5 // frames after which the picture counts as back: the first may be an old one
)

type framePause struct {
	since time.Time
	had   uint64 // frames sent before it
}

// begin starts a pause (or goes on with one) after the encoder ended; false
// when there never was a picture, which is an error to report.
func (p *framePause) begin(frames uint64, now time.Time) bool {
	if frames == 0 {
		return false
	}
	if !p.on() {
		p.since = now
	}
	p.had = frames
	return true
}

func (p *framePause) on() bool                   { return !p.since.IsZero() }
func (p *framePause) over(frames uint64) bool    { return frames >= p.had+pauseProof }
func (p *framePause) expired(now time.Time) bool { return now.Sub(p.since) > pauseMax }
func (p *framePause) end(now time.Time) time.Duration {
	d := now.Sub(p.since)
	p.since = time.Time{}
	return d
}

// ownerPaused: the owner said its Veyra gives no frames now, so their absence
// is not a broken connection (receiveRTP).
var ownerPaused atomic.Bool
