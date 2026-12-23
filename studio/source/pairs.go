// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"
)

// 14.1: friends see each other. Two friends share a key, and from it both get
// the same topic on the public servers (meet.go). While Together is open each
// says there now and then what it does: it is here, it calls («Позвать»), it
// wants to play («Подключиться»), it plays. A newcomer asks and is answered at
// once, so a call shows up within a second and disappears when it is taken
// back. Until 14.0 a PC knocked every five seconds on two rooms of every
// friend at the PeerJS server instead (friendcall.go).
//
// The DHT carries calls only: whoever calls writes a note there, the others
// look every half a minute.

type pairBoard struct {
	inst  string // this program, this run
	mu    sync.Mutex
	pairs map[string]*pair
	mine  map[string]string // friend key → host or want
	n     uint64
	poke  chan struct{}

	own     string      // 14.2: our friend code: a word of ours from another process is not the friend's
	resting string      // 14.2: "bell" in VTBell.exe (bell.go), said in place of "here"
	silent  atomic.Bool // 14.2: leave without "bye"
}

type pair struct {
	key, friend string
	topic       *meetTopic
	servers     []*mqttBroker
	stop        []func()
	sent        time.Time // the last word
	said        string
	asked       bool // the first word asks for an answer
	greeted     int  // servers that had our first word

	theirs string // "", here, bell, host, want, play
	seen   time.Time
	from   string
	n      uint64
	way    string // "dht" when only the DHT brought it

	reader dhtReader
	look   time.Time // next look into the DHT
	wrote  time.Time // our last note there
	note   string
	busy   bool
}

type pairWord struct {
	Inst string `json:"i"`
	N    uint64 `json:"n"`
	St   string `json:"st"` // here, bell, host, want, play, bye
	Ask  bool   `json:"q,omitempty"`
	Ver  string `json:"v,omitempty"`
	Own  string `json:"o,omitempty"` // whose word it is (ownMark)
}

var ( // shorter in tests
	pairTick  = 500 * time.Millisecond
	pairCalls = 12 * time.Second // a call is repeated this often
	pairHere  = 60 * time.Second
	pairFresh = 40 * time.Second // a call not repeated for this long is over
	pairNote  = 40 * time.Second // the same in the DHT
	pairLook  = 30 * time.Second
	pairStale = 100 * time.Second
)

const pairMax = 24

func newPairBoard() *pairBoard {
	return &pairBoard{inst: randomHex(6), pairs: map[string]*pair{}, mine: map[string]string{}, poke: make(chan struct{}, 1)}
}

// mark tells our own words from the friend's: both PCs share one key, and
// Veyra and the bell are two programs of one person. The caller holds b.mu.
func (b *pairBoard) mark(p *pair) string {
	if b.own == "" {
		return ""
	}
	m := hmac.New(sha256.New, []byte(p.key))
	m.Write([]byte("vt-own:" + b.own))
	return hex.EncodeToString(m.Sum(nil)[:6])
}

func pairTopic(key string) *meetTopic {
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte("vt-friend-pair"))
	return topicOf("pair-" + hex.EncodeToString(m.Sum(nil)))
}

// set says to a friend that we call; the returned function takes it back.
func (b *pairBoard) set(key, state string) (unset func()) {
	b.mu.Lock()
	b.mine[key] = state
	b.mu.Unlock()
	b.now()
	return func() {
		b.mu.Lock()
		if b.mine[key] == state {
			delete(b.mine, key)
		}
		b.mu.Unlock()
		b.now()
	}
}

func (b *pairBoard) now() {
	select {
	case b.poke <- struct{}{}:
	default:
	}
}

// met: the friend was heard here, so it has 14.1 or newer.
func (b *pairBoard) met(key string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	p := b.pairs[key]
	return p != nil && p.theirs != "" && time.Since(p.seen) < pairStale
}

// here lists the friends that are there now: friend id → here, bell, host, want, play.
func (b *pairBoard) here() map[string]string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := map[string]string{}
	for _, p := range b.pairs {
		if p.theirs != "" && time.Since(p.seen) < pairStale {
			out[p.friend] = p.theirs
		}
	}
	return out
}

func (b *pairBoard) run(ctx context.Context, h *callHub) {
	defer guard("friend-board")
	t := time.NewTicker(pairTick)
	defer t.Stop()
	defer b.leave()
	for {
		b.turn(ctx, h)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-b.poke:
		}
	}
}

func (b *pairBoard) turn(ctx context.Context, h *callHub) {
	busy := h.busyFn()
	list, code := h.callableCode(pairMax)
	b.mu.Lock()
	b.own = code
	want := map[string]bool{}
	for _, f := range list {
		want[f.Key] = true
		if p := b.pairs[f.Key]; p == nil {
			b.join(h, f)
		} else {
			p.friend = f.ID
		}
	}
	var stops []func()
	for k, p := range b.pairs {
		if !want[k] {
			stops = append(stops, p.stop...)
			delete(b.pairs, k)
		}
	}
	b.mu.Unlock()
	for _, s := range stops {
		s()
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	for _, p := range b.pairs {
		st := b.mine[p.key]
		calls := st != ""
		if !calls {
			if st = "here"; busy {
				st = "play"
			} else if b.resting != "" {
				st = b.resting
			}
		}
		// A server that joined later hears the first word too.
		up := 0
		for _, m := range p.servers {
			if m.hears(p.topic.name) {
				up++
			}
		}
		every := pairHere
		if calls {
			every = pairCalls
		}
		if up > p.greeted {
			p.asked = true
		}
		if up > 0 && (st != p.said || p.asked || now.Sub(p.sent) > every) {
			b.say(p, st, p.asked)
		}
		p.greeted = up
		b.dht(ctx, h, p, st, calls, busy)
		if p.theirs != "" && p.theirs != "here" && p.theirs != "bell" && p.theirs != "play" {
			fresh := pairFresh
			if p.way == "dht" {
				fresh = pairLook + pairNote + 15*time.Second
			}
			if now.Sub(p.seen) > fresh {
				p.theirs = ""
			} else if !busy {
				go h.called(p.friend, p.theirs) // keeps the call on the screen
			}
		}
	}
}

// join listens to a friend. The caller holds b.mu.
func (b *pairBoard) join(h *callHub, f friendEntry) {
	p := &pair{key: f.Key, friend: f.ID, topic: pairTopic(f.Key), servers: *meetServers.Load(), look: time.Now().Add(3*time.Second + rand.N(5*time.Second))}
	p.reader = dhtReader{pub: p.topic.sign.Public().(ed25519.PublicKey)}
	b.pairs[f.Key] = p
	for _, m := range p.servers {
		p.stop = append(p.stop, m.listen(p.topic.name, func(box []byte) { b.heard(h, p, box, "mqtt") }))
	}
}

func (b *pairBoard) say(p *pair, st string, ask bool) {
	b.n++
	p.sent, p.said, p.asked = time.Now(), st, false
	raw, _ := json.Marshal(pairWord{Inst: b.inst, N: b.n, St: st, Ask: ask, Ver: togetherVersion, Own: b.mark(p)})
	box := p.topic.seal(raw)
	go func() {
		defer guard("friend-word")
		for _, m := range p.servers {
			m.publish(p.topic.name, box)
		}
	}()
}

func (b *pairBoard) heard(h *callHub, p *pair, box []byte, way string) {
	raw, err := p.topic.open(box)
	var w pairWord
	if err != nil || json.Unmarshal(raw, &w) != nil || w.Inst == b.inst || w.Inst == "" {
		return
	}
	b.mu.Lock()
	if b.pairs[p.key] != p || w.Own != "" && w.Own == b.mark(p) || w.Inst == p.from && w.N <= p.n {
		b.mu.Unlock()
		return // a repeat: every server brings a copy
	}
	if w.St == "bye" && p.from != "" && w.Inst != p.from {
		b.mu.Unlock()
		return // 14.2: Veyra closed, but his bell has spoken already
	}
	p.from, p.n, p.seen, p.way = w.Inst, w.N, time.Now(), way
	was := p.theirs
	switch w.St {
	case "host", "want", "here", "bell", "play":
		p.theirs = w.St
	default:
		p.theirs = ""
	}
	theirs, friend := p.theirs, p.friend
	if w.Ask && way == "mqtt" && p.said != "" {
		b.say(p, p.said, false)
	}
	b.mu.Unlock()
	switch {
	case theirs == "host" || theirs == "want":
		if !h.busyFn() {
			h.called(friend, theirs)
		}
	case was == "host" || was == "want":
		h.mu.Lock()
		delete(h.calls, friend)
		h.mu.Unlock()
	}
	if theirs != "host" && theirs != "want" {
		h.mu.Lock() // the next call is news again
		delete(h.seen, "host"+friend)
		delete(h.seen, "want"+friend)
		h.mu.Unlock()
	}
}

// dht writes our call as a note and looks for theirs. The caller holds b.mu.
func (b *pairBoard) dht(ctx context.Context, h *callHub, p *pair, st string, calls, busy bool) {
	now := time.Now()
	write := calls && (p.note != st || now.Sub(p.wrote) > pairNote) || !calls && p.note != "" && p.note != "here"
	read := !busy && now.After(p.look)
	if p.busy || !write && !read || meetNoDHT.Load() {
		return
	}
	p.busy = true
	b.n++
	n, own := b.n, b.mark(p)
	if !calls {
		st = "here"
	}
	go func() {
		defer guard("friend-dht")
		done := func() {
			b.mu.Lock()
			p.busy = false
			b.mu.Unlock()
		}
		defer done()
		d := openDHT()
		if d == nil {
			return
		}
		ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		if write {
			raw, _ := json.Marshal(pairWord{Inst: b.inst, N: n, St: st, Ver: togetherVersion, Own: own})
			err := dhtWrite(ctx, d, p.topic, p.topic.seal(raw))
			b.mu.Lock()
			if p.wrote = time.Now(); err == nil {
				p.note = st
			} else {
				p.wrote = p.wrote.Add(5*time.Second - pairNote)
			}
			b.mu.Unlock()
			return
		}
		p.reader.d = d // only one of these runs at a time
		if box := p.reader.read(ctx); box != nil {
			b.heard(h, p, box, "dht")
		}
		b.mu.Lock()
		p.look = time.Now().Add(pairLook + rand.N(pairLook/6+1))
		b.mu.Unlock()
	}()
}

// leave says goodbye when Together closes.
func (b *pairBoard) leave() {
	b.mu.Lock()
	pairs := b.pairs
	b.pairs = map[string]*pair{}
	for _, p := range pairs {
		if p.said != "" && !b.silent.Load() {
			b.say(p, "bye", false)
		}
	}
	b.mu.Unlock()
	time.AfterFunc(time.Second, func() {
		for _, p := range pairs {
			for _, s := range p.stop {
				s()
			}
		}
	})
}
