// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// The tests never touch the public servers: TestLiveMeeting does, and only
// when asked to (.github/workflows/live-check.yml).
func init() {
	meetServers.Store(&[]*mqttBroker{})
	meetNoDHT.Store(true)
	mqttLinger = 300 * time.Millisecond
}

func dialPeerJS(ctx context.Context, id string) (*peerJS, error) {
	return dialPeerAt(ctx, id, peerJSBase())
}

// testBroker is an MQTT 3.1.1 server for QoS 0, over TCP or WebSocket.
type testBroker struct {
	mu     sync.Mutex
	subs   map[*bufio.Writer]map[string]bool
	conns  map[net.Conn]bool
	frozen map[*bufio.Writer]bool // takes everything and says nothing more
	drop   int                    // loses that many of the next messages
	seen   []string
	l      net.Listener
}

func newTestBroker(t *testing.T) *testBroker {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	b := &testBroker{subs: map[*bufio.Writer]map[string]bool{}, conns: map[net.Conn]bool{}, l: l}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go b.serve(c, c)
		}
	}()
	t.Cleanup(func() { l.Close(); b.kick() })
	return b
}

func (b *testBroker) kick() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for c := range b.conns {
		c.Close()
	}
}

// freeze stops the connections of now, as a provider does; new ones work.
func (b *testBroker) freeze() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.frozen = map[*bufio.Writer]bool{}
	for w := range b.subs {
		b.frozen[w] = true
	}
}

func (b *testBroker) serve(c net.Conn, rw interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
}) {
	w := bufio.NewWriter(rw)
	b.mu.Lock()
	b.conns[c] = true
	b.mu.Unlock()
	defer func() {
		c.Close()
		b.mu.Lock()
		delete(b.subs, w)
		delete(b.conns, c)
		b.mu.Unlock()
	}()
	r := bufio.NewReader(rw)
	for {
		head, body, err := readMQTT(r)
		if err != nil {
			return
		}
		b.mu.Lock()
		if b.frozen[w] {
			b.mu.Unlock()
			continue
		}
		switch head >> 4 {
		case 1:
			if string(body[2:6]) != "MQTT" || body[6] != 4 {
				b.mu.Unlock()
				return
			}
			b.subs[w] = map[string]bool{}
			w.Write([]byte{0x20, 2, 0, 0})
		case 8:
			n := int(binary.BigEndian.Uint16(body[2:]))
			b.subs[w][string(body[4:4+n])] = true
			w.Write([]byte{0x90, 3, body[0], body[1], 0})
		case 10:
			n := int(binary.BigEndian.Uint16(body[2:]))
			delete(b.subs[w], string(body[4:4+n]))
			w.Write([]byte{0xB0, 2, body[0], body[1]})
		case 12:
			w.Write([]byte{0xD0, 0})
		case 3:
			n := int(binary.BigEndian.Uint16(body))
			topic := string(body[2 : 2+n])
			b.seen = append(b.seen, topic+" "+string(body[2+n:]))
			if b.drop > 0 {
				b.drop--
				break
			}
			for o, list := range b.subs {
				if list[topic] && !b.frozen[o] {
					o.Write(mqttPacket(head, body))
					o.Flush()
				}
			}
		}
		w.Flush()
		b.mu.Unlock()
	}
}

// useBrokers makes the program meet only over these servers.
func useBrokers(t *testing.T, doors ...string) {
	list := []*mqttBroker{}
	for i, d := range doors {
		list = append(list, &mqttBroker{name: fmt.Sprint("test", i+1), doors: strings.Fields(d)})
	}
	meetServers.Store(&list)
	t.Setenv("VT_PEERJS", "ws://127.0.0.1:9/") // nothing there
	t.Cleanup(func() { meetServers.Store(&[]*mqttBroker{}) })
}

func meetTest(t *testing.T, id string) *meetPoint {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	p, err := dialMeeting(ctx, id)
	if err != nil {
		t.Fatal(id, err)
	}
	t.Cleanup(p.close)
	return p
}

func hearTest(t *testing.T, p *meetPoint, d time.Duration) peerMsg {
	t.Helper()
	select {
	case m := <-p.in:
		return m
	case <-time.After(d):
		t.Fatal("nothing came to", p.id)
	}
	return peerMsg{}
}

func quietTest(t *testing.T, p *meetPoint, d time.Duration) {
	t.Helper()
	select {
	case m := <-p.in:
		t.Fatal("unexpected", m.Type, string(m.Payload))
	case <-time.After(d):
	}
}

func TestMeetSeal(t *testing.T) {
	a, b := topicOf("vc10-123456"), topicOf("vc10-123457")
	if a.name == b.name || strings.Contains(a.name, "123456") {
		t.Fatal("names", a.name, b.name)
	}
	plain := []byte(strings.Repeat(`a=candidate:1 1 udp 2130706431 192.168.0.5 50000 typ host`, 20))
	box := a.seal(plain)
	if len(box) > len(plain)/2 || strings.Contains(string(box), "candidate") {
		t.Fatal("not packed", len(box), len(plain))
	}
	if got, err := a.open(box); err != nil || string(got) != string(plain) {
		t.Fatal("open", err)
	}
	if _, err := b.open(box); err == nil {
		t.Fatal("opened with another code")
	}
	box[30] ^= 1
	if _, err := a.open(box); err == nil {
		t.Fatal("a changed message was taken")
	}
	// A bomb of zeros must not fill the memory.
	if _, err := a.open(a.seal(make([]byte, meetPlainMax+1))); err == nil {
		t.Fatal("too long")
	}
}

// Two PCs meet over MQTT; what the server loses comes again, nothing twice.
func TestMeetMQTT(t *testing.T) {
	one, two := newTestBroker(t), newTestBroker(t)
	useBrokers(t, "tcp://"+one.l.Addr().String(), "tcp://"+two.l.Addr().String())
	room, guest := meetTest(t, "vc10-482716"), meetTest(t, "vcg10-"+randomUUID())
	waitFor(t, "both servers", 5*time.Second, func() bool { return room.mqttUp() == 2 && guest.mqttUp() == 2 })
	if w := room.ways(); w != "test1, test2" {
		t.Fatal(w)
	}
	one.mu.Lock()
	one.drop = 1
	one.mu.Unlock()
	two.mu.Lock()
	two.drop = 1
	two.mu.Unlock()
	guest.send(peerMsg{Type: "OFFER", Dst: room.id, Payload: json.RawMessage(`{"label":"vc10","connectionId":"dc_1"}`)})
	m := hearTest(t, room, 4*time.Second)
	if m.Type != "OFFER" || m.Src != guest.id || !strings.Contains(string(m.Payload), "dc_1") {
		t.Fatal(m)
	}
	room.send(peerMsg{Type: "ANSWER", Dst: m.Src, Payload: json.RawMessage(`{"connectionId":"dc_1"}`)})
	if m := hearTest(t, guest, 4*time.Second); m.Type != "ANSWER" || m.Src != room.id {
		t.Fatal(m)
	}
	quietTest(t, room, 1500*time.Millisecond)
	quietTest(t, guest, 100*time.Millisecond)
	guest.mu.Lock()
	left := len(guest.out)
	guest.mu.Unlock()
	if left != 0 {
		t.Fatal("still sending", left)
	}
	for _, b := range []*testBroker{one, two} {
		b.mu.Lock()
		for _, s := range b.seen {
			if strings.Contains(s, "482716") || strings.Contains(s, "OFFER") || strings.Contains(s, "dc_1") {
				t.Fatal("the server can read it")
			}
		}
		b.mu.Unlock()
	}
}

// A room that is not there is reported as PeerJS reports it.
func TestMeetNobody(t *testing.T) {
	b := newTestBroker(t)
	useBrokers(t, "tcp://"+b.l.Addr().String())
	defer func(d time.Duration) { meetReply = d }(meetReply)
	meetReply = 700 * time.Millisecond
	guest := meetTest(t, "vcg10-"+randomUUID())
	guest.send(peerMsg{Type: "OFFER", Dst: "vc10-000001", Payload: json.RawMessage(`{}`)})
	guest.send(peerMsg{Type: "CANDIDATE", Dst: "vc10-000001", Payload: json.RawMessage(`{}`)})
	if m := hearTest(t, guest, 3*time.Second); m.Type != "EXPIRE" || m.Src != "vc10-000001" {
		t.Fatal(m)
	}
	quietTest(t, guest, 500*time.Millisecond)
}

// A provider freezes the connection: it looks open and nothing passes. The
// point notices, opens another one and the message arrives.
func TestMeetFrozen(t *testing.T) {
	b := newTestBroker(t)
	useBrokers(t, "tcp://"+b.l.Addr().String())
	room, guest := meetTest(t, "vc10-f"+randomHex(8)), meetTest(t, "vcg10-"+randomUUID())
	time.Sleep(1600 * time.Millisecond) // the server was silent for a while
	b.freeze()
	guest.send(peerMsg{Type: "OFFER", Dst: room.id, Payload: json.RawMessage(`{"n":1}`)})
	hearTest(t, room, 14*time.Second)
	// The server throws everyone out: both come back by themselves.
	b.kick()
	room.send(peerMsg{Type: "ANSWER", Dst: guest.id, Payload: json.RawMessage(`{"n":2}`)})
	hearTest(t, guest, 9*time.Second)
}

// Every way is gone for good: the point ends, so the screens can say so.
func TestMeetLost(t *testing.T) {
	b := newTestBroker(t)
	useBrokers(t, "tcp://"+b.l.Addr().String())
	defer func(d time.Duration) { meetLost = d }(meetLost)
	meetLost = 800 * time.Millisecond
	p := meetTest(t, "vc10-f"+randomHex(8))
	b.l.Close()
	b.kick()
	select {
	case <-p.done:
	case <-time.After(6 * time.Second):
		t.Fatal("still waiting")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := dialMeeting(ctx, "x"); err == nil {
		t.Fatal("met nowhere")
	}
}

// WebSocket is the first door; when it is shut the next one opens.
func TestMeetDoors(t *testing.T) {
	b := newTestBroker(t)
	up := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }, Subprotocols: []string{"mqtt"}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := up.Upgrade(w, r, nil)
		if err != nil || c.Subprotocol() != "mqtt" {
			return
		}
		b.serve(c.NetConn(), &wsStream{ws: c})
	}))
	defer srv.Close()
	ws := "ws" + strings.TrimPrefix(srv.URL, "http") + "/mqtt"
	useBrokers(t, ws+" tcp://127.0.0.1:9", "ws://127.0.0.1:9/mqtt tcp://"+b.l.Addr().String())
	room, guest := meetTest(t, "vc10-f"+randomHex(8)), meetTest(t, "vcg10-"+randomUUID())
	waitFor(t, "both", 6*time.Second, func() bool { return room.mqttUp() == 2 && guest.mqttUp() == 2 })
	guest.send(peerMsg{Type: "OFFER", Dst: room.id, Payload: json.RawMessage(`{"n":1}`)})
	hearTest(t, room, 3*time.Second)
	if _, door, _, _ := (*meetServers.Load())[1].state(); !strings.HasPrefix(door, "tcp://") {
		t.Fatal(door)
	}
	list := tryWays(context.Background(), true)
	if len(list) != 3 || list[0].OK || !list[1].OK || !list[2].OK {
		t.Fatal(waysLine(list))
	}
	if v := meetVerdict(list); v.State != "ok" || v.Text != "Друзья вас найдут." {
		t.Fatal(v)
	}
	if v := meetVerdict(list[:1]); v.State != "warn" || v.Note != "0/1" {
		t.Fatal(v)
	}
}

// useDHT lets the points use the DHT of newDHTNet, looking often.
func useDHT(t *testing.T) {
	quick, slow := dhtQuick, dhtSlow
	dhtQuick = time.Second
	meetNoDHT.Store(false)
	t.Cleanup(func() {
		meetNoDHT.Store(true)
		dhtQuick, dhtSlow = quick, slow
		sharedDHTLock.Lock()
		if sharedDHT != nil {
			sharedDHT.close()
			sharedDHT = nil
		}
		sharedDHTLock.Unlock()
	})
}

// Without any server the DHT brings the two together.
func TestMeetDHT(t *testing.T) {
	newDHTNet(t, 80, 10, 10)
	useBrokers(t) // none
	useDHT(t)
	seed, _ := newDHT()
	defer seed.close()
	seed.find(context.Background(), topicOf("warm").sign.Public().(ed25519Public), "")
	id := "vc10-f" + randomHex(8)
	// A leftover of the last game must not count as a call.
	old := peerMsg{Type: "OFFER", Payload: json.RawMessage(`{"old":true}`)}
	raw, _ := json.Marshal([]meetFrame{{ID: "aa", Src: "vcg10-old", Type: old.Type, Load: old.Payload}})
	if err := dhtWriteAt(seed, topicOf(id), topicOf(id).seal(raw), time.Now().Add(-10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	room, guest := meetTest(t, id), meetTest(t, "vcg10-"+randomUUID())
	if w := room.ways(); w != "DHT" {
		t.Fatal(w)
	}
	quietTest(t, room, 2*time.Second)
	start := time.Now()
	long := strings.Repeat(randomHex(16), 60) // four notes at most
	guest.send(peerMsg{Type: "OFFER", Dst: room.id, Payload: json.RawMessage(`{"n":"` + long + `"}`)})
	guest.send(peerMsg{Type: "CANDIDATE", Dst: room.id, Payload: json.RawMessage(`{"n":2}`)})
	if m := hearTest(t, room, 15*time.Second); m.Type != "OFFER" || !strings.Contains(string(m.Payload), long) {
		t.Fatal(m)
	}
	if m := hearTest(t, room, 5*time.Second); m.Type != "CANDIDATE" {
		t.Fatal(m)
	}
	room.send(peerMsg{Type: "ANSWER", Dst: guest.id, Payload: json.RawMessage(`{"n":3}`)})
	if m := hearTest(t, guest, 15*time.Second); m.Type != "ANSWER" {
		t.Fatal(m)
	}
	t.Logf("met over the DHT in %v", time.Since(start).Round(10*time.Millisecond))
	quietTest(t, room, 3*time.Second)
	waitFor(t, "confirmed", 10*time.Second, func() bool { guest.mu.Lock(); defer guest.mu.Unlock(); return len(guest.out) == 0 })
}

// TestLiveMeeting meets over the real public servers and the real DHT.
func TestLiveMeeting(t *testing.T) {
	if os.Getenv("VT_LIVE") == "" {
		t.Skip("VT_LIVE is not set")
	}
	none := []*mqttBroker{}
	meetServers.Store(&publicBrokers)
	meetNoDHT.Store(false)
	defer func() { meetServers.Store(&none); meetNoDHT.Store(true) }()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	// Every door of every server by itself, for the list in mqttpool.go.
	var doors sync.WaitGroup
	for _, b := range append(publicBrokers[:len(publicBrokers):len(publicBrokers)],
		&mqttBroker{name: "Eclipse", doors: []string{"wss://mqtt.eclipseprojects.io/mqtt", "tls://mqtt.eclipseprojects.io:8883", "tcp://mqtt.eclipseprojects.io:1883"}},
		&mqttBroker{name: "other", doors: []string{"wss://test.mosquitto.org:8081", "wss://broker.hivemq.com:8884", "wss://mqtt-dashboard.com:8884/mqtt", "tls://broker.mqttdashboard.com:8883"}}) {
		for _, d := range b.doors {
			doors.Add(1)
			go func() {
				defer doors.Done()
				start := time.Now()
				dctx, stop := context.WithTimeout(ctx, 12*time.Second)
				defer stop()
				rw, who, err := openMQTT(dctx, d)
				if err == nil {
					var c *mqttConn
					if c, err = newMQTT(dctx, rw, who, func(string, []byte) {}, func(uint16, bool) {}); err == nil {
						c.close()
					}
				}
				t.Logf("door %-9s %-45s %5d ms %v", b.name, d[:strings.Index(d, ":")]+d[strings.LastIndex(d, "@")+1:], time.Since(start).Milliseconds(), err)
			}()
		}
	}
	doors.Wait()
	ctx, cancel = context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	good := 0
	for _, w := range tryWays(ctx, true) {
		t.Logf("%-10s ok=%v %v %s %s", w.Name, w.OK, w.Took.Round(time.Millisecond), w.How, w.Err)
		if w.OK {
			good++
		}
	}
	if good < 3 {
		t.Fatal("too few ways work from here")
	}
	bad := 0
	defer func() {
		if bad > 1 {
			t.Error("more than one server is out of order")
		}
	}()
	meet := func(name string) {
		t.Run(name, func(t *testing.T) {
			c, stop := context.WithTimeout(context.Background(), 13*time.Second)
			room, err := dialMeeting(c, "vc10-f"+randomHex(12))
			stop()
			if err != nil {
				bad++
				t.Skip(err)
			}
			t.Cleanup(room.close)
			guest := meetTest(t, "vcg10-"+randomUUID())
			t.Log("room: ", room.ways(), "| guest:", guest.ways())
			start := time.Now()
			sdp := strings.Repeat("a=candidate:1 1 udp 2130706431 192.168.0.5 50000 typ host "+randomHex(8), 12)
			guest.send(peerMsg{Type: "OFFER", Dst: room.id, Payload: json.RawMessage(`{"n":"` + sdp + `"}`)})
			hearTest(t, room, 25*time.Second)
			room.send(peerMsg{Type: "ANSWER", Dst: guest.id, Payload: json.RawMessage(`{"n":"` + sdp + `x"}`)})
			hearTest(t, guest, 25*time.Second)
			t.Logf("met in %v", time.Since(start).Round(10*time.Millisecond))
		})
	}
	t.Setenv("VT_PEERJS", "ws://127.0.0.1:9/")
	meetNoDHT.Store(true)
	for _, b := range publicBrokers {
		meetServers.Store(&[]*mqttBroker{b})
		meet(b.name)
	}
	meetNoDHT.Store(false)
	meetServers.Store(&none)
	meet("DHT")
	meetServers.Store(&publicBrokers)
	meet("all")
}
