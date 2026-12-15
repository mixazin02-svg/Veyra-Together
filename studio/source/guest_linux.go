// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"errors"
	"io"

	rtc "github.com/pion/webrtc/v4"
)

// Linux builds run the harness and tests: sinks are replaced by tests.
const nativeRTPAvailable = false

var openVideoFeed = func(ctx context.Context, gpu bool) (*videoFeed, error) {
	return nil, errors.New("no player")
}

var openAudioSink = func(ctx context.Context, volume int) (io.WriteCloser, error) {
	return nil, errors.New("no audio")
}

func receiveNativeRTP(ctx context.Context, b *bridge, sdp string, gpu bool, relay []rtc.ICEServer, emit func(any) bool) {
	emit(map[string]any{"error": "Native RTP недоступен"})
}

// No keyboard polling on Linux: tests set readKeys themselves.
var readKeys func() func(keyID) bool
