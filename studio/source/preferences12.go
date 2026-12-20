// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Immutable snapshots keep the 1 kHz sender independent of filesystem latency.
type padTuning struct {
	Stick     int     `json:"stick"`
	Trigger   int     `json:"trigger"`
	Vibration int     `json:"vibration"`
	Map       [16]int `json:"map"`
}

func neutralTuning() padTuning {
	p := padTuning{Stick: 10, Vibration: 100}
	for i := range p.Map {
		p.Map[i] = i
	}
	return p
}
func (p padTuning) valid() bool {
	if p.Stick < 0 || p.Stick > 30 || p.Trigger < 0 || p.Trigger > 30 || p.Vibration < 0 || p.Vibration > 100 {
		return false
	}
	var seen uint32
	for i, v := range p.Map {
		if v < 0 || v >= 16 || seen&(1<<v) != 0 || ((i == 6 || i == 7) && v != i) {
			return false
		}
		seen |= 1 << v
	}
	return true
}
func (p padTuning) apply(st sdlState) (sdlState, zoneConfig) {
	buttons := st.Buttons
	st.Buttons = 0
	for i, v := range p.Map {
		if buttons&(1<<i) != 0 {
			st.Buttons |= 1 << v
		}
	}
	return st, zoneConfig{stick: float64(p.Stick) / 100, trigger: float64(p.Trigger) / 100, shape: zoneRadialScaled}
}

type studioPrefs struct {
	Pads   map[string]padTuning `json:"pads"`
	Backup string               `json:"backup"`
	Smooth bool                 `json:"smooth"` // 13.0: VTPlay paces frames to the screen
}

var prefs12 atomic.Pointer[studioPrefs]
var prefsLock sync.Mutex

func validServer(s string) bool {
	if s == "" {
		return true
	}
	u, e := url.Parse(s)
	return len(s) <= 240 && e == nil && u.Scheme == "wss" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && !u.ForceQuery
}
func loadStudio() *studioPrefs {
	if p := prefs12.Load(); p != nil {
		return p
	}
	p := &studioPrefs{}
	if dir, e := togetherDir(); e == nil {
		if data, e := os.ReadFile(filepath.Join(dir, "studio12.json")); e == nil && len(data) < 1<<20 {
			if json.Unmarshal(data, p) != nil {
				p = &studioPrefs{}
			}
		}
	}
	if !validServer(p.Backup) {
		p.Backup = ""
	}
	for k, v := range p.Pads {
		if !v.valid() {
			delete(p.Pads, k)
		}
	}
	prefs12.CompareAndSwap(nil, p)
	return prefs12.Load()
}
func (g *nativeGuest) configure(raw []byte) []byte {
	prefsLock.Lock()
	defer prefsLock.Unlock()
	var c struct {
		Op, Backup string
		Slot       uint32
		Smooth     bool
		Tuning     padTuning
	}
	bad := []byte(`{"ok":false}`)
	if json.Unmarshal(raw, &c) != nil {
		return bad
	}
	prev := loadStudio()
	if c.Op == "studio-read" {
		b, _ := json.Marshal(map[string]any{"backup": prev.Backup, "smooth": prev.Smooth})
		return b
	}
	next := &studioPrefs{Backup: prev.Backup, Smooth: prev.Smooth, Pads: map[string]padTuning{}}
	for k, v := range prev.Pads {
		next.Pads[k] = v
	}
	switch c.Op {
	case "server-save":
		s := strings.TrimSpace(c.Backup)
		if !validServer(s) {
			return bad
		}
		next.Backup = s
	case "smooth-save":
		next.Smooth = c.Smooth
	case "pad-tune", "pad-reset":
		g.mu.Lock()
		key := ""
		for _, p := range g.pads {
			if p.Slot == c.Slot {
				key = p.Key
				break
			}
		}
		g.mu.Unlock()
		if key == "" {
			return bad
		}
		if c.Op == "pad-reset" {
			delete(next.Pads, key)
		} else {
			if !c.Tuning.valid() {
				return bad
			}
			next.Pads[key] = c.Tuning
		}
	default:
		return bad
	}
	data, e := json.Marshal(next)
	if e != nil || len(data) >= 1<<20 {
		return bad
	}
	dir, e := togetherDir()
	if e != nil || os.MkdirAll(dir, 0700) != nil {
		return bad
	}
	f, e := os.CreateTemp(dir, "prefs-*.tmp")
	if e != nil {
		return bad
	}
	defer os.Remove(f.Name())
	_, err := f.Write(data)
	if f.Close() != nil || err != nil || os.Rename(f.Name(), filepath.Join(dir, "studio12.json")) != nil {
		return bad
	}
	prefs12.Store(next)
	return []byte(`{"ok":true}`)
}
func padKey(p sdlState, serial string) string {
	return fmt.Sprintf("%04x-%04x-%d-%s-%s", p.VID, p.PID, p.Kind, p.Name, serial)
}
func tuningFor(st sdlState) (padTuning, bool) {
	if st.Key != "" {
		if p, ok := loadStudio().Pads[st.Key]; ok {
			return p, true
		}
	}
	return neutralTuning(), false
}
func backupServer() string {
	if s := loadStudio().Backup; s != "" {
		return strings.TrimRight(s, "/") + "/"
	}
	return ""
}
func dialWithBackup(ctx context.Context, id, primary, backup string) (*peerJS, error) {
	if backup == "" || backup == primary {
		return dialPeerAt(ctx, id, primary)
	}
	first, stop := context.WithTimeout(ctx, 4500*time.Millisecond)
	p, err := dialPeerAt(first, id, primary)
	stop()
	if err == nil || ctx.Err() != nil || err.Error() == "unavailable-id" {
		return p, err
	}
	p, err = dialPeerAt(ctx, id, backup)
	if p != nil {
		p.backup = true
	}
	return p, err
}
