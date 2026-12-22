//go:build linux

// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"context"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	rtc "github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

type sinkBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *sinkBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}
func (s *sinkBuffer) Close() error { return nil }
func (s *sinkBuffer) bytes() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return bytes.Clone(s.buf.Bytes())
}

// The check number and the resume proof must equal what app.js computes.
func TestGuestCheckAndProof(t *testing.T) {
	local := "v=0\r\na=fingerprint:sha-256 AA:BB:CC\r\n"
	remote := "v=0\r\na=fingerprint:sha-256 11:22:33\r\n"
	check, prints := checkNumber(local, remote)
	// node: crypto.createHash('sha256').update('11:22:33|AA:BB:CC').digest().readUInt32BE(0) % 1e6
	if prints != "11:22:33|AA:BB:CC" || check != "871782" {
		t.Fatalf("check %q prints %q", check, prints)
	}
	// node: crypto.createHmac('sha256', Buffer.alloc(32, 1)).update('vt-resume|guest|11:22:33|AA:BB:CC').digest('hex')
	proof := resumeProofHex(strings.Repeat("01", 32), "guest", prints)
	if proof != "3530574f1499601f110eb865f1d9a0f2dc93962c707d41641a9ace6fc5817e98" {
		t.Fatalf("proof %q", proof)
	}
	if c, _ := checkNumber("v=0", remote); c != "" {
		t.Fatal("missing fingerprint must fail")
	}
}

// Without an output of our own (runSpeaker fails on Linux) Opus from the
// owner reaches ffplay as Ogg; mute drops packets and a volume change
// restarts the sink.
func TestGuestAudio(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	fastLoopback = true
	defer func() { fastLoopback = false }()

	var mu sync.Mutex
	var sinks []*sinkBuffer
	var volumes []int
	saved := openAudioSink
	openAudioSink = func(ctx context.Context, volume int) (io.WriteCloser, error) {
		mu.Lock()
		defer mu.Unlock()
		s := &sinkBuffer{}
		sinks = append(sinks, s)
		volumes = append(volumes, volume)
		return s, nil
	}
	defer func() { openAudioSink = saved }()

	owner, err := guestPC(guestConfig{Route: "lan"})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	track, err := rtc.NewTrackLocalStaticSample(rtc.RTPCodecCapability{MimeType: rtc.MimeTypeOpus, ClockRate: 48000, Channels: 2}, "audio", "veyra")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := owner.AddTrack(track); err != nil {
		t.Fatal(err)
	}
	pc, err := guestPC(guestConfig{Route: "lan"})
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	g := &nativeGuest{slot: -1, audioUp: make(chan struct{}, 1)}
	g.volume.Store(80)
	s := &guestSession{g: g, ctx: ctx, pc: pc}
	got := make(chan struct{}, 1)
	pc.OnTrack(func(tr *rtc.TrackRemote, _ *rtc.RTPReceiver) {
		go s.playAudio(ctx, tr)
		got <- struct{}{}
	})
	offer, err := videoDescription(ctx, owner, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := pc.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeOffer, SDP: offer}); err != nil {
		t.Fatal(err)
	}
	answer, err := videoDescription(ctx, pc, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeAnswer, SDP: answer}); err != nil {
		t.Fatal(err)
	}
	frame := bytes.Repeat([]byte{0xfc, 0xff, 0xfe}, 20) // any payload: the sink only packs it into Ogg
	sendFor := func(d time.Duration) {
		for end := time.Now().Add(d); time.Now().Before(end); {
			track.WriteSample(media.Sample{Data: frame, Duration: 20 * time.Millisecond})
			time.Sleep(20 * time.Millisecond)
		}
	}
	sendFor(time.Second)
	select {
	case <-got:
	case <-ctx.Done():
		t.Fatal("no audio track")
	}
	sendFor(2500 * time.Millisecond) // three tries of our own output
	mu.Lock()
	if len(sinks) == 0 {
		t.Fatal("no fallback to ffplay")
	}
	first := sinks[0].bytes()
	mu.Unlock()
	if !bytes.HasPrefix(first, []byte("OggS")) || !bytes.Contains(first, []byte("OpusHead")) || bytes.Count(first, []byte("OggS")) < 10 {
		t.Fatalf("ogg: %d bytes, %d pages", len(first), bytes.Count(first, []byte("OggS")))
	}
	g.muted.Store(true)
	time.Sleep(100 * time.Millisecond)
	before, rx, played := len(sinks[0].bytes()), s.audioRx.Load(), s.audioPkts.Load()
	sendFor(400 * time.Millisecond)
	if after := len(sinks[0].bytes()); after != before {
		t.Fatalf("mute still writes: %d → %d", before, after)
	}
	// 12.1: muted packets still count as received, not as played
	if s.audioRx.Load() <= rx || s.audioPkts.Load() != played {
		t.Fatalf("muted: received %d → %d, played %d → %d", rx, s.audioRx.Load(), played, s.audioPkts.Load())
	}
	g.muted.Store(false)
	g.volume.Store(35)
	g.audioUp <- struct{}{}
	sendFor(600 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(sinks) != 2 || volumes[0] != 80 || volumes[1] != 35 || bytes.Count(sinks[1].bytes(), []byte("OggS")) < 5 {
		t.Fatalf("restart: sinks %d volumes %v", len(sinks), volumes)
	}
}

// The command interface validates the code and reports pads and audio settings.
func TestGuestCommand(t *testing.T) {
	g := &nativeGuest{slot: -1, st: guestState{Phase: "idle", Slot: -1}, audioUp: make(chan struct{}, 1)}
	out := string(g.command([]byte(`{"op":"start","code":"12 34"}`)))
	if !strings.Contains(out, "приглашение целиком") || !strings.Contains(out, `"phase":"idle"`) {
		t.Fatal(out)
	}
	out = string(g.command([]byte(`{"op":"audio","mute":true,"volume":140}`)))
	if !strings.Contains(out, `"muted":true`) || !strings.Contains(out, `"volume":100`) {
		t.Fatal(out)
	}
	g.pads = []sdlState{{Slot: 7, Name: "DualSense", Buttons: 1}}
	if g.activeSlot() != 7 {
		t.Fatal("first pad")
	}
	out = string(g.command([]byte(`{"op":"slot","slot":9}`)))
	if g.activeSlot() != 9 || !strings.Contains(out, `"name":"DualSense"`) {
		t.Fatal(out)
	}
}
