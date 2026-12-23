// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"time"
)

// 14.2: «Дай поиграть». Until now a friend who wanted the gamepad had to say
// so in a chat, and the owner had to leave the game for the Together screen.
//
// The friend sends {"ask":"control"}; the owner's PC shows it over the game
// (HandToast.qml) and takes the answer from a click, F4 or Ctrl+Alt+F11. Yes is
// the usual {"armed":true}, no is {"asked":"no"}, silence {"asked":"late"}.
// {"ask":"cancel"} takes the question back, and {"ask":"back"} gives the
// gamepad back. A Together before 14.2 ignores these words, so the buttons are
// there only when both PCs know them.

var ( // shorter in tests
	askLife  = 45 * time.Second // a question nobody answers is over
	askPause = 12 * time.Second // after a "no" the next one has to wait
	askShown = 6 * time.Second  // the answer stays on the friend's screen
)

// knowsAsk: the Together of this version understands "ask".
func knowsAsk(version string) bool {
	return version != "" && !newerVersion("14.2.0-alpha.0", version)
}

// ---- the friend's side -----------------------------------------------------

// askFor sends a request to the owner: control, cancel or back.
func (s *guestSession) askFor(what string) {
	if !s.ready || !s.peerAsks {
		return
	}
	now := time.Now()
	switch what {
	case "control":
		if s.armed || !s.askedAt.IsZero() || now.Before(s.askNext) {
			return
		}
		s.askedAt = now
		s.setAsk("wait")
	case "cancel":
		if s.askedAt.IsZero() {
			return
		}
		s.askedAt = time.Time{}
		s.setAsk("")
	case "back":
		if !s.armed {
			return
		}
		// Our buttons stop now, not when the owner's PC confirms it.
		s.armed = false
		s.gate()
		s.g.updateRun(s.run, func(x *guestState) {
			x.Armed, x.Focused, x.Text = false, false, "Вы отдали управление."
		})
	default:
		return
	}
	s.send(map[string]string{"ask": what})
}

func (s *guestSession) setAsk(v string) {
	s.askSaid = time.Now()
	s.g.updateRun(s.run, func(x *guestState) { x.Ask = v })
}

// asked reads the owner's answer.
func (s *guestSession) asked(answer string) {
	if s.askedAt.IsZero() || answer != "no" && answer != "late" {
		return
	}
	s.askedAt = time.Time{}
	if answer == "no" {
		s.askNext = time.Now().Add(askPause)
	}
	s.setAsk(answer)
}

// askTick ends a question without an answer and takes old answers off the screen.
func (s *guestSession) askTick(now time.Time) {
	switch {
	case !s.askedAt.IsZero() && now.Sub(s.askedAt) > askLife+5*time.Second:
		s.askedAt = time.Time{}
		s.setAsk("late")
	case s.askedAt.IsZero() && !s.askSaid.IsZero() && now.Sub(s.askSaid) > askShown:
		s.setAsk("")
		s.askSaid = time.Time{}
	}
}

// ---- the owner's side --------------------------------------------------------

func (s *ownerSession) askMessage(raw json.RawMessage) {
	var what string
	if json.Unmarshal(raw, &what) != nil || !s.ready {
		return
	}
	now := time.Now()
	switch what {
	case "control":
		if s.armed || !s.askedAt.IsZero() {
			return
		}
		if now.Before(s.askNext) {
			s.send(map[string]string{"asked": "no"})
			return
		}
		s.askedAt = now
		logEvent("owner: the friend asks for control")
		s.o.updateRun(s.run, func(x *ownerState) { x.Ask, x.AskError = true, "" })
		notifyAsk(s.cfg.Friend)
	case "cancel":
		s.askOver()
	case "back":
		if s.armed {
			logEvent("owner: the friend gave control back")
			s.arm(false)
			s.o.updateRun(s.run, func(x *ownerState) { x.Text = "Друг вернул управление." })
		}
	}
}

func (s *ownerSession) askOver() {
	s.askedAt = time.Time{}
	s.o.updateRun(s.run, func(x *ownerState) { x.Ask, x.AskError = false, "" })
}

// askAnswer is the owner's word: arm takes the question away when it works.
func (s *ownerSession) askAnswer(yes bool) {
	if s.askedAt.IsZero() {
		return
	}
	if yes {
		s.arm(true)
		if !s.armed {
			// The console is not ready: say it where the question stands.
			s.o.updateRun(s.run, func(x *ownerState) { x.AskError = x.Error })
		}
		return
	}
	s.askNext = time.Now().Add(askPause)
	s.askOver()
	s.send(map[string]string{"asked": "no"})
}

func (s *ownerSession) askTick(now time.Time) {
	if !s.askedAt.IsZero() && now.Sub(s.askedAt) > askLife {
		s.askOver()
		s.send(map[string]string{"asked": "late"})
	}
}

// notifyAsk: when Veyra is not in front, Windows says that the friend asks.
func notifyAsk(name string) {
	front := appInFront
	if frontHook != nil {
		front = frontHook
	}
	if front() {
		return
	}
	n := askNote(name, notifyEnglish.Load())
	if noteHook != nil {
		noteHook(n)
		return
	}
	showNote(n)
}

func askNote(name string, en bool) desktopNote {
	switch {
	case en && name == "":
		return desktopNote{"Veyra Together", "Your friend asks for the gamepad. Ctrl+Alt+F11 hands it over."}
	case en:
		return desktopNote{"Veyra Together", name + " asks for the gamepad. Ctrl+Alt+F11 hands it over."}
	case name == "":
		return desktopNote{"Veyra Together", "Друг просит геймпад. Отдать: Ctrl+Alt+F11."}
	}
	return desktopNote{"Veyra Together", "«" + name + "» просит геймпад. Отдать: Ctrl+Alt+F11."}
}

// handKeys watches the owner's keys from bridge.tick (40 ms): Ctrl+Alt+F11
// hands control over or takes it back in any window, F4 answers a question
// while Veyra is in front.
type handKeys struct{ chord, single bool }

func (k *handKeys) poll(chord, single bool) {
	hit, one := chord && !k.chord, single && !k.single
	k.chord, k.single = chord, single
	switch {
	case hit:
		away := !veyraFocused()
		hostNative.do(func(s *ownerSession) {
			if !s.ready {
				return
			}
			s.arm(!s.armed)
			if s.armed && away { // pressed in another window: or the friend would have to wait
				s.background(true)
			}
		})
	case one:
		hostNative.do(func(s *ownerSession) { s.askAnswer(true) })
	}
}
