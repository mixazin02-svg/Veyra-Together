// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"fmt"
	"time"
)

// 10.5: Native RTP on PCs without NVIDIA. VTEncode (NVENC) stays the fast
// path; other PCs encode through FFmpeg with AMD AMF, Intel Quick Sync, or
// x264 on the processor. Every encoder makes one slice per frame (readFrames).
const (
	encNVENC = "nvenc"
	encAMF   = "amf"
	encQSV   = "qsv"
	encX264  = "x264"
)

// encoderOrder is the probe order; x264 is in every FFmpeg build we ship.
var encoderOrder = []string{encNVENC, encAMF, encQSV}

func encoderFFmpeg(enc string) string {
	switch enc {
	case encAMF:
		return "h264_amf"
	case encQSV:
		return "h264_qsv"
	case encX264:
		return "libx264"
	}
	return "h264_nvenc"
}

func encoderLabel(enc string) string {
	switch enc {
	case encAMF:
		return "AMD AMF"
	case encQSV:
		return "Intel Quick Sync"
	case encX264:
		return "x264 (процессор)"
	}
	return "NVENC"
}

// probed (14.1) is the answer of a short test clip: late when the encoder did
// not finish in time, said is its own words when it refused.
type probed struct {
	ok, late bool
	said     string
}

func (p probed) why() string {
	switch {
	case p.late:
		return "no answer in time"
	case p.said == "":
		return "refused"
	}
	return p.said
}

// encoderWaits is how long each try of an encoder may take. 14.1: on a PC with
// an NVIDIA driver one late or refused try says little. The first start of
// freshly updated files is read by the antivirus, a sleeping laptop card wakes
// up for seconds: eight seconds were not enough, and a PC with an RTX 5060
// showed a whole game through the processor's own graphics.
func encoderWaits(enc string, nvidia bool) []time.Duration {
	if enc == encNVENC && nvidia {
		return []time.Duration{12 * time.Second, 15 * time.Second}
	}
	return []time.Duration{8 * time.Second}
}

// tryEncoder tries one encoder as often as encoderWaits says.
func tryEncoder(enc, name string, nvidia bool, try func(name string, wait time.Duration) probed) probed {
	var p probed
	for _, wait := range encoderWaits(enc, nvidia) {
		if p = try(name, wait); p.ok {
			return p
		}
		logEvent("rtp: %s: %s", name, p.why())
	}
	return p
}

// chooseEncoder returns the first encoder that works, or x264.
func chooseEncoder(nvidia bool, try func(name string, wait time.Duration) probed) string {
	for _, enc := range encoderOrder {
		if tryEncoder(enc, encoderFFmpeg(enc), nvidia, try).ok {
			return enc
		}
	}
	return encX264
}

// awaitNVENC (14.1) looks for NVENC again while a show runs without it, so the
// game does not stay with the spare encoder to its end. The channel gets one
// value when it answers; nil without an NVIDIA driver.
func awaitNVENC(ctx context.Context, nvidia bool, every time.Duration, works func(context.Context) bool) <-chan struct{} {
	if !nvidia {
		return nil
	}
	out := make(chan struct{}, 1)
	go func() {
		defer guard("nvenc")
		for range 20 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(every):
			}
			if works(ctx) {
				out <- struct{}{}
				return
			}
		}
	}()
	return out
}

// spareNote tells the owner why the picture is simpler than it could be.
func spareNote(enc string) string {
	return "Видеокарта NVIDIA пока не отвечает, видео сжимает " + encoderLabel(enc) + ": картинка проще. Как только карта ответит, программа перейдёт на неё сама."
}

const nvencBack = "Видеокарта NVIDIA ответила: видео снова сжимает она."

// h264Args are the FFmpeg encoder options for the non-NVENC encoders: CBR at
// the target rate, no B-frames, a key frame every half second, baseline
// profile (the WebRTC track is constrained baseline) and one slice per frame.
func h264Args(enc string, rate, fps int) []string {
	m := fmt.Sprintf("%dM", rate)
	// 14.1: Quick Sync held to two frames' worth of bits (this buffer and
	// low_delay_brc) cut the end off its keyframes: a friend's decoder reported
	// broken data in the bottom rows of the picture, with no packet lost.
	buf := rate * 34
	if enc == encQSV {
		buf = rate * 120
	}
	common := []string{"-b:v", m, "-maxrate", m, "-bufsize", fmt.Sprintf("%dk", buf), "-bf", "0", "-g", fmt.Sprint(max(1, fps/2))}
	var a []string
	switch enc {
	case encAMF:
		a = []string{"-c:v", "h264_amf", "-usage", "ultralowlatency", "-quality", "speed", "-rc", "cbr", "-profile:v", "constrained_baseline"}
	case encQSV:
		a = []string{"-c:v", "h264_qsv", "-preset", "veryfast", "-look_ahead", "0", "-async_depth", "1", "-profile:v", "baseline"}
	default:
		// One thread keeps one slice per frame; ultrafast 720p60 fits one core.
		a = []string{"-c:v", "libx264", "-preset", "ultrafast", "-tune", "zerolatency", "-threads", "1", "-profile:v", "baseline"}
	}
	return append(a, common...)
}

// startHeight caps the first picture for the processor encoder: 1080p60 on
// x264 would take most of a CPU that also runs the game.
func startHeight(enc string, height int) int {
	if enc == encX264 && height > 720 {
		return 720
	}
	return height
}
