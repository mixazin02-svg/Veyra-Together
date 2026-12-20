// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/gorilla/websocket"
	rtc "github.com/pion/webrtc/v4"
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

func videoWindows(w http.ResponseWriter) {
	enumLock.Lock()
	defer enumLock.Unlock()
	choices = []videoWindow{}
	enumerate.Call(enumCallback, 0)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(choices)
}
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
func encoderArgs(r vidRequest, preview bool) ([]string, error) {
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
	if r.RTP && r.Codec == "hevc" && !r.Live { // 11.9: H.265 RTP comes from VTEncode
		return nil, errors.New("RTP codec")
	}
	source := fmt.Sprintf("gfxcapture=hwnd=%d:width=%d:height=%d:max_framerate=%d:capture_cursor=0:resize_mode=scale_aspect:output_fmt=bgra", r.HWND, r.Height*16/9, r.Height, r.FPS)
	args := []string{"-hide_banner", "-nostdin", "-loglevel", "error"}
	if preview {
		return append(args, "-filter_complex", source+",hwdownload,format=bgra,scale=640:360,format=rgb24[out]", "-map", "[out]", "-frames:v", "1", "-c:v", "png", "-f", "image2pipe", "pipe:1"), nil
	}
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
		if r.RTP {
			return append(args, "-f", "h264", "-flush_packets", "1", "pipe:1"), nil
		}
		return append(args, "-muxdelay", "0", "-muxpreload", "0", "-flush_packets", "1", "-f", "mpegts", "pipe:1"), nil
	}
	rate := fmt.Sprintf("%dM", r.Rate)
	args = append(args, "-init_hw_device", "d3d11va=nv:,vendor_id=0x10de", "-filter_hw_device", "nv", "-filter_complex", source+"[out]", "-map", "[out]", "-an", "-c:v", r.Codec+"_nvenc", "-preset", "p3", "-tune", "ull", "-rc", "cbr", "-b:v", rate, "-maxrate", rate, "-bufsize", fmt.Sprintf("%dk", r.Rate*34), "-bf", "0", "-rc-lookahead", "0", "-zerolatency", "1", "-g", fmt.Sprint(r.FPS/2), "-fps_mode", "passthrough")
	if r.RTP {
		if r.Codec == "av1" {
			return append(args, "-f", "ivf", "-flush_packets", "1", "pipe:1"), nil
		}
		return append(args, "-profile:v", "baseline", "-aud", "1", "-slices", "1", "-f", "h264", "-flush_packets", "1", "pipe:1"), nil
	}
	return append(args, "-muxdelay", "0", "-muxpreload", "0", "-flush_packets", "1", "-f", "mpegts", "pipe:1"), nil
}
func playerArgs(hardware bool) []string {
	a := []string{"-hide_banner", "-loglevel", "error", "-window_title", "Veyra Together · Native", "-autoexit", "-an", "-sn", "-framedrop", "-sync", "video", "-flags", "low_delay", "-probesize", "65536", "-analyzeduration", "100000", "-protocol_whitelist", "pipe", "-f", "mpegts"}
	if hardware {
		a = append(a, "-hwaccel", "d3d11va")
	}
	return append(a, "-i", "pipe:0")
}
func previewNative(w http.ResponseWriter, r *http.Request) {
	var options vidRequest
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&options) != nil || !ownedWindow(options.HWND) {
		http.Error(w, "Открой окно Veyra с игрой.", 400)
		return
	}
	args, e := encoderArgs(options, true)
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	cmd := nativeExe(ctx, "ffmpeg", args...)
	if options.RTP && options.Render {
		feed, err := openFrames(ctx, options.FPS)
		if err != nil {
			http.Error(w, err.Error(), 503)
			return
		}
		defer feed.close()
		cmd = nativeExe(ctx, "ffmpeg", feed.args(options, true, args)...)
		cmd.Stdin = io.LimitReader(feed, int64(len(feed.frame)))
	}
	data, e := cmd.Output()
	if e != nil || len(data) < 8 || !ownedWindow(options.HWND) {
		http.Error(w, "Не удалось получить кадр Windows Graphics Capture. Разверни окно или выбери WebView2.", 503)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Write(data)
}
func nativePC(local bool) (*rtc.PeerConnection, error) {
	config := rtc.Configuration{}
	if !local {
		config.ICEServers = []rtc.ICEServer{{URLs: []string{"stun:stun.cloudflare.com:3478", "stun:stun.l.google.com:19302"}}}
	}
	se := rtc.SettingEngine{}
	se.SetIncludeLoopbackCandidate(local)
	applyRoute(&se) // 13.1: the «Tailscale» choice (tailscale.go)
	se.SetNetworkTypes([]rtc.NetworkType{rtc.NetworkTypeUDP4, rtc.NetworkTypeUDP6})
	return rtc.NewAPI(rtc.WithSettingEngine(se)).NewPeerConnection(config)
}
func applyDescription(pc *rtc.PeerConnection, offer bool, s string) error {
	if len(s) > 32768 || !strings.Contains(s, "m=application ") || strings.Contains(s, "m=video ") || strings.Contains(s, "m=audio ") {
		return errors.New("Неверное описание видеоканала")
	}
	kind := rtc.SDPTypeAnswer
	if offer {
		kind = rtc.SDPTypeOffer
	}
	return pc.SetRemoteDescription(rtc.SessionDescription{Type: kind, SDP: s})
}

const maxQueue = 192 * 1024

func pumpNative(ctx context.Context, dc *rtc.DataChannel, src io.Reader, count *atomic.Uint64) error {
	buf := make([]byte, 16*1024)
	for {
		n, e := src.Read(buf)
		if n > 0 {
			start := time.Now()
			for dc.BufferedAmount() > maxQueue {
				if time.Since(start) > 700*time.Millisecond {
					return errors.New("Перегрузка видеоканала. Уменьши битрейт.")
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(2 * time.Millisecond):
				}
			}
			if err := dc.Send(buf[:n]); err != nil {
				return err
			}
			count.Add(uint64(n))
		}
		if e != nil {
			return e
		}
	}
}
func (b *bridge) nativeSocket(w http.ResponseWriter, r *http.Request, origin, key string) {
	up := websocket.Upgrader{CheckOrigin: func(req *http.Request) bool { return req.Header.Get("Origin") == origin }}
	ws, e := up.Upgrade(w, r, nil)
	if e != nil {
		return
	}
	defer ws.Close()
	ws.SetReadLimit(65536)
	ws.SetReadDeadline(time.Now().Add(4 * time.Second))
	kind, msg, e := ws.ReadMessage()
	if e != nil || kind != 1 || string(msg) != key {
		return
	}
	if !nativeBusy.CompareAndSwap(false, true) {
		ws.WriteJSON(map[string]string{"error": "Native уже запущен"})
		return
	}
	defer nativeBusy.Store(false)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	emit := func(v any) bool { ws.SetWriteDeadline(time.Now().Add(time.Second)); return ws.WriteJSON(v) == nil }
	fail := func(s string) { emit(map[string]string{"error": s}) }
	var req vidRequest
	if ws.ReadJSON(&req) != nil {
		return
	}
	host := req.Op == "host"
	if !host && req.Op != "guest" {
		return
	}
	if host && !ownedWindow(req.HWND) {
		fail("Окно Veyra недоступно.")
		return
	}
	ws.SetReadDeadline(time.Time{})
	in := make(chan vidRequest, 2)
	go func() {
		defer cancel()
		for {
			var m vidRequest
			if ws.ReadJSON(&m) != nil || m.Op != "answer" {
				return
			}
			select {
			case in <- m:
			default:
				return
			}
		}
	}()
	if req.RTP && host {
		b.serveRTP(ctx, req, in, emit, fail)
		return
	}
	if req.RTP {
		b.receiveRTP(ctx, req, emit, fail)
		return
	}
	pc, e := nativePC(false)
	if e != nil {
		fail("Ошибка native WebRTC")
		return
	}
	defer pc.Close()
	connected := make(chan *rtc.DataChannel, 1)
	lost := make(chan string, 1)
	abort := func(s string) {
		select {
		case lost <- s:
		default:
		}
	}
	var count atomic.Uint64
	var playerLine atomic.Value
	var buffer = make(chan []byte, 24)
	var once sync.Once
	setup := func(dc *rtc.DataChannel) {
		if dc.Label() != "vt6-video" {
			dc.Close()
			return
		}
		dc.OnClose(func() { abort("Видеоканал закрыт.") })
		dc.OnOpen(func() { once.Do(func() { connected <- dc }) })
		dc.OnMessage(func(m rtc.DataChannelMessage) {
			if host || m.IsString || len(m.Data) > 16384 {
				return
			}
			select {
			case buffer <- m.Data:
			default:
				abort("Декодер перегружен. Уменьши битрейт.")
			}
		})
	}
	if host {
		dc, err := pc.CreateDataChannel("vt6-video", nil)
		if err != nil {
			fail("Канал недоступен")
			return
		}
		setup(dc)
	} else {
		pc.OnDataChannel(setup)
		if applyDescription(pc, true, req.SDP) != nil {
			fail("Ошибка приглашения Native")
			return
		}
	}
	sdp, err := videoDescription(ctx, pc, host)
	if err != nil || !emit(map[string]any{"sdp": sdp}) {
		return
	}
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	start := time.Now()
	last := start
	var dc *rtc.DataChannel
	var total uint64
	var answered bool
	for {
		select {
		case <-ctx.Done():
			return
		case reason := <-lost:
			fail(reason)
			return
		case reply := <-in:
			if !host || answered || applyDescription(pc, false, reply.SDP) != nil {
				fail("Ошибка ответа Native")
				return
			}
			answered = true
		case dc = <-connected:
			if host {
				if !ownedWindow(req.HWND) {
					fail("Окно закрыто")
					return
				}
				args, err := encoderArgs(req, false)
				if err != nil {
					fail(err.Error())
					return
				}
				cmd := nativeExe(ctx, "ffmpeg", args...)
				out, err := cmd.StdoutPipe()
				if err != nil || cmd.Start() != nil {
					fail("Не удалось запустить FFmpeg.")
					return
				}
				go func(d *rtc.DataChannel) {
					err := pumpNative(ctx, d, out, &count)
					if err != io.EOF && ctx.Err() == nil {
						abort("Передача остановлена. Проверь сеть и снизь битрейт.")
						cmd.Process.Kill()
					}
					cmd.Wait()
					abort("Захват или NVENC остановлен. Проверь драйвер NVIDIA и попробуй H.264 или WebView2.")
				}(dc)
			} else {
				cmd := nativeExe(ctx, "ffplay", playerArgs(req.Hardware)...)
				if req.Player8 {
					mode := "cpu"
					if req.GPU9 {
						mode = "gpu" // D3D11VA decode presented on the GPU, CPU copy as fallback
					} else if req.Hardware {
						mode = "gdi"
					}
					cmd = nativeExe(ctx, "VTPlay", mode)
					if errs, err := cmd.StderrPipe(); err == nil {
						go watchPlayer(errs, &playerLine)
					}
				}
				stdin, err := cmd.StdinPipe()
				if err != nil || cmd.Start() != nil {
					fail("Не удалось открыть проигрыватель.")
					return
				}
				pid := uint32(cmd.Process.Pid)
				nativeViewer.Store(pid)
				defer nativeViewer.CompareAndSwap(pid, 0)
				go func() {
					cmd.Wait()
					nativeViewer.CompareAndSwap(pid, 0)
					abort("Проигрыватель закрыт. При ошибке отключи D3D11VA.")
				}()
				go func() {
					defer stdin.Close()
					for {
						select {
						case <-ctx.Done():
							return
						case data := <-buffer:
							if _, err := stdin.Write(data); err != nil {
								abort("Ошибка видеодекодера.")
								return
							}
							count.Add(uint64(len(data)))
						}
					}
				}()
			}
			start = time.Now()
		case now := <-tick.C:
			b.Lock()
			ended := b.ended || now.Sub(b.beat) > 10*time.Second
			b.Unlock()
			if ended || host && !ownedWindow(req.HWND) {
				fail("Сеанс остановлен или окно свёрнуто.")
				return
			}
			if dc == nil {
				if now.Sub(start) > 45*time.Second {
					fail("Нет прямого соединения Native. Используй WebView2.")
					return
				}
				continue
			}
			if now.Sub(start) > 12*time.Second && count.Load() == 0 {
				fail("Нет кадров. Выбери WebView2.")
				return
			}
			if now.Sub(last) >= time.Second {
				n := count.Load()
				player, _ := playerLine.Load().(string)
				if !emit(map[string]any{"rate": float64(n-total) * 8e-6 / now.Sub(last).Seconds(), "bytes": n, "queue": dc.BufferedAmount(), "focus": !host && foregroundPID() == nativeViewer.Load(), "player": player}) {
					return
				}
				last = now
				total = n
			}
		}
	}
}
