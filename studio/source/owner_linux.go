// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"

	rtc "github.com/pion/webrtc/v4"
)

// Linux builds run the harness: tests set ownerVideo and ownerAudioHook.
func veyraWindow() uintptr { return 0 }

var ownerAudioHook func(ctx context.Context) *rtc.TrackLocalStaticRTP

func ownerAudio(ctx context.Context) *rtc.TrackLocalStaticRTP {
	if ownerAudioHook != nil {
		return ownerAudioHook(ctx)
	}
	return nil
}
