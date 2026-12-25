// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// 16.3: how smooth the screens are on this PC, for the problem report. Two
// things can hold them: a command that VeyraLink answers late (the screens wait
// for it) and everything else on the thread of the window, which a timer of the
// shell notices (Shell.qml, "ui"). Neither was visible in a report before.

const (
	slowCommand = 40 * time.Millisecond // two frames and a half
	screenLeast = 120                   // ms, a stop that the eye sees
	screenMost  = 20000                 // more is a PC that slept
)

type screenWatch struct {
	mu     sync.Mutex
	draw   string // software, d3d11, d3d12; "software/d3d11": drawn by the one, chosen the other
	view   string // "1536x816 at 1.25, 165 Hz"
	stalls int
	worst  int // ms
	total  int // ms
	slow   map[string]int
	most   map[string]time.Duration
	said   time.Time // the last line in the log: at most one in two seconds
}

var screens = &screenWatch{slow: map[string]int{}, most: map[string]time.Duration{}}

// took is told how long a command held the screens.
func (w *screenWatch) took(op string, d time.Duration) {
	if d < slowCommand {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.slow[op]++
	if d > w.most[op] {
		w.most[op] = d
	}
	w.say("screens: %q answered after %d ms", op, d.Milliseconds())
}

func (w *screenWatch) say(format string, args ...any) {
	if now := time.Now(); now.Sub(w.said) > 2*time.Second {
		w.said = now
		logEvent(format, args...)
	}
}

// command serves "ui": {"draw","window"} once the window is there or changed,
// {"stall": ms} when the shell's timer came late.
func (w *screenWatch) command(raw []byte) []byte {
	var c struct {
		Draw  string `json:"draw"`
		View  string `json:"window"`
		Stall int    `json:"stall"`
	}
	if json.Unmarshal(raw, &c) != nil {
		return []byte("{}")
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(c.Draw) > 16 || len(c.View) > 64 {
		return []byte("{}")
	}
	if c.Draw != "" && (c.Draw != w.draw || c.View != w.view) {
		w.draw, w.view = c.Draw, c.View
		logEvent("screens: drawn by %s, %s", c.Draw, c.View)
	}
	if c.Stall >= screenLeast && c.Stall <= screenMost {
		w.stalls++
		w.total += c.Stall
		w.worst = max(w.worst, c.Stall)
		w.say("screens: stood still for %d ms", c.Stall)
	}
	return []byte("{}")
}

// line is what report.txt says about it.
func (w *screenWatch) line() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.draw == "" {
		return "нет данных"
	}
	s := fmt.Sprintf("%s, %s; остановок %d", w.draw, w.view, w.stalls)
	if w.stalls > 0 {
		s += fmt.Sprintf(" (дольше всего %d мс, всего %d мс)", w.worst, w.total)
	}
	ops := make([]string, 0, len(w.slow))
	for op := range w.slow {
		ops = append(ops, op)
	}
	sort.Strings(ops)
	for i, op := range ops {
		ops[i] = fmt.Sprintf("%s ×%d до %d мс", op, w.slow[op], w.most[op].Milliseconds())
	}
	if len(ops) > 0 {
		s += "; долгие ответы: " + strings.Join(ops, ", ")
	}
	return s
}
