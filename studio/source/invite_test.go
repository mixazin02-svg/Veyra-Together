// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	rtc "github.com/pion/webrtc/v4"
)

func TestInviteCodes(t *testing.T) {
	sdp := "v=0\r\no=- 1 2 IN IP4 127.0.0.1\r\nm=application 9 UDP/DTLS/SCTP webrtc-datachannel\r\na=candidate:1 1 udp 2122260223 192.168.1.2 50000 typ host\r\n"
	code := packInvite("VC3", "0123456789abcdef", sdp)
	if !strings.HasPrefix(code, "VC3.0123456789abcdef.") {
		t.Fatal(code)
	}
	// Chat apps wrap long lines: whitespace inside the text is ignored.
	id, got, err := unpackInvite(code[:30]+"\n "+code[30:], "VC3")
	if err != nil || id != "0123456789abcdef" || got != sdp {
		t.Fatal(id, err)
	}
	for _, bad := range []string{
		"", code[:len(code)-8], strings.Replace(code, "VC3", "VR3", 1),
		packInvite("VC3", "short", sdp),
		packInvite("VC3", "0123456789abcdef", strings.Replace(sdp, "a=candidate", "a=x", 1)),
		packInvite("VC3", "0123456789abcdef", sdp+"m=video 9 UDP/TLS/RTP/SAVPF 96\r\n"),
	} {
		if _, _, err := unpackInvite(bad, "VC3"); err == nil {
			t.Fatalf("accepted %.40q", bad)
		}
	}
}

// The text the panel makes (CompressionStream "deflate", base64url, no
// padding), produced by Node with the code of app.js pack().
func TestInvitePanelText(t *testing.T) {
	const panel = "VC3.0123456789abcdef.eJwFwUEKwjAQBdB9IHf4F2icGbVaISu7KYgUWg8wpoUWaho0Kt7e9z6erFl9AYaguaJpd2A5OHLk2JqH15SWOWie14gKt7rd1P2l23TnvsV3vD9zKAbNGiaNcVysUR80DvOgeTwxGO8hQVhEShLZgitxXB4dO8GeiAj5lzCtr2zNH3GtJhk"
	sdp := "v=0\r\no=- 1 2 IN IP4 127.0.0.1\r\nm=application 9 UDP/DTLS/SCTP webrtc-datachannel\r\na=candidate:1 1 udp 2122260223 192.168.1.2 50000 typ host\r\n"
	id, got, err := unpackInvite(panel, "VC3")
	if err != nil || id != "0123456789abcdef" || got != sdp {
		t.Fatal(id, got, err)
	}
}

func TestInviteGoToGo(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	o, err := ownerPC(ownerConfig{Route: "lan"})
	if err != nil {
		t.Fatal(err)
	}
	defer o.Close()
	g, err := guestPC(guestConfig{Route: "lan", Invite: "x"})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	od, _ := sessionChannel(o)
	gd, _ := sessionChannel(g)
	got := make(chan string, 1)
	gd.OnMessage(func(m rtc.DataChannelMessage) { got <- fmt.Sprint(m.IsString, " ", string(m.Data)) })
	od.OnOpen(func() { od.SendText(`{"caps":1}`) })

	off, _ := o.CreateOffer(nil)
	o.SetLocalDescription(off)
	osdp, err := gatherAll(ctx, o, false)
	if err != nil {
		t.Fatal(err)
	}
	id, offer, err := unpackInvite(packInvite("VC3", "0123456789abcdef", osdp), "VC3")
	if err != nil {
		t.Fatal(err)
	}
	cands := sdpCandLine.FindAllString(offer, -1)
	if len(cands) == 0 {
		t.Fatal("no candidates")
	}
	if err := g.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeOffer, SDP: sdpCandDrop.ReplaceAllString(offer, "")}); err != nil {
		t.Fatal(err)
	}
	ans, _ := g.CreateAnswer(nil)
	g.SetLocalDescription(ans)
	gsdp, err := gatherAll(ctx, g, false)
	if err != nil {
		t.Fatal(err)
	}
	rid, answer, err := unpackInvite(packInvite("VR3", id, gsdp), "VR3")
	if err != nil || rid != id {
		t.Fatal(err)
	}
	if err := o.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeAnswer, SDP: answer}); err != nil {
		t.Fatal(err)
	}
	select {
	case m := <-got:
		if m != `true {"caps":1}` {
			t.Fatal(m)
		}
	case <-ctx.Done():
		t.Fatal("no message over the session channel")
	}
}

func TestSystemProxy(t *testing.T) {
	for in, want := range map[string]string{
		"":                                      "",
		"10.0.0.1:3128":                         "http://10.0.0.1:3128",
		"http=a:1;https=b:2":                    "http://b:2",
		"http=a:1":                              "http://a:1",
		"socks=127.0.0.1:1080":                  "socks5://127.0.0.1:1080",
		"ftp=x:1":                               "",
		"https=http://proxy.local:8080;ftp=x:1": "http://proxy.local:8080",
	} {
		u, _ := parseSystemProxy(in, "wss")
		got := ""
		if u != nil {
			got = u.String()
		}
		if got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	// A local test server is never sent through a proxy.
	old := systemProxy
	systemProxy = func() string { return "10.0.0.1:3128" }
	defer func() { systemProxy = old }()
	req, _ := http.NewRequest("GET", "http://127.0.0.1:9000/peerjs", nil)
	if u, _ := peerProxy(req); u != nil {
		t.Fatal(u)
	}
}

func TestPeerJSReasons(t *testing.T) {
	ctx := context.Background()
	// Nothing listens: refused, after three tries.
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := l.Addr().String()
	l.Close()
	t.Setenv("VT_PEERJS", "ws://"+addr+"/")
	tries := 0
	start := time.Now()
	_, err := dialMeetingRetry(ctx, "vc10-000000", func(int) { tries++ })
	if err == nil || tries != 3 || time.Since(start) < 4*time.Second {
		t.Fatal(err, tries)
	}
	if r := peerJSReason(err); !strings.Contains(r, "отказал") {
		t.Fatal(r)
	}
	// A web server that is not PeerJS: the HTTP status is named.
	var ua, origin string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua, origin = r.Header.Get("User-Agent"), r.Header.Get("Origin")
		w.Header().Set("Server", "cloudflare")
		w.WriteHeader(403)
		w.Write([]byte("<html><title>Attention Required!</title></html>"))
	}))
	defer srv.Close()
	t.Setenv("VT_PEERJS", "ws://"+strings.TrimPrefix(srv.URL, "http://")+"/")
	_, err = dialPeerJS(ctx, "x")
	if r := peerJSReason(err); r != "сервер ответил ошибкой HTTP 403 (cloudflare)" {
		t.Fatal(r, err)
	}
	if !strings.Contains(err.Error(), "Attention Required") {
		t.Fatal("the page start belongs in the report:", err)
	}
	// The server sees the headers of the panel's browser, not Go's.
	if !strings.HasPrefix(ua, "Mozilla/5.0") || origin == "" {
		t.Fatal(ua, origin)
	}
	for err, want := range map[error]string{
		errPeerServer:                        "отклонил",
		&net.DNSError{Err: "no such host"}:   "DNS",
		context.DeadlineExceeded:             "10 секунд",
		errors.New("tls: handshake failure"): "TLS",
		errors.New("wsarecv: An existing connection was forcibly closed by the remote host."): "сброшено",
	} {
		if r := peerJSReason(err); !strings.Contains(r, want) {
			t.Errorf("%v: %q", err, r)
		}
	}
}

// 10.4: one invitation carries the room code and the direct VC3 offer.
func TestInviteInvitation(t *testing.T) {
	sdp := "v=0\r\no=- 1 2 IN IP4 127.0.0.1\r\nm=application 9 UDP/DTLS/SCTP webrtc-datachannel\r\na=candidate:1 1 udp 2122260223 192.168.1.2 50000 typ host\r\n"
	vc3 := packInvite("VC3", "0123456789abcdef", sdp)
	for _, c := range []struct{ text, code, vc3 string }{
		{makeInvitation("482716", vc3), "482716", vc3},
		{makeInvitation("", vc3), "", vc3},
		{" " + makeInvitation("482716", vc3)[:40] + "\n" + makeInvitation("482716", vc3)[40:], "482716", vc3},
		{vc3, "", vc3},
		{"482 716", "482716", ""},
	} {
		code, got, err := parseInvitation(c.text)
		if err != nil || code != c.code || got != c.vc3 {
			t.Fatalf("%.30q: %q %v", c.text, code, err)
		}
	}
	for _, bad := range []string{"", "12345", "VT4.12345.x", "VT4.48a716." + vc3, makeInvitation("482716", vc3)[:60], "4827161234567"} {
		if _, _, err := parseInvitation(bad); err == nil {
			t.Fatalf("accepted %.40q", bad)
		}
	}
}
