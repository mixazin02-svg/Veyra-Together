// SPDX-License-Identifier: GPL-3.0-only
package main

// 13.3: what the network does to the picture, in numbers and in one line of
// words, for F3 and «Диагностика»; and the other PC's version.

import (
	"regexp"
	"time"
)

// lossMeter follows the sequence numbers at the friend: which packets were
// lost on their first way, and what brought them back.
type lossMeter struct {
	on      bool
	top     uint16
	missing map[uint16]lostPacket

	total, lost, resent, rebuilt uint64
}

type lostPacket struct {
	at      time.Time
	rebuilt bool
}

// add takes a packet from the network, or one rebuilt from parity. A packet
// that comes late but sooner than a resend could was only overtaken.
func (m *lossMeter) add(seq uint16, now time.Time, rtt time.Duration, rebuilt bool) {
	if !m.on {
		if !rebuilt {
			m.on, m.top, m.missing = true, seq, map[uint16]lostPacket{}
			m.total++
		}
		return
	}
	d := int16(seq - m.top)
	if d > 1500 || d < -1500 { // the owner's video started again
		m.on = false
		m.add(seq, now, rtt, rebuilt)
		return
	}
	if d > 0 {
		for s := m.top + 1; s != seq; s++ {
			m.missing[s] = lostPacket{at: now}
			m.lost++
		}
		m.total += uint64(d)
		m.top = seq
		if rebuilt {
			m.missing[seq] = lostPacket{now, true}
			m.lost++
			m.rebuilt++
		}
		if len(m.missing) > 1024 {
			for s, p := range m.missing {
				if now.Sub(p.at) > time.Second {
					delete(m.missing, s)
				}
			}
		}
		return
	}
	p, ok := m.missing[seq]
	if !ok {
		return
	}
	if rtt <= 0 {
		rtt = 20 * time.Millisecond
	}
	switch {
	case rebuilt:
		if !p.rebuilt {
			m.missing[seq] = lostPacket{p.at, true}
			m.rebuilt++
		}
		return
	case now.Sub(p.at) < rtt:
		m.lost--
		if p.rebuilt {
			m.rebuilt--
		}
	case !p.rebuilt:
		m.resent++
	}
	delete(m.missing, seq)
}

// netCounts are the running totals the report is made from.
type netCounts struct {
	at                                   time.Time
	total, lost, resent, rebuilt, broken uint64
}

// netReport is the last few seconds of the video's network as the friend
// sees it. The friend also sends it to the owner.
type netReport struct {
	Loss    float64 `json:"loss"`    // % of the packets lost on their first way
	Resent  float64 `json:"resent"`  // of them, a second: came back by a resend
	Rebuilt float64 `json:"rebuilt"` // rebuilt from parity
	Broken  int     `json:"broken"`  // frames given up
	Jitter  float64 `json:"jitter"`  // ms
}

const netReportSpan = 5 // seconds

type netWindow struct{ c []netCounts }

func (w *netWindow) add(c netCounts) netReport {
	w.c = append(w.c, c)
	if len(w.c) > netReportSpan+1 {
		w.c = append(w.c[:0], w.c[1:]...)
	}
	a := w.c[0]
	sec := c.at.Sub(a.at).Seconds()
	if sec <= 0 {
		return netReport{}
	}
	// lost and rebuilt may go back when a packet was only overtaken
	diff := func(x, y uint64) float64 { return max(0, float64(x)-float64(y)) }
	r := netReport{Resent: diff(c.resent, a.resent) / sec, Rebuilt: diff(c.rebuilt, a.rebuilt) / sec, Broken: int(diff(c.broken, a.broken))}
	if n := diff(c.total, a.total); n > 0 {
		r.Loss = min(100, 100*diff(c.lost, a.lost)/n)
	}
	return r
}

// The verdicts. The screens translate whole texts (Shell.qml, trGo).
const (
	netFine        = "Сеть и оба ПК справляются."
	netLossHeals   = "Сеть теряет пакеты, но кадры восстанавливаются."
	netLossHurts   = "Мешает сеть: часть кадров не доходит. Помогут кабель или Wi-Fi 5 ГГц."
	netJitter      = "Мешает сеть: пакеты приходят неровно. Помогут кабель или Wi-Fi 5 ГГц."
	netFar         = "Мешает расстояние: у сети большой пинг, отклик будет запаздывать."
	netNarrow      = "Канал до друга уже выбранного битрейта — программа его снизила."
	netUplink      = "Мешает ваш исходящий канал: пакеты ждут отправки. Выберите битрейт ниже."
	pcDecoder      = "Мешает этот ПК: видеокарта не успевает раскодировать кадры. Попросите картинку поменьше."
	pcFriend       = "Мешает ПК друга: он не успевает раскодировать кадры. Выберите картинку поменьше."
	pcOwnerFew     = "Сеть в порядке, но от владельца приходит мало кадров: занят его ПК или сама игра их не даёт."
	pcOwnFew       = "Veyra на этом ПК отдаёт мало кадров: занята видеокарта или сама игра их не даёт."
	pcScreen       = "Мешает этот ПК: кадры приходят и раскодируются, но на экран попадает только часть. Закройте тяжёлые программы и проверьте частоту экрана."
	pcScreenFriend = "Мешает ПК друга: кадры доходят, но на его экран попадает только часть."
	pcPaused       = "Veyra у владельца меняет режим и пока не отдаёт кадры. Показ продолжится сам."
	pcOwnPaused    = "Veyra пока не отдаёт кадры: меняется режим или остановлен источник. Показ продолжится сам."
	verdictFrames  = 24 // fewer frames a second than this are few at any setting
	verdictRepeats = 3
)

// tooSlow: decoding takes most of the time between two frames.
func (v *viewReport) tooSlow() bool {
	return v != nil && v.DecodeMs > 0 && v.Shown+v.Dropped >= 20 && v.DecodeMs >= 0.85*1000/(v.Shown+v.Dropped)
}

// halfShown (14.1): the frames are decoded, but most of them never reach the
// screen. 60 frames on a 30 Hz television show half of them: not that yet.
func (v *viewReport) halfShown() bool {
	return v != nil && v.Shown+v.Dropped >= verdictFrames && v.Shown < verdictFrames && v.Shown < 0.45*(v.Shown+v.Dropped)
}

// guestVerdict names what holds the friend's picture back now, the worst
// first.
func guestVerdict(n *netReport, v *viewReport, rttMs int, fps float64) string {
	switch {
	case ownerPaused.Load():
		return pcPaused
	case n != nil && n.Broken > 0:
		return netLossHurts
	case v.tooSlow():
		return pcDecoder
	case v.halfShown():
		return pcScreen
	case n != nil && n.Jitter > 25:
		return netJitter
	case fps > 0 && fps < verdictFrames:
		return pcOwnerFew
	case rttMs >= 120:
		return netFar
	case n != nil && n.Loss >= 1:
		return netLossHeals
	}
	return netFine
}

// ownerVerdict is the same from the owner's side. n and v come from the
// friend, n only from 13.3; loss is what the owner sees by itself, in percent.
func ownerVerdict(n *netReport, v *viewReport, x *ownerState, loss, fps float64) string {
	if n != nil {
		loss = n.Loss
	}
	switch {
	case x.Paused:
		return pcOwnPaused
	case x.QueuePeakMs > 60:
		return netUplink
	case n != nil && n.Broken > 0:
		return netLossHurts
	case v.tooSlow():
		return pcFriend
	case v.halfShown():
		return pcScreenFriend
	case x.Auto && x.Target > 0 && x.Limit > 0 && x.Target*10 < x.Limit*7:
		return netNarrow
	case n != nil && n.Jitter > 25:
		return netJitter
	case fps > 0 && fps < verdictFrames:
		return pcOwnFew
	case x.RTT >= 120:
		return netFar
	case loss >= 1:
		return netLossHeals
	}
	return netFine
}

// verdictHold keeps the line from flickering: a new one shows after it held
// for a few seconds, a lost frame at once.
type verdictHold struct {
	shown, next string
	n           int
	logged      time.Time
}

// note writes the verdict with its numbers into the event log, which goes into
// «Отчёт о проблеме»: when it changes, and once a minute.
func (h *verdictHold) note(who, v string, r *netReport, rttMs int, rate, fps float64, now time.Time) string {
	before := h.shown
	if v = h.take(v); v != before || now.Sub(h.logged) >= time.Minute {
		h.logged = now
		if r == nil {
			r = &netReport{}
		}
		logEvent("%s: %s rtt %d ms, %.1f Mbit/s, %.0f fps, lost %.1f%%, resent %.0f/s, rebuilt %.0f/s, frames lost %d, jitter %.0f ms",
			who, v, rttMs, rate, fps, r.Loss, r.Resent, r.Rebuilt, r.Broken, r.Jitter)
	}
	return v
}

func (h *verdictHold) take(v string) string {
	if v != h.next {
		h.next, h.n = v, 0
	}
	h.n++
	switch {
	case v == netBeyond && h.n < verdictRepeats:
		// 16.2: the other PC's word about its router is up to a second behind
		if h.shown == "" || !netHurts(h.shown) {
			h.shown = netLossHurts
		}
	case h.shown == "" || netHurts(v) || v == pcPaused || v == pcOwnPaused || h.n >= verdictRepeats:
		h.shown = v
	}
	return h.shown
}

// ---- the other PC's version ------------------------------------------------------

// Versions travel in "caps" since 13.3. An older Together sends none.
var peerVersionShape = regexp.MustCompile(`^\d{1,3}\.\d{1,3}\.\d{1,3}(-[a-z]{1,8}\.\d{1,3})?$`)

// peerVersion checks what the other PC says about itself. age is "old" or
// "new" compared with this PC, "" when equal.
func peerVersion(said string) (version, age string) {
	if !peerVersionShape.MatchString(said) {
		return "", "old"
	}
	switch {
	case newerVersion(togetherVersion, said):
		return said, "old"
	case newerVersion(said, togetherVersion):
		return said, "new"
	}
	return said, ""
}
