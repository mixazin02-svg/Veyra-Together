// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"io"
	"time"

	"github.com/pion/rtp"
	rtc "github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media/oggwriter"
)

// playAudio plays the owner's Opus packets. 13.4: through soundBox and the
// bridge's own output (soundout_windows.go). The former way, Ogg into
// ffplay, stays for a PC where our output cannot be opened at all.
func (s *guestSession) playAudio(ctx context.Context, t *rtc.TrackRemote) {
	defer guard("guest-audio")
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	box := newSoundBox()
	packets := make(chan *rtp.Packet, 12) // for ffplay only
	go func() {
		defer guard("guest-audio-read")
		defer cancel()
		for {
			p, _, err := t.ReadRTP()
			if err != nil {
				return
			}
			s.audioRx.Add(1)
			box.push(p.SequenceNumber, p.Payload, time.Now())
			if s.oldSound.Load() {
				select {
				case packets <- p:
				default: // the sink is behind: drop rather than add delay
				}
			}
		}
	}()
	s.box.Store(box)
	defer s.box.CompareAndSwap(box, nil)
	fill := func(out []float32) {
		vol := soundLevel(s.g.volume.Load()) / 100
		if s.g.muted.Load() {
			vol = 0
		}
		box.pull(out, vol)
	}
	for worked, fails := false, 0; ctx.Err() == nil; {
		err := runSpeaker(ctx, func() {
			worked = true
			s.g.updateRun(s.run, func(x *guestState) { x.Audio = true })
		}, fill)
		if ctx.Err() != nil {
			return
		}
		s.g.updateRun(s.run, func(x *guestState) { x.Audio = false })
		if fails++; fails == 1 || fails%20 == 0 {
			logEvent("guest: sound output: %v", err)
		}
		if !worked && fails >= 3 {
			logEvent("guest: sound through ffplay")
			s.oldSound.Store(true)
			s.playOgg(ctx, packets)
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

// playOgg writes the packets as Ogg into the audio sink. Mute drops packets;
// a volume change restarts the sink with the new level.
func (s *guestSession) playOgg(ctx context.Context, packets <-chan *rtp.Packet) {
	wait := func(d time.Duration) bool {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(d):
			return true
		}
	}
	for ctx.Err() == nil {
		sink, err := openAudioSink(ctx, int(s.g.volume.Load()))
		if err != nil {
			s.g.updateRun(s.run, func(x *guestState) { x.Audio = false })
			wait(time.Second)
			continue
		}
		s.g.updateRun(s.run, func(x *guestState) { x.Audio = true })
		s.feedOgg(ctx, sink, packets, wait)
	}
}

func (s *guestSession) feedOgg(ctx context.Context, sink io.WriteCloser, packets <-chan *rtp.Packet, wait func(time.Duration) bool) {
	ogg, err := oggwriter.NewWith(sink, 48000, 2)
	if err != nil {
		sink.Close()
		wait(time.Second)
		return
	}
	defer ogg.Close()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.g.audioUp:
			return
		case p := <-packets:
			if s.g.muted.Load() {
				continue
			}
			if ogg.WriteRTP(p) != nil {
				wait(250 * time.Millisecond)
				return
			}
			s.audioPkts.Add(1)
		}
	}
}

// soundNow is the sound's line once a second; nil without sound.
func (s *guestSession) soundNow(now time.Time) *soundReport {
	box := s.box.Load()
	if box == nil {
		return nil
	}
	if s.oldSound.Load() {
		return &soundReport{Device: "ffplay"}
	}
	c, wait, played := box.read()
	s.audioPkts.Store(played)
	r := &soundReport{Wait: wait, Device: "own"}
	s.soundPast = append(s.soundPast, soundSample{now, c})
	if len(s.soundPast) > netReportSpan+1 {
		s.soundPast = append(s.soundPast[:0], s.soundPast[1:]...)
	}
	a := s.soundPast[0]
	if sec := now.Sub(a.at).Seconds(); sec > 0 {
		got, lost := float64(c.packets-a.n.packets), float64(c.lost-a.n.lost)
		if got+lost > 0 {
			r.Lost = 100 * lost / (got + lost)
		}
		r.Saved = float64(c.saved-a.n.saved) / sec
	}
	return r
}

type soundSample struct {
	at time.Time
	n  soundCounts
}
