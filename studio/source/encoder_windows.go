// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/windows"
)

var (
	encoderMu     sync.Mutex
	encoderPicked string
	encoderAt     time.Time
	encoderNVIDIA = sync.OnceValue(nvidiaDriver)
)

func init() { // 13.4 (precheck.go), 14.1 (owner.go)
	checkEncoder, checkNVIDIA, warmEncoder = pickEncoder, encoderNVIDIA, warmEncoders
}

// nvidiaDriver (14.1) reports that the NVIDIA driver with NVENC is installed:
// its library is there. It is not loaded into Veyra's process for this.
func nvidiaDriver() bool {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(dir, "nvEncodeAPI64.dll"))
	return err == nil
}

// tryClip runs an FFmpeg encoder over a short test clip.
func tryClip(ctx context.Context, size string) func(string, time.Duration) probed {
	return func(name string, wait time.Duration) probed {
		ctx, cancel := context.WithTimeout(ctx, wait)
		defer cancel()
		var said strings.Builder
		cmd := nativeExe(ctx, "ffmpeg", "-hide_banner", "-nostdin", "-loglevel", "error", "-f", "lavfi", "-i", "color=c=black:s="+size+":r=60", "-frames:v", "3", "-c:v", name, "-f", "null", "-")
		cmd.Stderr = &said
		err := cmd.Run()
		line, _, _ := strings.Cut(strings.TrimSpace(said.String()), "\n")
		if line == "" && err != nil {
			line = err.Error()
		}
		return probed{ok: err == nil, late: ctx.Err() == context.DeadlineExceeded, said: fmt.Sprintf("%.160s", strings.TrimSpace(line))}
	}
}

// pickEncoder probes the GPU encoders with a short test clip. VT_ENCODER
// (nvenc, amf, qsv, x264) overrides the probe for testing. 11.9.2: NVENC is
// kept once found; anything else is probed again after a minute, since an
// NVENC that is busy for a moment would otherwise leave x264 until restart.
func pickEncoder() string {
	encoderMu.Lock()
	defer encoderMu.Unlock()
	switch v := os.Getenv("VT_ENCODER"); v {
	case encNVENC, encAMF, encQSV, encX264:
		return v
	}
	if encoderPicked == encNVENC || encoderPicked != "" && time.Since(encoderAt) < time.Minute {
		return encoderPicked
	}
	from := time.Now()
	encoderPicked = chooseEncoder(encoderNVIDIA(), tryClip(context.Background(), "1280x720"))
	encoderAt = time.Now()
	logEvent("rtp: encoder %s, found in %v", encoderPicked, time.Since(from).Round(100*time.Millisecond))
	return encoderPicked
}

// nvencWorks (14.1) is one more try while a show runs on the spare encoder.
func nvencWorks(ctx context.Context) bool {
	encoderMu.Lock()
	defer encoderMu.Unlock()
	if os.Getenv("VT_ENCODER") != "" {
		return false
	}
	if encoderPicked != encNVENC && tryClip(ctx, "1280x720")(encoderFFmpeg(encNVENC), 12*time.Second).ok {
		encoderPicked = encNVENC
	}
	return encoderPicked == encNVENC
}

// warmEncoders (14.1) runs the probes while the owner still waits for the
// friend: the picture starts sooner, and a slow first answer costs nothing.
func warmEncoders() {
	defer guard("warm")
	if pickEncoder() == encNVENC {
		hevcEncoder()
		av1Encoder(context.Background())
	}
}

var (
	hevcMu    sync.Mutex
	hevcOK    bool
	hevcTried time.Time
	av1Mu     sync.Mutex
	av1OK     bool
)

// av1Encoder (13.0) probes for AV1 (GeForce RTX 40 and newer); 14.1: a yes is
// kept.
func av1Encoder(ctx context.Context) bool {
	av1Mu.Lock()
	defer av1Mu.Unlock()
	if !av1OK {
		av1OK = tryClip(ctx, "1280x720")("av1_nvenc", 5*time.Second).ok
	}
	return av1OK
}

// hevcEncoder (11.9) probes whether this NVIDIA GPU encodes H.265 (every one
// since the GTX 950 does; the GTX 750 and older do not). 11.9.2: a yes is
// kept; a no is tried again after a minute, since a busy NVENC (GeForce cards
// allow only a few sessions at once) also says no.
func hevcEncoder() bool {
	hevcMu.Lock()
	defer hevcMu.Unlock()
	if hevcOK || !hevcTried.IsZero() && time.Since(hevcTried) < time.Minute {
		return hevcOK
	}
	hevcOK = tryClip(context.Background(), "1920x1080")("hevc_nvenc", 10*time.Second).ok
	hevcTried = time.Now()
	logEvent("rtp: hevc_nvenc %v", hevcOK)
	return hevcOK
}
