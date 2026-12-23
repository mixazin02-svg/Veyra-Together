// SPDX-License-Identifier: GPL-3.0-only
package main

import "testing"

func TestAskKeys(t *testing.T) {
	old := hostNative
	defer func() { hostNative = old }()
	o, s := askOwner(t, true)
	b := current
	o.cmds = make(chan func(*ownerSession), 8)
	hostNative = o
	run := func() int {
		n := len(o.cmds)
		for range n {
			(<-o.cmds)(s)
		}
		return n
	}
	var k handKeys
	k.poll(true, false)
	k.poll(true, false) // held
	if run() != 1 || !s.armed || b.background {
		t.Fatal("Ctrl+Alt+F11 hands over once; Veyra is in front")
	}
	k.poll(false, false)
	k.poll(true, false)
	if run() != 1 || s.armed {
		t.Fatal("and takes back")
	}
	focus = false
	defer func() { focus = true }()
	k.poll(false, false)
	k.poll(true, false)
	if run(); !s.armed || !b.background {
		t.Fatal("from another window the friend may play at once")
	}
	s.arm(false)
	k.poll(false, true)
	if run() != 1 || s.armed {
		t.Fatal("F4 without a question does nothing")
	}
	ownerGets(s, `{"ask":"control"}`)
	k.poll(false, false)
	k.poll(false, true)
	if run(); !s.armed {
		t.Fatal("F4 answers yes")
	}
}
