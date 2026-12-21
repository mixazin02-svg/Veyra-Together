// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"io"
	"time"

	rtc "github.com/pion/webrtc/v4"
	"strconv"
	"sync/atomic"
)

const nativeRTPAvailable = true

func init() {
	canDecodeAV1 = func(ctx context.Context) bool {
		ctx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
		defer cancel()
		return nativeExe(ctx, "VTPlay", "probe-av1").Run() == nil
	}
}

// openVideoFeed starts VTPlay for raw H.264 from the owner's browser track.
func openVideoFeed(ctx context.Context, gpu bool) (*videoFeed, error) {
	mode := "cpu"
	if gpu {
		mode = "gpu"
	}
	parent := embedParent()
	cmd := nativeExe(ctx, "VTPlay", playerArgs8(mode, parent, codecH264)...)
	line := &atomic.Value{}
	if errs, err := cmd.StderrPipe(); err == nil {
		go watchPlayer(errs, line)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	pid := uint32(cmd.Process.Pid)
	nativeViewer.Store(pid)
	if parent != 0 {
		go adoptPlayer(ctx, parent, pid)
	}
	var running atomic.Bool
	running.Store(true)
	go func() {
		cmd.Wait()
		running.Store(false)
		nativeViewer.CompareAndSwap(pid, 0)
	}()
	return &videoFeed{w: stdin, stats: &rtpStats{}, line: line, alive: running.Load, close: func() {
		stdin.Close()
		cmd.Process.Kill()
	}}, nil
}

// openAudioSink plays Ogg Opus through ffplay without a window.
func openAudioSink(ctx context.Context, volume int) (io.WriteCloser, error) {
	cmd := nativeExe(ctx, "ffplay", "-hide_banner", "-loglevel", "error", "-nodisp", "-autoexit",
		"-fflags", "nobuffer", "-flags", "low_delay", "-probesize", "32", "-analyzeduration", "0",
		"-volume", strconv.Itoa(volume), "-f", "ogg", "-i", "pipe:0")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go cmd.Wait()
	return stdin, nil
}

// receiveNativeRTP answers the owner's Native RTP offer with the shared receiver (VTPlay).
func receiveNativeRTP(ctx context.Context, b *bridge, sdp string, gpu bool, route string, relay []rtc.ICEServer, emit func(any) bool) {
	b.receiveRTP(ctx, vidRequest{Op: "guest", RTP: true, SDP: sdp, GPU9: gpu, Embed: true, LAN: hostOnly(route), Tailscale: route == "tailscale", Relay: relay}, emit, func(s string) { emit(map[string]any{"error": s}) })
}
