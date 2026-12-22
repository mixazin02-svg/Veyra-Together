// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/binary"
	"errors"
	"math"
	"sync"
	"testing"
	"time"
)

// The bridge's own output on a real Windows device, heard back through the
// owner's capture of this very process. The runner gets a virtual sound card
// (portable9.yml); without one the test is skipped.
func TestSpeakerWindows(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	open := make(chan struct{})
	var once sync.Once
	var mu sync.Mutex
	frames, blocks, phase := 0, 0, 0
	failed := make(chan error, 1)
	go func() {
		failed <- runSpeaker(ctx, func() { once.Do(func() { close(open) }) }, func(out []float32) {
			mu.Lock()
			defer mu.Unlock()
			for i := range len(out) / 2 {
				v := float32(0.4 * math.Sin(2*math.Pi*440*float64(phase)/48000))
				out[2*i], out[2*i+1] = v, v
				phase++
			}
			frames += len(out) / 2
			blocks++
		})
	}()
	select {
	case err := <-failed:
		if errors.Is(err, errNoSpeaker) {
			t.Skip("no output device on this PC")
		}
		t.Skipf("the output did not open: %v", err)
	case <-open:
	}
	begin := time.Now()
	token := ownAudioToken()
	done := make(chan struct{})
	var heard []int16
	capture := make(chan error, 1)
	go func() {
		capture <- captureApp(token, done, func(pcm []byte) error {
			mu.Lock()
			defer mu.Unlock()
			for i := 0; i+1 < len(pcm); i += 4 {
				heard = append(heard, int16(binary.LittleEndian.Uint16(pcm[i:])))
			}
			return nil
		})
	}()
	time.Sleep(3 * time.Second)
	mu.Lock()
	rate := float64(frames) / time.Since(begin).Seconds()
	mean := float64(frames) / float64(max(1, blocks)) / 48
	got := append([]int16(nil), heard...)
	mu.Unlock()
	close(done)
	cancel()
	t.Logf("%.0f frames/s in blocks of %.1f ms; captured %d frames", rate, mean, len(got))
	if rate < 45000 || rate > 53000 {
		t.Errorf("the device took %.0f frames/s", rate)
	}
	select {
	case err := <-capture:
		if err != nil {
			t.Logf("capture: %v", err)
			return
		}
	case <-time.After(3 * time.Second):
	}
	if len(got) < 48000 {
		t.Logf("nothing to compare with")
		return
	}
	// the 440 Hz tone is what came back
	var s, c, all float64
	for i, v := range got[len(got)/2:] {
		x := float64(v) / 32768
		a := 2 * math.Pi * 440 * float64(i) / 48000
		s, c, all = s+x*math.Sin(a), c+x*math.Cos(a), all+x*x
	}
	n := float64(len(got) - len(got)/2)
	part := 2 * (s*s + c*c) / n / math.Max(all, 1e-9)
	t.Logf("440 Hz is %.1f%% of the captured sound, level %.3f", 100*part, math.Sqrt(all/n))
	if part < 0.9 {
		t.Errorf("the tone came back wrong: %.2f", part)
	}
}
