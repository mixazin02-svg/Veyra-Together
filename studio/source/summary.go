// SPDX-License-Identifier: GPL-3.0-only
package main

// 13.4: the summary after a game: how long it was, how the network and the
// two PCs did, and the one thing that was most in the way. Counted once a
// second while the picture runs, over reconnects too; shown when the session
// ends and written into the event log for «Отчёт о проблеме».

import (
	"sync"
	"time"
)

type gameSummary struct {
	ID      int64   `json:"id"` // the end, Unix ms: a new one opens the card again
	Role    string  `json:"role"`
	Friend  string  `json:"friend"`
	Seconds int     `json:"seconds"`
	Ping    int     `json:"ping"` // ms, average
	Ping95  int     `json:"ping95"`
	Loss    float64 `json:"loss"` // %, on the first way, before any repair
	FPS     float64 `json:"fps"`
	Rate    float64 `json:"rate"`    // Mbit/s
	Hurt    int     `json:"hurt"`    // seconds in which frames were lost for good
	Drops   int     `json:"drops"`   // the connection broke and came back
	Verdict string  `json:"verdict"` // nethealth.go
	Share   int     `json:"share"`   // % of the time the verdict held
	Side    string  `json:"side"`    // whose: "fine", "net", "here", "there"
}

const (
	summaryLeast = 20 // seconds: a shorter session is not a game
	summaryPings = 60 // 10 ms steps
)

// gameLog counts one game; the zero value is ready.
type gameLog struct {
	mu       sync.Mutex
	seconds  int
	last     time.Time
	ping     int
	pings    [summaryPings]int
	loss     float64
	fps      float64
	rate     float64
	hurt     int
	drops    int
	own      bool // 14.1: the owner's log: its reports also pause while an encoder starts
	broke    bool // 14.1: the session is being restored
	verdicts map[string]int
}

func (g *gameLog) reset() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.seconds, g.last, g.ping, g.pings = 0, time.Time{}, 0, [summaryPings]int{}
	g.loss, g.fps, g.rate, g.hurt, g.drops, g.verdicts = 0, 0, 0, 0, 0, nil
	g.broke = false
}

// again (14.1) says that the connection broke and is being restored.
func (g *gameLog) again() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.broke = g.seconds > 0
}

// second notes one second of the picture. A friend's reports come once a
// second, so a pause of a few of them is a break in the picture; the owner's
// also pause while an encoder starts, which used to count as "2 breaks" in a
// game without any.
func (g *gameLog) second(verdict string, r *netReport, rttMs int, loss, rate, fps float64, now time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.last.IsZero() {
		since := now.Sub(g.last)
		if since < 500*time.Millisecond {
			return
		}
		if g.broke || since > 4*time.Second && !g.own {
			g.drops++
		}
	}
	g.broke = false
	g.last = now
	g.seconds++
	g.ping += rttMs
	g.pings[min(max(rttMs, 0)/10, summaryPings-1)]++
	if r != nil {
		loss = r.Loss
		if r.Broken > 0 {
			g.hurt++
		}
	}
	g.loss, g.rate, g.fps = g.loss+loss, g.rate+rate, g.fps+fps
	if g.verdicts == nil {
		g.verdicts = map[string]int{}
	}
	g.verdicts[verdict]++
}

// side says whose trouble a verdict names, seen from this PC.
func verdictSide(v string) string {
	switch v {
	case netFine, netLossHeals, "":
		return "fine"
	case pcDecoder, pcOwnFew:
		return "here"
	case pcFriend, pcOwnerFew:
		return "there"
	}
	return "net"
}

// summary is nil for a session too short to say anything.
func (g *gameLog) summary(role, friend string, now time.Time) *gameSummary {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.seconds < summaryLeast {
		return nil
	}
	n := float64(g.seconds)
	s := &gameSummary{ID: now.UnixMilli(), Role: role, Friend: friend, Seconds: g.seconds,
		Ping: int(float64(g.ping)/n + 0.5), Loss: g.loss / n, FPS: g.fps / n, Rate: g.rate / n,
		Hurt: g.hurt, Drops: g.drops, Verdict: netFine, Side: "fine"}
	for i, seen := 0, 0; i < summaryPings; i++ {
		if seen += g.pings[i]; seen*100 >= g.seconds*95 {
			s.Ping95 = i*10 + 10
			break
		}
	}
	s.Ping95 = max(s.Ping95, s.Ping)
	// What was in the way most of the time. Less than one second in twenty is
	// not worth a word, unless frames were lost.
	most := 0
	for v, k := range g.verdicts {
		if verdictSide(v) != "fine" && (k > most || k == most && v < s.Verdict) {
			most, s.Verdict = k, v
		}
	}
	switch {
	case most > 0 && (most*20 >= g.seconds || s.Verdict == netLossHurts && most*50 >= g.seconds):
		s.Side, s.Share = verdictSide(s.Verdict), max(1, most*100/g.seconds)
	case g.verdicts[netLossHeals]*10 >= g.seconds:
		s.Verdict, s.Share = netLossHeals, g.verdicts[netLossHeals]*100/g.seconds
	default:
		s.Verdict, s.Share = netFine, 0
	}
	logEvent("%s: game over: %d s, ping %d/%d ms, lost %.1f%%, %.0f fps, %.1f Mbit/s, %d s with lost frames, %d reconnects: %s (%d%%)",
		role, s.Seconds, s.Ping, s.Ping95, s.Loss, s.FPS, s.Rate, s.Hurt, s.Drops, s.Verdict, s.Share)
	return s
}
