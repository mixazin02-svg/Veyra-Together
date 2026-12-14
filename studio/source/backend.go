// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"sync"
	"time"
)

// inputBackend is the boundary between the input engine and a console
// transport. The engine has already checked the grant, focus and freshness.
//
// Lifecycle: the transport connects and authorizes itself (Xbox V2: the player
// WebSocket with the per-process key), reports ready(), accepts states through
// write(), reports rumble through bridge.feedback(), and is closed by the
// bridge on revocation, loss or shutdown. A future transport (Input Only,
// another console) implements the same five methods.
type inputBackend interface {
	name() string
	ready() bool
	write(report) bool // queue one state; false when the transport is gone
	neutral()          // drop queued states and release everything now
	close()
}

// Minimum time a press stays visible before its release is delivered. It only
// delays the release of a press shorter than this, never a press or a stick.
const minHold = 8 * time.Millisecond
const maxQueued = 16

type queued struct {
	data []byte // nil releases everything
	at   time.Time
}

// padQueue keeps every button transition in order and coalesces consecutive
// states that differ only in analog values. A neutral state flushes the queue.
type padQueue struct {
	mu    sync.Mutex
	items []queued
	gen   uint64
	wake  chan struct{}
}

func newPadQueue() *padQueue { return &padQueue{wake: make(chan struct{}, 1)} }

func (q *padQueue) signal() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}
func (q *padQueue) push(data []byte, now time.Time) {
	q.mu.Lock()
	defer q.mu.Unlock()
	defer q.signal()
	stats.Lock()
	defer stats.Unlock()
	if data == nil {
		q.items = append(q.items[:0], queued{nil, now})
		q.gen++
		stats.neutral++
		return
	}
	stats.queued++
	if n := len(q.items); n > 0 && q.items[n-1].data != nil && digital(report(q.items[n-1].data)) == digital(report(data)) {
		q.items[n-1] = queued{data, now}
		stats.coalesced++
		return
	}
	if len(q.items) >= maxQueued {
		q.items = q.items[1:]
		q.gen++
		stats.overflow++
	}
	q.items = append(q.items, queued{data, now})
	stats.maxQueue = max(stats.maxQueue, len(q.items))
}
func (q *padQueue) peek() (queued, uint64, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return queued{}, q.gen, false
	}
	return q.items[0], q.gen, true
}

// take removes the head if nothing reordered the queue since peek. A head
// coalesced in the meantime is returned with its newest analog values.
func (q *padQueue) take(gen uint64) (queued, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if gen != q.gen || len(q.items) == 0 {
		return queued{}, false
	}
	item := q.items[0]
	q.items = q.items[1:]
	q.gen++
	return item, true
}

// holdFor returns how long the next state must wait so the previous press is
// visible for at least minHold.
func holdFor(prev []byte, prevAt time.Time, next queued, now time.Time) time.Duration {
	if prev == nil || next.data == nil {
		return 0
	}
	if digital(report(prev))&^digital(report(next.data)) == 0 {
		return 0
	}
	return minHold - now.Sub(prevAt)
}

// drain delivers queued states in order until done is closed or send fails.
func (q *padQueue) drain(done <-chan struct{}, send func([]byte) error) {
	var prev []byte
	var prevAt time.Time
	for {
		item, gen, ok := q.peek()
		if !ok {
			select {
			case <-done:
				return
			case <-q.wake:
			}
			continue
		}
		if wait := holdFor(prev, prevAt, item, time.Now()); wait > 0 {
			stats.Lock()
			stats.held++
			stats.Unlock()
			select {
			case <-done:
				return
			case <-q.wake:
			case <-time.After(wait):
			}
			continue
		}
		if item, ok = q.take(gen); !ok {
			continue
		}
		if send(item.data) != nil {
			return
		}
		now := time.Now()
		stats.Lock()
		stats.delivered++
		stats.queue.add(ms(now.Sub(item.at)))
		stats.Unlock()
		prev, prevAt = item.data, now
	}
}

// xboxV2 drives gamepad 0 of Veyra 2.2.5's Xbox V2 player without changing its protocol:
// one 12-byte binary state per message, an empty message for release.
type xboxV2 struct{ link *player }

func (d *xboxV2) name() string { return "Xbox V2" }
func (d *xboxV2) ready() bool  { return d.link.ready }
func (d *xboxV2) write(p report) bool {
	if !d.link.ready {
		return false
	}
	d.link.queue.push(append([]byte(nil), p[:]...), time.Now())
	return true
}
func (d *xboxV2) neutral() { d.link.queue.push(nil, time.Now()) }
func (d *xboxV2) close()   { d.link.queue.push(nil, time.Now()) }
