// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"net"
	"net/netip"
	"slices"
	"sync"
	"testing"
	"time"
)

// dhtNet is a small DHT on this PC: every node knows a random part of the
// others, keeps notes as BEP 44 asks and checks tokens, sizes, signatures and
// numbers. silent of the nodes never answer.
type dhtNet struct {
	mu    sync.Mutex
	nodes []*dhtTestNode
	puts  int
}

type dhtTestNode struct {
	net    *dhtNet
	c      *net.UDPConn
	me     dhtNode
	knows  []dhtNode
	notes  map[dhtID]map[string]any
	token  []byte
	silent bool
	old    bool // answers find_node only
}

func newDHTNet(t *testing.T, n, silent, old int) *dhtNet {
	w := &dhtNet{}
	for i := range n {
		c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		x := &dhtTestNode{net: w, c: c, notes: map[dhtID]map[string]any{}, token: make([]byte, 8), silent: i > 0 && i <= silent, old: i > silent && i <= silent+old}
		rand.Read(x.token)
		rand.Read(x.me.id[:])
		x.me.addr = c.LocalAddr().(*net.UDPAddr).AddrPort()
		w.nodes = append(w.nodes, x)
		t.Cleanup(func() { c.Close() })
	}
	all := make([]dhtNode, 0, n)
	for _, x := range w.nodes {
		all = append(all, x.me)
	}
	for _, x := range w.nodes {
		x.knows = slices.Clone(all)
		slices.SortFunc(x.knows, closer(x.me.id))
		near := min(20, n)
		for i := near; i < n; i++ { // its neighbours and some of the rest
			if (int(x.knows[i].id[0])+i)%3 != 0 {
				x.knows[i] = x.knows[i%near]
			}
		}
		go x.run()
	}
	seeds, public := dhtSeeds, dhtPublic
	dhtSeeds = []string{w.nodes[0].me.addr.String()}
	dhtPublic = func(netip.Addr) bool { return true }
	t.Cleanup(func() { dhtSeeds, dhtPublic = seeds, public })
	return w
}

func (x *dhtTestNode) run() {
	buf := make([]byte, 4096)
	for {
		n, from, err := x.c.ReadFromUDPAddrPort(buf)
		if err != nil {
			return
		}
		if x.silent {
			continue
		}
		v, _, err := bdecode(bytes.Clone(buf[:n]), 0)
		m, _ := v.(map[string]any)
		if err != nil {
			continue
		}
		a, _ := m["a"].(map[string]any)
		q, _ := m["q"].([]byte)
		r := map[string]any{"id": x.me.id[:]}
		code := int64(0)
		x.net.mu.Lock()
		target, _ := a["target"].([]byte)
		if len(target) == 20 {
			near := slices.Clone(x.knows)
			slices.SortFunc(near, closer(dhtID(target)))
			near = slices.Compact(near)
			var b []byte
			for _, k := range near[:min(8, len(near))] {
				ip := k.addr.Addr().As4()
				b = binary.BigEndian.AppendUint16(append(append(b, k.id[:]...), ip[:]...), k.addr.Port())
			}
			r["nodes"] = b
		}
		switch {
		case string(q) == "find_node":
		case x.old:
			code = 204
		case string(q) == "get" && len(target) == 20:
			r["token"] = x.token
			for k, v := range x.notes[dhtID(target)] {
				r[k] = v
			}
		case string(q) == "put":
			k, _ := a["k"].([]byte)
			salt, _ := a["salt"].([]byte)
			sig, _ := a["sig"].([]byte)
			seq, _ := a["seq"].(int64)
			raw, _ := a[" v"].([]byte)
			tok, _ := a["token"].([]byte)
			if len(k) != 32 || len(raw) == 0 {
				code = 203
				break
			}
			id := dhtTarget(k, string(salt))
			old, has := x.notes[id]["seq"].(int64)
			switch {
			case !bytes.Equal(tok, x.token):
				code = 203
			case len(raw) > 1000:
				code = 205
			case len(salt) > 64:
				code = 207
			case !ed25519.Verify(k, dhtSigned(string(salt), seq, raw), sig):
				code = 206
			case has && old > seq:
				code = 302
			default:
				x.notes[id] = map[string]any{"k": k, "sig": sig, "seq": seq, "v": a["v"]}
				x.net.puts++
			}
		default:
			code = 204
		}
		x.net.mu.Unlock()
		out := map[string]any{"t": m["t"], "y": "r", "r": r}
		if code != 0 {
			out = map[string]any{"t": m["t"], "y": "e", "e": []any{code, "no"}}
		}
		x.c.WriteToUDPAddrPort(bencode(nil, out), from)
	}
}

func TestBencode(t *testing.T) {
	v := map[string]any{"b": int64(-7), "a": []any{"x", int64(0)}, "v": map[string]any{"z": ""}}
	b := bencode(nil, v)
	if string(b) != "d1:al1:xi0ee1:bi-7e1:vd1:z0:ee" {
		t.Fatal(string(b))
	}
	m, rest, err := bdecode(append(b, 'q'), 0)
	if err != nil || string(rest) != "q" || string(m.(map[string]any)[" v"].([]byte)) != "d1:z0:e" {
		t.Fatal(m, rest, err)
	}
	for _, bad := range []string{"", "i", "ie", "i12", "5:abc", "-1:a", "l", "d", "d1:a", "di1ei2ee", "99999999:a", "x", "llllllllllllllllleeeeeeeeeeeeeeeee"} {
		if _, _, err := bdecode([]byte(bad), 0); err == nil {
			t.Error("accepted", bad)
		}
	}
}

// The worked example of BEP 44: our signature base and target are the ones
// every other client uses.
func TestDHTVectors(t *testing.T) {
	pub, _ := hex.DecodeString("77ff84905a91936367c01360803104f92432fcd904a43511876df5cdf3e7e548")
	for _, c := range []struct{ salt, target, sig string }{
		{"", "4a533d47ec9c7d95b1ad75f576cffc641853b750", "305ac8aeb6c9c151fa120f120ea2cfb923564e11552d06a5d856091e5e853cff1260d3f39e4999684aa92eb73ffd136e6f4f3ecbfda0ce53a1608ecd7ae21f01"},
		{"foobar", "411eba73b6f087ca51a3795d9c8c938d365e32c1", "6834284b6b24c3204eb2fea824d82f88883a3d95e8b4a21b8c0ded553d17d17ddf9a8a7104b1258f30bed3787e6cb896fca78c58f8e03b5f18f14951a87d9a08"},
	} {
		if id := dhtTarget(pub, c.salt); hex.EncodeToString(id[:]) != c.target {
			t.Error("target", c.salt, hex.EncodeToString(id[:]))
		}
		sig, _ := hex.DecodeString(c.sig)
		if !ed25519.Verify(pub, dhtSigned(c.salt, 1, []byte("12:Hello World!")), sig) {
			t.Error("signature", c.salt)
		}
	}
}

func TestDHTNotes(t *testing.T) {
	w := newDHTNet(t, 120, 25, 20)
	a, err := newDHT()
	if err != nil {
		t.Fatal(err)
	}
	defer a.close()
	b, _ := newDHT()
	defer b.close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	key := topicOf("vc10-f0123").sign
	pub := key.Public().(ed25519.PublicKey)
	if _, found, err := b.get(ctx, pub, "0"); found || err != nil {
		t.Fatal("empty", found, err)
	}
	start := time.Now()
	n, seq, err := a.put(ctx, key, "0", bytes.Repeat([]byte("x"), dhtNoteMax))
	if err != nil || n < 6 {
		t.Fatal("put", n, err)
	}
	t.Logf("kept by %d nodes in %v, %d known", n, time.Since(start).Round(time.Millisecond), a.knows())
	start = time.Now()
	got, found, err := b.get(ctx, pub, "0") // remembers who keeps it
	if err != nil || !found || got.seq != seq || len(got.v) != dhtNoteMax {
		t.Fatal("get", found, err, got.seq, seq)
	}
	t.Logf("read in %v", time.Since(start).Round(time.Millisecond))
	// The other side writes over it, with a clock an hour behind: still newer.
	w.mu.Lock()
	for _, x := range w.nodes {
		for id, note := range x.notes {
			far := seq + 3_600_000
			v := bencode(nil, note["v"])
			x.notes[id] = map[string]any{"k": note["k"], "v": note["v"], "seq": far, "sig": ed25519.Sign(key, dhtSigned("0", far, v))}
		}
	}
	w.mu.Unlock()
	if n, s, err := b.put(ctx, key, "0", []byte("short")); err != nil || n < 6 || s != seq+3_600_001 {
		t.Fatal("second writer", n, s, err)
	}
	if got, found, _ := a.get(ctx, pub, "0"); !found || string(got.v) != "short" {
		t.Fatal("after the second writer", found, string(got.v))
	}
	if _, found, _ := a.get(ctx, pub, "1"); found {
		t.Fatal("another salt is another note")
	}
	// A forged note counts for nothing.
	w.mu.Lock()
	for _, x := range w.nodes {
		for id, note := range x.notes {
			x.notes[id] = map[string]any{"k": note["k"], "v": []byte("forged"), "seq": note["seq"].(int64) + 5, "sig": note["sig"]}
		}
	}
	w.mu.Unlock()
	if _, found, _ := a.get(ctx, pub, "0"); found {
		t.Fatal("a forged note was taken")
	}
}

type ed25519Public = ed25519.PublicKey

// dhtWriteAt writes a note that says it was written at another time.
func dhtWriteAt(d *dhtClient, t *meetTopic, box []byte, at time.Time) error {
	pub := t.sign.Public().(ed25519.PublicKey)
	if _, _, err := d.find(context.Background(), pub, "0"); err != nil {
		return err
	}
	data := append([]byte{1, 0, 0, 0, 0}, box...)
	seq := at.UnixMilli()
	s := d.spot(dhtTarget(pub, "0"))
	for _, n := range s.nodes {
		d.ask(context.Background(), n.addr, "put", map[string]any{"k": []byte(pub), "seq": seq, "sig": ed25519.Sign(t.sign, dhtSigned("0", seq, bencode(nil, data))), "token": s.tokens[n.addr], "v": data, "salt": "0"})
	}
	return nil
}
