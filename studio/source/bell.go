// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// 14.2: calls while Veyra is closed.
//
// VTBell.exe is a small program next to VeyraLink.dll: it loads the same
// library and calls VeyraBell (exports.go). It shows an icon near the clock
// and listens to the friends the way the screens do (friendcall.go,
// pairs.go), only slower. A friend's call becomes a Windows notification; a
// click on it opens Veyra, which connects at once.
//
// It is off until the user turns it on, and only one of the two listens at a
// time: Veyra holds a named mutex while it is open, and the bell is silent as
// long as it sees it. Both have the same keys, so together they would answer
// each other's words and fight over the same address at the meeting server.
//
// Files in the program's data folder: bell.json is the choice (on, off,
// quiet), bell-run.json says which bell runs, bell-go.json is what a click
// asked Veyra to do, bell-req.json holds friend requests the bell received.

type bellChoice struct {
	Mode string `json:"mode"` // "" not asked yet, on, quiet, off
}

type bellInfo struct {
	Version string `json:"version"`
	Exe     string `json:"exe"`
	PID     int    `json:"pid"`
}

// bellErrand is what Veyra does first when it was opened from a notification.
type bellErrand struct {
	Friend string    `json:"id"`
	Kind   string    `json:"kind"` // host, want, request
	At     time.Time `json:"at"`
}

const bellErrandLife = 3 * time.Minute // Veyra may take a while to open

var bellErr struct {
	sync.Mutex
	text string
}

func bellFile(name string, v any, write bool) bool {
	dir, err := togetherDir()
	if err != nil {
		return false
	}
	path := filepath.Join(dir, name)
	if !write {
		raw, err := os.ReadFile(path)
		return err == nil && json.Unmarshal(raw, v) == nil
	}
	raw, err := json.Marshal(v)
	if err != nil || os.MkdirAll(dir, 0700) != nil || os.WriteFile(path+".new", raw, 0600) != nil {
		return false
	}
	// Windows refuses while the other program reads the file: only a moment.
	for i := 0; ; i++ {
		if err = os.Rename(path+".new", path); err == nil || i == 5 {
			return err == nil
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func bellForget(name string) {
	if dir, err := togetherDir(); err == nil {
		os.Remove(filepath.Join(dir, name))
	}
}

func readBell() bellChoice {
	var c bellChoice
	bellFile("bell.json", &c, false)
	return c
}

// bellMode reads the choice again; a file that cannot be read at this moment
// changes nothing.
func bellMode(now string) string {
	var c bellChoice
	if bellFile("bell.json", &c, false) {
		return c.Mode
	}
	if dir, err := togetherDir(); err == nil {
		if _, err = os.Stat(filepath.Join(dir, "bell.json")); errors.Is(err, os.ErrNotExist) {
			return ""
		}
	}
	return now
}

func bellWanted(mode string) bool { return mode == "on" || mode == "quiet" }

// ---- in Veyra ---------------------------------------------------------------

var bellOnce sync.Mutex

// bellBoot brings the bell in line with the choice: it runs, it is this
// version from this folder, and Windows starts the right file.
func bellBoot() {
	if !bellCan() {
		return
	}
	bellOnce.Lock()
	defer bellOnce.Unlock()
	say := func(s string) { bellErr.Lock(); bellErr.text = s; bellErr.Unlock() }
	say("")
	want := bellWanted(readBell().Mode)
	exe := bellExe()
	if on, path := bellAuto(); on && (!want || path != exe) {
		setBellAuto(want)
	}
	if bellRunning() {
		var run bellInfo
		bellFile("bell-run.json", &run, false)
		if want && run.Version == togetherVersion && run.Exe == exe {
			return
		}
		if !bellQuit(4 * time.Second) {
			logEvent("bell: the old one does not go")
			return
		}
	}
	if !want {
		return
	}
	if err := bellStart(); err != nil {
		logEvent("bell: %v", err)
		say("Значок у часов не запустился. Возможно, его удалил антивирус: проверьте, на месте ли файл VTBell.exe в папке app.")
	}
}

// bellCommand serves the "bell…" ops of the screens.
func bellCommand(raw []byte) []byte {
	var c struct {
		Op   string `json:"op"`
		Mode string `json:"mode"`
		On   *bool  `json:"on"`
	}
	json.Unmarshal(raw, &c)
	switch c.Op {
	case "bell-set":
		if c.Mode == "on" || c.Mode == "off" || c.Mode == "quiet" {
			bellFile("bell.json", bellChoice{c.Mode}, true)
			go func() {
				defer guard("bell-boot")
				bellBoot()
			}()
		}
	case "bell-auto":
		if c.On != nil && bellCan() {
			if err := setBellAuto(*c.On && bellWanted(readBell().Mode)); err != nil {
				logEvent("bell autostart: %v", err)
			}
		}
	case "bell-go": // once: what the notification asked for
		var e bellErrand
		ok := bellFile("bell-go.json", &e, false)
		if ok {
			bellForget("bell-go.json")
		}
		if !ok || time.Since(e.At) > bellErrandLife || e.At.After(time.Now().Add(time.Minute)) {
			e = bellErrand{}
		}
		out, _ := json.Marshal(e)
		return out
	}
	auto := false
	if bellCan() {
		auto, _ = bellAuto()
	}
	bellErr.Lock()
	text := bellErr.text
	bellErr.Unlock()
	out, _ := json.Marshal(map[string]any{"can": bellCan(), "mode": readBell().Mode, "auto": auto, "up": bellRunning(), "error": text})
	return out
}

// afterBell waits until the bell is silent and takes over the friend
// requests it holds; the hub of Veyra calls it before it listens itself.
func (h *callHub) afterBell() {
	bellHush(2 * time.Second)
	var list []friendRequest
	if !bellFile("bell-req.json", &list, false) {
		return
	}
	bellForget("bell-req.json")
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, r := range list {
		if time.Since(r.At) < requestWait && len(h.requests) < 5 && len(r.Pub) == 64 {
			r.Name = cleanName(r.Name)
			h.requests = append(h.requests, r)
			h.alertSeq++
		}
	}
}

// ---- in VTBell.exe ------------------------------------------------------------

// bell is the listening part, without the window (bell_windows.go).
type bell struct {
	hub  *callHub
	make func() *callHub // bellHub, or the test's
	last desktopNote     // what a click on the notification means

	began, saved string // the log for the report
}

// slowBell: a program that is always there asks seldom. Only for VTBell.exe:
// these are the same variables the screens use.
func slowBell() {
	knockEvery, callFresh = 20*time.Second, 50*time.Second
	pairTick, pairLook = 2*time.Second, 75*time.Second
}

func bellHub() *callHub {
	h := newCallHub()
	h.friendsFn = bellFriends()
	h.addFn = func(string, string) error { return errors.New("the bell only reads") }
	h.busyFn = func() bool { return false }
	h.board.resting = "bell"
	return h
}

// bellFriends reads the list as Veyra left it. The bell never writes it: the
// other program may be writing at this moment, and a list that cannot be read
// now is not an empty one. It is read again only when the file changed.
func bellFriends() func() ([]friendEntry, string, string) {
	var last friendFile
	var at time.Time
	var mu sync.Mutex
	return func() ([]friendEntry, string, string) {
		mu.Lock()
		defer mu.Unlock()
		dir, err := friendsDir()
		if err == nil {
			if st, err := os.Stat(filepath.Join(dir, "friends-v10.json")); err == nil && !st.ModTime().Equal(at) {
				if f := loadFriends(); f.Code != "" {
					last, at = f, st.ModTime()
				}
			}
		}
		return append([]friendEntry(nil), last.Friends...), myName(last), last.Code
	}
}

// keep starts or ends listening. When Veyra opens, the friends hear nothing:
// Veyra says "here" a moment later.
func (b *bell) keep(ring, veyra bool) (changed bool) {
	switch {
	case ring && b.hub == nil:
		h := b.make()
		if _, _, code := h.friendsFn(); code == "" {
			return false // the list cannot be read, or Veyra never had one
		}
		b.hub = h
		b.hub.start()
		logEvent("bell: listens")
	case !ring && b.hub != nil:
		b.hub.board.silent.Store(veyra)
		b.hub.stop()
		b.hub.mu.Lock()
		list := b.hub.requests
		b.hub.mu.Unlock()
		if veyra && len(list) > 0 {
			bellFile("bell-req.json", list, true)
		}
		b.hub = nil
		logEvent("bell: silent, Veyra open: %v", veyra)
	default:
		return false
	}
	return true
}

// save writes what the bell knows for «Отчёт о проблеме», when it changed: a
// call that did not come through is otherwise nobody's to explain.
func (b *bell) save() {
	text := "started " + b.began + "\n"
	if list := meetServers.Load(); list != nil {
		for _, m := range *list {
			up, door, _, err := m.state()
			text += fmt.Sprintf("%s: up %v %s", m.name, up, door)
			if !up && err != nil {
				text += " " + err.Error()
			}
			text += "\n"
		}
	}
	text += strings.Join(eventLines(), "\n") + "\n"
	dir, err := togetherDir()
	if err != nil || text == b.saved {
		return
	}
	if os.MkdirAll(dir, 0700) == nil && os.WriteFile(filepath.Join(dir, bellLogName), []byte(text), 0600) == nil {
		b.saved = text
	}
}

const bellLogName = "bell-log.txt"

// errand leaves word for Veyra before a click on the notification opens it.
func (b *bell) errand() {
	if b.last.kind != "" {
		bellFile("bell-go.json", bellErrand{b.last.friend, b.last.kind, time.Now()}, true)
	}
	b.last = desktopNote{}
}

func bellTip(mode string, veyra, en bool) string {
	pick := func(ru, english string) string {
		if en {
			return english
		}
		return ru
	}
	switch {
	case veyra:
		return pick("Veyra Together открыта", "Veyra Together is open")
	case mode == "quiet":
		return pick("Veyra Together: не беспокоить", "Veyra Together: do not disturb")
	}
	return pick("Veyra Together: ждём звонка", "Veyra Together: waiting for a call")
}
