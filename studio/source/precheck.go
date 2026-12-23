// SPDX-License-Identifier: GPL-3.0-only
package main

// 13.4: the check before a game, by one button. It looks at everything a
// session needs, the way the session itself does it, and says what to fix
// and where, instead of a session that fails for a reason nobody sees.

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/pion/stun/v4"
)

type checkItem struct {
	ID    string `json:"id"`
	State string `json:"state"` // wait, ok, warn, bad
	Text  string `json:"text"`
	Fix   string `json:"fix,omitempty"` // which screen helps (CheckCard.qml)
	Note  string `json:"note,omitempty"`
}

type checkState struct {
	Running bool        `json:"running"`
	Role    string      `json:"role"`
	At      int64       `json:"at"`
	Items   []checkItem `json:"items"`
}

type checkCommand struct {
	Op     string `json:"op"`
	Role   string `json:"role"`
	Route  string `json:"route"`
	Source int    `json:"source"` // the owner's Veyra: 0 no source, 1 chosen, 2 playing
	GPU    bool   `json:"gpu"`
}

type preCheck struct {
	mu     sync.Mutex
	st     checkState
	cancel context.CancelFunc
	gen    uint64
}

var checks preCheck

const checkTime = 14 * time.Second

func (p *preCheck) command(raw []byte) []byte {
	var c checkCommand
	json.Unmarshal(raw, &c)
	switch c.Op {
	case "check-start":
		p.start(c)
	case "check-stop":
		p.stop()
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.st.Items == nil {
		p.st.Items = []checkItem{}
	}
	out, _ := json.Marshal(p.st)
	return out
}

func (p *preCheck) stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	p.gen++
	p.st = checkState{}
}

// checkStep is one line of the list; the steps run side by side.
type checkStep struct {
	id  string
	run func(ctx context.Context) checkItem
}

func (p *preCheck) start(c checkCommand) {
	steps := guestSteps(c)
	if c.Role == "owner" {
		steps = ownerSteps(c)
	} else {
		c.Role = "guest"
	}
	p.mu.Lock()
	if p.cancel != nil {
		p.cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), checkTime)
	p.cancel = cancel
	p.gen++
	gen := p.gen
	p.st = checkState{Running: true, Role: c.Role, At: time.Now().UnixMilli()}
	for _, s := range steps {
		p.st.Items = append(p.st.Items, checkItem{ID: s.id, State: "wait"})
	}
	p.mu.Unlock()
	var all sync.WaitGroup
	for i, s := range steps {
		all.Add(1)
		go func() {
			defer all.Done()
			defer guard("check-" + s.id)
			it := s.run(ctx)
			it.ID = s.id
			p.mu.Lock()
			if p.gen == gen {
				p.st.Items[i] = it
			}
			p.mu.Unlock()
			logEvent("check %s: %s %s %s", s.id, it.State, it.Text, it.Note)
		}()
	}
	go func() {
		defer guard("check")
		all.Wait()
		cancel()
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.gen == gen {
			p.st.Running, p.cancel = false, nil
		}
	}()
}

func ownerSteps(c checkCommand) []checkStep {
	return []checkStep{
		{"source", func(context.Context) checkItem {
			switch c.Source {
			case 2:
				return checkItem{State: "ok", Text: "Veyra показывает игру."}
			case 1:
				return checkItem{State: "warn", Text: "Источник выбран, но видео не идёт: запустите его.", Fix: "source"}
			}
			return checkItem{State: "bad", Text: "Veyra ничего не показывает: выберите карту захвата.", Fix: "source"}
		}},
		{"encoder", func(ctx context.Context) checkItem {
			if checkEncoder == nil {
				return checkItem{State: "warn", Text: "Кодировщик на этой системе не проверен."}
			}
			// 14.1: a slow first answer of the video card must not hold the list
			found := make(chan string, 1)
			go func() {
				defer guard("check-encoder")
				found <- checkEncoder()
			}()
			var name string
			select {
			case name = <-found:
			case <-ctx.Done():
				return checkItem{State: "warn", Text: "Видеокарта долго не отвечает. Подождите минуту и проверьте ещё раз."}
			}
			if name != encNVENC && checkNVIDIA != nil && checkNVIDIA() {
				return checkItem{State: "warn", Text: "Видеокарта NVIDIA есть, но сжимать видео отказалась: картинка будет проще. Обновите драйвер NVIDIA и перезапустите ПК.", Note: encoderLabel(name)}
			}
			switch name {
			case encNVENC:
				return checkItem{State: "ok", Text: "Видеокарта сжимает видео сама.", Note: "NVENC"}
			case encAMF, encQSV:
				return checkItem{State: "ok", Text: "Видеокарта сжимает видео сама.", Note: strings.ToUpper(strings.TrimPrefix(name, "h264_"))}
			}
			return checkItem{State: "warn", Text: "Видео сжимает процессор: в тяжёлых играх кадры могут пропадать. Обновите драйвер видеокарты.", Note: "x264"}
		}},
		{"sound", checkOwnerSound},
		{"control", func(context.Context) checkItem {
			b := current
			if b == nil {
				return checkItem{State: "bad", Text: "VeyraLink не запущен: перезапустите Veyra."}
			}
			b.Lock()
			st := b.status()
			b.Unlock()
			if st == "ready" {
				return checkItem{State: "ok", Text: "Xbox подключён и примет кнопки друга."}
			}
			return checkItem{State: "warn", Text: "Xbox не подключён: друг увидит игру, но управлять не сможет.", Fix: "xbox"}
		}},
		{"meeting", checkMeeting(c.Route)},
		{"path", checkPath(c.Route)},
		{"version", checkVersions},
	}
}

func guestSteps(c checkCommand) []checkStep {
	return []checkStep{
		{"pad", func(ctx context.Context) checkItem {
			guest.watchPads()
			for {
				guest.mu.Lock()
				pads := append([]sdlState(nil), guest.pads...)
				slot := guest.slot
				guest.mu.Unlock()
				for _, p := range pads {
					if slot < 0 || int64(p.Slot) == slot || len(pads) == 1 {
						if p.Battery >= 0 && p.Battery <= 15 && p.Power == 1 {
							return checkItem{State: "warn", Text: "Геймпад почти разряжен: подключите его по кабелю.", Fix: "pad", Note: p.Name}
						}
						return checkItem{State: "ok", Text: "Геймпад подключён.", Fix: "pad", Note: p.Name}
					}
				}
				select {
				case <-ctx.Done():
				case <-time.After(300 * time.Millisecond):
					if deadline, _ := ctx.Deadline(); time.Until(deadline) > checkTime-3*time.Second {
						continue // SDL finds the pads a moment after it starts
					}
				}
				if guest.keys.Load() {
					return checkItem{State: "warn", Text: "Геймпад не найден: играть можно с клавиатуры.", Fix: "pad"}
				}
				return checkItem{State: "bad", Text: "Геймпад не найден. Подключите его по USB или Bluetooth.", Fix: "pad"}
			}
		}},
		{"speaker", func(ctx context.Context) checkItem {
			ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			opened := false
			runSpeaker(ctx, func() { opened = true; time.AfterFunc(200*time.Millisecond, cancel) }, func(out []float32) { clear(out) })
			switch {
			case !opened:
				return checkItem{State: "bad", Text: "Звук не открылся: проверьте, что в Windows выбраны колонки или наушники."}
			case guest.muted.Load() || guest.volume.Load() == 0:
				return checkItem{State: "warn", Text: "Звук друга у вас выключен.", Fix: "video"}
			}
			return checkItem{State: "ok", Text: "Колонки или наушники готовы."}
		}},
		{"decoder", func(context.Context) checkItem {
			if !c.GPU {
				return checkItem{State: "warn", Text: "Выбран декодер на процессоре: видео будет в H.264 и с большей задержкой.", Fix: "video"}
			}
			if !nativeRTPAvailable {
				return checkItem{State: "bad", Text: "Окно видео недоступно: переустановите Veyra Together."}
			}
			return checkItem{State: "ok", Text: "Видео раскодирует видеокарта."}
		}},
		{"meeting", checkMeeting(c.Route)},
		{"path", checkPath(c.Route)},
		{"version", checkVersions},
	}
}

// checkEncoder names the encoder a session would start with (Windows).
var checkEncoder func() string

// checkNVIDIA (14.1) reports an NVIDIA driver; warmEncoder runs the encoder
// probes ahead of the show (encoder_windows.go).
var (
	checkNVIDIA func() bool
	warmEncoder func()
)

func checkOwnerSound(ctx context.Context) checkItem {
	hostNative.mu.Lock()
	hostNative.st.TestAudio = ""
	hostNative.mu.Unlock()
	hostNative.testSound()
	for {
		hostNative.mu.Lock()
		st := hostNative.st.TestAudio
		if hostNative.st.AudioState != "" && hostNative.st.Phase == "live" {
			st = hostNative.st.AudioState
		}
		hostNative.mu.Unlock()
		switch st {
		case "signal":
			return checkItem{State: "ok", Text: "Звук игры слышен."}
		case "silent":
			return checkItem{State: "warn", Text: "Veyra молчит: включите в игре звук или музыку и проверьте ещё раз."}
		case "waiting", "":
			return checkItem{State: "warn", Text: "Звук Veyra не найден: запустите видео и проверьте выход звука в Veyra.", Fix: "source"}
		}
		select {
		case <-ctx.Done():
			return checkItem{State: "warn", Text: "Звук не проверен."}
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// checkMeeting opens a room at the meeting server and closes it.
func checkMeeting(route string) func(ctx context.Context) checkItem {
	return func(ctx context.Context) checkItem {
		ctx, cancel := context.WithTimeout(ctx, 11*time.Second)
		defer cancel()
		return meetVerdict(tryWays(ctx, false))
	}
}

// meetVerdict says whether friends will find us; the note counts the ways that work.
func meetVerdict(list []wayState) checkItem {
	good, fast, old := 0, false, false
	for _, w := range list {
		if !w.OK {
			continue // why is in the log and in the report
		}
		good++
		fast = fast || w.Name != "DHT" && w.Name != "PeerJS"
		old = old || w.Name == "PeerJS"
	}
	note := fmt.Sprintf("%d/%d", good, len(list))
	switch {
	case good == 0:
		return checkItem{State: "warn", Text: "Ни один сервер встреч не отвечает: короткий код и кнопки друзей не сработают. Подойдёт большое приглашение с ответом.", Fix: "net", Note: note}
	case fast:
		return checkItem{State: "ok", Text: "Друзья вас найдут.", Note: note}
	case old:
		return checkItem{State: "ok", Text: "Друзья вас найдут, но отвечает только один сервер встреч.", Note: note}
	}
	return checkItem{State: "ok", Text: "Друзья вас найдут запасным путём: это займёт до 20 секунд.", Note: note}
}

// checkPath says whether two PCs can talk directly from here.
func checkPath(route string) func(ctx context.Context) checkItem {
	return func(ctx context.Context) checkItem {
		switch validRoute(route) {
		case "tailscale":
			if tailscaleHere() {
				return checkItem{State: "ok", Text: "Tailscale включён. У друга он тоже должен быть включён."}
			}
			return checkItem{State: "bad", Text: "Выбран Tailscale, но он выключен: включите его или выберите «Интернет».", Fix: "net"}
		case "turn":
			if _, ok := loadTurn(); ok {
				return checkItem{State: "ok", Text: "Выбран TURN: видео пойдёт через ваш ретранслятор."}
			}
			return checkItem{State: "bad", Text: "Выбран TURN, но его адрес не сохранён.", Fix: "net"}
		case "lan":
			return checkItem{State: "ok", Text: "Локальная сеть: оба ПК должны быть в одной сети."}
		}
		nat := probeNAT(ctx, stunServers)
		switch nat.kind {
		case natOpen:
			return checkItem{State: "ok", Text: "Прямое соединение возможно."}
		case natStrict:
			if tailscaleHere() {
				return checkItem{State: "ok", Text: "Роутер строгий, но включён Tailscale: он поможет, если есть и у друга."}
			}
			return checkItem{State: "warn", Text: "Роутер строгий: напрямую соединиться выйдет не с каждым. Если не соединится, включите Tailscale на обоих ПК.", Fix: "net"}
		case natOne:
			return checkItem{State: "ok", Text: "Интернет отвечает, прямое соединение вероятно."}
		}
		if tailscaleHere() {
			return checkItem{State: "warn", Text: "UDP закрыт, соединиться поможет только Tailscale на обоих ПК.", Fix: "net"}
		}
		return checkItem{State: "bad", Text: "UDP закрыт сетью или VPN: прямого соединения не будет. Выключите VPN либо выберите Tailscale или TURN.", Fix: "net"}
	}
}

// checkVersions: this PC's version, then the friends' as last seen.
func checkVersions(ctx context.Context) checkItem {
	tag, _ := latestRelease()
	for i := 0; tag == "" && i < 20 && refreshing.Load(); i++ {
		select {
		case <-ctx.Done():
			i = 20
		case <-time.After(200 * time.Millisecond):
			tag, _ = latestRelease()
		}
	}
	if tag != "" {
		return checkItem{State: "warn", Text: "Вышла новая версия Together: обновитесь оба, до игры.", Fix: "updates", Note: strings.TrimPrefix(tag, "v")}
	}
	friendFileLock.Lock()
	list := loadFriends().Friends
	friendFileLock.Unlock()
	var old []string
	for _, f := range list {
		if f.Ver != "" && !f.Blocked && newerVersion(togetherVersion, f.Ver) && time.Since(time.Unix(f.Last, 0)) < 30*24*time.Hour {
			old = append(old, f.Name+" "+f.Ver)
		}
	}
	if len(old) > 0 {
		return checkItem{State: "warn", Text: "У друга была старая версия: попросите обновиться.", Note: strings.Join(old[:min(3, len(old))], ", ")}
	}
	return checkItem{State: "ok", Text: "У вас последняя версия.", Note: togetherVersion}
}

// noteFriendVersion keeps what the friend runs, for the check above.
func noteFriendVersion(key, version string) {
	if key == "" || version == "" {
		return
	}
	friendFileLock.Lock()
	defer friendFileLock.Unlock()
	f := loadFriends()
	for i := range f.Friends {
		if x := &f.Friends[i]; x.Key == key && x.Ver != version {
			x.Ver = version
			saveFriends(f)
			return
		}
	}
}

// ---- the router ------------------------------------------------------------------

type natKind int

const (
	natClosed natKind = iota // no answer over UDP
	natOne                   // one server answered: nothing to compare with
	natOpen                  // the same address for everyone: a friend can reach it
	natStrict                // a new port for every address (symmetric NAT)
)

type natResult struct {
	kind  natKind
	addrs []string
}

// the same servers as a session's (guest.go)
var stunServers = []string{"stun.cloudflare.com:3478", "stun.l.google.com:19302", "stun1.l.google.com:19302"}

// probeNAT asks several STUN servers from one socket how they see it. A
// router that shows each of them another port is one that hole punching
// does not get through on its own.
func probeNAT(ctx context.Context, servers []string) natResult {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, err := net.ListenPacket("udp4", ":0")
	if err != nil {
		return natResult{}
	}
	defer conn.Close()
	var to []*net.UDPAddr
	for _, s := range servers {
		host, port, _ := net.SplitHostPort(s)
		ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", host)
		if err != nil || len(ips) == 0 {
			continue
		}
		n, _ := net.LookupPort("udp", port)
		if a := (&net.UDPAddr{IP: ips[0], Port: n}); !hasUDP(to, a) {
			to = append(to, a)
		}
	}
	if len(to) == 0 {
		return natResult{}
	}
	asked := map[[stun.TransactionIDSize]byte]int{}
	seen := map[int]string{}
	buf := make([]byte, 1500)
	for try := 0; try < 4 && len(seen) < len(to) && ctx.Err() == nil; try++ {
		for i, a := range to {
			if _, ok := seen[i]; !ok {
				m := stun.MustBuild(stun.TransactionID, stun.BindingRequest)
				asked[m.TransactionID] = i
				conn.WriteTo(m.Raw, a)
			}
		}
		conn.SetReadDeadline(time.Now().Add(700 * time.Millisecond))
		for len(seen) < len(to) {
			n, _, err := conn.ReadFrom(buf)
			if err != nil {
				break
			}
			m := &stun.Message{Raw: append([]byte(nil), buf[:n]...)}
			if m.Decode() != nil || m.Type != stun.BindingSuccess {
				continue
			}
			var addr stun.XORMappedAddress
			if i, ok := asked[m.TransactionID]; ok && addr.GetFrom(m) == nil {
				seen[i] = addr.String()
			}
		}
	}
	r := natResult{}
	for _, a := range seen {
		r.addrs = append(r.addrs, a)
	}
	switch {
	case len(r.addrs) == 1:
		r.kind = natOne
	case len(r.addrs) > 1:
		r.kind = natOpen
		for _, a := range r.addrs[1:] {
			if a != r.addrs[0] {
				r.kind = natStrict
			}
		}
	}
	return r
}

func hasUDP(list []*net.UDPAddr, a *net.UDPAddr) bool {
	for _, x := range list {
		if x.IP.Equal(a.IP) && x.Port == a.Port {
			return true
		}
	}
	return false
}
