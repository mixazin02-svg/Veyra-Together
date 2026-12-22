// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"crypto/ed25519"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// 14.1: where two PCs find each other. Until now that was one server,
// 0.peerjs.com, and since it turns players in Russia away (HTTP 403) friends,
// calls and short codes were dead there and people pasted invitations of 775
// characters. A meeting point now has several independent ways at once:
//
//   - PeerJS (and the player's own backup server) as before, which is also how
//     Together up to 14.0 is met;
//   - public MQTT servers (mqttpool.go);
//   - notes in the DHT of BitTorrent (dht.go): no server at all, but slow.
//
// Whoever waits listens on all of them, whoever calls sends on all of them,
// so one way that both have is enough. On the new ways a message is repeated
// until the other side confirms it; what nobody confirms in time comes back
// as EXPIRE, the word PeerJS uses.

type meetPoint struct {
	id    string
	topic *meetTopic
	// the MQTT servers this point listens on
	servers []*mqttBroker
	in      chan peerMsg
	done    chan struct{}
	once    sync.Once
	ctx     context.Context
	stop    context.CancelFunc

	mu    sync.Mutex
	pjs   [2]*peerJS // the common PeerJS server and the player's own, nil while not connected
	pjErr [2]error
	alias bool // PeerJS: another program holds this id, we are there under another name
	out   []*meetOut
	seen  map[string]time.Time // what was delivered: the same may come another way
	acks  map[string][]string  // by whom to tell: messages to confirm in the DHT
	quick time.Time            // look into the DHT often until then
	up    time.Time            // when a way last worked
	dirty map[string]time.Time // whose DHT note must be written, since when
	notes map[string]meetNote  // what we last wrote there
	dht   *dhtClient
}

type meetOut struct {
	id, dst string
	plain   json.RawMessage
	first   time.Time
	next    time.Time
	tries   int
	life    time.Duration
	expire  bool // tell the caller when nobody confirms
	peer    bool // PeerJS took it as well; it says so when nobody is there
	done    bool
	gone    int // how many PeerJS servers say that the other side is not there
}

type meetNote struct {
	at  time.Time
	sum string
}

// meetFrame is one message under the seal.
type meetFrame struct {
	ID   string          `json:"i,omitempty"`
	Src  string          `json:"s"`
	Type string          `json:"t,omitempty"`
	Load json.RawMessage `json:"p,omitempty"`
	Acks []string        `json:"a,omitempty"`
}

// Which ways are used; tests switch the public ones off.
var (
	meetLost    = 25 * time.Second // no way worked for this long: the point is given up
	meetReply   = 20 * time.Second // a room that did not confirm by then is not there
	meetRequest = 50 * time.Second // the inbox of a friend code is read slowly in the DHT
	dhtQuick    = 3 * time.Second
	dhtSlow     = 30 * time.Second
	dhtPatience = 1500 * time.Millisecond // what the servers confirm sooner never goes to the DHT
)

// reclaimEvery: how often (ns) a point that sits at PeerJS under another name
// asks for its own (11.10.1).
var reclaimEvery = func() *atomic.Int64 { v := &atomic.Int64{}; v.Store(int64(30 * time.Second)); return v }()

var meetNoDHT atomic.Bool // for tests

var (
	sharedDHTLock sync.Mutex
	sharedDHT     *dhtClient
)

func openDHT() *dhtClient {
	if meetNoDHT.Load() {
		return nil
	}
	sharedDHTLock.Lock()
	defer sharedDHTLock.Unlock()
	if sharedDHT == nil {
		d, err := newDHT()
		if err != nil {
			logEvent("dht: %v", err)
			return nil
		}
		sharedDHT = d
	}
	return sharedDHT
}

var errMeetNowhere = errors.New("no way to meet")

// dialMeeting opens a meeting point and returns when the first way works; the
// others join in when they can. An error names why none does.
func dialMeeting(ctx context.Context, id string) (*meetPoint, error) {
	p := &meetPoint{id: id, in: make(chan peerMsg, 256), done: make(chan struct{}), seen: map[string]time.Time{}, acks: map[string][]string{}, dirty: map[string]time.Time{}, notes: map[string]meetNote{}}
	p.ctx, p.stop = context.WithCancel(context.Background())
	p.topic, p.servers = topicOf(id), *meetServers.Load()
	var stops []func()
	for _, b := range p.servers {
		stops = append(stops, b.listen(p.topic.name, func(box []byte) { p.unseal(box, false) }))
		b.hurry()
	}
	context.AfterFunc(p.ctx, func() {
		for _, s := range stops {
			s()
		}
	})
	p.dht = openDHT()
	p.up = time.Now()
	go p.peerLeg(0, peerJSBase())
	second := backupServer() != "" && backupServer() != peerJSBase()
	if second {
		go p.peerLeg(1, backupServer())
	}
	if p.dht != nil {
		go p.dhtLeg()
	}
	dctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	t := time.NewTicker(50 * time.Millisecond)
	defer t.Stop()
	for {
		if p.ready() {
			go p.run()
			return p, nil
		}
		p.mu.Lock()
		err, err1 := p.pjErr[0], p.pjErr[1]
		p.mu.Unlock()
		if len(p.servers) == 0 && p.dht == nil && err != nil && (err1 != nil || !second || err.Error() == "unavailable-id") {
			p.close()
			return nil, err
		}
		select {
		case <-dctx.Done():
			p.close()
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if err == nil {
				err = context.DeadlineExceeded
			}
			return nil, fmt.Errorf("%w: %w", errMeetNowhere, err)
		case <-t.C:
		}
	}
}

// dialMeetingRetry tries three times with a pause, except when the id is
// taken (the caller picks another one) or the run was cancelled.
func dialMeetingRetry(ctx context.Context, id string, try func(n int)) (*meetPoint, error) {
	var err error
	for n := 1; n <= 3; n++ {
		if try != nil {
			try(n)
		}
		var p *meetPoint
		if p, err = dialMeeting(ctx, id); err == nil {
			return p, nil
		}
		logEvent("meet: try %d: %v", n, err)
		if ctx.Err() != nil || err.Error() == "unavailable-id" || n == 3 {
			break
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(n) * 1500 * time.Millisecond):
		}
	}
	return nil, err
}

// noMeeting says in words a player can act on that no way worked.
func noMeeting(err error) string {
	return "Нет связи ни с одним сервером встреч: " + peerJSReason(err) + ". Проверьте интернет, VPN и прокси."
}

// meetsAnywhere: a Together of this version knows the ways of this file.
func meetsAnywhere(version string) bool {
	return version != "" && !newerVersion("14.1.0-alpha.0", version)
}

// ways names the ways that bring messages to us now.
func (p *meetPoint) ways() string {
	var list []string
	p.mu.Lock()
	if p.pjs[0] != nil {
		list = append(list, "PeerJS")
	}
	if p.pjs[1] != nil {
		list = append(list, "свой сервер")
	}
	p.mu.Unlock()
	for _, b := range p.servers {
		if b.hears(p.topic.name) {
			list = append(list, b.name)
		}
	}
	if p.dht.up() {
		list = append(list, "DHT")
	}
	return strings.Join(list, ", ")
}

// ready: some way brings messages to us.
func (p *meetPoint) ready() bool {
	return len(p.peers()) > 0 || p.mqttUp() > 0 || p.dht.up()
}

// listed: messages for our id reach us.
func (p *meetPoint) listed() bool {
	p.mu.Lock()
	alias := p.alias
	p.mu.Unlock()
	return !alias && len(p.peers()) > 0 || p.mqttUp() > 0 || p.dht.up()
}

func (p *meetPoint) mqttUp() int {
	n := 0
	for _, b := range p.servers {
		if b.hears(p.topic.name) {
			n++
		}
	}
	return n
}

func (p *meetPoint) close() {
	p.once.Do(func() {
		close(p.done)
		p.stop()
		for _, pj := range p.peers() {
			pj.close()
		}
	})
}

func (p *meetPoint) deliver(m peerMsg) {
	select {
	case <-p.done:
	case p.in <- m:
	default:
		logEvent("meet: too many messages, one dropped")
	}
}

// ---- PeerJS -----------------------------------------------------------------------

// peerLeg keeps the connection to a PeerJS server: 0 is the common one, 1 the
// player's own. An inbox whose id another program holds (or the server still
// counts as ours after a restart, 11.10.1) is joined under another name for
// the time being: enough to knock on friends' doors.
func (p *meetPoint) peerLeg(n int, base string) {
	defer guard("meet-peerjs")
	pause := 3 * time.Second
	alias := false
	for p.ctx.Err() == nil {
		id := p.id
		if alias {
			id = "vck-" + randomUUID()
		}
		pj, err := dialPeerAt(p.ctx, id, base)
		if p.ctx.Err() != nil {
			if pj != nil {
				pj.close()
			}
			return
		}
		if err != nil && err.Error() == "unavailable-id" && strings.HasPrefix(p.id, "vci-") && !alias {
			alias = true
			continue
		}
		p.mu.Lock()
		p.pjs[n], p.pjErr[n], p.alias = pj, err, alias
		p.mu.Unlock()
		peerSeen.note(n, err)
		if err != nil {
			var h *peerHTTPError
			if errors.As(err, &h) {
				pause = max(pause, time.Minute) // turned away, not unreachable
			}
			select {
			case <-p.ctx.Done():
				return
			case <-time.After(pause):
				pause = min(pause*2, 5*time.Minute)
			}
			continue
		}
		opened := time.Now()
		p.pump(n, base, pj, alias)
		p.mu.Lock()
		p.pjs[n], p.pjErr[n] = nil, errPeerClosed
		p.mu.Unlock()
		alias = false // ask for the inbox itself again
		wait := pause // it lets us in and throws us out: not too often
		if time.Since(opened) > 10*time.Second {
			pause, wait = 3*time.Second, 300*time.Millisecond
		} else {
			pause = min(pause*2, 5*time.Minute)
		}
		select {
		case <-p.ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

var errPeerClosed = errors.New("connection reset")

// peerSeen remembers how the last try of each PeerJS server went, for the
// check and the report.
var peerSeen peerNews

type peerNews struct {
	mu   sync.Mutex
	at   [2]time.Time
	errs [2]error
}

func (s *peerNews) note(n int, err error) {
	s.mu.Lock()
	news := s.at[n].IsZero() || (err == nil) != (s.errs[n] == nil)
	s.at[n], s.errs[n] = time.Now(), err
	s.mu.Unlock()
	if news && err != nil {
		logEvent("peerjs: %v", err)
	}
}

func (p *meetPoint) pump(n int, base string, pj *peerJS, alias bool) {
	defer func() { pj.close() }()
	var reclaim <-chan time.Time
	if alias {
		reclaim = time.After(time.Duration(reclaimEvery.Load()))
	}
	got := make(chan *peerJS, 1)
	for {
		select {
		case <-p.ctx.Done():
			return
		case <-pj.done:
			for len(pj.in) > 0 {
				p.fromPeerJS(<-pj.in)
			}
			return
		case <-reclaim:
			go func() {
				defer guard("meet-reclaim")
				own, _ := dialPeerAt(p.ctx, p.id, base)
				if p.ctx.Err() != nil && own != nil {
					own.close()
				}
				got <- own
			}()
		case own := <-got:
			if own == nil {
				reclaim = time.After(time.Duration(reclaimEvery.Load()))
				continue
			}
			logEvent("friends: inbox reclaimed")
			p.mu.Lock()
			p.pjs[n], p.alias = own, false
			p.mu.Unlock()
			pj.close()
			pj = own
		case m := <-pj.in:
			p.fromPeerJS(m)
		}
	}
}

// peers lists the PeerJS connections that are open now.
func (p *meetPoint) peers() (list []*peerJS) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, pj := range p.pjs {
		if pj != nil {
			list = append(list, pj)
		}
	}
	return list
}

func (p *meetPoint) fromPeerJS(m peerMsg) {
	m.pj = true
	if m.Type == "EXPIRE" {
		p.mu.Lock()
		others := 0
		for _, pj := range p.pjs {
			if pj != nil {
				others++
			}
		}
		if len(p.servers) > 0 || p.dht != nil {
			others += 2
		}
		waits := false
		for _, o := range p.out {
			if o.dst == m.Src && !o.done && o.expire {
				o.gone++
				waits = waits || o.gone < others
			}
		}
		p.mu.Unlock()
		if waits {
			return // it may still answer elsewhere; run() reports in time
		}
		p.deliver(m)
		return
	}
	if m.Src != "" { // up to 14.0 nobody confirms: an answer does
		p.mu.Lock()
		for _, o := range p.out {
			if o.dst == m.Src && (m.Type == "ANSWER" || m.Type == "CANDIDATE") {
				o.done = true
			}
		}
		p.mu.Unlock()
	}
	if p.repeat(m) {
		return
	}
	p.deliver(m)
}

// repeat: the same message came another way already.
func (p *meetPoint) repeat(m peerMsg) bool {
	var v any
	if isKnock(m) || json.Unmarshal(m.Payload, &v) != nil {
		return false
	}
	same, _ := json.Marshal(v)
	key := m.Type + " " + m.Src + " " + string(same)
	p.mu.Lock()
	defer p.mu.Unlock()
	_, was := p.seen[key]
	p.seen[key] = time.Now()
	return was
}

// ---- sending ----------------------------------------------------------------------

func (p *meetPoint) send(m peerMsg) error {
	select {
	case <-p.done:
		return errPeerClosed
	default:
	}
	now := time.Now()
	o := &meetOut{id: randomHex(6), dst: m.Dst, first: now, next: now, life: 40 * time.Second}
	if m.Type == "OFFER" {
		o.life, o.expire = meetReply, true
		if strings.HasPrefix(m.Dst, "vci-") {
			o.life = meetRequest
		}
	}
	o.plain, _ = json.Marshal(meetFrame{ID: o.id, Src: p.id, Type: m.Type, Load: m.Payload})
	p.mu.Lock()
	if len(p.out) > 200 {
		p.out = p.out[1:]
	}
	p.out = append(p.out, o)
	p.quick = later(p.quick, now.Add(o.life+10*time.Second))
	o.peer = p.pjs[0] != nil || p.pjs[1] != nil
	p.mu.Unlock()
	p.sendPeerJS(m)
	go func() {
		defer guard("meet-send")
		topicOf(o.dst) // a room code takes a moment
		p.mqttOut(o)
	}()
	return nil
}

// sendPeerJS sends the old way only: knocks and their answers.
func (p *meetPoint) sendPeerJS(m peerMsg) {
	for _, pj := range p.peers() {
		if pj.send(m) != nil {
			pj.close()
		}
	}
}

func (p *meetPoint) mqttOut(o *meetOut) {
	if len(p.servers) == 0 {
		return
	}
	t := topicOf(o.dst)
	box := t.seal(o.plain)
	for _, b := range p.servers {
		b.publish(t.name, box)
	}
}

func (p *meetPoint) run() {
	defer guard("meet")
	t := time.NewTicker(150 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-p.done:
			return
		case <-t.C:
		}
		now := time.Now()
		up := p.ready()
		var again []*meetOut
		var gone []string
		p.mu.Lock()
		if up {
			p.up = now
		}
		lost := now.Sub(p.up) > meetLost
		keep := p.out[:0]
		doubt := false
		for _, o := range p.out {
			age := now.Sub(o.first)
			switch {
			case o.done:
				continue
			case age > o.life:
				if o.expire && (!o.peer || o.gone > 0) { // else a Together up to 14.0 has it
					gone = append(gone, o.dst)
				}
				continue
			case now.After(o.next):
				o.tries++
				o.next = now.Add(min(time.Duration(500+o.tries*500)*time.Millisecond, 4*time.Second))
				if o.tries > 1 { // the first went out at once
					again = append(again, o)
				}
				doubt = doubt || o.tries == 3
			}
			keep = append(keep, o)
		}
		for i := len(keep); i < len(p.out); i++ {
			p.out[i] = nil
		}
		p.out = keep
		for k, at := range p.seen {
			if len(p.seen) > 500 || now.Sub(at) > 5*time.Minute {
				delete(p.seen, k)
			}
		}
		p.mu.Unlock()
		for _, o := range again {
			p.mqttOut(o)
		}
		if doubt {
			for _, b := range p.servers {
				b.doubt()
			}
		}
		for i, dst := range gone {
			if i == 0 || gone[i-1] != dst {
				p.deliver(peerMsg{Type: "EXPIRE", Src: dst})
			}
		}
		if lost {
			logEvent("meet: no way left")
			p.close()
			return
		}
	}
}

// ---- receiving --------------------------------------------------------------------

// unseal opens what came for us, confirms it and hands it on once.
func (p *meetPoint) unseal(box []byte, fromDHT bool) {
	plain, err := p.topic.open(box)
	if err != nil {
		return
	}
	var frames []meetFrame
	if len(plain) > 0 && plain[0] == '[' {
		err = json.Unmarshal(plain, &frames)
	} else {
		frames = make([]meetFrame, 1)
		err = json.Unmarshal(plain, &frames[0])
	}
	if err != nil {
		return
	}
	acks := map[string][]string{}
	for _, f := range frames {
		if f.Src == "" || len(f.Src) > 128 || f.Src == p.id {
			continue
		}
		if len(f.Acks) > 0 {
			p.mu.Lock()
			for _, o := range p.out {
				for _, id := range f.Acks {
					if o.id == id && o.dst == f.Src {
						o.done = true
					}
				}
			}
			p.mu.Unlock()
		}
		if f.ID == "" || len(f.ID) > 32 {
			continue
		}
		acks[f.Src] = append(acks[f.Src], f.ID)
		if heardBefore(p.id + " " + f.Src + " " + f.ID) {
			continue
		}
		switch f.Type {
		case "OFFER", "ANSWER", "CANDIDATE":
			if m := (peerMsg{Type: f.Type, Src: f.Src, Dst: p.id, Payload: f.Load}); !p.repeat(m) {
				p.deliver(m)
			}
		}
	}
	for src, ids := range acks {
		if fromDHT {
			p.mu.Lock()
			have := p.acks[src]
			for _, id := range ids {
				if !strings.Contains(strings.Join(have, " "), id) {
					have = append(have, id)
					p.dirty[src] = time.Now()
				}
			}
			p.acks[src] = have[max(0, len(have)-40):]
			p.quick = later(p.quick, time.Now().Add(20*time.Second))
			p.mu.Unlock()
		}
		if len(p.servers) > 0 {
			go func() { // the topic of a room code takes a moment, and we are on the server's thread
				defer guard("meet-ack")
				st := topicOf(src)
				raw, _ := json.Marshal(meetFrame{Src: p.id, Acks: ids})
				box := st.seal(raw)
				for _, b := range p.servers {
					b.publish(st.name, box)
				}
			}()
		}
	}
}

// heard keeps the messages of the last minutes for the whole program: the
// room of two friends opens again under the same id, and the DHT still shows
// the call of the last game.
var (
	heardLock sync.Mutex
	heard     = map[string]time.Time{}
)

func heardBefore(key string) bool {
	heardLock.Lock()
	defer heardLock.Unlock()
	_, was := heard[key]
	heard[key] = time.Now()
	if len(heard) > 1000 {
		for k, at := range heard {
			if time.Since(at) > 15*time.Minute || len(heard) > 4000 {
				delete(heard, k)
			}
		}
	}
	return was
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

// ---- the DHT ----------------------------------------------------------------------

// A mailbox in the DHT is a note under the key of the point it is for; what
// does not fit goes on in notes "1", "2" and "3". A part: how many there are,
// four random bytes all share, its bytes.
const dhtParts = 4

func (p *meetPoint) dhtLeg() {
	defer guard("meet-dht")
	go p.dhtOut()
	reader := dhtReader{d: p.dht, pub: p.topic.sign.Public().(ed25519.PublicKey)}
	for p.ctx.Err() == nil {
		if box := reader.read(p.ctx); box != nil {
			p.unseal(box, true)
		}
		p.mu.Lock()
		quick := time.Now().Before(p.quick) || strings.HasPrefix(p.id, "vc10-")
		p.mu.Unlock()
		pause := dhtSlow
		if quick {
			pause = dhtQuick
		}
		until := time.Now().Add(pause)
		for time.Now().Before(until) && p.ctx.Err() == nil {
			time.Sleep(100 * time.Millisecond)
			p.mu.Lock()
			if !quick && time.Now().Before(p.quick) {
				until = time.Time{}
			}
			p.mu.Unlock()
		}
	}
}

// dhtReader reads one mailbox and tells what is new in it. A note stays in the
// DHT for hours, so what was there when we came counts only if it says that it
// is young; PCs' clocks differ, so a note that changed under our eyes is new
// whatever it says.
type dhtReader struct {
	d      *dhtClient
	pub    ed25519.PublicKey
	seq    int64
	looked bool
	Err    error
}

const dhtYoung = 90 * time.Second

func (r *dhtReader) read(ctx context.Context) []byte {
	n, found, err := r.d.get(ctx, r.pub, "0")
	r.Err = err
	if err != nil {
		return nil
	}
	first := !r.looked
	r.looked = true
	if !found || n.seq == r.seq || len(n.v) < 5 {
		return nil
	}
	if age := time.Since(time.UnixMilli(n.seq)); first && (age > dhtYoung || age < -dhtYoung) {
		r.seq = n.seq
		return nil
	}
	parts := int(n.v[0])
	if parts < 1 || parts > dhtParts {
		r.seq = n.seq
		return nil
	}
	got := make([][]byte, parts)
	got[0] = n.v[5:]
	var wg sync.WaitGroup
	for i := 1; i < parts; i++ {
		wg.Add(1)
		go func() {
			defer guard("dht-part")
			defer wg.Done()
			if m, ok, _ := r.d.get(ctx, r.pub, string(rune('0'+i))); ok && len(m.v) > 5 && string(m.v[1:5]) == string(n.v[1:5]) {
				got[i] = m.v[5:]
			}
		}()
	}
	wg.Wait()
	var box []byte
	for _, g := range got {
		if g == nil {
			return nil // a part is still on its way: look again
		}
		box = append(box, g...)
	}
	r.seq = n.seq
	return box
}

func dhtWrite(ctx context.Context, d *dhtClient, t *meetTopic, box []byte) error {
	n := (len(box) + dhtNoteMax - 6) / (dhtNoteMax - 5)
	if n > dhtParts {
		return errors.New("dht: too long")
	}
	mark := binary.BigEndian.AppendUint32([]byte{byte(n)}, uint32(time.Now().UnixNano()))
	errs := make(chan error, n)
	put := func(i int) {
		part := box[i*(dhtNoteMax-5) : min(len(box), (i+1)*(dhtNoteMax-5))]
		_, _, err := d.put(ctx, t.sign, string(rune('0'+i)), append(append([]byte(nil), mark...), part...))
		errs <- err
	}
	for i := 1; i < n; i++ {
		go put(i)
	}
	var bad error
	for i := 1; i < n; i++ {
		if err := <-errs; err != nil {
			bad = err
		}
	}
	if bad != nil {
		return bad
	}
	put(0) // last: it says that the rest is there
	return <-errs
}

// dhtOut writes to the mailboxes of others what no server confirmed.
func (p *meetPoint) dhtOut() {
	defer guard("meet-dht-out")
	busy := map[string]bool{}
	var mu sync.Mutex
	t := time.NewTicker(200 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-p.ctx.Done():
			return
		case <-t.C:
		}
		now := time.Now()
		patience := dhtPatience
		if p.mqttUp() == 0 {
			patience = 400 * time.Millisecond // let the first candidates join the offer
		}
		boxes := map[string][]json.RawMessage{}
		sums := map[string]string{}
		p.mu.Lock()
		for _, o := range p.out {
			if !o.done && now.Sub(o.first) > patience {
				boxes[o.dst] = append(boxes[o.dst], o.plain)
				sums[o.dst] += o.id
			}
		}
		for dst, at := range p.dirty {
			if now.Sub(at) > 400*time.Millisecond {
				if boxes[dst] == nil {
					boxes[dst] = []json.RawMessage{}
				}
			}
		}
		for dst, list := range boxes {
			if ids := p.acks[dst]; len(ids) > 0 {
				raw, _ := json.Marshal(meetFrame{Src: p.id, Acks: ids})
				boxes[dst] = append(list, raw)
				sums[dst] += "+" + strings.Join(ids, "")
			}
			// Unchanged: written again now and then, for a reader whose clock differs.
			if was := p.notes[dst]; was.sum == sums[dst] && now.Sub(was.at) < 10*time.Second {
				delete(boxes, dst)
			}
		}
		p.mu.Unlock()
		for dst, list := range boxes {
			mu.Lock()
			if busy[dst] || len(list) == 0 {
				mu.Unlock()
				continue
			}
			busy[dst] = true
			mu.Unlock()
			go func() {
				defer guard("meet-dht-put")
				raw, _ := json.Marshal(list)
				topic := topicOf(dst)
				ctx, cancel := context.WithTimeout(p.ctx, 15*time.Second)
				err := dhtWrite(ctx, p.dht, topic, topic.seal(raw))
				cancel()
				p.mu.Lock()
				if err == nil {
					p.notes[dst] = meetNote{time.Now(), sums[dst]}
					delete(p.dirty, dst)
				}
				p.mu.Unlock()
				if err != nil && p.ctx.Err() == nil {
					logEvent("dht: note for a friend: %v", err)
				}
				mu.Lock()
				delete(busy, dst)
				mu.Unlock()
			}()
		}
	}
}
