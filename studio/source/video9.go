// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"time"
)

// watchPlayer keeps the newest "VT9 ..." statistics line of VTPlay as a short
// status: path, frames shown and decode->present percentiles in ms.
func watchPlayer(r io.Reader, latest *atomic.Value) {
	defer guard("player-log")
	s := bufio.NewScanner(r)
	for n := 0; s.Scan(); n++ {
		if f, ok := parseEye(s.Text()); ok {
			eyeSeen(f) // 16.1 (response.go)
			n--
			continue
		}
		// statistics once every 10 s, everything else as it comes
		if text := s.Text(); !strings.HasPrefix(text, "VT9 stat") || n%10 == 0 {
			logEvent("VTPlay: %s", text)
		}
		if line, ok := playerStatus(s.Text()); ok {
			latest.Store(line)
			if n, ok := parsePlayerNums(s.Text()); ok {
				playerNow.Store(&n)
			}
		}
	}
}

// playerNums (13.0): the counters of the newest "VT9 stat" line of VTPlay,
// cumulative frame counts and per-second percentiles in ms.
type playerNums struct {
	At                         time.Time
	Decoded, Shown, Superseded uint64
	Present50, Present95       float64
	Dec50, Dec95               float64
	Gap50, Gap95               float64
	Paced                      bool // 13.0: VTPlay shows one frame per refresh
}

// playerNow: one VTPlay plays at a time on a guest
var playerNow atomic.Pointer[playerNums]

func parsePlayerNums(line string) (playerNums, bool) {
	if !strings.HasPrefix(line, "VT9 stat ") {
		return playerNums{}, false
	}
	n := playerNums{At: time.Now()}
	for _, f := range strings.Fields(line[9:]) {
		k, x, ok := strings.Cut(f, "=")
		if !ok {
			continue
		}
		var u uint64
		var v float64
		fmt.Sscan(x, &v)
		fmt.Sscan(x, &u)
		switch k {
		case "decoded":
			n.Decoded = u
		case "shown":
			n.Shown = u
		case "superseded":
			n.Superseded = u
		case "p50":
			n.Present50 = v
		case "p95":
			n.Present95 = v
		case "dec50":
			n.Dec50 = v
		case "dec95":
			n.Dec95 = v
		case "gap50":
			n.Gap50 = v
		case "gap95":
			n.Gap95 = v
		case "pace":
			n.Paced = u == 1
		}
	}
	return n, true
}

// viewReport (13.0): what the guest's screen really shows, once a second,
// for the guest's F3 and the owner's diagnostics.
type viewReport struct {
	Shown    float64 `json:"shown"`    // frames shown in the last second
	Dropped  float64 `json:"dropped"`  // decoded but replaced by a newer one
	DecodeMs float64 `json:"decodeMs"` // packet in -> frame out, median
	ShowMs   float64 `json:"showMs"`   // decoded -> on screen, 95th percentile
	Gap50    float64 `json:"gap50"`    // time between two shown frames
	Gap95    float64 `json:"gap95"`
	Paced    bool    `json:"paced,omitempty"` // 13.0: «Плавный показ» is on
}

// slowDecoder (13.0) reads the friend's reports: a median decode time that
// stays above most of a frame's time means the friend's decoder, not the
// network, holds the picture back. A smaller picture helps there; a lower
// bitrate would not. At most one step a minute.
type slowDecoder struct {
	run  int
	last time.Time
}

func (d *slowDecoder) report(v *viewReport, now time.Time) bool {
	if v == nil || v.DecodeMs <= 0 || v.Shown+v.Dropped < 20 {
		d.run = 0
		return false
	}
	if v.DecodeMs < 0.85*1000/(v.Shown+v.Dropped) {
		d.run = 0
		return false
	}
	d.run++
	if d.run < 5 || (!d.last.IsZero() && now.Sub(d.last) < time.Minute) {
		return false
	}
	d.run, d.last = 0, now
	return true
}

// view turns two samples a second apart into per-second rates.
func (n playerNums) view(prev *playerNums) (viewReport, bool) {
	if time.Since(n.At) > 3*time.Second {
		return viewReport{}, false
	}
	v := viewReport{DecodeMs: n.Dec50, ShowMs: n.Present95, Gap50: n.Gap50, Gap95: n.Gap95, Paced: n.Paced}
	if prev != nil && n.At.After(prev.At) && n.Shown >= prev.Shown && n.Superseded >= prev.Superseded {
		sec := n.At.Sub(prev.At).Seconds()
		v.Shown = float64(n.Shown-prev.Shown) / sec
		v.Dropped = float64(n.Superseded-prev.Superseded) / sec
	}
	return v, true
}

func playerStatus(line string) (string, bool) {
	if !strings.HasPrefix(line, "VT9 ") {
		return "", false
	}
	v := map[string]string{}
	for _, f := range strings.Fields(line[4:]) {
		if k, x, ok := strings.Cut(f, "="); ok {
			v[k] = x
		}
	}
	if v["path"] == "" {
		return "", false
	}
	out := "плеер " + strings.ToUpper(v["path"]) + " · вывод P50/P95/P99 " + v["p50"] + "/" + v["p95"] + "/" + v["p99"] + " мс · пропущено " + v["superseded"]
	if v["fallbacks"] != "" && v["fallbacks"] != "0" {
		out += " · откат на CPU"
	}
	return out, true
}

// netSample is one receiver report from the guest for the RTP video stream.
type netSample struct {
	loss   uint8         // fraction lost, 1/256
	rtt    time.Duration // 0 when the report carries no sender report reference
	jitter time.Duration
	// 13.1: the GCC estimate from TWCC (bwe.go), Mbit/s, 0 without one, and
	// whether it just fell, and whether it fell within 30 seconds.
	bwe         int
	fell, tight bool
	light       bool // 14.1: it fell while little was being sent: got is not the path's limit
	got         int  // 13.2: received lately, Mbit/s by TWCC
	dropping    bool // 13.2: packets are being lost right now
	broken      bool // 13.2: the friend lost a frame since the last report (PLI)
	heal        int  // 16.2: the rate to come back to after a stall, Mbit/s; 0 = none
	healed      bool // and the stall is over
}

// calm is the loss that does not hold the rate back: 13.2: below 2% with TWCC,
// which tells a full path apart from a lossy one; without it, as before.
func (s netSample) calm() uint8 {
	if s.bwe > 0 {
		return 4
	}
	return 1
}

// netControl adapts the target bitrate to loss and to queueing delay: a round
// trip that stays well above the lowest one seen recently means a buffer on
// the path is filling, which comes before loss. Increases wait for a quiet
// network (low loss, no queueing, low jitter).
type netControl struct {
	rate, limit       int
	bad, good, queued int
	base, rtt, jitter time.Duration
	curMin, prevMin   time.Duration
	baseAt            time.Time
	bwe               int // 13.1: the last GCC estimate, Mbit/s
	// 13.2: the last step up, from what, and the last cut
	raisedAt, cutAt time.Time
	before          int
	lossAt          uint8 // the loss before that step
	// 13.2: what the path carried when it last overflowed, Mbit/s (0 unknown),
	// when, and how many steps past it failed since
	ceil, tries int
	ceilAt      time.Time
	feeling     bool // 13.3: climbing from a low start (feelOut)
}

const feelStart = 6 // Mbit/s

// feelOut (13.3) starts low with a friend before 13.1, whose path nothing has
// measured: the chosen rate on a narrower one gave no whole frame for half a
// minute. While nothing is lost the rate then climbs a quarter every other
// report, 20 Mbit/s within half a minute, and the first loss ends that.
func (n *netControl) feelOut() bool {
	if n.rate <= feelStart {
		return false
	}
	n.rate, n.feeling = feelStart, true
	return true
}

const (
	queueMargin = 30 * time.Millisecond
	jitterQuiet = 30 * time.Millisecond
)

// note records a report for the monitor and the round-trip baseline without
// moving the rate (adaptation off or paused).
func (n *netControl) note(s netSample, now time.Time) {
	n.jitter = s.jitter
	if s.rtt <= 0 {
		return
	}
	n.rtt = s.rtt
	// Baseline = the lowest round trip of the current and the previous
	// 20-second window, so a queue that persists is not taken for the path.
	if n.baseAt.IsZero() || now.Sub(n.baseAt) > 20*time.Second {
		n.prevMin, n.curMin, n.baseAt = n.curMin, 0, now
	}
	if n.curMin == 0 || s.rtt < n.curMin {
		n.curMin = s.rtt
	}
	n.base = n.curMin
	if n.prevMin > 0 && n.prevMin < n.base {
		n.base = n.prevMin
	}
}

// ready (13.2) is false while the last change is still settling: 5 seconds as
// before without TWCC. With it a fall shows within a second (fast), so the
// next step up may follow after one second and the next judgement of a cut
// after three.
func (n *netControl) ready(s netSample, now time.Time) bool {
	switch {
	case s.bwe > 0 && s.loss >= 26 && now.Sub(n.cutAt) > time.Second:
		return true // still losing a tenth after a cut: it was not enough
	case s.bwe == 0 && s.loss >= 26 && now.Sub(n.cutAt) < 6*time.Second:
		return now.Sub(n.cutAt) > 1500*time.Millisecond
	case n.feeling:
		return now.Sub(n.raisedAt) > 1500*time.Millisecond
	case n.bwe == 0:
		return now.Sub(n.raisedAt) > 5*time.Second && now.Sub(n.cutAt) > 5*time.Second
	case n.cutAt.After(n.raisedAt):
		return now.Sub(n.cutAt) > 3*time.Second
	}
	return now.Sub(n.raisedAt) > time.Second
}

// cut lowers the rate and remembers what the path carried (13.2), 0 = unknown.
// A cut soon after a step up means the step went past the path: the next try
// near that limit waits longer.
func (n *netControl) cut(to, carried int, now time.Time) bool {
	to = max(3, min(to, n.rate))
	n.good, n.bad, n.queued = 0, 0, 0
	n.feeling = false
	if carried > 0 {
		if n.ceil > 0 && now.Sub(n.raisedAt) < 10*time.Second {
			n.tries = min(n.tries+1, 4)
		}
		n.ceil, n.ceilAt = carried, now
	}
	if to == n.rate {
		return false
	}
	n.rate, n.cutAt = to, now
	return true
}

func (n *netControl) raise(to int, now time.Time) bool {
	to = min(n.limit, to)
	if to <= n.rate {
		return false // at the limit: keep the count, the picture size waits for it (adapt)
	}
	n.good, n.bad, n.queued = 0, 0, 0
	n.before, n.rate, n.raisedAt = n.rate, to, now
	n.feeling = n.feeling && to < n.limit
	return true
}

// random (13.2): 2 to 10% lost while the path shows no congestion is the
// radio, not the rate. Parity gets denser (fec.go) and the rate stays, unless
// the friend still loses frames: a lower rate does not make Wi-Fi lose less.
// Loss that began with the last step up is that step's. Without TWCC the two
// cannot be told apart.
func (n *netControl) random(s netSample, now time.Time) bool {
	return s.bwe > 0 && !s.fell && s.loss >= 5 && s.loss < 26 && (now.Sub(n.raisedAt) > 8*time.Second || s.loss <= n.lossAt+4)
}

// parity (13.2) is the loss the FEC should be ready for: none extra on a full
// path, where more parity only loses more. Without TWCC, at most the 3% step
// as before. far: a resend from this friend comes too late.
func (n *netControl) parity(s netSample, now time.Time) (loss uint8, far bool) {
	switch {
	case s.bwe == 0:
		return min(s.loss, 19), false
	case s.loss >= 5 && !n.random(s, now):
		return 0, false
	}
	return s.loss, n.base >= rsFar
}

// run (13.4) is how many losses in a row the parity should survive. On a path
// that is full, or was within the last half minute, runs are its queue
// spilling over: more parity would only fill it further, and it gets 0.
func (n *netControl) run(s netSample, now time.Time, seen int) int32 {
	if s.bwe == 0 || s.tight || n.queued > 0 || s.loss >= 5 && !n.random(s, now) || s.rtt > n.base+max(queueMargin, n.base/2) {
		return 0
	}
	return int32(seen)
}

func (n *netControl) feedback(s netSample, now time.Time) bool {
	n.note(s, now)
	n.bwe = s.bwe
	if n.ceil > 0 && now.Sub(n.ceilAt) > 5*time.Minute {
		n.ceil, n.tries = 0, 0
	}
	// 13.1: the path's estimate fell below the rate: a queue is filling.
	squeezed := s.bwe > 0 && s.fell && s.bwe*10 < n.rate*9
	// and no climb past what the estimate allows once the path showed its limit
	roomy := s.bwe == 0 || !s.tight || s.bwe*5 >= n.rate*6
	margin := max(queueMargin, n.base/2)
	if s.rtt > 0 && s.rtt > n.base+margin {
		n.queued++
	} else {
		n.queued = 0
	}
	radio := n.queued == 0 && n.random(s, now)
	switch {
	case s.loss >= 5 && (!radio || s.broken && n.rate*2 > n.limit):
		n.bad++
		n.good = 0
	case (s.loss <= s.calm() || radio && !s.broken) && n.queued == 0 && s.jitter < jitterQuiet && !squeezed && roomy:
		n.good++
		n.bad = 0
	default:
		n.good = 0
		n.bad = 0
	}
	carried := 0
	if s.fell && !s.light {
		carried = s.got
	}
	switch {
	case n.feeling && s.loss >= 13:
		// Below what held: resends and new keyframes need room as well, and
		// at the old rate they kept the path full for ten seconds.
		return n.cut(max(n.before, feelStart)*2/3, 0, now)
	case s.bwe == 0 && s.loss >= 26 && now.Sub(n.cutAt) > 1500*time.Millisecond && now.Sub(n.cutAt) < 6*time.Second:
		return n.cut(n.rate*3/4, 0, now) // still losing a tenth: not enough
	case s.bwe > 0 && s.loss >= 26 && now.Sub(n.cutAt) > time.Second && now.Sub(n.cutAt) < 6*time.Second:
		return n.cut(n.rate*3/4, 0, now)
	case n.bad >= 2 && s.bwe > 0 && now.Sub(n.raisedAt) < 10*time.Second:
		// 13.2: loss right after a step up, with no queue: a policed link.
		return n.cut(min(n.before, n.rate*3/4+1), max(n.before, 3), now)
	case n.bad >= 2 && radio:
		// Parity and resends did not save every frame: smaller frames are
		// easier to deliver whole, but below half the limit it is not worth it.
		return n.cut(max(n.rate*3/4, (n.limit+1)/2), 0, now)
	case n.bad >= 2:
		return n.cut(n.rate*3/4, carried, now)
	case squeezed:
		return n.cut(min(n.rate*85/100, s.bwe), carried, now)
	case n.queued >= 2 || n.queued == 1 && s.rtt > n.base+3*margin:
		return n.cut(n.rate*85/100, carried, now)
	case n.good >= n.climbAfter(s):
		n.lossAt = s.loss
		return n.raise(n.rate+n.step(s), now)
	}
	return false
}

// fast (13.1): between receiver reports, a fall of the estimate lowers the
// rate at once. 13.2: any fall below 90% of the rate, twice a second at most;
// before, it took a fall below 70%, and a milder one after a step up waited
// for five seconds while the queue grew.
func (n *netControl) fast(s netSample, now time.Time) bool {
	bwe := s.bwe
	if bwe <= 0 || !s.fell || bwe*10 >= n.rate*9 || now.Sub(n.cutAt) < 500*time.Millisecond {
		return false
	}
	n.bwe = bwe
	to := (bwe*9 + 5) / 10
	if now.Sub(n.raisedAt) < 5*time.Second {
		to = bwe // the last step up did it: the queue is short
		if s.dropping {
			// Going past this path costs lost frames, not a short queue:
			// try again half as often.
			n.tries++
		}
	}
	if s.light {
		return n.cut(to, 0, now)
	}
	return n.cut(to, s.got, now)
}

// comeBack (16.2): a stall of the network is over (bwe.go, watchStall), and the
// rate returns to what the path carried before it as fast as the estimate shows
// it does, a few steps in a few seconds. The limit seen during the stall was
// the stall's, not the path's.
func (n *netControl) comeBack(s netSample, now time.Time) bool {
	if s.heal <= n.rate || !s.healed || n.queued > 0 || now.Sub(n.cutAt) < time.Second || now.Sub(n.raisedAt) < 600*time.Millisecond {
		return false
	}
	to := min(s.heal, s.bwe*9/10)
	if to < s.heal && to*4 < n.rate*5 {
		return false // the estimate goes first
	}
	n.ceil, n.tries = 0, 0
	return n.raise(to, now)
}

// near (13.2): the next step comes close to or passes what the path carried.
func (n *netControl) near() bool {
	return n.ceil > 0 && (n.rate+(n.rate+3)/4)*10 > n.ceil*9
}

// climbAfter is how many quiet reports raise the rate. Without TWCC, as in
// 11.4: 15 near the limit, 8 while the rate is at three quarters of it or
// lower. 13.2: with TWCC 2 while the path is known to have room, and 5, 10,
// 20, 40 or 80 for a step near the limit the path showed, longer after each step
// that failed. A quiet scene sends little and proves nothing about the path:
// the old pace.
func (n *netControl) climbAfter(s netSample) int {
	switch {
	case n.feeling:
		return 2
	case s.bwe > 0 && n.near():
		return 5 << n.tries
	case s.bwe > 0 && s.got*10 >= n.rate*6:
		return 2
	case n.rate*4 <= n.limit*3:
		return 8
	}
	return 15
}

func (n *netControl) step(s netSample) int {
	if s.bwe > 0 && n.near() {
		if n.rate*10 >= n.ceil*11 {
			n.ceil, n.tries = 0, 0 // held above the old limit: the path has changed
		}
		return max(1, n.rate/10)
	}
	if s.bwe > 0 || n.feeling {
		return (n.rate + 3) / 4
	}
	return max(1, n.rate/5)
}

// roundTrip follows RFC 3550 6.4.1: now - LSR - DLSR in NTP 16.16 units.
func roundTrip(now time.Time, lsr, dlsr uint32) time.Duration {
	if lsr == 0 {
		return 0
	}
	v := compactNTP(now) - lsr - dlsr
	if v > 10<<16 { // more than 10 s: clock trouble or a stale report
		return 0
	}
	return time.Duration(uint64(v) * uint64(time.Second) >> 16)
}

func compactNTP(t time.Time) uint32 {
	const offset = 2208988800 // 1900 to 1970
	sec := uint64(t.Unix()) + offset
	frac := uint64(t.Nanosecond()) << 32 / uint64(time.Second)
	return uint32((sec<<32 | frac) >> 16)
}

func (n *netControl) summary() string {
	out := ""
	if n.rtt > 0 {
		out += " · RTT " + millis(n.rtt)
	}
	if n.jitter > 0 {
		out += " · джиттер " + millis(n.jitter)
	}
	if n.bwe > 0 {
		out += fmt.Sprintf(" · канал ~%d Мбит/с", n.bwe)
	}
	if n.queued > 0 {
		out += " · очередь в сети"
	}
	return out
}

func millis(d time.Duration) string {
	return fmt.Sprintf("%.0f мс", float64(d)/float64(time.Millisecond))
}

// tierControl (10.4) steps the picture down when the bitrate falls below what
// a size and frame rate need, and back up once the network was quiet for a
// while: 1080p60 → 720p60 → 720p30. The encoder restarts with the new size;
// VTPlay follows a new SPS without a new session.
type tierControl struct {
	boost   float64 // 16.2: bits a frame against the chosen frame rate (frameBudget); 0 = 1
	tiers   []videoTier
	at      int
	changed time.Time
	hold    time.Time // 10.5: the friend asked for less; no automatic step up before this
}

type videoTier struct {
	height, fps int
	floor       int // Mbit/s below which this tier gives up
	up          int // Mbit/s the bitrate must reach before coming back to it
}

func newTierControl(height, fps int, codec string, now time.Time) *tierControl {
	// 11.3: 1080p60 needs 12 Mbit/s (was 8) and 16 to come back: from a
	// noisy Xbox stream 1080p at 8-11 Mbit/s showed 16x16 blocks, where 720p
	// at the same rate is clean.
	// 11.9: H.264 still showed them at 12-13, so 14 and 18 to come back.
	// H.265 needs about a third fewer bits for the same picture: 9 and 12.
	all := []videoTier{{1080, 60, 14, 18}, {720, 60, 4, 7}, {720, 30, 0, 0}}
	if codec == codecHEVC || codec == codecAV1 {
		all[0].floor, all[0].up = 9, 12
	}
	start := 0
	switch {
	case height <= 720 && fps <= 30:
		start = 2
	case height <= 720:
		start = 1
	}
	if height == 1440 {
		all = append([]videoTier{{1440, 60, 24, 32}}, all...)
	}
	if fps == 30 && height > 720 {
		all = all[:len(all)-1]
		for i := range all {
			all[i].fps = 30
		}
		all[len(all)-1].floor = 0
	}
	t := &tierControl{tiers: all[start:], changed: now}
	if fps > 60 && start == 0 {
		t.tiers[0].fps = fps // a 120 FPS request keeps its rate on the first tier
	}
	return t
}

func (t *tierControl) current() videoTier { return t.tiers[t.at] }

// step returns true when the tier changed for the given target bitrate. 16.2:
// what a size needs is bits a frame: 6 Mbit/s for 30 frames are as good as 12
// for 60.
func (t *tierControl) step(rate int, now time.Time) bool {
	cur := t.tiers[t.at]
	rate = t.worth(rate)
	if t.at+1 < len(t.tiers) && rate < cur.floor && now.Sub(t.changed) >= 4*time.Second {
		t.at++
		t.changed = now
		return true
	}
	if t.at > 0 && rate >= t.tiers[t.at-1].up && now.Sub(t.changed) >= 30*time.Second && !now.Before(t.hold) {
		t.at--
		t.changed = now
		return true
	}
	return false
}

func (t *tierControl) worth(rate int) int { return int(float64(rate)*max(t.boost, 1) + 0.5) }

// note is the line for the owner's video details.
func (t *tierControl) note() string {
	cur := t.current()
	s := fmt.Sprintf(" · %dp%d", cur.height, cur.fps)
	if t.at > 0 {
		s += " · снижено из-за связи"
	}
	return s
}

// force moves one tier by request (10.5): +1 is a smaller picture, -1 a
// larger one. A step down holds automatic steps up for a minute.
func (t *tierControl) force(dir int, now time.Time) bool {
	switch {
	case dir > 0 && t.at+1 < len(t.tiers):
		t.at++
		t.hold = now.Add(time.Minute)
	case dir < 0 && t.at > 0:
		t.at--
	default:
		return false
	}
	t.changed = now
	return true
}

// liveState (10.5) is what the owner and the friend may change during the
// stream: the picture, the source, the bitrate limit and automatic quality.
type liveState struct {
	height, fps int
	render      bool
	auto        bool
	cap         int // the owner's bitrate limit
	encLimit    int // the most the running encoder takes without a restart; 0 = none
	rate        *netControl
	tier        *tierControl
	codec       string // 11.9: h264 or hevc, for the tier thresholds
}

type liveAction int

const (
	liveNone    liveAction = iota
	liveRate               // write the new rate to the running encoder
	liveRestart            // restart the encoder with the new picture
)

// apply takes one request from the stream's control channel:
// "set" from the owner's screen, "down" and "up" from the friend.
func (l *liveState) apply(u vidRequest, now time.Time) liveAction {
	switch u.Op {
	case "set":
		if (u.Height != 720 && u.Height != 1080 && u.Height != 1440) || (u.FPS != 30 && u.FPS != 60 && u.FPS != 120) || u.Rate < 3 || u.Rate > 150 {
			return liveNone
		}
		l.auto = u.Adaptive
		l.cap, l.rate.limit, l.rate.rate = u.Rate, u.Rate, u.Rate
		if u.Height != l.height || u.FPS != l.fps || u.Render != l.render {
			l.height, l.fps, l.render = u.Height, u.FPS, u.Render
			l.tier = newTierControl(u.Height, u.FPS, l.codec, now)
			return liveRestart
		}
		return l.rateAction()
	case "down":
		lim := max(3, l.rate.limit*6/10)
		l.rate.limit = lim
		l.rate.rate = min(l.rate.rate, lim)
		if l.tier.force(1, now) {
			cur := l.tier.current()
			l.height, l.fps = cur.height, cur.fps
			return liveRestart
		}
		return l.rateAction()
	case "slow":
		// 13.0: the friend's decoder is behind (slowDecoder): a smaller
		// picture at the same limit, with automatic quality only, and no
		// automatic step back up for ten minutes: the same decoder would
		// fall behind again.
		if l.auto && l.tier.force(1, now) {
			l.tier.hold = now.Add(10 * time.Minute)
			cur := l.tier.current()
			l.height, l.fps = cur.height, cur.fps
			return liveRestart
		}
		return liveNone
	case "up":
		lim := min(l.cap, l.rate.limit*10/6+1)
		l.rate.limit, l.rate.rate = lim, lim
		if l.tier.force(-1, now) {
			cur := l.tier.current()
			l.height, l.fps = cur.height, cur.fps
			return liveRestart
		}
		return l.rateAction()
	}
	return liveNone
}

func (l *liveState) rateAction() liveAction {
	if l.encLimit > 0 && l.rate.rate <= l.encLimit {
		return liveRate
	}
	return liveRestart
}

// encoderInfo (11.3) is what VTEncode said about the picture: the size Veyra's
// virtual camera gives, the size sent and the H.264 profile it opened with.
type encoderInfo struct {
	camW, camH, outW, outH int
	profile                string
}

// watchEncoder reads VTEncode's stderr: every line goes to the log, the size
// and profile lines into info.
func watchEncoder(r io.Reader, info *atomic.Value) {
	defer guard("encoder-log")
	s := bufio.NewScanner(r)
	cur := encoderInfo{}
	for s.Scan() {
		line := s.Text()
		logEvent("VTEncode: %s", line)
		var a, b, c, d int
		if n, _ := fmt.Sscanf(line, "virtual camera %dx%d -> %dx%d", &a, &b, &c, &d); n == 4 {
			cur.camW, cur.camH = a, b
			info.Store(cur)
		} else if n, _ := fmt.Sscanf(line, "encoder %dx%d", &a, &b); n == 2 {
			cur.outW, cur.outH = a, b
			cur.profile = "High"
			switch {
			case strings.HasSuffix(line, "baseline"):
				cur.profile = "Baseline"
			case strings.Contains(line, " main"): // 11.9: H.265 Main
				cur.profile = "Main"
			}
			info.Store(cur)
		}
	}
}

// summary is the owner's status addition: " · 1920×1080 High".
func (e encoderInfo) summary() string {
	if e.outH == 0 {
		return ""
	}
	return fmt.Sprintf(" · %d×%d %s", e.outW, e.outH, e.profile)
}

// smallSource is the advice when Veyra gives a smaller picture than chosen:
// the guest then stretches it and every block of the encoder grows with it.
func (e encoderInfo) smallSource(height int) string {
	if e.camH == 0 || e.camH >= height-8 {
		return ""
	}
	return fmt.Sprintf("Veyra отдаёт картинку %d×%d — меньше выбранных %dp, и у друга она растягивается. Разверните окно Veyra и выберите в ней качество потока 1080p.", e.camW, e.camH, height)
}

// Recheck resolution once the dwell time expires even if the encoder has
// already reached its bitrate ceiling (or floor). Only climb on a clean link.
func (t *tierControl) adapt(n *netControl, sample netSample, now time.Time) (bool, bool) {
	changed := n.feedback(sample, now)
	if n.feeling {
		return changed, false // 13.3: a few seconds; a smaller picture would last half a minute
	}
	if sample.heal > 0 && t.worth(n.rate) < t.current().floor {
		// 16.2: a stall that has just begun or passed. A smaller picture
		// starts the encoder again, twice about a second without a frame.
		return changed, false
	}
	if t.worth(n.rate) >= t.current().floor && (!changed && n.good < n.climbAfter(sample) || sample.loss > sample.calm() || sample.jitter >= jitterQuiet || sample.rtt > n.base+max(queueMargin, n.base/2)) {
		return changed, false
	}
	return changed, t.step(n.rate, now)
}
