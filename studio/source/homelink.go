// SPDX-License-Identifier: GPL-3.0-only
package main

// 16.2: whose network breaks. «Мешает сеть» left two people guessing who should
// move the router. While the picture runs, each PC asks its own router for an
// answer five times a second and tells the other PC how that goes. When frames
// are lost and one of the two routers answered late in the same seconds, that
// side has the trouble; when both answered as always, it is out on the internet.
//
// Every stall is written into the event log with both sides' numbers, so a
// report about a bad evening says where to look.

import (
	"context"
	"fmt"
	"math"
	"slices"
	"sync"
	"time"
)

const (
	homeEvery = 200 * time.Millisecond
	homeWait  = 400 * time.Millisecond // no answer after this is a lost one
	homeSpan  = 5 * time.Second        // as netReportSpan: the two are compared
	homeUsual = 150                    // answers the usual time is taken from, half a minute
	homeLeast = 25                     // and fewer than this say nothing
)

// homeReport is a PC's own link to its router. The other PC gets it as it is.
type homeReport struct {
	Via  string  `json:"via"`  // "wifi" or "cable"
	Ms   float64 `json:"ms"`   // the usual answer
	Peak float64 `json:"peak"` // the slowest of the last five seconds
	Lost int     `json:"lost"` // and how many never came
}

// shaky: late or missing answers, not the few milliseconds any Wi-Fi swings by.
func (h *homeReport) shaky() bool {
	return h != nil && (h.Lost > 0 || h.Peak >= max(30, 4*h.Ms))
}

func (h *homeReport) String() string {
	if h == nil {
		return "unknown"
	}
	return fmt.Sprintf("%s %.0f/%.0f ms, lost %d", h.Via, h.Ms, h.Peak, h.Lost)
}

type homeLink struct {
	mu        sync.Mutex
	via       string
	at        []time.Time // of the last answers, with ms; math.NaN() = none came
	ms        []float64
	all, none int
}

func (l *homeLink) reset(via string) {
	l.mu.Lock()
	l.via, l.at, l.ms, l.all, l.none = via, l.at[:0], l.ms[:0], 0, 0
	l.mu.Unlock()
}

// add takes one answer; ms < 0: it never came.
func (l *homeLink) add(ms float64, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.all++
	if ms < 0 {
		l.none++
		ms = math.NaN()
	}
	if len(l.ms) >= homeUsual {
		l.at, l.ms = slices.Delete(l.at, 0, 1), slices.Delete(l.ms, 0, 1)
	}
	l.at, l.ms = append(l.at, now), append(l.ms, ms)
}

// report is nil while there is nothing to say: no router found, too few
// answers, or a router that does not answer such questions at all.
func (l *homeLink) report(now time.Time) *homeReport {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.via == "" || l.all < homeLeast || l.none*5 > l.all || len(l.at) == 0 || now.Sub(l.at[len(l.at)-1]) > homeSpan {
		return nil
	}
	r := &homeReport{Via: l.via}
	usual := make([]float64, 0, len(l.ms))
	for i, ms := range l.ms {
		late := now.Sub(l.at[i]) <= homeSpan
		switch {
		case !math.IsNaN(ms):
			usual = append(usual, ms)
			if late {
				r.Peak = max(r.Peak, ms)
			}
		case late:
			r.Lost++
		}
	}
	if len(usual) == 0 {
		return nil
	}
	slices.Sort(usual)
	r.Ms = math.Round(usual[len(usual)/2]*10) / 10
	r.Peak = math.Round(r.Peak*10) / 10
	return r
}

// homeWatch runs while a session holds it. Only one PC side can be playing, but
// a lost session and the next one may overlap for a moment.
type homeWatch struct {
	mu   sync.Mutex
	n    int
	stop context.CancelFunc
	link homeLink
	run  func(ctx context.Context, link *homeLink) // homelink_windows.go
}

var home = homeWatch{run: homeRun}

// hold starts the watch; the function it returns lets it go, once.
func (h *homeWatch) hold() func() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.n++; h.n == 1 {
		ctx, stop := context.WithCancel(context.Background())
		h.stop = stop
		h.link.reset("")
		go func() {
			defer guard("home-link")
			h.run(ctx, &h.link)
		}()
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			h.mu.Lock()
			defer h.mu.Unlock()
			if h.n--; h.n == 0 {
				h.stop()
			}
		})
	}
}

// knowsHome: the Together of this version understands {"home":…}.
func knowsHome(version string) bool {
	return version != "" && !newerVersion("16.2.0-alpha.0", version)
}

// ---- where it breaks ---------------------------------------------------------

const (
	netHereWifi   = "Рвётся у вас, между ПК и роутером. Помогут кабель или Wi-Fi 5 ГГц поближе к роутеру."
	netHereCable  = "Рвётся у вас, между ПК и роутером. Проверьте кабель и сам роутер."
	netThereWifi  = "Рвётся у друга, между его ПК и роутером. Ему помогут кабель или Wi-Fi 5 ГГц поближе к роутеру."
	netThereCable = "Рвётся у друга, между его ПК и роутером. Ему стоит проверить кабель и сам роутер."
	netBeyond     = "Рвётся дальше, в интернете: до роутеров у вас и у друга всё ровно."
	netBeat       = "Сбои приходят почти ровно раз в минуту. Так бывает, когда Wi-Fi ищет другие сети или какая-то программа либо роутер делает что-то по расписанию."
)

// netPlace says where a network in trouble breaks; "" when that is not known.
func netPlace(mine, theirs *homeReport) string {
	switch {
	case mine.shaky() && mine.Via == "cable":
		return netHereCable
	case mine.shaky():
		return netHereWifi
	case theirs.shaky() && theirs.Via == "cable":
		return netThereCable
	case theirs.shaky():
		return netThereWifi
	case mine != nil && theirs != nil:
		return netBeyond
	}
	return ""
}

// placed puts the place into a verdict about the network.
func placed(v string, mine, theirs *homeReport) string {
	if v == netLossHurts || v == netJitter {
		if p := netPlace(mine, theirs); p != "" {
			return p
		}
	}
	return v
}

// netHurts: frames are being lost now, wherever.
func netHurts(v string) bool {
	switch v {
	case netLossHurts, netHereWifi, netHereCable, netThereWifi, netThereCable, netBeyond:
		return true
	}
	return false
}

// ---- the stalls of a game ------------------------------------------------------

const (
	stallCalm  = 5 // seconds without trouble before the next stall counts as new
	stallLeast = 3 // stalls before the summary names a place
	beatLeast  = 8 // and before it speaks of a rhythm
	beatWindow = 8 // seconds of a minute
)

// stallLog collects the stalls of one game: where each broke, and at which
// second of the minute it began. Two real PCs lost frames for an hour at the
// same second of almost every minute, and nobody saw it.
type stallLog struct {
	on           bool
	calm         int
	began        time.Time
	worst        netReport
	mine, theirs *homeReport // as shaky as they got
	knew         bool        // both routers answered
	places       map[string]int
	seconds      []int // of the minute
	n            int
	still        int // seconds without a stall, and with a router late all the same
	lazy         [2]int
}

// trust takes away the word of a router that answers late when nothing is
// wrong too: some have better things to do than to answer a ping.
func (l *stallLog) trust(mine, theirs *homeReport) (*homeReport, *homeReport) {
	if l.still >= 30 {
		if l.lazy[0]*3 > l.still {
			mine = nil
		}
		if l.lazy[1]*3 > l.still {
			theirs = nil
		}
	}
	return mine, theirs
}

// lately counts a second for trust: raw reports, whatever trust made of them.
func (l *stallLog) lately(mine, theirs *homeReport) {
	if l.on {
		return
	}
	l.still++
	for i, h := range []*homeReport{mine, theirs} {
		if h.shaky() {
			l.lazy[i]++
		}
	}
}

func (l *stallLog) second(who string, r *netReport, mine, theirs *homeReport, now time.Time) {
	bad := r != nil && (r.Broken > 0 || r.Jitter > 25 || r.Loss >= 3)
	if !bad {
		if l.calm++; l.on && l.calm >= stallCalm {
			l.end(who)
		}
		return
	}
	if !l.on {
		l.on, l.began, l.worst, l.mine, l.theirs, l.knew = true, now, netReport{}, mine, theirs, false
	}
	l.calm = 0
	l.worst.Broken = max(l.worst.Broken, r.Broken)
	l.worst.Loss, l.worst.Jitter = max(l.worst.Loss, r.Loss), max(l.worst.Jitter, r.Jitter)
	l.knew = l.knew || mine != nil && theirs != nil
	if mine.shaky() {
		l.mine = mine
	}
	if theirs.shaky() {
		l.theirs = theirs
	}
}

func (l *stallLog) end(who string) {
	l.on = false
	l.n++
	if l.places == nil {
		l.places = map[string]int{}
	}
	p := ""
	if l.knew || l.mine.shaky() || l.theirs.shaky() {
		p = netPlace(l.mine, l.theirs)
	}
	l.places[p]++
	l.seconds = append(l.seconds, l.began.Second())
	logEvent("%s: stall at %s: lost %.1f%%, jitter %.0f ms, frames %d; this router %v; the friend's %v", who, l.began.Format("15:04:05"), l.worst.Loss, l.worst.Jitter, l.worst.Broken, l.mine, l.theirs)
}

// place is where most of the stalls broke, "" when no place has most of them.
func (l *stallLog) place() string {
	known, most, where := 0, 0, ""
	for p, n := range l.places {
		if p == "" {
			continue
		}
		if known += n; n > most || n == most && p < where {
			most, where = n, p
		}
	}
	if known < stallLeast || most*5 < known*3 {
		return ""
	}
	return where
}

// beat: three of five stalls began within the same few seconds of a minute.
func (l *stallLog) beat() bool {
	if len(l.seconds) < beatLeast {
		return false
	}
	for from := range 60 {
		in := 0
		for _, s := range l.seconds {
			if (s-from+60)%60 < beatWindow {
				in++
			}
		}
		if in*5 >= len(l.seconds)*3 {
			return true
		}
	}
	return false
}
