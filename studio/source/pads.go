package main

import (
	"encoding/binary"
	"fmt"
	"github.com/ebitengine/purego"
	"github.com/gorilla/websocket"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"time"
	"unsafe"
)

// All SDL calls are made from the same locked OS thread. No SDL video or audio subsystems.
const gamepadSubsystem = 0x2000

type padAPI struct {
	GetGamepadPowerInfo        func(uintptr, *int32) int32
	GetGamepadSerial           func(uintptr) string
	RumbleGamepad              func(uintptr, uint16, uint16, uint32) bool
	SetHint                    func(string, string) bool
	Init                       func(uint32) bool
	Quit                       func()
	AddGamepadMappingsFromFile func(string) int32
	GetGamepads                func(*int32) *uint32
	Free                       func(unsafe.Pointer)
	OpenGamepad                func(uint32) uintptr
	CloseGamepad               func(uintptr)
	GamepadConnected           func(uintptr) bool
	GetGamepadVendor           func(uintptr) uint16
	GetGamepadProduct          func(uintptr) uint16
	GetGamepadName             func(uintptr) string
	GetRealGamepadType         func(uintptr) int32
	GetGamepadJoystick         func(uintptr) uintptr
	GetJoystickName            func(uintptr) string
	GetGamepadButton           func(uintptr, int32) bool
	GetGamepadAxis             func(uintptr, int32) int16
	PumpEvents                 func()
	FlushEvents                func(uint32, uint32)
}

func loadPadAPI(handle uintptr) (s *padAPI, err error) {
	defer func() {
		if r := recover(); r != nil {
			s = nil
			err = fmt.Errorf("SDL3: %v", r)
		}
	}()
	s = &padAPI{}
	func() {
		defer func() { recover() }()
		purego.RegisterLibFunc(&s.GetGamepadPowerInfo, handle, "SDL_GetGamepadPowerInfo")
		purego.RegisterLibFunc(&s.GetGamepadSerial, handle, "SDL_GetGamepadSerial")
	}()
	purego.RegisterLibFunc(&s.RumbleGamepad, handle, "SDL_RumbleGamepad")
	purego.RegisterLibFunc(&s.SetHint, handle, "SDL_SetHint")
	purego.RegisterLibFunc(&s.Init, handle, "SDL_Init")
	purego.RegisterLibFunc(&s.Quit, handle, "SDL_Quit")
	purego.RegisterLibFunc(&s.AddGamepadMappingsFromFile, handle, "SDL_AddGamepadMappingsFromFile")
	purego.RegisterLibFunc(&s.GetGamepads, handle, "SDL_GetGamepads")
	purego.RegisterLibFunc(&s.Free, handle, "SDL_free")
	purego.RegisterLibFunc(&s.OpenGamepad, handle, "SDL_OpenGamepad")
	purego.RegisterLibFunc(&s.CloseGamepad, handle, "SDL_CloseGamepad")
	purego.RegisterLibFunc(&s.GamepadConnected, handle, "SDL_GamepadConnected")
	purego.RegisterLibFunc(&s.GetGamepadVendor, handle, "SDL_GetGamepadVendor")
	purego.RegisterLibFunc(&s.GetGamepadProduct, handle, "SDL_GetGamepadProduct")
	purego.RegisterLibFunc(&s.GetGamepadName, handle, "SDL_GetGamepadName")
	purego.RegisterLibFunc(&s.GetRealGamepadType, handle, "SDL_GetRealGamepadType")
	purego.RegisterLibFunc(&s.GetGamepadJoystick, handle, "SDL_GetGamepadJoystick")
	purego.RegisterLibFunc(&s.GetJoystickName, handle, "SDL_GetJoystickName")
	purego.RegisterLibFunc(&s.GetGamepadButton, handle, "SDL_GetGamepadButton")
	purego.RegisterLibFunc(&s.GetGamepadAxis, handle, "SDL_GetGamepadAxis")
	purego.RegisterLibFunc(&s.PumpEvents, handle, "SDL_PumpEvents")
	purego.RegisterLibFunc(&s.FlushEvents, handle, "SDL_FlushEvents")
	return s, nil
}

type sdlState struct {
	Key     string   `json:"-"`
	Battery int      `json:"battery"`
	Power   int32    `json:"power"`
	Slot    uint32   `json:"slot"`
	Name    string   `json:"name"`
	Raw     string   `json:"raw"`
	VID     uint16   `json:"vid"`
	PID     uint16   `json:"pid"`
	Kind    int32    `json:"kind"`
	Buttons uint16   `json:"buttons"`
	Axes    [6]int16 `json:"axes"`
}
type sdlPad struct {
	ptr  uintptr
	info sdlState
}
type padReader struct {
	s        *padAPI
	open     map[uint32]sdlPad
	nextList time.Time
}

func (reader *padReader) poll(now time.Time, active bool) []sdlState {
	s := reader.s
	s.PumpEvents()
	s.FlushEvents(0, 0xffff)
	refresh := !now.Before(reader.nextList)
	if refresh {
		reader.nextList = now.Add(350 * time.Millisecond)
		var count int32
		ids := s.GetGamepads(&count)
		if ids != nil {
			for _, id := range unsafe.Slice(ids, count) {
				if _, ok := reader.open[id]; ok {
					continue
				}
				ptr := s.OpenGamepad(id)
				if ptr == 0 {
					continue
				}
				st := sdlState{Slot: id, Name: s.GetGamepadName(ptr), VID: s.GetGamepadVendor(ptr), PID: s.GetGamepadProduct(ptr), Kind: s.GetRealGamepadType(ptr)}
				if j := s.GetGamepadJoystick(ptr); j != 0 {
					st.Raw = s.GetJoystickName(j)
				}
				serial := ""
				if s.GetGamepadSerial != nil {
					serial = s.GetGamepadSerial(ptr)
				}
				st.Key = padKey(st, serial)
				st.Battery = -1
				reader.open[id] = sdlPad{ptr, st}
			}
			s.Free(unsafe.Pointer(ids))
		}
	}
	result := make([]sdlState, 0, len(reader.open))
	for id, p := range reader.open {
		if !s.GamepadConnected(p.ptr) {
			s.CloseGamepad(p.ptr)
			delete(reader.open, id)
			continue
		}
		if refresh && s.GetGamepadPowerInfo != nil {
			var pct int32 = -1
			p.info.Power = s.GetGamepadPowerInfo(p.ptr, &pct)
			p.info.Battery = -1
			if p.info.Power > 0 && p.info.Power != 2 && pct >= 0 && pct <= 100 {
				p.info.Battery = int(pct)
			}
			reader.open[id] = p
		}
		st := p.info
		if active {
			// Gamepad API order, by physical position, regardless of the labels printed on a controller.
			for i, button := range [...]int32{0, 1, 2, 3, 9, 10, -1, -1, 4, 6, 7, 8, 11, 12, 13, 14} {
				if button >= 0 && s.GetGamepadButton(p.ptr, button) {
					st.Buttons |= 1 << i
				}
			}
			for i := range st.Axes {
				st.Axes[i] = s.GetGamepadAxis(p.ptr, int32(i))
			}
		}
		result = append(result, st)
	}
	slices.SortFunc(result, func(a, b sdlState) int { return int(a.Slot) - int(b.Slot) })
	return result
}
func (reader *padReader) close() {
	for _, p := range reader.open {
		reader.s.CloseGamepad(p.ptr)
	}
	reader.s.Quit()
}

var padBusy atomic.Bool
var padLoop atomic.Bool // the SDL3 thread drives the native sender

func localControllers(w http.ResponseWriter, r *http.Request, origin, secret string) {
	upgrader := websocket.Upgrader{CheckOrigin: func(req *http.Request) bool { return req.Header.Get("Origin") == origin }, HandshakeTimeout: 2 * time.Second}
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer ws.Close()
	ws.SetReadLimit(64)
	ws.SetReadDeadline(time.Now().Add(2 * time.Second))
	kind, b, err := ws.ReadMessage()
	if err != nil || kind != 1 || string(b) != secret {
		return
	}
	ws.SetReadDeadline(time.Time{})
	if !padBusy.CompareAndSwap(false, true) {
		return
	}
	defer padBusy.Store(false)
	done := make(chan struct{})
	effects := make(chan [8]byte, 1)
	go func() {
		defer close(done)
		for {
			typ, buf, err := ws.ReadMessage()
			if err != nil || typ != websocket.BinaryMessage || len(buf) != 8 {
				return
			}
			select {
			case <-effects:
			default:
			}
			effects <- [8]byte(buf)
		}
	}()
	runPads(done, effects, func(state []sdlState) bool {
		ws.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
		return ws.WriteJSON(state) == nil
	}, func(slot uint32, ok bool) bool {
		ws.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
		return ws.WriteJSON(map[string]any{"effect": slot, "ok": ok}) == nil
	})
}

// runPads owns SDL3 on a locked OS thread until done closes: it polls the
// gamepads, drives the native input sender and plays rumble effects
// (slot u32 LE | low u8 | high u8 | ms u16 LE). publish gets every changed
// list of gamepads; returning false stops the loop. Used by the panel's
// /controllers socket and by the native guest (10.0).
func runPads(done <-chan struct{}, effects <-chan [8]byte, publish func([]sdlState) bool, effected func(uint32, bool) bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	exe, err := os.Executable()
	if err != nil {
		return
	}
	dir := filepath.Dir(exe)
	h, err := openSDL(dir)
	if err != nil {
		return
	}
	s, err := loadPadAPI(h)
	if err != nil {
		return
	}
	// The native helper owns no window. Explicitly gate all samples by the Veyra process ID.
	s.SetHint("SDL_JOYSTICK_ALLOW_BACKGROUND_EVENTS", "1")
	if !s.Init(gamepadSubsystem) {
		return
	}
	s.AddGamepadMappingsFromFile(filepath.Join(dir, "gamecontrollerdb.txt"))
	reader := padReader{s: s, open: make(map[uint32]sdlPad)}
	defer reader.close()
	var running uint32
	halt := func() {
		if pad, ok := reader.open[running]; ok {
			s.RumbleGamepad(pad.ptr, 0, 0, 0)
		}
		running = 0
	}
	defer halt()
	padLoop.Store(true)
	defer padLoop.Store(false)
	var previous []sdlState
	var last, polled time.Time
	period := sender.period()
	timer := time.NewTicker(period)
	defer timer.Stop()
	for {
		select {
		case <-done:
			return
		case data := <-effects:
			slot := binary.LittleEndian.Uint32(data[:4])
			ms := min(uint32(binary.LittleEndian.Uint16(data[6:])), 1000)
			if running != 0 && running != slot {
				halt()
			}
			if ms == 0 || (data[4] == 0 && data[5] == 0) || !padFocused() {
				halt()
				continue
			}
			pad, found := reader.open[slot]
			if found {
				if profile, ok := tuningFor(pad.info); ok {
					data[4] = byte(int(data[4]) * profile.Vibration / 100)
					data[5] = byte(int(data[5]) * profile.Vibration / 100)
					if profile.Vibration == 0 {
						halt()
						continue
					}
				}
			}
			ok := found && s.GamepadConnected(pad.ptr) && s.RumbleGamepad(pad.ptr, uint16(data[4])*257, uint16(data[5])*257, ms)
			if ok {
				running = slot
			}
			if effected != nil && !effected(slot, ok) {
				return
			}
		case now := <-timer.C:
			if p := sender.period(); p != period {
				period = p
				timer.Reset(period)
			}
			active := padFocused()
			if !active && running != 0 {
				halt()
			}
			state := reader.poll(now, active)
			// Native path: the binary report leaves here, on the SDL thread, without JSON or JavaScript.
			native := sender.active()
			if native {
				if !polled.IsZero() {
					stats.Lock()
					stats.polls++
					stats.poll.add(ms(now.Sub(polled)))
					stats.Unlock()
				}
				polled = now
				sender.step(state, active, now)
			} else {
				polled = time.Time{}
			}
			if slices.Equal(previous, state) && now.Sub(last) < 100*time.Millisecond {
				continue
			}
			// The panel only draws the controller; at most 30 updates per second while native.
			if native && len(previous) == len(state) && now.Sub(last) < 33*time.Millisecond {
				continue
			}
			if !publish(state) {
				return
			}
			previous = state
			last = now
		}
	}
}
