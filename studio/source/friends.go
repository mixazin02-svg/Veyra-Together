// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Friends (10.7): add a friend once, then connect without a code.
//
// During a verified session one side offers friendship over the session
// channel ({"friend":{"op":"offer","key":…,"name":…}}), the other accepts
// ({"op":"accept"}). Both keep the 32-byte key in friends-v10.json. Later
// one of them presses "Показать" (the native owner opens the room derived
// from the key) and the other "Подключиться" (the native guest dials that
// room); both prove the key with the resume proof, so there is no code to
// send and no check number to compare. Whoever presses first waits.

const friendWait = 5 * time.Minute // the guest keeps trying this long
const friendHold = 10 * time.Minute

type friendEntry struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Key   string `json:"key,omitempty"`
	Added int64  `json:"added"`
	Last  int64  `json:"last"`
	// 11.0: on Windows the key is kept sealed by DPAPI for this Windows user
	// (friends_windows.go); a plain key from 10.7 is sealed on the next load.
	Sealed  string        `json:"sealed,omitempty"`
	Fav     bool          `json:"fav,omitempty"`     // 11.0: favourites come first
	Blocked bool          `json:"blocked,omitempty"` // 11.0: no room for or with them
	Count   int           `json:"count,omitempty"`   // 11.0: sessions together
	History []friendVisit `json:"history,omitempty"` // 11.0: the last games
	Total   int64         `json:"total,omitempty"`   // 18.0: seconds of all the games together
	Ver     string        `json:"ver,omitempty"`     // 13.4: their Together, as last seen (precheck.go)
}

// friendVisit is one session with a friend: when and who shared.
type friendVisit struct {
	At   int64  `json:"at"`
	Role string `json:"role"`           // owner: we shared; guest: we watched
	Sec  int    `json:"sec,omitempty"`  // 17.0: how long the game was
	Ping int    `json:"ping,omitempty"` // 18.0: ms, the average of the game
}

const friendHistory = 60 // 18.0: a week on the start page; ten before

type friendFile struct {
	Me      string        `json:"me"`
	Code    string        `json:"code,omitempty"` // 11.3: the friend code of this install (friendcall.go)
	Friends []friendEntry `json:"friends"`
}

type friendView struct {
	ID      string        `json:"id"`
	Name    string        `json:"name"`
	Last    int64         `json:"last"`
	Fav     bool          `json:"fav"`
	Blocked bool          `json:"blocked"`
	Count   int           `json:"count"`
	History []friendVisit `json:"history"`
	Total   int64         `json:"total"` // 18.0: seconds together
	Ver     string        `json:"ver"`   // 13.4
	Old     bool          `json:"old"`   // 13.4: older than this PC's
	Art     string        `json:"art"`   // 18.0: the colours of the last game: file:///….jpg (cover.go)
}

type friendOffer struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

type friendHub struct {
	mu       sync.Mutex
	incoming *friendOffer // the other side offered friendship
	outgoing string       // the key we offered
	note     string
	send     func(any) // the live session that delivers friend messages
	gen      uint64
}

var friends = &friendHub{}

// friendsDir is replaced by tests.
var friendsDir = func() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "VeyraTogether"), nil
}

var friendFileLock sync.Mutex

func loadFriends() friendFile {
	var f friendFile
	dir, err := friendsDir()
	if err != nil {
		return f
	}
	data, err := os.ReadFile(filepath.Join(dir, "friends-v10.json"))
	if err == nil {
		json.Unmarshal(data, &f)
	}
	plain := false
	ok := f.Friends[:0]
	for _, x := range f.Friends {
		if x.Sealed != "" {
			x.Key, _ = openKey(x.Sealed) // another Windows user or PC: the key is gone
		} else if x.Key != "" {
			plain = true
		}
		if validKey(x.Key) && x.ID != "" {
			ok = append(ok, x)
		}
	}
	f.Friends = ok
	if plain && keySealing {
		saveFriends(f) // 11.0: seal the plain keys of 10.7
	}
	return f
}

func saveFriends(f friendFile) error {
	dir, err := friendsDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	out := f
	out.Friends = make([]friendEntry, len(f.Friends))
	for i, x := range f.Friends {
		x.Sealed = ""
		if s, ok := sealKey(x.Key); ok {
			x.Key, x.Sealed = "", s
		}
		out.Friends[i] = x
	}
	data, _ := json.MarshalIndent(out, "", " ")
	tmp, err := os.CreateTemp(dir, ".friends-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), filepath.Join(dir, "friends-v10.json"))
	}
	return err
}

func validKey(k string) bool {
	if len(k) != 64 {
		return false
	}
	_, err := hex.DecodeString(k)
	return err == nil
}

// cleanName keeps a short printable name.
func cleanName(s string) string {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, s))
	for utf8.RuneCountInString(s) > 32 {
		_, n := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-n]
	}
	return s
}

func myName(f friendFile) string {
	if f.Me != "" {
		return f.Me
	}
	if n := cleanName(os.Getenv("USERNAME")); n != "" {
		return n
	}
	if n := cleanName(os.Getenv("USER")); n != "" {
		return n
	}
	return "Друг"
}

// friendRoom is the PeerJS room both sides derive from the key.
func friendRoom(key string) string {
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte("vt-friend-room"))
	return "f" + hex.EncodeToString(m.Sum(nil))[:24]
}

func findFriend(id string) (friendEntry, bool) {
	friendFileLock.Lock()
	defer friendFileLock.Unlock()
	for _, x := range loadFriends().Friends {
		if x.ID == id {
			return x, true
		}
	}
	return friendEntry{}, false
}

// touchFriend notes when the friend was last seen and keeps the session in
// the history; role is "owner" when we shared, "guest" when we watched.
func touchFriend(key, role string) {
	friendFileLock.Lock()
	defer friendFileLock.Unlock()
	f := loadFriends()
	for i := range f.Friends {
		if x := &f.Friends[i]; x.Key == key {
			x.Last = time.Now().Unix()
			x.Count++
			x.History = append(x.History, friendVisit{At: x.Last, Role: role})
			if len(x.History) > friendHistory {
				x.History = x.History[len(x.History)-friendHistory:]
			}
			saveFriends(f)
			return
		}
	}
}

// playedWith (17.0) writes down how long the game was that has just ended. Two
// who became friends during it have no visit yet: that game is their first.
// 18.0: and the ping of it, for the start page.
func playedWith(key, role string, since time.Time, seconds, ping int) {
	friendFileLock.Lock()
	defer friendFileLock.Unlock()
	f := loadFriends()
	for i := range f.Friends {
		x := &f.Friends[i]
		if x.Key != key {
			continue
		}
		x.Total = together(*x) + int64(seconds)
		if n := len(x.History); n > 0 && x.History[n-1].At >= since.Unix()-1 {
			x.History[n-1].Sec, x.History[n-1].Ping = seconds, ping
		} else {
			x.Count++
			x.History = append(x.History, friendVisit{At: since.Unix(), Role: role, Sec: seconds, Ping: ping})
			x.History = x.History[max(0, len(x.History)-friendHistory):]
		}
		x.Last = time.Now().Unix()
		saveFriends(f)
		return
	}
}

// together (18.0) is how many seconds the two have played. Before 18.0 only the
// last ten games were kept: what they say is the start.
func together(x friendEntry) int64 {
	if x.Total > 0 {
		return x.Total
	}
	var sum int64
	for _, v := range x.History {
		sum += int64(v.Sec)
	}
	return sum
}

// friendIDOf finds the friend of a key, "" when there is none.
func friendIDOf(key string) string {
	if key == "" {
		return ""
	}
	friendFileLock.Lock()
	defer friendFileLock.Unlock()
	for _, x := range loadFriends().Friends {
		if x.Key == key {
			return x.ID
		}
	}
	return ""
}

func addFriend(key, name string) error {
	friendFileLock.Lock()
	defer friendFileLock.Unlock()
	f := loadFriends()
	name = cleanName(name)
	if name == "" {
		name = "Друг"
	}
	now := time.Now().Unix()
	for i := range f.Friends {
		if f.Friends[i].Key == key {
			f.Friends[i].Name, f.Friends[i].Last = name, now
			return saveFriends(f)
		}
	}
	if len(f.Friends) >= 50 {
		return os.ErrInvalid
	}
	f.Friends = append(f.Friends, friendEntry{ID: randomHex(6), Name: name, Key: key, Added: now, Last: now})
	return saveFriends(f)
}

// attach is called by a session that became ready; detach when it ends.
func (h *friendHub) attach(send func(any)) uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.gen++
	h.send, h.incoming, h.outgoing, h.note = send, nil, "", ""
	return h.gen
}

func (h *friendHub) detach(gen uint64) {
	h.mu.Lock()
	if h.gen == gen {
		h.send, h.incoming, h.outgoing = nil, nil, ""
	}
	h.mu.Unlock()
}

// message handles {"friend":…} from the other PC.
func (h *friendHub) message(raw json.RawMessage) {
	var m struct {
		Op   string `json:"op"`
		Key  string `json:"key"`
		Name string `json:"name"`
	}
	if json.Unmarshal(raw, &m) != nil || !validKey(m.Key) {
		return
	}
	name := cleanName(m.Name)
	if name == "" {
		name = "Друг"
	}
	h.mu.Lock()
	switch m.Op {
	case "offer":
		h.incoming = &friendOffer{Key: m.Key, Name: name}
		h.note = ""
	case "accept":
		if h.outgoing == m.Key {
			h.outgoing = ""
			h.mu.Unlock()
			err := addFriend(m.Key, name)
			go covers.known(m.Key)
			h.mu.Lock()
			h.note = "«" + name + "» теперь в друзьях."
			if err != nil {
				h.note = "Не удалось сохранить друга: " + err.Error()
			}
		}
	case "decline":
		if h.outgoing == m.Key {
			h.outgoing, h.note = "", "«"+name+"» не принял дружбу."
		}
	}
	h.mu.Unlock()
}

type friendCommand struct {
	Op   string `json:"op"`
	ID   string `json:"id"`
	Name string `json:"name"`
	On   *bool  `json:"on"`
	Code string `json:"code"` // 11.3: a friend's code for friend-add
	Lang string `json:"lang"` // 11.7: "en" or "ru", for the Windows notifications
}

// command serves the "friends…" ops for Qt.
func (h *friendHub) command(raw []byte) []byte {
	var c friendCommand
	json.Unmarshal(raw, &c)
	switch c.Op {
	case "friends":
		if c.Lang != "" {
			notifyEnglish.Store(c.Lang == "en")
		}
		friendCalls.start() // 11.3: the screens are open, knock on the friends' rooms
	case "friend-add":
		friendCalls.request(c.Code)
	case "friend-request":
		friendCalls.answer(c.ID, c.On != nil && *c.On)
	case "friend-hide":
		friendCalls.hide(c.ID)
	case "friend-name":
		friendFileLock.Lock()
		f := loadFriends()
		f.Me = cleanName(c.Name)
		saveFriends(f)
		friendFileLock.Unlock()
	case "friend-fav", "friend-block":
		// 11.0: favourites first; a blocked friend gets no room either way
		friendFileLock.Lock()
		f := loadFriends()
		for i := range f.Friends {
			if f.Friends[i].ID == c.ID && c.On != nil {
				if c.Op == "friend-fav" {
					f.Friends[i].Fav = *c.On
				} else {
					f.Friends[i].Blocked = *c.On
				}
			}
		}
		saveFriends(f)
		friendFileLock.Unlock()
	case "friend-remove":
		friendFileLock.Lock()
		f := loadFriends()
		out := f.Friends[:0]
		for _, x := range f.Friends {
			if x.ID != c.ID {
				out = append(out, x)
			}
		}
		f.Friends = out
		saveFriends(f)
		friendFileLock.Unlock()
		dropCover(c.ID)
	case "friend-offer":
		friendFileLock.Lock()
		me := myName(loadFriends())
		friendFileLock.Unlock()
		h.mu.Lock()
		if h.send != nil {
			if h.incoming != nil {
				// both pressed: accepting theirs is enough
				h.mu.Unlock()
				return h.command([]byte(`{"op":"friend-accept","on":true}`))
			}
			h.outgoing = randomHex(32)
			h.send(map[string]any{"friend": map[string]string{"op": "offer", "key": h.outgoing, "name": me}})
			h.note = "Предложение отправлено. Ждём, когда друг примет."
		} else {
			h.note = "Добавить в друзья можно во время сеанса."
		}
		h.mu.Unlock()
	case "friend-accept":
		h.mu.Lock()
		in, send := h.incoming, h.send
		h.incoming = nil
		h.mu.Unlock()
		if in != nil && send != nil {
			friendFileLock.Lock()
			me := myName(loadFriends())
			friendFileLock.Unlock()
			if c.On != nil && !*c.On {
				send(map[string]any{"friend": map[string]string{"op": "decline", "key": in.Key, "name": me}})
				break
			}
			err := addFriend(in.Key, in.Name)
			go covers.known(in.Key)
			send(map[string]any{"friend": map[string]string{"op": "accept", "key": in.Key, "name": me}})
			h.mu.Lock()
			h.note = "«" + in.Name + "» теперь в друзьях."
			if err != nil {
				h.note = "Не удалось сохранить друга: " + err.Error()
			}
			h.mu.Unlock()
		}
	}
	return h.state()
}

func (h *friendHub) state() []byte {
	friendFileLock.Lock()
	f := loadFriends()
	if f.Code == "" {
		f.Code = newFriendCode()
		saveFriends(f)
	}
	friendFileLock.Unlock()
	list := make([]friendView, 0, len(f.Friends))
	art := coverList()
	for _, x := range f.Friends {
		h := x.History
		if h == nil {
			h = []friendVisit{}
		}
		list = append(list, friendView{ID: x.ID, Name: x.Name, Last: x.Last, Fav: x.Fav, Blocked: x.Blocked, Count: x.Count, History: h, Total: together(x), Ver: x.Ver, Old: x.Ver != "" && newerVersion(togetherVersion, x.Ver), Art: art[x.ID]})
	}
	// favourites, then the friends seen most recently; blocked ones last
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.Blocked != b.Blocked {
			return !a.Blocked
		}
		if a.Fav != b.Fav {
			return a.Fav
		}
		return a.Last > b.Last
	})
	h.mu.Lock()
	defer h.mu.Unlock()
	st := map[string]any{"me": myName(f), "list": list, "live": h.send != nil, "sent": h.outgoing != "", "note": h.note}
	if h.incoming != nil {
		st["incoming"] = h.incoming.Name
	}
	for k, v := range friendCalls.view(f.Friends, f.Code) {
		st[k] = v
	}
	out, _ := json.Marshal(st)
	return out
}

// friendKey is the key two PCs start with when they are friends, "" for a game
// by a code: its secret belongs to that session only.
func friendKey(name, secret string) string {
	if name == "" {
		return ""
	}
	return secret
}
