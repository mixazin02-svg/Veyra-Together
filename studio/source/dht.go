// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha1"
	"encoding/binary"
	"errors"
	"maps"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"sync"
	"time"
)

// 14.1: the meeting place without a server. BitTorrent clients keep a common
// address book (the Mainline DHT, BEP 5); since BEP 44 it also keeps notes of
// up to 1000 bytes, each under a public key whose owner may change it. Two PCs
// that know the same secret have the same key, so one writes and the other
// reads. It goes over UDP and through no single company, and it is slow: a few
// seconds a note. Hence the last resort (meet.go), after the MQTT servers.
//
// This is a reader and writer only: it answers no one and asks not to be
// listed (BEP 43, "ro"), so nobody's downloads go through the player's PC.

// ---- bencode ----------------------------------------------------------------------

var errBencode = errors.New("bencode")

// bencode writes int64, string, []byte, map[string]any and []any.
func bencode(b []byte, v any) []byte {
	switch x := v.(type) {
	case int64:
		b = append(b, 'i')
		b = strconv.AppendInt(b, x, 10)
		return append(b, 'e')
	case []byte:
		b = strconv.AppendInt(b, int64(len(x)), 10)
		return append(append(b, ':'), x...)
	case string:
		b = strconv.AppendInt(b, int64(len(x)), 10)
		return append(append(b, ':'), x...)
	case []any:
		b = append(b, 'l')
		for _, e := range x {
			b = bencode(b, e)
		}
		return append(b, 'e')
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		b = append(b, 'd')
		for _, k := range keys {
			b = bencode(b, k)
			b = bencode(b, x[k])
		}
		return append(b, 'e')
	}
	panic("bencode: type")
}

// bdecode reads one value: strings come as []byte, the rest as above. A map
// also keeps the exact bytes of its "v" (what a signature covers) as " v".
func bdecode(b []byte, depth int) (v any, rest []byte, err error) {
	if len(b) == 0 || depth > 12 {
		return nil, nil, errBencode
	}
	switch c := b[0]; {
	case c == 'i':
		i := bytes.IndexByte(b, 'e')
		if i < 2 || i > 21 {
			return nil, nil, errBencode
		}
		n, e := strconv.ParseInt(string(b[1:i]), 10, 64)
		if e != nil {
			return nil, nil, errBencode
		}
		return n, b[i+1:], nil
	case c >= '0' && c <= '9':
		i := bytes.IndexByte(b, ':')
		if i < 1 || i > 5 {
			return nil, nil, errBencode
		}
		n, e := strconv.Atoi(string(b[:i]))
		if e != nil || n > len(b)-i-1 {
			return nil, nil, errBencode
		}
		return b[i+1 : i+1+n], b[i+1+n:], nil
	case c == 'l':
		list := []any{}
		for b = b[1:]; len(b) > 0 && b[0] != 'e'; {
			var e any
			if e, b, err = bdecode(b, depth+1); err != nil {
				return nil, nil, err
			}
			list = append(list, e)
		}
		if len(b) == 0 {
			return nil, nil, errBencode
		}
		return list, b[1:], nil
	case c == 'd':
		m := map[string]any{}
		for b = b[1:]; len(b) > 0 && b[0] != 'e'; {
			var k, e any
			if k, b, err = bdecode(b, depth+1); err != nil {
				return nil, nil, err
			}
			key, ok := k.([]byte)
			if !ok {
				return nil, nil, errBencode
			}
			before := b
			if e, b, err = bdecode(b, depth+1); err != nil {
				return nil, nil, err
			}
			m[string(key)] = e
			if string(key) == "v" {
				m[" v"] = before[:len(before)-len(b)]
			}
		}
		if len(b) == 0 {
			return nil, nil, errBencode
		}
		return m, b[1:], nil
	}
	return nil, nil, errBencode
}

// ---- the network ------------------------------------------------------------------

type dhtID [20]byte

type dhtNode struct {
	id   dhtID
	addr netip.AddrPort
}

type dhtReply struct {
	from netip.AddrPort
	r    map[string]any // nil: an error or no answer
	code int64          // of an error
}

type dhtClient struct {
	conn *net.UDPConn
	id   dhtID

	mu      sync.Mutex
	pending map[string]dhtAsked
	good    map[netip.AddrPort]dhtGood // who answered lately: the way back in
	spots   map[dhtID]*dhtSpot
}

type dhtAsked struct {
	to netip.AddrPort
	ch chan dhtReply
}
type dhtGood struct {
	id dhtID
	at time.Time
}

// dhtSpot remembers who keeps a note, so the next look asks them at once.
type dhtSpot struct {
	nodes  []dhtNode
	tokens map[netip.AddrPort][]byte
	at     time.Time // of the tokens
	born   time.Time // of the walk that found the nodes: others may be closer by now
}

const (
	dhtKeepers  = 16  // nodes that get a copy: many go away or never kept one
	dhtNoteMax  = 960 // of the 1000 bytes the protocol allows
	dhtAsk      = 1200 * time.Millisecond
	dhtLookup   = 9 * time.Second
	dhtSpotLife = 4 * time.Minute // tokens last five to ten
)

var dhtSeeds = []string{"router.bittorrent.com:6881", "dht.transmissionbt.com:6881", "router.utorrent.com:6881", "dht.libtorrent.org:25401"}

func newDHT() (*dhtClient, error) {
	c, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return nil, err
	}
	c.SetReadBuffer(1 << 20)
	d := &dhtClient{conn: c, pending: map[string]dhtAsked{}, good: map[netip.AddrPort]dhtGood{}, spots: map[dhtID]*dhtSpot{}}
	rand.Read(d.id[:])
	go d.read()
	return d, nil
}

func (d *dhtClient) close() { d.conn.Close() }

func (d *dhtClient) read() {
	defer guard("dht")
	buf := make([]byte, 4096)
	for {
		n, from, err := d.conn.ReadFromUDPAddrPort(buf)
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			time.Sleep(2 * time.Millisecond) // no network: do not spin
			continue                         // Windows reports a closed port over there as our error
		}
		from = netip.AddrPortFrom(from.Addr().Unmap(), from.Port())
		v, _, err := bdecode(bytes.Clone(buf[:n]), 0)
		m, _ := v.(map[string]any)
		if err != nil || m == nil {
			continue
		}
		t, _ := m["t"].([]byte)
		d.mu.Lock()
		q, ok := d.pending[string(t)]
		if ok = ok && q.to == from; ok {
			delete(d.pending, string(t))
		}
		d.mu.Unlock()
		if !ok {
			continue
		}
		rep := dhtReply{from: from}
		if y, _ := m["y"].([]byte); string(y) == "r" {
			rep.r, _ = m["r"].(map[string]any)
			if id, _ := rep.r["id"].([]byte); len(id) == 20 {
				d.mu.Lock()
				if len(d.good) > 400 {
					for a, g := range d.good {
						if len(d.good) > 300 || time.Since(g.at) > 10*time.Minute {
							delete(d.good, a)
						}
						if len(d.good) < 200 {
							break
						}
					}
				}
				d.good[from] = dhtGood{dhtID(id), time.Now()}
				d.mu.Unlock()
			}
		} else if e, _ := m["e"].([]any); len(e) > 0 {
			rep.code, _ = e[0].(int64)
			if rep.code == 0 {
				rep.code = 201
			}
		}
		q.ch <- rep // has room for one
	}
}

// ask sends one question and waits for its answer.
func (d *dhtClient) ask(ctx context.Context, to netip.AddrPort, method string, args map[string]any) dhtReply {
	t := make([]byte, 4)
	rand.Read(t)
	args["id"] = d.id[:]
	q := bencode(nil, map[string]any{"t": t, "y": "q", "q": method, "a": args, "ro": int64(1)})
	ch := make(chan dhtReply, 1)
	d.mu.Lock()
	d.pending[string(t)] = dhtAsked{to, ch}
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		delete(d.pending, string(t))
		d.mu.Unlock()
	}()
	if _, err := d.conn.WriteToUDPAddrPort(q, to); err != nil {
		return dhtReply{from: to}
	}
	wait := time.NewTimer(dhtAsk)
	defer wait.Stop()
	select {
	case r := <-ch:
		return r
	case <-wait.C:
	case <-ctx.Done():
	}
	return dhtReply{from: to}
}

func (d *dhtClient) knows() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	n := 0
	for _, g := range d.good {
		if time.Since(g.at) < 10*time.Minute {
			n++
		}
	}
	return n
}

// up: enough nodes answer to leave notes there.
func (d *dhtClient) up() bool { return d != nil && d.knows() >= 5 }

func (d *dhtClient) seeds(ctx context.Context) []netip.AddrPort {
	var mu sync.Mutex
	var out []netip.AddrPort
	var wg sync.WaitGroup
	for _, s := range dhtSeeds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			host, port, _ := net.SplitHostPort(s)
			p, _ := strconv.Atoi(port)
			ctx, stop := context.WithTimeout(ctx, 3*time.Second)
			defer stop()
			ips, _ := net.DefaultResolver.LookupNetIP(ctx, "ip4", host)
			mu.Lock()
			for _, ip := range ips {
				out = append(out, netip.AddrPortFrom(ip.Unmap(), uint16(p)))
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
	return out
}

// ---- notes (BEP 44) ----------------------------------------------------------------

type dhtNote struct {
	v   []byte
	seq int64
}

func dhtTarget(pub ed25519.PublicKey, salt string) dhtID {
	return sha1.Sum(append(bytes.Clone(pub), salt...))
}

func dhtSigned(salt string, seq int64, v []byte) []byte {
	var b []byte
	if salt != "" {
		b = append(b, "4:salt"...)
		b = bencode(b, salt)
	}
	b = append(b, "3:seqi"...)
	b = strconv.AppendInt(b, seq, 10)
	b = append(b, "e1:v"...)
	return append(b, v...)
}

// note checks what a node says it keeps for us.
func (r dhtReply) note(pub ed25519.PublicKey, salt string) (dhtNote, bool) {
	raw, _ := r.r[" v"].([]byte)
	v, _ := r.r["v"].([]byte)
	sig, _ := r.r["sig"].([]byte)
	seq, ok := r.r["seq"].(int64)
	if v == nil || !ok || len(sig) != ed25519.SignatureSize || !ed25519.Verify(pub, dhtSigned(salt, seq, raw), sig) {
		return dhtNote{}, false
	}
	return dhtNote{v, seq}, true
}

func compactNodes(b []byte) []dhtNode {
	var out []dhtNode
	for ; len(b) >= 26; b = b[26:] {
		a := netip.AddrPortFrom(netip.AddrFrom4([4]byte(b[20:24])), binary.BigEndian.Uint16(b[24:]))
		if a.Port() == 0 || !dhtPublic(a.Addr()) {
			continue
		}
		out = append(out, dhtNode{dhtID(b[:20]), a})
	}
	return out
}

// dhtPublic: only addresses on the Internet are asked. (Replaced in tests.)
var dhtPublic = func(a netip.Addr) bool {
	return a.IsGlobalUnicast() && !a.IsPrivate()
}

func closer(target dhtID) func(a, b dhtNode) int {
	return func(a, b dhtNode) int {
		for i := range target {
			if x, y := a.id[i]^target[i], b.id[i]^target[i]; x != y {
				return cmp.Compare(x, y)
			}
		}
		return 0
	}
}

// find walks towards the target and returns the newest note there. The nodes
// that keep it stay in d.spots with their tokens.
func (d *dhtClient) find(ctx context.Context, pub ed25519.PublicKey, salt string) (best dhtNote, found bool, err error) {
	target := dhtTarget(pub, salt)
	ctx, cancel := context.WithTimeout(ctx, dhtLookup)
	defer cancel()

	const (
		fresh = iota
		asked
		answered // keeps notes, or could
		useless  // silent, or knows only other nodes
	)
	state := map[netip.AddrPort]int{}
	var list []dhtNode
	add := func(n dhtNode) {
		if _, seen := state[n.addr]; !seen && len(state) < 600 {
			state[n.addr] = fresh
			list = append(list, n)
		}
	}
	d.mu.Lock()
	if s := d.spots[target]; s != nil {
		for _, n := range s.nodes {
			add(n)
		}
	}
	var known []dhtNode
	for a, g := range d.good {
		known = append(known, dhtNode{g.id, a})
	}
	d.mu.Unlock()
	slices.SortFunc(known, closer(target))
	for i, n := range known {
		if i < 24 {
			add(n)
		}
	}
	tokens := map[netip.AddrPort][]byte{}
	replies := make(chan dhtReply, 64)
	flying := 0
	// widen asks the nearest nodes for the neighbourhood next to the target, once
	// the walk ended with few that keep notes: everybody there names the same eight.
	rings := 0
	widen := func() {
		bits := 0
		for x := list[min(7, len(list)-1)]; bits < 159 && (x.id[bits/8]^target[bits/8])>>(7-bits%8)&1 == 0; {
			bits++
		}
		next := target
		if bits -= rings; bits >= 0 {
			next[bits/8] ^= 0x80 >> (bits % 8)
		}
		rings++
		n := 0
		for _, x := range list {
			if state[x.addr] == answered && n < 4 {
				n++
				flying++
				go func() {
					defer guard("dht-ask")
					replies <- d.ask(ctx, x.addr, "find_node", map[string]any{"target": next[:]})
				}()
			}
		}
	}
	launch := func(n dhtNode, method string) {
		state[n.addr] = asked
		flying++
		go func() {
			defer guard("dht-ask")
			r := d.ask(ctx, n.addr, method, map[string]any{"target": target[:]})
			if r.code != 0 && method == "get" { // keeps no notes, still knows its neighbours
				r = d.ask(ctx, n.addr, "find_node", map[string]any{"target": target[:]})
			}
			replies <- r
		}()
	}
	seeded := false
	seed := func() {
		seeded = true
		far := target
		far[0] ^= 0x80 // unknown ids count as far away
		for _, a := range d.seeds(ctx) {
			if _, was := state[a]; !was {
				state[a] = fresh
				launch(dhtNode{far, a}, "find_node")
			}
		}
	}
	if len(list) < 8 {
		seed()
	}
	for {
		slices.SortFunc(list, closer(target))
		kept, waiting := 0, 0
		for _, n := range list {
			if kept >= dhtKeepers || flying >= 12 {
				break
			}
			switch state[n.addr] {
			case fresh:
				launch(n, "get")
				waiting++
			case asked:
				waiting++
			case answered:
				kept++
			}
			if kept+waiting >= dhtKeepers+8 {
				break
			}
		}
		if flying == 0 {
			if len(tokens) == 0 && !seeded {
				seed()
				if flying > 0 {
					continue
				}
			}
			if kept > 0 && kept < 8 && rings < 3 {
				widen()
				continue
			}
			break
		}
		if kept >= dhtKeepers && waiting == 0 {
			break // only slow or far ones are still out
		}
		select {
		case <-ctx.Done():
			flying = 0
		case r := <-replies:
			flying--
			if state[r.from] != answered {
				state[r.from] = useless
			}
			if r.r == nil {
				continue
			}
			if b, _ := r.r["nodes"].([]byte); b != nil {
				for i, n := range compactNodes(b) {
					if i < 20 {
						add(n)
					}
				}
			}
			if tok, _ := r.r["token"].([]byte); len(tok) > 0 && len(tok) < 256 {
				state[r.from], tokens[r.from] = answered, tok
			}
			if n, ok := r.note(pub, salt); ok && (!found || n.seq > best.seq) {
				best, found = n, true
			}
			continue
		}
		if ctx.Err() != nil {
			break
		}
	}
	spot := &dhtSpot{tokens: tokens, at: time.Now(), born: time.Now()}
	for _, n := range list {
		if state[n.addr] == answered && len(spot.nodes) < dhtKeepers {
			spot.nodes = append(spot.nodes, n)
		}
	}
	if len(spot.nodes) == 0 {
		return best, found, errDHTNobody
	}
	d.mu.Lock()
	if len(d.spots) > 200 {
		d.spots = map[dhtID]*dhtSpot{}
	}
	d.spots[target] = spot
	d.mu.Unlock()
	return best, found, nil
}

var errDHTNobody = errors.New("dht: nobody answered")

func (d *dhtClient) spot(target dhtID) *dhtSpot {
	d.mu.Lock()
	defer d.mu.Unlock()
	if s := d.spots[target]; s != nil && time.Since(s.at) < dhtSpotLife && time.Since(s.born) < 3*dhtSpotLife && len(s.nodes) >= 4 {
		return s
	}
	return nil
}

// get returns the newest note under a key. Right after a find it asks only
// the nodes that keep it.
func (d *dhtClient) get(ctx context.Context, pub ed25519.PublicKey, salt string) (dhtNote, bool, error) {
	target := dhtTarget(pub, salt)
	s := d.spot(target)
	if s == nil {
		return d.find(ctx, pub, salt)
	}
	replies := make(chan dhtReply, len(s.nodes))
	for _, n := range s.nodes {
		go func() {
			defer guard("dht-get")
			replies <- d.ask(ctx, n.addr, "get", map[string]any{"target": target[:]})
		}()
	}
	var best dhtNote
	found, alive := false, 0
	next := &dhtSpot{nodes: s.nodes, tokens: maps.Clone(s.tokens), at: time.Now(), born: s.born}
	for range s.nodes {
		r := <-replies
		if r.r != nil {
			alive++
		}
		if tok, _ := r.r["token"].([]byte); len(tok) > 0 && len(tok) < 256 {
			next.tokens[r.from] = tok
		}
		if n, ok := r.note(pub, salt); ok && (!found || n.seq > best.seq) {
			best, found = n, true
		}
	}
	d.mu.Lock()
	if alive >= 3 {
		d.spots[target] = next
	} else {
		delete(d.spots, target)
	}
	d.mu.Unlock()
	if alive < 3 && ctx.Err() == nil {
		return d.find(ctx, pub, salt)
	}
	return best, found, nil
}

// put writes a note and returns how many nodes took it and its number.
func (d *dhtClient) put(ctx context.Context, key ed25519.PrivateKey, salt string, data []byte) (int, int64, error) {
	pub := key.Public().(ed25519.PublicKey)
	target := dhtTarget(pub, salt)
	// The number must grow, whoever of the two wrote last and whatever their clocks say.
	last, _, err := d.get(ctx, pub, salt)
	s := d.spot(target)
	if s == nil {
		if err == nil {
			err = errDHTNobody
		}
		return 0, 0, err
	}
	seq := max(time.Now().UnixMilli(), last.seq+1)
	v := bencode(nil, data)
	sig := ed25519.Sign(key, dhtSigned(salt, seq, v))
	replies := make(chan dhtReply, len(s.nodes))
	for _, n := range s.nodes {
		go func() {
			defer guard("dht-put")
			args := map[string]any{"k": []byte(pub), "seq": seq, "sig": sig, "token": s.tokens[n.addr], "v": data}
			if salt != "" {
				args["salt"] = salt
			}
			replies <- d.ask(ctx, n.addr, "put", args)
		}()
	}
	took := 0
	for range s.nodes {
		if r := <-replies; r.r != nil {
			took++
		}
	}
	if took == 0 {
		d.mu.Lock()
		delete(d.spots, target)
		d.mu.Unlock()
		return 0, seq, errDHTNobody
	}
	return took, seq, nil
}
