// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"testing"
	"time"
)

type menuRig struct {
	t   *testing.T
	m   *padMenu
	now time.Time
	did chan string
	it  []menuItem
}

func newMenuRig(t *testing.T) *menuRig {
	r := &menuRig{t: t, now: time.Now(), did: make(chan string, 16)}
	r.it = []menuItem{{K: "ask", St: "ask"}, {K: "volume", V: 50, On: true}, {K: "quality"}, {K: "hud"}, {K: "end"}}
	r.m = &padMenu{do: func(k string, dir int) { r.did <- k + map[int]string{-1: "-", 0: "", 1: "+"}[dir] }, of: func() []menuItem { return r.it }}
	menuLive.Store(true)
	menuOff.Store(false)
	t.Cleanup(func() { menuLive.Store(false); menuOff.Store(false) })
	return r
}

// hold keeps these buttons for d, one sample a 4 ms, and returns all the game saw.
func (r *menuRig) hold(buttons uint16, d time.Duration) (seen uint16) {
	for end := r.now.Add(d); r.now.Before(end); r.now = r.now.Add(4 * time.Millisecond) {
		r.m.mu.Lock()
		r.m.polled = r.now
		r.m.mu.Unlock()
		st := sdlState{Buttons: buttons, Axes: [6]int16{0, 0, 0, 0, 1000, 0}}
		r.m.pad(&st, r.now)
		seen |= st.Buttons
		if r.m.open && st.Axes != ([6]int16{}) {
			r.t.Fatal("a trigger goes to the game under the menu")
		}
	}
	return seen
}

func (r *menuRig) press(b uint16) uint16 {
	return r.hold(b, 60*time.Millisecond) | r.hold(0, 100*time.Millisecond)
}

func (r *menuRig) done(want string) {
	r.t.Helper()
	select {
	case got := <-r.did:
		if got != want {
			r.t.Fatalf("did %q, want %q", got, want)
		}
	case <-time.After(time.Second):
		r.t.Fatalf("no %q", want)
	}
}

func (r *menuRig) nothing() {
	r.t.Helper()
	time.Sleep(10 * time.Millisecond)
	if len(r.did) != 0 {
		r.t.Fatalf("did %q", <-r.did)
	}
}

// 14.2: View+Menu held open the menu; alone or shortly they are the game's.
func TestPadMenuChord(t *testing.T) {
	r := newMenuRig(t)
	if seen := r.press(btnView); seen != btnView || r.m.open {
		t.Fatalf("View alone is lost: %x", seen)
	}
	if seen := r.press(btnMenu | btnA); seen != btnMenu|btnA {
		t.Fatalf("Menu with A: %x", seen)
	}
	// Twice quickly: the second one is not lost.
	r.hold(btnMenu, 60*time.Millisecond)
	r.hold(0, 40*time.Millisecond)
	r.hold(btnMenu, 60*time.Millisecond)
	r.hold(0, 40*time.Millisecond)
	if seen := r.hold(0, 200*time.Millisecond); seen != btnMenu {
		t.Fatalf("the second Menu of two: %x", seen)
	}
	if seen := r.hold(btnMenu, 400*time.Millisecond); seen != btnMenu {
		t.Fatalf("a long Menu: %x", seen)
	}
	r.hold(0, 40*time.Millisecond)
	if seen := r.hold(menuChord, 200*time.Millisecond) | r.hold(0, 120*time.Millisecond); seen != menuChord || r.m.open {
		t.Fatalf("a short View+Menu belongs to the game: %x", seen)
	}
	r.hold(0, 60*time.Millisecond)
	if seen := r.hold(menuChord, 520*time.Millisecond); seen != 0 || !r.m.open {
		t.Fatalf("held: open %v, the game saw %x", r.m.open, seen)
	}
	if r.hold(menuChord, time.Second) != 0 || !r.m.open {
		t.Fatal("still held: the menu stays")
	}
	r.hold(0, 40*time.Millisecond)
	// View closes it; the game does not get that press.
	if seen := r.press(btnView); seen != 0 || r.m.open {
		t.Fatalf("View closes: open %v, the game saw %x", r.m.open, seen)
	}
	if seen := r.press(btnView); seen != btnView {
		t.Fatalf("the next one is the game's: %x", seen)
	}
	// One of the two long before the other: the menu opens too.
	r.hold(btnView, 300*time.Millisecond)
	r.hold(menuChord, 520*time.Millisecond)
	if !r.m.open {
		t.Fatal("View first, Menu later")
	}
}

func TestPadMenuWalk(t *testing.T) {
	r := newMenuRig(t)
	open := func() { r.hold(menuChord, 540*time.Millisecond); r.hold(0, 40*time.Millisecond) }
	open()
	if r.m.index != 0 {
		t.Fatal("the question is first")
	}
	if seen := r.press(btnDown); seen != 0 || r.m.index != 1 {
		t.Fatalf("down: %d, the game saw %x", r.m.index, seen)
	}
	r.press(btnRight)
	r.done("volume+")
	r.hold(btnLeft, 700*time.Millisecond) // held: again and again
	r.done("volume-")
	r.done("volume-")
	r.done("volume-")
	r.hold(0, 40*time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	for len(r.did) > 0 {
		<-r.did
	}
	r.press(btnA)
	r.done("volume")
	r.press(btnDown)
	r.press(btnA)
	r.nothing()
	r.hold(btnRight, 700*time.Millisecond) // one step a press
	r.done("quality+")
	r.nothing()
	r.hold(0, 40*time.Millisecond)
	r.press(btnDown)
	// A closes the menu with the numbers on; the game does not get this A.
	if seen := r.hold(btnA, 300*time.Millisecond); seen != 0 || r.m.open {
		t.Fatalf("hud: open %v, the game saw %x", r.m.open, seen)
	}
	r.done("hud")
	r.hold(0, 40*time.Millisecond)
	if seen := r.press(btnA); seen != btnA {
		t.Fatalf("the next A is the game's: %x", seen)
	}

	open()
	r.press(btnUp) // round to the end
	if r.m.index != 4 {
		t.Fatal(r.m.index)
	}
	r.press(btnA)
	r.nothing()
	if !r.m.open {
		t.Fatal("a short A does not end the game")
	}
	r.hold(btnA, 500*time.Millisecond)
	if v := r.m.fill(r.now); v < 0.4 || v > 0.7 {
		t.Fatal("the fill", v)
	}
	r.hold(btnA, 500*time.Millisecond)
	r.done("end")
	if r.m.open {
		t.Fatal("open after the end")
	}
	r.hold(0, 40*time.Millisecond)

	r.it[0].St = "give"
	open()
	if r.m.index != 1 {
		t.Fatal("«Отдать управление» is not under the thumb at once")
	}
	r.press(btnB)
	if r.m.open {
		t.Fatal("B closes")
	}
	r.nothing()
}

func TestPadMenuLetsGo(t *testing.T) {
	r := newMenuRig(t)
	r.hold(menuChord, 540*time.Millisecond)
	r.hold(0, menuIdle+time.Second)
	if r.m.open {
		t.Fatal("nobody touches it: it closes")
	}
	// A screen that stopped asking cannot show the menu: the game gets the buttons.
	r.hold(menuChord, 540*time.Millisecond)
	r.hold(0, 40*time.Millisecond)
	r.now = r.now.Add(menuSeen + time.Second)
	st := sdlState{Buttons: btnX}
	r.m.pad(&st, r.now)
	st = sdlState{}
	r.m.pad(&st, r.now)
	st = sdlState{Buttons: btnX}
	r.m.pad(&st, r.now)
	if r.m.open || st.Buttons != btnX {
		t.Fatalf("no screen: open %v, buttons %x", r.m.open, st.Buttons)
	}
	menuOff.Store(true)
	if seen := r.hold(menuChord, time.Second); seen != menuChord || r.m.open {
		t.Fatal("switched off in the settings")
	}
	menuOff.Store(false)
	menuLive.Store(false)
	if seen := r.hold(menuChord, time.Second); seen != menuChord || r.m.open {
		t.Fatal("no game")
	}
}

const btnX = 1 << 2

func TestPadMenuKeyboard(t *testing.T) {
	r := newMenuRig(t)
	keys := func(k ...keyID) bool {
		r.now = r.now.Add(4 * time.Millisecond)
		r.m.mu.Lock()
		r.m.polled = r.now
		r.m.mu.Unlock()
		return r.m.keyboard(func(q keyID) bool {
			for _, x := range k {
				if x == q {
					return true
				}
			}
			return false
		}, r.now)
	}
	f4, down, enter := keyID{vk: 0x73}, keyID{vk: 0x28}, keyID{vk: 0x0d}
	if !keys() || !keys(enter) {
		t.Fatal("closed: the keys are the game's")
	}
	if keys(f4) || !r.m.open || keys() {
		t.Fatal("F4 opens")
	}
	keys(down)
	keys()
	if r.m.index != 1 {
		t.Fatal("arrows", r.m.index)
	}
	keys(f4)
	if r.m.open || keys(f4) || !keys() {
		t.Fatal("F4 closes, and the game gets the keys once it is let go")
	}
	// The same with Enter on «ask».
	keys(f4)
	keys()
	keys(enter)
	r.done("ask")
	if r.m.open || keys(enter) || !keys() || !keys(enter) {
		t.Fatal("the Enter that chose does not reach the game")
	}
}

// The screen's side: the commands, the setting and the items of a real state.
func TestPadMenuCommands(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("LOCALAPPDATA", home)
	r := newMenuRig(t)
	owner.Store(uint32(os.Getpid()))
	guest.mu.Lock()
	old := guest.st
	guest.st = guestState{Phase: "playing", CanAsk: true, Audio: true, Volume: 70}
	guest.mu.Unlock()
	defer func() {
		guest.mu.Lock()
		guest.st = old
		guest.mu.Unlock()
	}()
	if it := menuItems(); len(it) != 5 || it[0] != (menuItem{K: "ask", St: "ask"}) || it[1] != (menuItem{K: "volume", V: 70, On: true}) {
		t.Fatal(it)
	}
	guest.update(func(s *guestState) { s.Armed, s.Audio = true, false })
	if it := menuItems(); len(it) != 5 || it[0].St != "give" || it[3].K != "response" {
		t.Fatal(it)
	}
	guest.update(func(s *guestState) { s.CanAsk = false })
	if it := menuItems(); len(it) != 4 || it[3].K != "end" {
		t.Fatal(it)
	}
	r.m.command([]byte(`{"op":"menu-off","on":true}`))
	if !menuOff.Load() || readView().PadMenu != "off" {
		t.Fatal("the setting is kept")
	}
	r.m.command([]byte(`{"op":"menu-off","on":false}`))
	if menuOff.Load() || readView().PadMenu != "" {
		t.Fatal("and taken back")
	}
	r.m.command([]byte(`{"op":"menu-toggle"}`))
	r.m.command([]byte(`{"op":"menu-point","index":3}`))
	if !padFocused() {
		t.Skip("no foreground window here")
	}
	if !r.m.open || r.m.index != 3 {
		t.Fatal("the mouse", r.m.open, r.m.index)
	}
	r.m.command([]byte(`{"op":"menu-step","index":1,"on":true}`))
	r.done("volume+")
	r.m.command([]byte(`{"op":"menu-point","index":99,"on":true}`))
	r.m.command([]byte(`{"op":"menu-point","index":3,"on":true}`))
	r.done("hud")
}
