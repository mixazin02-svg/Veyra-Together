// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

// 11.3: friends without messages.
//
// Calls. Since 14.1 friends tell each other themselves (pairs.go). Friends up
// to 14.0 are knocked: while Veyra Together is open and no session runs, every
// few seconds on their rooms through the PeerJS server: the room
// a friend opens with «Позвать» (friendRoom) and the room a friend waits in
// after «Подключиться» (wantRoom). A room that is there answers the knock, so
// "«Миша» зовёт играть — Подключиться" or "«Миша» хочет поиграть — Позвать"
// shows up without anyone writing in a chat. The room ids come from the
// friend's key, so only the two friends can knock on them.
//
// Friend codes. Each install has a code (K7QM-4XHT) and, while it is open,
// waits on the inbox derived from it. "Добавить по коду" sends the name and
// an X25519 key share to that inbox; the friend presses «Принять» and answers
// with theirs. Both derive the same 32-byte friend key, as if they had added
// each other during a session. The server relays only the public shares.

const (
	knockMax    = 12 // friends knocked per round: favourites and the most recent first
	requestWait = 2 * time.Minute
	codeAlpha   = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no 0/O, 1/I
)

// shorter in tests
var (
	knockEvery = 5 * time.Second
	callFresh  = 13 * time.Second // a call not answered again for this long is over
)

// knockLabel marks a knock (and its answer) among the room's OFFER messages;
// a room of 11.2 or older ignores the label it does not know.
const knockLabel = "vt-knock"
const requestLabel = "vt-friend"

type knockPayload struct {
	Type         string `json:"type"`
	Label        string `json:"label"`
	ConnectionID string `json:"connectionId"`
	// friend requests
	Name string `json:"name,omitempty"`
	Pub  string `json:"pub,omitempty"`
	OK   bool   `json:"ok,omitempty"`
}

// wantRoom is where a friend waits after «Подключиться» when nobody shares.
func wantRoom(key string) string {
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte("vt-friend-want"))
	return "w" + hex.EncodeToString(m.Sum(nil))[:24]
}

// normCode keeps the letters of a friend code: "k7qm 4xht" → "K7QM4XHT".
func normCode(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(s)) {
		switch {
		case strings.ContainsRune(codeAlpha, r):
			b.WriteRune(r)
		case r == ' ' || r == '-':
		default:
			return "" // 0, O, 1, I or anything else is never part of a code
		}
	}
	return b.String()
}

func newFriendCode() string {
	b := make([]byte, 8)
	rand.Read(b)
	out := make([]byte, 8)
	for i, x := range b {
		out[i] = codeAlpha[int(x)%len(codeAlpha)]
	}
	return string(out)
}

func showCode(c string) string {
	if len(c) != 8 {
		return c
	}
	return c[:4] + "-" + c[4:]
}

// inboxID is the PeerJS id an install with this code waits on.
func inboxID(code string) string {
	h := sha256.Sum256([]byte("vt-inbox:" + code))
	return "vci-" + hex.EncodeToString(h[:12])
}

// sharedFriendKey turns an X25519 exchange into the friend key both keep.
func sharedFriendKey(priv *ecdh.PrivateKey, peerPub string) (string, error) {
	raw, err := hex.DecodeString(peerPub)
	if err != nil {
		return "", err
	}
	pub, err := ecdh.X25519().NewPublicKey(raw)
	if err != nil {
		return "", err
	}
	secret, err := priv.ECDH(pub)
	if err != nil {
		return "", err
	}
	a, b := hex.EncodeToString(priv.PublicKey().Bytes()), peerPub
	if a > b {
		a, b = b, a
	}
	sum := sha256.Sum256([]byte("vt-friend-key:" + hex.EncodeToString(secret) + ":" + a + ":" + b))
	return hex.EncodeToString(sum[:]), nil
}

type friendCall struct {
	Kind string    // host: they share and wait for us; want: they wait for us to share
	Seen time.Time // the last answer to a knock
}

type friendRequest struct {
	Conn string
	Src  string
	Name string
	Pub  string
	At   time.Time
}

type outgoingRequest struct {
	dst, conn, code string
	priv            *ecdh.PrivateKey
	at              time.Time
}

type callHub struct {
	mu        sync.Mutex
	started   bool
	online    bool
	inbox     bool // false when another copy of the app holds our inbox
	pj        *meetPoint
	board     *pairBoard            // 14.1 (pairs.go)
	calls     map[string]friendCall // friend id
	hidden    map[string]time.Time  // friend id → until when its call is not shown
	knocks    map[string]string     // connection id → friend id
	requests  []friendRequest
	out       *outgoingRequest
	note      string
	wants     map[string]context.CancelFunc // friend key → its want room
	alertSeq  int                           // grows with each new call or request, for the taskbar
	seen      map[string]bool               // what alertSeq already counted
	stopLoop  context.CancelFunc
	lastErr   string         // 11.8.1: why the meeting server cannot be reached, for the note
	kick      chan struct{}  // 11.8.1: try the server again now, not after the backoff
	queued    *queuedRequest // 11.9.2: the request waiting for the server, if any
	friendsFn func() (list []friendEntry, me, code string)
	addFn     func(key, name string) error
	busyFn    func() bool
}

var friendCalls = newCallHub()

func newCallHub() *callHub {
	return &callHub{
		board: newPairBoard(),
		calls: map[string]friendCall{}, hidden: map[string]time.Time{}, knocks: map[string]string{},
		wants: map[string]context.CancelFunc{}, seen: map[string]bool{}, kick: make(chan struct{}, 1),
		friendsFn: func() ([]friendEntry, string, string) {
			friendFileLock.Lock()
			defer friendFileLock.Unlock()
			f := loadFriends()
			if f.Code == "" {
				f.Code = newFriendCode()
				saveFriends(f)
			}
			return f.Friends, myName(f), f.Code
		},
		addFn:  addFriend,
		busyFn: sessionBusy,
	}
}

// sessionBusy: a session (or its room) runs, so nobody is knocked.
func sessionBusy() bool {
	idle := func(phase string) bool { return phase == "" || phase == "idle" || phase == "ended" }
	hostNative.mu.Lock()
	o := hostNative.cancel != nil && !idle(hostNative.st.Phase)
	hostNative.mu.Unlock()
	guest.mu.Lock()
	g := !idle(guest.st.Phase)
	guest.mu.Unlock()
	return o || g
}

// start runs the knocker once the screens ask for the friends.
func (h *callHub) start() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.started {
		return
	}
	h.started = true
	ctx, cancel := context.WithCancel(context.Background())
	h.stopLoop = cancel
	go h.loop(ctx)
}

func (h *callHub) stop() {
	h.mu.Lock()
	cancel := h.stopLoop
	h.started, h.stopLoop = false, nil
	for k, c := range h.wants {
		c()
		delete(h.wants, k)
	}
	h.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (h *callHub) loop(ctx context.Context) {
	defer guard("friend-calls")
	backoff := 5 * time.Second
	if h.board.resting == "" {
		h.afterBell() // 14.2: one of the two listens at a time (bell.go)
	}
	go h.board.run(ctx, h) // 14.1: friends with 14.1 (pairs.go)
	for ctx.Err() == nil {
		_, _, code := h.friendsFn()
		pj, err := dialMeeting(ctx, inboxID(code))
		if err != nil {
			if ctx.Err() == nil {
				logEvent("friends: %v", err)
			}
			h.mu.Lock()
			h.lastErr = peerJSReason(err)
			h.mu.Unlock()
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
				backoff = min(backoff*2, time.Minute)
			case <-h.kick: // «Добавить» was pressed: try at once
				backoff = 5 * time.Second
			}
			continue
		}
		backoff = 5 * time.Second
		h.mu.Lock()
		h.pj, h.online, h.inbox, h.lastErr = pj, true, pj.listed(), ""
		h.mu.Unlock()
		h.serve(ctx, pj)
		pj.close()
		h.mu.Lock()
		h.pj, h.online = nil, false
		h.calls = map[string]friendCall{}
		h.mu.Unlock()
	}
}

// serve knocks and reads answers until the meeting point is given up.
func (h *callHub) serve(ctx context.Context, pj *meetPoint) {
	tick := time.NewTicker(knockEvery)
	defer tick.Stop()
	look := time.NewTicker(200 * time.Millisecond)
	defer look.Stop()
	h.knock(pj)
	for {
		select {
		case <-ctx.Done():
			return
		case <-pj.done:
			return
		case <-tick.C:
			h.knock(pj)
		case <-look.C:
			on, in := pj.ready(), pj.listed()
			h.mu.Lock()
			h.online, h.inbox = on, on && in
			h.mu.Unlock()
		case m := <-pj.in:
			h.handle(pj, m)
		}
	}
}

// knock asks each friend's rooms whether someone is there.
// 14.1: only over PeerJS, for friends with Together up to 14.0; the others
// say by themselves when they call (pairs.go).
func (h *callHub) knock(pj *meetPoint) {
	now := time.Now()
	h.mu.Lock()
	for id, c := range h.calls {
		if now.Sub(c.Seen) > callFresh {
			delete(h.calls, id)
		}
	}
	if h.out != nil && now.Sub(h.out.at) > requestWait {
		h.out, h.note = nil, "Друг не ответил на запрос. Попробуйте ещё раз, когда у него будет открыт Veyra Together."
	}
	keep := h.requests[:0]
	for _, r := range h.requests {
		if now.Sub(r.At) < requestWait {
			keep = append(keep, r)
		}
	}
	h.requests = keep
	if len(h.knocks) > 4*knockMax*2 {
		h.knocks = map[string]string{}
	}
	h.mu.Unlock()
	if h.busyFn() {
		h.mu.Lock()
		h.calls = map[string]friendCall{}
		h.mu.Unlock()
		return
	}
	if len(pj.peers()) == 0 {
		return
	}
	for _, f := range h.callable(knockMax) {
		if h.board.met(f.Key) {
			continue // answers on the new ways: no need to knock
		}
		for _, k := range []struct{ kind, room string }{{"host", friendRoom(f.Key)}, {"want", wantRoom(f.Key)}} {
			conn := k.kind + "-" + randomHex(6)
			h.mu.Lock()
			h.knocks[conn] = f.ID
			h.mu.Unlock()
			payload, _ := json.Marshal(knockPayload{Type: "data", Label: knockLabel, ConnectionID: conn})
			pj.sendPeerJS(peerMsg{Type: "OFFER", Dst: "vc10-" + k.room, Payload: payload})
		}
	}
}

// callable lists the friends who may call, favourites and the latest first.
func (h *callHub) callable(most int) []friendEntry {
	list, _ := h.callableCode(most)
	return list
}

// callableCode also gives our own friend code.
func (h *callHub) callableCode(most int) ([]friendEntry, string) {
	list, _, code := h.friendsFn()
	out := make([]friendEntry, 0, len(list))
	for _, f := range list {
		if !f.Blocked && validKey(f.Key) {
			out = append(out, f)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Fav != out[j].Fav {
			return out[i].Fav
		}
		return out[i].Last > out[j].Last
	})
	return out[:min(len(out), most)], code
}

// called notes that a friend shares ("host") or waits for us to ("want").
func (h *callHub) called(id, kind string) {
	h.mu.Lock()
	fresh := false
	if _, was := h.calls[id]; !was && !h.seen[kind+id] {
		h.alertSeq++
		fresh = true
	}
	h.seen[kind+id] = true
	h.calls[id] = friendCall{Kind: kind, Seen: time.Now()}
	h.mu.Unlock()
	if fresh { // 11.7: a Windows notification as well (notify.go)
		name := ""
		list, _, _ := h.friendsFn()
		for _, f := range list {
			if f.ID == id {
				name = f.Name
			}
		}
		n := callNote(kind, name, notifyEnglish.Load())
		n.kind, n.friend = kind, id
		h.notifyFriend(n)
	}
}

func (h *callHub) handle(pj *meetPoint, m peerMsg) {
	var p knockPayload
	if m.Type != "EXPIRE" && json.Unmarshal(m.Payload, &p) != nil {
		return
	}
	switch {
	case m.Type == "ANSWER" && p.Label == knockLabel:
		h.mu.Lock()
		id, ok := h.knocks[p.ConnectionID]
		h.mu.Unlock()
		if ok {
			kind, _, _ := strings.Cut(p.ConnectionID, "-")
			h.called(id, kind)
		}
	case m.Type == "OFFER" && p.Label == knockLabel:
		answerKnock(pj, m) // our inbox is no room; answering does no harm
	case m.Type == "OFFER" && p.Label == requestLabel:
		name := cleanName(p.Name)
		if name == "" {
			name = "Друг"
		}
		if len(p.Pub) != 64 || p.ConnectionID == "" || len(p.ConnectionID) > 64 {
			return
		}
		h.mu.Lock()
		for _, r := range h.requests {
			if r.Conn == p.ConnectionID {
				h.mu.Unlock()
				return
			}
		}
		if len(h.requests) < 5 {
			h.requests = append(h.requests, friendRequest{Conn: p.ConnectionID, Src: m.Src, Name: name, Pub: p.Pub, At: time.Now()})
			h.alertSeq++
			h.mu.Unlock()
			n := requestNote(name, notifyEnglish.Load())
			n.kind = "request"
			h.notifyFriend(n)
			return
		}
		h.mu.Unlock()
	case m.Type == "ANSWER" && p.Label == requestLabel:
		h.mu.Lock()
		out := h.out
		if out == nil || p.ConnectionID != out.conn {
			h.mu.Unlock()
			return
		}
		h.out = nil
		name := cleanName(p.Name)
		if name == "" {
			name = "Друг"
		}
		if !p.OK {
			h.note = "«" + name + "» не принял запрос в друзья."
			h.mu.Unlock()
			return
		}
		h.mu.Unlock()
		key, err := sharedFriendKey(out.priv, p.Pub)
		if err == nil {
			err = h.addFn(key, name)
		}
		h.mu.Lock()
		h.note = "«" + name + "» теперь в друзьях."
		if err != nil {
			h.note = "Не удалось сохранить друга: " + err.Error()
		}
		h.alertSeq++
		h.mu.Unlock()
	case m.Type == "EXPIRE":
		h.mu.Lock()
		if h.out != nil && m.Src == h.out.dst {
			h.out = nil
			h.note = "Друг с этим кодом сейчас не в сети. Попросите его открыть Veyra Together и отправьте запрос ещё раз."
		}
		h.mu.Unlock()
	}
}

// answerKnock tells a knocking friend that this room is here.
func answerKnock(pj *meetPoint, m peerMsg) {
	var p knockPayload
	if json.Unmarshal(m.Payload, &p) != nil || p.Label != knockLabel || p.ConnectionID == "" || len(p.ConnectionID) > 64 || m.Src == "" {
		return
	}
	payload, _ := json.Marshal(knockPayload{Type: "data", Label: knockLabel, ConnectionID: p.ConnectionID})
	pj.sendPeerJS(peerMsg{Type: "ANSWER", Dst: m.Src, Payload: payload})
}

// isKnock: an OFFER on a room that only asks whether someone is there.
func isKnock(m peerMsg) bool {
	var p knockPayload
	return m.Type == "OFFER" && json.Unmarshal(m.Payload, &p) == nil && p.Label == knockLabel
}

// want opens the room that tells the friend we wait for them to share.
func (h *callHub) want(key string) {
	if !validKey(key) {
		return
	}
	h.mu.Lock()
	if c := h.wants[key]; c != nil {
		c()
	}
	ctx, cancel := context.WithTimeout(context.Background(), friendWait)
	h.wants[key] = cancel
	h.mu.Unlock()
	go func() {
		defer guard("friend-want")
		defer cancel()
		defer h.board.set(key, "want")()
		pj, err := dialMeeting(ctx, "vc10-"+wantRoom(key))
		if err != nil {
			logEvent("friends: want room: %v", err)
			return
		}
		defer pj.close()
		for {
			select {
			case <-ctx.Done():
				return
			case <-pj.done:
				return
			case m := <-pj.in:
				if isKnock(m) {
					answerKnock(pj, m)
				}
			}
		}
	}()
}

func (h *callHub) unwant(key string) {
	h.mu.Lock()
	if c := h.wants[key]; c != nil {
		c()
		delete(h.wants, key)
	}
	h.mu.Unlock()
}

func (h *callHub) unwantAll() {
	h.mu.Lock()
	for k, c := range h.wants {
		c()
		delete(h.wants, k)
	}
	h.mu.Unlock()
}

var errNoInbox = errors.New("no server")

// request sends our name and key share to the inbox of a friend code.
func (h *callHub) request(code string) error {
	code = normCode(code)
	_, me, mine := h.friendsFn()
	if len(code) != 8 {
		h.setNote("Код друга — 8 букв и цифр, например K7QM-4XHT.")
		return nil
	}
	if code == mine {
		h.setNote("Это ваш собственный код. Введите код друга.")
		return nil
	}
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	h.mu.Lock()
	pj := h.pj
	if pj == nil {
		// 11.8.1: the app may have opened a moment ago, or the server just
		// dropped us: try again at once and wait a little, off the UI thread.
		h.note = "Подключаемся к серверам встреч…"
		started := h.started
		// 11.9.2: one wait at a time; another «→» meanwhile replaces the
		// code it sends, so the friend gets one request, not one per click.
		waiting := h.queued != nil
		h.queued = &queuedRequest{code: code, me: me, priv: priv}
		h.mu.Unlock()
		if !started {
			h.start()
		}
		select {
		case h.kick <- struct{}{}:
		default:
		}
		if waiting {
			return errNoInbox
		}
		go func() {
			deadline := time.Now().Add(serverWait)
			for time.Now().Before(deadline) {
				time.Sleep(200 * time.Millisecond)
				h.mu.Lock()
				pj, q := h.pj, h.queued
				if pj != nil {
					h.queued = nil
				}
				h.mu.Unlock()
				if pj != nil && q != nil {
					h.sendRequest(pj, q.code, q.me, q.priv)
					return
				}
			}
			h.mu.Lock()
			h.queued = nil
			h.note = noServerNote(h.lastErr)
			h.mu.Unlock()
		}()
		return errNoInbox
	}
	h.queued = nil // a later click wins over a request that still waits
	h.mu.Unlock()
	return h.sendRequest(pj, code, me, priv)
}

var serverWait = 15 * time.Second // how long «Добавить» waits for the meeting server

// queuedRequest is the friend request that waits for the meeting server.
type queuedRequest struct {
	code, me string
	priv     *ecdh.PrivateKey
}

// noServerNote says why the meeting server is out of reach, in words a player can act on.
func noServerNote(reason string) string {
	if reason == "" {
		reason = "сервер не ответил"
	}
	return "Нет связи ни с одним сервером встреч: " + reason + ". Проверьте интернет, VPN или прокси и нажмите ещё раз."
}

func (h *callHub) sendRequest(pj *meetPoint, code, me string, priv *ecdh.PrivateKey) error {
	h.mu.Lock()
	out := &outgoingRequest{dst: inboxID(code), conn: "req-" + randomHex(8), code: code, priv: priv, at: time.Now()}
	h.out = out
	h.note = "Запрос отправлен на код " + showCode(code) + ". Ждём, когда друг нажмёт «Принять»."
	h.mu.Unlock()
	payload, _ := json.Marshal(knockPayload{Type: "data", Label: requestLabel, ConnectionID: out.conn, Name: me, Pub: hex.EncodeToString(priv.PublicKey().Bytes())})
	return pj.send(peerMsg{Type: "OFFER", Dst: out.dst, Payload: payload})
}

// answer accepts or declines a friend request that came to our inbox.
func (h *callHub) answer(conn string, ok bool) {
	h.mu.Lock()
	if h.pj == nil { // 14.1: the request stays until the answer can go out
		h.note = noServerNote(h.lastErr)
		h.mu.Unlock()
		return
	}
	var r *friendRequest
	keep := h.requests[:0]
	for i := range h.requests {
		if h.requests[i].Conn == conn && r == nil {
			x := h.requests[i]
			r = &x
			continue
		}
		keep = append(keep, h.requests[i])
	}
	h.requests = keep
	pj := h.pj
	h.mu.Unlock()
	if r == nil {
		return
	}
	_, me, _ := h.friendsFn()
	reply := knockPayload{Type: "data", Label: requestLabel, ConnectionID: r.Conn, Name: me}
	if ok {
		priv, err := ecdh.X25519().GenerateKey(rand.Reader)
		var key string
		if err == nil {
			key, err = sharedFriendKey(priv, r.Pub)
		}
		if err == nil {
			err = h.addFn(key, r.Name)
		}
		if err != nil {
			h.setNote("Не удалось сохранить друга: " + err.Error())
			ok = false
		} else {
			reply.Pub, reply.OK = hex.EncodeToString(priv.PublicKey().Bytes()), true
			h.setNote("«" + r.Name + "» теперь в друзьях.")
		}
	}
	payload, _ := json.Marshal(reply)
	pj.send(peerMsg{Type: "ANSWER", Dst: r.Src, Payload: payload})
}

func (h *callHub) setNote(s string) {
	h.mu.Lock()
	h.note = s
	h.mu.Unlock()
}

// hide keeps a call off the screen for a while («Позже»).
func (h *callHub) hide(id string) {
	h.mu.Lock()
	h.hidden[id] = time.Now().Add(3 * time.Minute)
	h.mu.Unlock()
}

type callView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type requestView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// view is the calls part of the friends state.
func (h *callHub) view(list []friendEntry, code string) map[string]any {
	names := map[string]string{}
	for _, f := range list {
		if !f.Blocked {
			names[f.ID] = f.Name
		}
	}
	here := h.board.here() // 14.1: who has Together open, and who plays
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	calls := []callView{}
	status := map[string]string{}
	for id, c := range h.calls {
		name, ok := names[id]
		if !ok || now.Sub(c.Seen) > callFresh {
			continue
		}
		status[id] = c.Kind
		if until, hid := h.hidden[id]; hid && now.Before(until) {
			continue
		}
		calls = append(calls, callView{ID: id, Name: name, Kind: c.Kind})
	}
	sort.Slice(calls, func(i, j int) bool { return calls[i].Name < calls[j].Name })
	reqs := []requestView{}
	for _, r := range h.requests {
		reqs = append(reqs, requestView{ID: r.Conn, Name: r.Name})
	}
	return map[string]any{
		"code": showCode(code), "online": h.online, "inbox": h.inbox, "calls": calls, "status": status, "here": here,
		"requests": reqs, "asking": h.out != nil, "callNote": h.note, "alert": h.alertSeq,
	}
}
