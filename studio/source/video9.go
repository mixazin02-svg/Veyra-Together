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
	Present95, Dec50, Dec95    float64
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
	bwe               int       // 13.1: the last GCC estimate, Mbit/s
	fastAt            time.Time // 13.1: the last drop between receiver reports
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

func (n *netControl) feedback(s netSample, now time.Time) bool {
	n.note(s, now)
	n.bwe = s.bwe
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
	switch {
	case s.loss >= 5:
		n.bad++
		n.good = 0
	case s.loss <= 1 && n.queued == 0 && s.jitter < jitterQuiet && !squeezed && roomy:
		n.good++
		n.bad = 0
	default:
		n.good = 0
		n.bad = 0
	}
	next := n.rate
	switch {
	case n.bad >= 2:
		next = max(3, n.rate*3/4)
	case squeezed:
		next = max(3, min(n.rate*85/100, s.bwe))
	case n.queued >= 2 || n.queued == 1 && s.rtt > n.base+3*margin:
		next = max(3, n.rate*85/100)
	case n.good >= n.climbAfter():
		next = min(n.limit, n.rate+max(1, n.rate/5))
	}
	if squeezed && next > s.bwe {
		next = max(3, s.bwe) // never above an estimate that is falling
	}
	if next == n.rate {
		return false
	}
	n.rate = next
	n.good, n.bad, n.queued = 0, 0, 0
	return true
}

// fast (13.1): between receiver reports, a sharp fall of the estimate
// (below 70% of the rate) lowers the rate at once, at most once a second,
// instead of waiting up to a second for the next report.
func (n *netControl) fast(bwe int, fell bool, now time.Time) bool {
	if bwe <= 0 || !fell || bwe*10 >= n.rate*7 || now.Sub(n.fastAt) < time.Second {
		return false
	}
	n.fastAt = now
	n.bwe = bwe
	n.rate = max(3, bwe*9/10)
	n.good, n.bad, n.queued = 0, 0, 0
	return true
}

// climbAfter (11.4) is how many quiet reports raise the rate: 15 near the
// limit, 8 while the rate is at three quarters of it or lower, so a short
// loss burst does not leave the picture soft for a minute.
func (n *netControl) climbAfter() int {
	if n.rate*4 <= n.limit*3 {
		return 8
	}
	return 15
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

// step returns true when the tier changed for the given target bitrate.
func (t *tierControl) step(rate int, now time.Time) bool {
	cur := t.tiers[t.at]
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
	if n.rate >= t.current().floor && (!changed && n.good < n.climbAfter() || sample.loss > 1 || sample.jitter >= jitterQuiet || sample.rtt > n.base+max(queueMargin, n.base/2)) {
		return changed, false
	}
	return changed, t.step(n.rate, now)
}
