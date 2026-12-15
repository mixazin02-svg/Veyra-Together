// SPDX-License-Identifier: GPL-3.0-only
package main

import "fmt"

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

// chooseEncoder returns the first encoder that works, or x264.
func chooseEncoder(works func(ffmpegName string) bool) string {
	for _, enc := range encoderOrder {
		if works(encoderFFmpeg(enc)) {
			return enc
		}
	}
	return encX264
}

// h264Args are the FFmpeg encoder options for the non-NVENC encoders: CBR at
// the target rate, no B-frames, a key frame every half second, baseline
// profile (the WebRTC track is constrained baseline) and one slice per frame.
func h264Args(enc string, rate, fps int) []string {
	m := fmt.Sprintf("%dM", rate)
	common := []string{"-b:v", m, "-maxrate", m, "-bufsize", fmt.Sprintf("%dk", rate*34), "-bf", "0", "-g", fmt.Sprint(max(1, fps/2))}
	var a []string
	switch enc {
	case encAMF:
		a = []string{"-c:v", "h264_amf", "-usage", "ultralowlatency", "-quality", "speed", "-rc", "cbr", "-profile:v", "constrained_baseline"}
	case encQSV:
		a = []string{"-c:v", "h264_qsv", "-preset", "veryfast", "-look_ahead", "0", "-async_depth", "1", "-low_delay_brc", "1", "-profile:v", "baseline"}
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
