// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/binary"
	"sync/atomic"
	"time"
)

type meterKey struct{}
type soundMeter struct {
	peak     atomic.Int32
	last     atomic.Int64
	heard    atomic.Int64
	attempts atomic.Int32
}

func (m *soundMeter) sample(pcm []byte, now time.Time) {
	if len(pcm) < 2 {
		return
	}
	var peak int32
	for i := 0; i+1 < len(pcm); i += 2 {
		a := int32(int16(binary.LittleEndian.Uint16(pcm[i:])))
		if a < 0 {
			a = -a
		}
		if a > peak {
			peak = a
		}
	}
	m.last.Store(now.UnixMilli())
	if peak > 64 {
		m.heard.Store(now.UnixMilli())
	}
	for p := m.peak.Load(); p < peak && !m.peak.CompareAndSwap(p, peak); p = m.peak.Load() {
	}
}
func (m *soundMeter) read(now time.Time) (string, int32) {
	level := (m.peak.Swap(0)*100 + 32767) / 32768
	if now.UnixMilli()-m.last.Load() > 2500 {
		return "waiting", 0
	}
	if now.UnixMilli()-m.heard.Load() > 1800 {
		return "silent", 0
	}
	return "signal", level
}
