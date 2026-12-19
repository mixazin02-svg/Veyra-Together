// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"os"
	"sync"
	"time"
)

var (
	encoderOnce   sync.Once
	encoderPicked string
)

// pickEncoder probes the GPU encoders once with a short test clip.
// VT_ENCODER (nvenc, amf, qsv, x264) overrides the probe for testing.
func pickEncoder() string {
	encoderOnce.Do(func() {
		switch v := os.Getenv("VT_ENCODER"); v {
		case encNVENC, encAMF, encQSV, encX264:
			encoderPicked = v
			return
		}
		encoderPicked = chooseEncoder(func(name string) bool {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			cmd := nativeExe(ctx, "ffmpeg", "-hide_banner", "-nostdin", "-loglevel", "error", "-f", "lavfi", "-i", "color=c=black:s=1280x720:r=60", "-frames:v", "3", "-c:v", name, "-f", "null", "-")
			return cmd.Run() == nil
		})
		logEvent("rtp: encoder %s", encoderPicked)
	})
	return encoderPicked
}

var (
	hevcOnce sync.Once
	hevcOK   bool
)

// hevcEncoder (11.9) probes once whether this NVIDIA GPU encodes H.265
// (every one since the GTX 950 does; the GTX 750 and older do not).
func hevcEncoder() bool {
	hevcOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		cmd := nativeExe(ctx, "ffmpeg", "-hide_banner", "-nostdin", "-loglevel", "error", "-f", "lavfi", "-i", "color=c=black:s=1920x1080:r=60", "-frames:v", "3", "-c:v", "hevc_nvenc", "-f", "null", "-")
		hevcOK = cmd.Run() == nil
		logEvent("rtp: hevc_nvenc %v", hevcOK)
	})
	return hevcOK
}
