// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"os"
	"sync"
	"time"
)

var (
	encoderMu     sync.Mutex
	encoderPicked string
	encoderAt     time.Time
)

func init() { checkEncoder = pickEncoder } // 13.4 (precheck.go)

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
	encoderPicked = chooseEncoder(func(name string) bool {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		cmd := nativeExe(ctx, "ffmpeg", "-hide_banner", "-nostdin", "-loglevel", "error", "-f", "lavfi", "-i", "color=c=black:s=1280x720:r=60", "-frames:v", "3", "-c:v", name, "-f", "null", "-")
		return cmd.Run() == nil
	})
	encoderAt = time.Now()
	logEvent("rtp: encoder %s", encoderPicked)
	return encoderPicked
}

var (
	hevcMu    sync.Mutex
	hevcOK    bool
	hevcTried time.Time
)

// hevcEncoder (11.9) probes whether this NVIDIA GPU encodes H.265 (every one
// since the GTX 950 does; the GTX 750 and older do not). 11.9.2: a yes is
// kept; a no is tried again after a minute, since a busy NVENC (GeForce cards
// allow only a few sessions at once) also says no.
func av1Encoder(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	return nativeExe(ctx, "ffmpeg", "-hide_banner", "-nostdin", "-loglevel", "error", "-f", "lavfi", "-i", "color=c=black:s=1280x720:r=60", "-frames:v", "2", "-c:v", "av1_nvenc", "-f", "null", "-").Run() == nil
}
func hevcEncoder() bool {
	hevcMu.Lock()
	defer hevcMu.Unlock()
	if hevcOK || !hevcTried.IsZero() && time.Since(hevcTried) < time.Minute {
		return hevcOK
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := nativeExe(ctx, "ffmpeg", "-hide_banner", "-nostdin", "-loglevel", "error", "-f", "lavfi", "-i", "color=c=black:s=1920x1080:r=60", "-frames:v", "3", "-c:v", "hevc_nvenc", "-f", "null", "-")
	hevcOK, hevcTried = cmd.Run() == nil, time.Now()
	logEvent("rtp: hevc_nvenc %v", hevcOK)
	return hevcOK
}
