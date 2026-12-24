// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"sync"
	"sync/atomic"
	"time"
)

// 14.2: the menu over the game, for a friend who plays with a gamepad in the
// hands: ask for control or give it back, a lighter or better picture, the
// sound, the numbers, the end of the game.
//
// View and Menu held together for half a second open it (F4 on the keyboard).
// While it is open the console gets no buttons: every report is neutral. The
// screen (GameMenu.qml) only draws what view() tells, so the menu answers the
// gamepad on the SDL thread and not at the pace of the screen. It opens only
// while the screen asks for it: a menu nobody sees must not eat the buttons.

const (
	btnA, btnB        = 1 << 0, 1 << 1
	btnView, btnMenu  = 1 << 8, 1 << 9
	btnUp, btnDown    = 1 << 12, 1 << 13
	btnLeft, btnRight = 1 << 14, 1 << 15
	menuChord         = btnView | btnMenu
)

const (
	chordLate  = 70 * time.Millisecond  // View or Menu alone goes to the game this late
	chordHold  = 500 * time.Millisecond // both held this long open the menu
	chordPulse = 80 * time.Millisecond  // a short press that was held back is played this long
	menuEnd    = 900 * time.Millisecond // «Завершить игру» is held, not pressed
	menuIdle   = 25 * time.Second       // nobody touches it: back to the game
	menuSeen   = 700 * time.Millisecond // the screen asked for the state this recently
)

type menuItem struct {
	K  string `json:"k"` // ask, quality, volume, hud, response, end
	V  int    `json:"v"`
	On bool   `json:"on"`
	St string `json:"st,omitempty"` // ask: give, ask, wait, no
}

type menuView struct {
	Open  bool       `json:"open"`
	Index int        `json:"index"`
	Items []menuItem `json:"items"`
	Hold  float64    `json:"hold"` // how far «Завершить игру» is, 0–1
	Seq   int        `json:"seq"`  // grows with every action
	Act   string     `json:"act"`  // the last one, for what the screen does itself
	Off   bool       `json:"off"`  // switched off in the settings
}

// menuKeys is what one source holds down.
type menuKeys struct{ up, down, left, right, a, b, toggle bool }

type padMenu struct {
	mu     sync.Mutex
	open   bool
	index  int
	items  []menuItem
	polled time.Time
	moved  time.Time
	seq    int
	act    string

	held          [3]menuKeys // gamepad, keyboard, mouse
	was           menuKeys
	vdir, hdir    int
	vnext, hnext  time.Time
	press         time.Time // «Завершить игру» is held since
	chord         chordState
	drain         uint16 // buttons held when the menu closed: the game must not get them
	drainKeyboard bool

	do func(k string, dir int) // what an item does
	of func() []menuItem       // the items now
}

const (
	menuPad = iota
	menuKeyboard
	menuMouse
)

type chordPhase int

const (
	chordIdle    chordPhase = iota
	chordOne                // one of the two is down, the game does not know yet
	chordBoth               // both are, the menu may open
	chordPlay               // a short press is played to the game
	chordPass               // too slow for a chord: the game gets them as they are
	chordSwallow            // the menu opened: nothing until both are up
)

type chordState struct {
	phase chordPhase
	since time.Time
	had   uint16
	up    bool // let go since the short press
	both  time.Time
}

var (
	menuLive atomic.Bool // a game is on, as of the last view
	menuOff  atomic.Bool // switched off in the settings
)

var gameMenu = &padMenu{}

func init() { gameMenu.do, gameMenu.of = menuDo, menuItems }

func (m *padMenu) usable(now time.Time) bool {
	return menuLive.Load() && now.Sub(m.polled) < menuSeen
}

// pad takes one sample of the player's gamepad and leaves in it what the
// console may see.
func (m *padMenu) pad(st *sdlState, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.open && !m.usable(now) {
		m.close()
	}
	raw := st.Buttons
	if m.drain != 0 {
		m.drain &= raw
		st.Buttons &^= m.drain
	}
	if !m.open {
		if menuOff.Load() || !m.usable(now) {
			m.chord = chordState{}
			return
		}
		keep, open := m.chord.next(raw&menuChord, now)
		st.Buttons = st.Buttons&^uint16(menuChord) | keep&^m.drain
		if !open {
			return
		}
		m.show(now)
	} else {
		_, _ = m.chord.next(raw&menuChord, now)
	}
	const far = 18000
	k := menuKeys{
		up: raw&btnUp != 0 || st.Axes[1] < -far, down: raw&btnDown != 0 || st.Axes[1] > far,
		left: raw&btnLeft != 0 || st.Axes[0] < -far, right: raw&btnRight != 0 || st.Axes[0] > far,
		a: raw&btnA != 0, b: raw&btnB != 0,
		toggle: raw&menuChord != 0 && m.chord.phase != chordSwallow,
	}
	st.Buttons, st.Axes = 0, [6]int16{}
	m.input(menuPad, k, now)
}

// next is the chord: it returns what the game gets of the two buttons.
func (c *chordState) next(now2 uint16, now time.Time) (keep uint16, open bool) {
	switch c.phase {
	case chordIdle:
		if now2 == 0 {
			return 0, false
		}
		*c = chordState{phase: chordOne, since: now, had: now2}
		if now2 == menuChord {
			c.phase = chordBoth
		}
		return 0, false
	case chordOne:
		c.had |= now2
		switch {
		case now2 == menuChord:
			c.phase, c.since = chordBoth, now
		case now2 == 0:
			c.phase, c.since, c.up = chordPlay, now, true
			return c.had, false
		case now.Sub(c.since) > chordLate:
			*c = chordState{phase: chordPass}
			return now2, false
		}
		return 0, false
	case chordBoth:
		if now2 != menuChord { // a short View+Menu means something on the Xbox too
			c.phase, c.since, c.had, c.up = chordPlay, now, menuChord, now2 == 0
			return menuChord, false
		}
		if now.Sub(c.since) < chordHold {
			return 0, false
		}
		c.phase = chordSwallow
		return 0, true
	case chordPlay:
		c.up = c.up || now2 == 0
		if now.Sub(c.since) < chordPulse {
			return c.had, false
		}
		if c.up { // pressed again meanwhile: that press counts too
			*c = chordState{}
			return c.next(now2, now)
		}
		c.phase = chordSwallow
		return 0, false
	case chordPass:
		if now2 == 0 {
			*c = chordState{}
			return 0, false
		}
		if now2 != menuChord {
			c.both = time.Time{}
			return now2, false
		}
		if c.both.IsZero() {
			c.both = now
		}
		if now.Sub(c.both) < chordHold {
			return now2, false
		}
		c.phase = chordSwallow
		return 0, true
	default: // chordSwallow
		if now2 == 0 {
			*c = chordState{}
		}
		return 0, false
	}
}

// keyboard takes the keys of the menu and says whether the game may have the
// keyboard now.
func (m *padMenu) keyboard(down func(keyID) bool, now time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.open && !m.usable(now) {
		m.close()
	}
	var k menuKeys
	if down != nil {
		k = menuKeys{
			up: down(keyID{vk: 0x26}) || down(keyID{scan: 0x11}), down: down(keyID{vk: 0x28}) || down(keyID{scan: 0x1f}),
			left: down(keyID{vk: 0x25}) || down(keyID{scan: 0x1e}), right: down(keyID{vk: 0x27}) || down(keyID{scan: 0x20}),
			a: down(keyID{vk: 0x0d}) || down(keyID{vk: 0x20}), b: down(keyID{vk: 0x08}) || down(keyID{scan: 0x2e}),
			toggle: down(keyID{vk: 0x73}),
		}
	}
	if !m.open {
		first := k.toggle && !m.held[menuKeyboard].toggle
		m.held[menuKeyboard] = k
		if first && m.usable(now) {
			m.show(now)
			return false
		}
		if m.drainKeyboard && k != (menuKeys{}) {
			return false
		}
		m.drainKeyboard = false
		return true
	}
	m.input(menuKeyboard, k, now)
	return false
}

func (m *padMenu) show(now time.Time) {
	m.open, m.moved, m.press = true, now, time.Time{}
	m.items = m.of()
	// With the gamepad in hand «Отдать управление» is not the first thing
	// under the thumb.
	m.index = 0
	if len(m.items) > 1 && m.items[0].K == "ask" && m.items[0].St == "give" {
		m.index = 1
	}
	// What is held already does nothing until it is let go.
	m.was = m.all()
	m.vdir, m.hdir = m.was.dirs()
	m.vnext, m.hnext = now.Add(menuFirst), now.Add(menuFirst)
}

func (m *padMenu) close() {
	m.open, m.press = false, time.Time{}
	m.drain, m.drainKeyboard = 0xffff, true
	m.chord = chordState{phase: chordSwallow}
	m.held[menuPad], m.held[menuMouse] = menuKeys{}, menuKeys{}
}

const (
	menuFirst = 380 * time.Millisecond // a held direction repeats after this
	menuNext  = 130 * time.Millisecond // and then this often
)

// all is what the three sources hold together.
func (m *padMenu) all() (h menuKeys) {
	for _, x := range m.held {
		h.up, h.down, h.left, h.right = h.up || x.up, h.down || x.down, h.left || x.left, h.right || x.right
		h.a, h.b, h.toggle = h.a || x.a, h.b || x.b, h.toggle || x.toggle
	}
	return h
}

func (k menuKeys) dirs() (v, h int) {
	one := func(minus, plus bool) int {
		switch {
		case plus && !minus:
			return 1
		case minus && !plus:
			return -1
		}
		return 0
	}
	return one(k.up, k.down), one(k.left, k.right)
}

// input takes what one source holds and acts on what is new.
func (m *padMenu) input(src int, k menuKeys, now time.Time) {
	m.held[src] = k
	h, was := m.all(), m.was
	m.was = h
	if h != (menuKeys{}) {
		m.moved = now
	} else if now.Sub(m.moved) > menuIdle {
		m.close()
		return
	}
	if h.b && !was.b || h.toggle && !was.toggle {
		m.close()
		return
	}
	step := func(d int, dir *int, next *time.Time, again bool) int {
		switch {
		case d != *dir:
			*dir, *next = d, now.Add(menuFirst)
			return d
		case d != 0 && again && now.After(*next):
			*next = now.Add(menuNext)
			return d
		}
		return 0
	}
	v, side := h.dirs()
	if d := step(v, &m.vdir, &m.vnext, true); d != 0 && len(m.items) > 0 {
		m.index = (m.index + d + len(m.items)) % len(m.items)
		m.press = time.Time{}
	}
	if m.index >= len(m.items) {
		return
	}
	it := m.items[m.index]
	if d := step(side, &m.hdir, &m.hnext, it.K == "volume"); d != 0 && (it.K == "volume" || it.K == "quality") {
		m.run(it.K, d)
	}
	switch {
	case !h.a:
		m.press = time.Time{}
	case it.K == "end":
		if !was.a {
			m.press = now
		}
		if !m.press.IsZero() && now.Sub(m.press) >= menuEnd {
			m.close()
			m.run("end", 0)
		}
	case was.a || it.K == "quality": // quality has two directions and no middle
	case it.K == "volume" || it.K == "ask" && it.St == "wait":
		m.run(it.K, 0)
	default: // back to the game with it
		m.close()
		m.run(it.K, 0)
	}
}

func (m *padMenu) run(k string, dir int) {
	m.seq++
	m.act = k
	do := m.do
	go func() { // off the SDL thread: what it calls takes the guest's locks
		defer guard("game-menu")
		do(k, dir)
	}()
}

// fill is how much of «Завершить игру» is held, 0–1. Caller holds m.
func (m *padMenu) fill(now time.Time) float64 {
	if m.press.IsZero() {
		return 0
	}
	return min(1, float64(now.Sub(m.press))/float64(menuEnd))
}

// view is the state for the screen, which by asking says that it is there.
func (m *padMenu) view(now time.Time) menuView {
	guest.mu.Lock()
	live := guest.st.Phase == "playing"
	guest.mu.Unlock()
	menuLive.Store(live)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.polled = now
	if m.open && (!live || !padFocused()) {
		m.close()
	}
	v := menuView{Open: m.open, Seq: m.seq, Act: m.act, Off: menuOff.Load(), Items: []menuItem{}}
	if m.open {
		m.items = m.of()
		m.index = min(m.index, max(0, len(m.items)-1))
		v.Index, v.Items = m.index, m.items
		v.Hold = m.fill(now)
	}
	return v
}

type menuCommand struct {
	Op    string `json:"op"`
	Index *int   `json:"index"`
	On    *bool  `json:"on"`
}

// command serves the "menu…" ops of the screen.
func (m *padMenu) command(raw []byte) []byte {
	var c menuCommand
	json.Unmarshal(raw, &c)
	now := time.Now()
	menuLoaded.Do(func() { menuOff.Store(readView().PadMenu == "off") })
	on := c.On != nil && *c.On
	switch c.Op {
	case "menu-toggle": // the button under the video
		m.mu.Lock()
		if m.open {
			m.close()
		} else if menuLive.Load() {
			m.show(now)
		}
		m.mu.Unlock()
	case "menu-point": // the mouse is over a line, pressed or not
		m.mu.Lock()
		if m.open && c.Index != nil && *c.Index >= 0 && *c.Index < len(m.items) {
			if m.index != *c.Index {
				m.index, m.press = *c.Index, time.Time{}
			}
			m.input(menuMouse, menuKeys{a: on}, now)
		}
		m.mu.Unlock()
	case "menu-step": // the arrows of a line
		m.mu.Lock()
		if m.open && c.Index != nil && *c.Index >= 0 && *c.Index < len(m.items) {
			m.index, m.moved = *c.Index, now
			m.run(m.items[m.index].K, map[bool]int{false: -1, true: 1}[on])
		}
		m.mu.Unlock()
	case "menu-off":
		if c.On != nil {
			menuOff.Store(on)
			v := readView()
			v.PadMenu = map[bool]string{true: "off"}[on]
			writeView(v)
		}
	}
	out, _ := json.Marshal(m.view(now))
	return out
}

var menuLoaded sync.Once

// menuItems lists what can be done now.
func menuItems() []menuItem {
	g := guest
	g.mu.Lock()
	defer g.mu.Unlock()
	var out []menuItem
	if g.st.CanAsk {
		st := "ask"
		switch {
		case g.st.Armed:
			st = "give"
		case g.st.Ask != "":
			st = g.st.Ask
		}
		out = append(out, menuItem{K: "ask", St: st})
	}
	if g.st.Audio {
		out = append(out, menuItem{K: "volume", V: g.st.Volume, On: !g.st.Muted})
	}
	out = append(out, menuItem{K: "quality"}, menuItem{K: "hud"})
	if g.st.Armed { // 16.1 (response.go)
		out = append(out, menuItem{K: "response"})
	}
	return append(out, menuItem{K: "end"})
}

func menuDo(k string, dir int) {
	g := guest
	send := func(c map[string]any) {
		raw, _ := json.Marshal(c)
		g.command(raw)
	}
	g.mu.Lock()
	armed, ask, volume, muted := g.st.Armed, g.st.Ask, g.st.Volume, g.st.Muted
	g.mu.Unlock()
	switch k {
	case "ask":
		switch {
		case armed:
			g.ask("back")
		case ask == "wait":
			g.ask("cancel")
		default:
			g.ask("control")
		}
	case "volume":
		if dir == 0 {
			send(map[string]any{"op": "audio", "mute": !muted})
			return
		}
		v := min(100, max(0, (volume+5)/10*10+10*dir))
		send(map[string]any{"op": "audio", "volume": v, "mute": false})
	case "quality":
		send(map[string]any{"op": "quality", "dir": map[bool]string{false: "down", true: "up"}[dir > 0]})
	case "response":
		g.respond(true)
	case "end":
		g.stop("Сеанс завершён.")
	}
}
