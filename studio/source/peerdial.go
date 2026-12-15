// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"syscall"
	"time"
)

// 10.3: the room server is reached the way WebView2 reaches it. Go reads
// only HTTPS_PROXY by itself; the panel also follows the Windows proxy
// (Internet Settings), so a PC behind a proxy or a VPN client in proxy mode
// opened rooms in the panel and failed in Qt. A failure now names its cause.

// systemProxy returns the proxy of Windows Internet Settings ("" if none).
var systemProxy = func() string { return "" }

type peerHTTPError struct {
	status int
	by     string // who answered: cloudflare, nginx… (Server header)
	body   string // the start of the page, for the problem report
}

func (e *peerHTTPError) Error() string {
	return fmt.Sprintf("http %d server=%q body=%q", e.status, e.by, e.body)
}

func newPeerHTTPError(resp *http.Response) *peerHTTPError {
	e := &peerHTTPError{status: resp.StatusCode, by: strings.ToLower(strings.TrimSpace(resp.Header.Get("Server")))}
	if resp.Header.Get("Cf-Ray") != "" && !strings.Contains(e.by, "cloudflare") {
		e.by = strings.TrimSpace(e.by + " cloudflare")
	}
	if len(e.by) > 40 {
		e.by = e.by[:40]
	}
	if resp.Body != nil {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		e.body = strings.Join(strings.Fields(string(b)), " ")
	}
	return e
}

// 10.3.1: 0.peerjs.com answered 403 to the native screens while the panel
// (WebView2) got in: the server's protection turns away clients that do not
// look like a browser. The WebSocket now carries the headers the panel sends.
const peerUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0"

func peerHeaders() http.Header {
	return http.Header{
		"User-Agent":      {peerUserAgent},
		"Origin":          {"http://127.0.0.1"},
		"Accept-Language": {"ru-RU,ru;q=0.9,en;q=0.8"},
		"Cache-Control":   {"no-cache"},
		"Pragma":          {"no-cache"},
	}
}

var errPeerServer = errors.New("server-error")

// peerProxy picks the proxy for the PeerJS WebSocket: the environment first,
// then the Windows setting. Local test servers are always reached directly.
func peerProxy(req *http.Request) (*url.URL, error) {
	if h := req.URL.Hostname(); h == "127.0.0.1" || h == "localhost" {
		return nil, nil
	}
	if u, err := http.ProxyFromEnvironment(req); u != nil || err != nil {
		return u, err
	}
	return parseSystemProxy(systemProxy(), req.URL.Scheme)
}

// parseSystemProxy reads "host:port" or "http=h:p;https=h:p;socks=h:p".
func parseSystemProxy(v, scheme string) (*url.URL, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil, nil
	}
	pick := v
	if strings.Contains(v, "=") {
		pick = ""
		byKind := map[string]string{}
		for _, part := range strings.Split(v, ";") {
			k, val, ok := strings.Cut(strings.TrimSpace(part), "=")
			if ok && val != "" {
				byKind[strings.ToLower(k)] = val
			}
		}
		secure := scheme == "wss" || scheme == "https"
		for _, k := range []string{map[bool]string{true: "https", false: "http"}[secure], "http", "socks"} {
			if byKind[k] != "" {
				pick = byKind[k]
				if k == "socks" && !strings.Contains(pick, "://") {
					pick = "socks5://" + pick
				}
				break
			}
		}
		if pick == "" {
			return nil, nil
		}
	}
	if !strings.Contains(pick, "://") {
		pick = "http://" + pick
	}
	u, err := url.Parse(pick)
	if err != nil || u.Host == "" {
		return nil, nil
	}
	return u, nil
}

// peerJSReason turns a dial error into words a player can act on.
func peerJSReason(err error) string {
	var dns *net.DNSError
	var cert x509.UnknownAuthorityError
	var host x509.HostnameError
	var rec tls.RecordHeaderError
	var h *peerHTTPError
	var ne net.Error
	switch {
	case err == nil:
		return ""
	case errors.Is(err, errPeerServer):
		return "сервер отклонил регистрацию комнаты"
	case errors.As(err, &h):
		if h.by != "" {
			return fmt.Sprintf("сервер ответил ошибкой HTTP %d (%s)", h.status, h.by)
		}
		return fmt.Sprintf("сервер ответил ошибкой HTTP %d", h.status)
	case errors.As(err, &dns):
		return "не найден адрес " + strings.TrimSuffix(strings.TrimPrefix(peerJSHost(), "wss://"), "/") + " (DNS)"
	case errors.As(err, &cert), errors.As(err, &host), errors.As(err, &rec), strings.Contains(err.Error(), "tls:"), strings.Contains(err.Error(), "x509:"):
		return "ошибка защищённого соединения (TLS): антивирус, прокси или провайдер подменяет сертификат"
	case errors.Is(err, syscall.ECONNREFUSED), strings.Contains(err.Error(), "refused"):
		return "сервер отказал в подключении"
	case errors.Is(err, syscall.ECONNRESET), strings.Contains(err.Error(), "reset"), strings.Contains(err.Error(), "forcibly closed"), errors.Is(err, os.ErrClosed):
		return "соединение сброшено: сервер или провайдер блокирует его"
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &ne) && ne.Timeout():
		return "сервер не ответил за 10 секунд"
	case strings.Contains(err.Error(), "proxy"):
		return "прокси Windows не пропустил соединение"
	}
	return "нет связи с сервером (" + shortErr(err) + ")"
}

func peerJSHost() string {
	if u, err := url.Parse(peerJSBase()); err == nil {
		return u.Hostname()
	}
	return "0.peerjs.com"
}

func shortErr(err error) string {
	s := err.Error()
	if i := strings.LastIndex(s, ": "); i >= 0 && len(s)-i > 6 {
		s = s[i+2:]
	}
	if len(s) > 80 {
		s = s[:80]
	}
	return s
}

// dialPeerJSRetry tries three times with a pause, except when the id is
// taken (the caller picks another one) or the run was cancelled.
func dialPeerJSRetry(ctx context.Context, id string, try func(n int)) (*peerJS, error) {
	var err error
	for n := 1; n <= 3; n++ {
		if try != nil {
			try(n)
		}
		var p *peerJS
		p, err = dialPeerJS(ctx, id)
		if err == nil {
			return p, nil
		}
		logEvent("peerjs: try %d: %v", n, err)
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
