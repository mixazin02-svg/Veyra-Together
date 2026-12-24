// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// 16.1: «Измерить отклик»: how long after a press the friend sees the game
// answer. Until now only the parts were known (network, encoder, decoder), not
// the largest one, the console with its game, and not the sum.
//
// This PC presses the arrows of the gamepad by itself, one after another, and
// VTPlay says with every shown frame how much of the picture changed ("eye",
// player.c). The time from the press to the first changed frame is the answer.
// It needs a picture that rests by itself, such as a menu of the game, where
// the arrows move something. The gamepad's own cable or radio and the monitor
// are not in the number.

// The words of the test, written down in microseconds.
const (
	respQuiet   = 1_000_000 // the resting picture is watched this long
	respStart   = 2_500_000 // and frames must have come by then
	respHold    = 80_000    // a press: two frames of a game with 30 a second
	respWait    = 900_000   // no answer to a press after this long
	respRest    = 120_000   // no change for this long before a press
	respCalm    = 4_000_000 // and this long to get there
	respGap     = 330_000   // between two presses, and a random part on top
	respRandom  = 140_000
	respWant    = 10 // good answers
	respEnough  = 5
	respPresses = 18
	respDeaf    = 4 // presses without any answer: the other pair of arrows

	padUp, padDown, padLeft, padRight = 1, 2, 4, 8

	// what the screens say when it did not work (words.js knows them)
	respMoving  = "Картинка всё время меняется. Откройте в игре меню или паузу и попробуйте ещё раз."
	respSilent  = "Игра не ответила на крестовину. Откройте меню, где стрелки двигают выбор, и попробуйте ещё раз."
	respNoEye   = "Плеер не прислал кадры. Подключитесь заново и попробуйте ещё раз."
	respNoPad   = "Сначала возьмите геймпад: программа будет нажимать за вас."
	respTouched = "Вы нажали кнопку, замер остановлен. Не трогайте геймпад, пока он идёт."
	respStopped = "Замер остановлен."
	respLost    = "Замер остановлен: геймпад уже не у вас или окно игры не активно."
)

// eyeFrame is one "VT9E" line of VTPlay.
type eyeFrame struct {
	at          int64 // µs, the clock of eyeClock
	changed, of int
}

func parseEye(line string) (f eyeFrame, ok bool) {
	rest, ok := strings.CutPrefix(line, "VT9E ")
	if !ok {
		return f, false
	}
	n, err := fmt.Sscan(rest, &f.at, &f.changed, &f.of)
	return f, err == nil && n == 3 && f.of > 0 && f.changed >= 0
}

var eyeTo atomic.Pointer[chan eyeFrame] // the running test

func eyeSeen(f eyeFrame) {
	if c := eyeTo.Load(); c != nil {
		select {
		case *c <- f:
		default:
		}
	}
}

// respTest decides when to press and what a frame means. It knows no clock and
// no gamepad: step gets both, so the tests can play the console.
type respTest struct {
	began   int64
	noise   []int
	of      int
	usual   int
	limit   int   // more changed points than this are an answer
	least   int64 // sooner than this no answer can be here: the network alone takes longer
	restAt  int64 // the last frame over the limit
	frameAt int64 // the last frame
	calmBy  int64
	next    int64 // the earliest next press
	pressed int64 // 0: not waiting for an answer
	release int64 // 0: nothing is held
	down    uint16
	turn    int  // which arrow of the pair
	side    bool // left and right instead of up and down
	deaf    int  // presses in a row without an answer
	presses int
	spoiled int // something else moved first
	answers []int64
	why     string // set at the end when it did not work
	random  func(n int64) int64
}

// step takes the frames shown since the last call. It returns the buttons to
// hold now; end means that the test is over (why says how).
func (r *respTest) step(now int64, frames []eyeFrame) (buttons uint16, end bool) {
	if r.began == 0 {
		r.began = now
	}
	for _, f := range frames {
		r.frameAt = max(r.frameAt, f.at)
		if r.limit == 0 {
			r.noise, r.of = append(r.noise, f.changed), f.of
			continue
		}
		if f.changed <= r.limit {
			continue
		}
		r.restAt = max(r.restAt, f.at)
		if r.pressed != 0 && f.at > r.pressed {
			if f.at-r.pressed < r.least {
				r.spoiled++
			} else {
				r.answers = append(r.answers, f.at-r.pressed)
				r.deaf = 0
			}
			r.pressed = 0
			r.after(now)
		}
	}
	if r.limit == 0 {
		switch {
		case now-r.began >= respQuiet && len(r.noise) >= 10:
			slices.Sort(r.noise)
			// The usual change from frame to frame: noise of the picture and
			// of the encoder. A few larger ones, like a blinking cursor, are
			// waited out later.
			r.usual = r.noise[len(r.noise)*85/100]
			if r.usual > r.of/40 {
				return r.fail(respMoving)
			}
			r.limit = max(40, r.of/2500, 2*r.usual+20)
			r.calmBy = now + respCalm
		case now-r.began >= respStart:
			return r.fail(respNoEye)
		}
		return 0, false
	}
	if r.release != 0 && now >= r.release {
		r.release = 0
	}
	if r.pressed != 0 && now-r.pressed >= respWait {
		r.pressed = 0
		r.deaf++
		r.after(now)
		if r.deaf >= respDeaf && len(r.answers) == 0 {
			if r.side {
				return r.unheard()
			}
			r.side, r.deaf, r.turn = true, 0, 0
		}
	}
	if r.pressed == 0 && r.release == 0 {
		switch {
		case len(r.answers) >= respWant:
			return 0, true
		case r.presses >= respPresses:
			if len(r.answers) < respEnough {
				return r.unheard()
			}
			return 0, true
		case now-r.frameAt > respCalm:
			return r.fail(respNoEye)
		case now >= r.next && now-r.restAt >= respRest && now-r.frameAt < respRest:
			pair := [2]uint16{padDown, padUp}
			if r.side {
				pair = [2]uint16{padRight, padLeft}
			}
			r.down = pair[r.turn]
			r.turn ^= 1
			r.presses++
			r.pressed, r.release = now, now+respHold
		case now >= r.calmBy:
			return r.fail(respMoving)
		}
	}
	if r.release != 0 {
		return r.down, false
	}
	return 0, false
}

// after plans the next press. The random part keeps the presses from falling
// into step with the frames of the game.
func (r *respTest) after(now int64) {
	r.next = now + respGap + r.random(respRandom)
	r.calmBy = r.next + respCalm
}

// unheard is the end without answers: a restless picture may have hidden them.
func (r *respTest) unheard() (uint16, bool) {
	if r.spoiled*3 > r.presses || r.usual > r.of/200 {
		return r.fail(respMoving)
	}
	return r.fail(respSilent)
}

func (r *respTest) fail(why string) (uint16, bool) {
	r.why = why
	return 0, true
}

// respResult is one finished test, ms.
type respResult struct {
	At    int64 `json:"at"` // Unix, s
	Ms    int   `json:"ms"` // the median
	Low   int   `json:"low"`
	High  int   `json:"high"`
	N     int   `json:"n"`
	Net   int   `json:"net"`   // there and back
	Owner int   `json:"owner"` // the owner's PC: a frame from Veyra to the network
	Here  int   `json:"here"`  // this PC: a frame from the network to the screen
	Rest  int   `json:"rest"`  // the console, its game, the capture card and Veyra
	FPS   int   `json:"fps"`
}

func (r respResult) sane() bool {
	for _, v := range []int{r.Ms, r.Low, r.High, r.Net, r.Owner, r.Here, r.Rest, r.FPS} {
		if v < 0 || v > 5000 {
			return false
		}
	}
	return r.Ms > 0 && r.N > 0 && r.N <= 100
}

// result sums the answers up and takes the known parts off.
func (r *respTest) result(net, owner, here, fps float64) respResult {
	a := slices.Clone(r.answers)
	slices.Sort(a)
	ms := func(us int64) int { return int((us + 500) / 1000) }
	round := func(v float64) int { return int(max(0, v) + 0.5) }
	out := respResult{Ms: ms(a[len(a)/2]), Low: ms(a[0]), High: ms(a[len(a)-1]), N: len(a), Net: round(net), Owner: round(owner), Here: round(here), FPS: round(fps)}
	out.Rest = max(0, out.Ms-out.Net-out.Owner-out.Here)
	return out
}

// respState is what the screens show.
type respState struct {
	State string      `json:"state"` // "", run, done or fail
	Step  int         `json:"step"`  // answers so far
	Of    int         `json:"of"`
	Why   string      `json:"why"`
	Seq   int         `json:"seq"` // another one with every start
	Now   *respResult `json:"now,omitempty"`
	Prev  *respResult `json:"prev,omitempty"` // the one before, to compare with
}

// knowsResponse: the Together of this version understands {"resp":…}.
func knowsResponse(version string) bool {
	return version != "" && !newerVersion("16.1.0-alpha.0", version)
}

const respKept = 8

func respFile() string {
	dir, err := togetherDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "response.json")
}

// readResponses gives the kept results, the newest last.
func readResponses() []respResult {
	var all []respResult
	if raw, err := os.ReadFile(respFile()); err == nil {
		json.Unmarshal(raw, &all)
	}
	return slices.DeleteFunc(all, func(r respResult) bool { return !r.sane() })
}

func keepResponse(r respResult) {
	all := append(readResponses(), r)
	all = all[max(0, len(all)-respKept):]
	path := respFile()
	if path == "" || os.MkdirAll(filepath.Dir(path), 0700) != nil {
		return
	}
	raw, _ := json.Marshal(all)
	if os.WriteFile(path+".tmp", raw, 0600) == nil {
		os.Rename(path+".tmp", path)
	}
}

// lastResponses is the state of a new session: the results of earlier ones.
func lastResponses() *respState {
	all := readResponses()
	if len(all) == 0 {
		return nil
	}
	s := &respState{Of: respWant, Now: &all[len(all)-1]}
	if len(all) > 1 {
		s.Prev = &all[len(all)-2]
	}
	return s
}

var respRunning atomic.Pointer[chan struct{}] // closed to stop the test

// respond starts the test, or stops the running one.
func (g *nativeGuest) respond(on bool) {
	if !on {
		if c := respRunning.Swap(nil); c != nil {
			close(*c)
		}
		return
	}
	stop := make(chan struct{})
	if !respRunning.CompareAndSwap(nil, &stop) {
		return
	}
	g.mu.Lock()
	run, st := g.run, g.st
	old := respState{}
	if st.Resp != nil {
		old = *st.Resp
	}
	next := respState{State: "run", Of: respWant, Seq: old.Seq + 1, Now: old.Now, Prev: old.Prev}
	why := ""
	switch {
	case st.Phase != "playing" || !st.Armed:
		why = respNoPad
	case !eyeWatch(true):
		why = respNoEye
	}
	if why != "" {
		next.State, next.Why = "fail", why
	}
	g.st.Resp = &next
	g.mu.Unlock()
	if why != "" {
		respRunning.CompareAndSwap(&stop, nil)
		return
	}
	logEvent("response: the test starts")
	go func() {
		defer guard("response")
		defer respRunning.CompareAndSwap(&stop, nil)
		defer eyeWatch(false)
		t := &respTest{random: rand.Int64N, least: int64(max(st.InRTT, st.RTT)) * 700}
		why := g.responseRun(run, t, stop)
		done := next
		if why != "" {
			done.State, done.Why = "fail", why
			logEvent("response: %s (answers %d of %d, limit %d of %d)", why, len(t.answers), t.presses, t.limit, t.of)
		} else {
			r := g.responseSum(t)
			done.State, done.Step, done.Prev, done.Now = "done", respWant, old.Now, &r
			keepResponse(r)
			logEvent("response: %d ms (%d–%d, %d answers to %d presses) = network %d + owner %d + here %d + console and game %d, %d fps", r.Ms, r.Low, r.High, r.N, t.presses, r.Net, r.Owner, r.Here, r.Rest, r.FPS)
			g.mu.Lock()
			tell := g.run == run && knowsResponse(g.st.Peer)
			g.mu.Unlock()
			if tell {
				select {
				case g.outbox <- map[string]any{"resp": r}:
				default:
				}
			}
		}
		g.updateRun(run, func(x *guestState) { x.Resp = &done })
	}()
}

func (g *nativeGuest) responseRun(run uint64, t *respTest, stop chan struct{}) string {
	frames := make(chan eyeFrame, 256)
	eyeTo.Store(&frames)
	defer eyeTo.Store(nil)
	sender.tap(0, true)
	defer sender.tap(0, false)
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	var got []eyeFrame
	step := 0
	for {
		select {
		case <-stop:
			return respStopped
		case f := <-frames:
			got = append(got, f)
			continue
		case <-tick.C:
		}
		buttons, end := t.step(eyeClock(), got)
		got = got[:0]
		held, touched := sender.tap(buttons, !end)
		switch {
		case end:
			return t.why
		case touched:
			return respTouched
		case !held || !padFocused():
			return respLost
		}
		if len(t.answers) != step {
			step = len(t.answers)
			g.updateRun(run, func(x *guestState) {
				if x.Resp != nil && x.Resp.State == "run" {
					next := *x.Resp // the screens may be reading the old one
					next.Step = min(step, respWant)
					x.Resp = &next
				}
			})
		}
	}
}

// responseSum takes the parts from what the session measures all the time.
func (g *nativeGuest) responseSum(t *respTest) respResult {
	g.mu.Lock()
	st := g.st
	g.mu.Unlock()
	net := float64(st.InRTT)
	if net == 0 {
		net = float64(st.RTT)
	}
	here := st.SpreadMs
	if n := playerNow.Load(); n != nil {
		here += n.Dec50 + n.Present50
	}
	r := t.result(net, st.OwnerMs, here, st.FPS)
	r.At = time.Now().Unix()
	return r
}

// responseTold is the owner's side of it.
func responseTold(raw json.RawMessage) *respResult {
	var r respResult
	if json.Unmarshal(raw, &r) != nil || !r.sane() {
		return nil
	}
	return &r
}
