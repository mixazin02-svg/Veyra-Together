// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var nativeViewer atomic.Uint32
var videoVisible = user.NewProc("IsWindowVisible")
var minimized = user.NewProc("IsIconic")
var getTitle = user.NewProc("GetWindowTextW")
var getRect = user.NewProc("GetClientRect")
var enumerate = user.NewProc("EnumWindows")
var enumLock sync.Mutex
var choices []videoWindow

type videoWindow struct {
	HWND          uintptr
	Title         string
	Width, Height int32
}

func ownedWindow(h uintptr) bool {
	if h == 0 {
		return false
	}
	var id uint32
	pidFor.Call(h, uintptr(unsafe.Pointer(&id)))
	v, _, _ := videoVisible.Call(h)
	m, _, _ := minimized.Call(h)
	return id == uint32(os.Getpid()) && v != 0 && m == 0
}

var enumCallback = syscall.NewCallback(func(h, unused uintptr) uintptr {
	if !ownedWindow(h) {
		return 1
	}
	var rect [4]int32
	getRect.Call(h, uintptr(unsafe.Pointer(&rect[0])))
	var title [256]uint16
	getTitle.Call(h, uintptr(unsafe.Pointer(&title[0])), 256)
	name := syscall.UTF16ToString(title[:])
	if rect[2] >= 320 && rect[3] >= 180 && name != "" && !strings.Contains(name, "Совместная игра") {
		choices = append(choices, videoWindow{h, name, rect[2], rect[3]})
	}
	return 1
})

func nativeExe(ctx context.Context, file string, args ...string) *exec.Cmd {
	exe, _ := os.Executable()
	path := filepath.Join(filepath.Dir(exe), "Native6", file+".exe")
	c := exec.CommandContext(ctx, path, args...)
	c.Dir = filepath.Dir(path)
	if file == "VTPlay" {
		c.Env = playerEnv()
	}
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	c.WaitDelay = 2 * time.Second
	return c
}

// encoderArgs: FFmpeg takes the Veyra window and writes the elementary stream of
// one codec for serveRTP. H.265 comes from VTEncode only (11.9).
func encoderArgs(r vidRequest) ([]string, error) {
	if r.HWND == 0 || (r.Height != 720 && r.Height != 1080 && r.Height != 1440) || r.Rate < 3 || r.Rate > 150 {
		return nil, errors.New("Проверьте размер и битрейт")
	}
	switch r.Codec {
	case "h264", "hevc", "av1":
	default:
		return nil, errors.New("Неизвестный кодек")
	}
	if r.FPS == 0 {
		r.FPS = 60
	}
	if r.FPS != 30 && r.FPS != 60 && r.FPS != 120 { // 10.5: 720p30 is the last quality step
		return nil, errors.New("FPS")
	}
	if r.Codec == "hevc" && !r.Live {
		return nil, errors.New("RTP codec")
	}
	source := fmt.Sprintf("gfxcapture=hwnd=%d:width=%d:height=%d:max_framerate=%d:capture_cursor=0:resize_mode=scale_aspect:output_fmt=bgra", r.HWND, r.Height*16/9, r.Height, r.FPS)
	args := []string{"-hide_banner", "-nostdin", "-loglevel", "error"}
	if r.Encoder != "" && r.Encoder != encNVENC {
		// 10.5: AMD, Intel or the processor. The capture comes back to memory.
		if r.Codec != "h264" {
			return nil, errors.New("Без NVIDIA доступен только H.264")
		}
		pix := "nv12"
		if r.Encoder == encX264 {
			pix = "yuv420p"
		}
		args = append(args, "-init_hw_device", "d3d11va=dx", "-filter_hw_device", "dx", "-filter_complex", source+",hwdownload,format=bgra,format="+pix+"[out]", "-map", "[out]", "-an")
		args = append(args, h264Args(r.Encoder, r.Rate, r.FPS)...)
		args = append(args, "-fps_mode", "passthrough")
		return append(args, "-f", "h264", "-flush_packets", "1", "pipe:1"), nil
	}
	rate := fmt.Sprintf("%dM", r.Rate)
	args = append(args, "-init_hw_device", "d3d11va=nv:,vendor_id=0x10de", "-filter_hw_device", "nv", "-filter_complex", source+"[out]", "-map", "[out]", "-an", "-c:v", r.Codec+"_nvenc", "-preset", "p3", "-tune", "ull", "-rc", "cbr", "-b:v", rate, "-maxrate", rate, "-bufsize", fmt.Sprintf("%dk", r.Rate*34), "-bf", "0", "-rc-lookahead", "0", "-zerolatency", "1", "-g", fmt.Sprint(r.FPS/2), "-fps_mode", "passthrough")
	if r.Codec == "av1" {
		return append(args, "-f", "ivf", "-flush_packets", "1", "pipe:1"), nil
	}
	return append(args, "-profile:v", "baseline", "-aud", "1", "-slices", "1", "-f", "h264", "-flush_packets", "1", "pipe:1"), nil
}
