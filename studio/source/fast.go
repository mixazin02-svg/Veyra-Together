package main

import (
	"sync"
	"time"
)

// hostSink carries asynchronous notices from the bridge to the owner's session:
// status changes and rumble. Only the newest value of each kind is kept; nothing blocks the input path.
type hostSink struct {
	mu     sync.Mutex
	status string
	rumble *[4]byte
	wake   chan struct{}
}

func newSink() *hostSink { return &hostSink{wake: make(chan struct{}, 1)} }
func (s *hostSink) poke() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}
func (s *hostSink) state(v string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.status = v
	s.mu.Unlock()
	s.poke()
}
func (s *hostSink) buzz(v [4]byte) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.rumble = &v
	s.mu.Unlock()
	s.poke()
}
func (s *hostSink) take() (status string, rumble *[4]byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	status, rumble = s.status, s.rumble
	s.status, s.rumble = "", nil
	return
}

func (b *bridge) apply(p report) string {
	p[1] &= 0xf3 // no Guide or reserved buttons
	if !b.armed || b.pad == nil || !b.focusOK() {
		b.neutral()
		return "wait"
	}
	if !b.pad.write(p) {
		b.stop()
		return "lost"
	}
	b.active = true
	b.last = time.Now()
	return "ok"
}
