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
