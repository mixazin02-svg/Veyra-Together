// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	rtc "github.com/pion/webrtc/v4"
)

// TURN for the native guest (10.2): the same two choices as the panel's
// "Маршрут" — a Metered application (name + TURN API key) or one's own TURN
// server. The settings stay on this PC (guest-turn.json, like the panel's
// localStorage); keys never go into an invitation or the state shown by Qt.

type turnConfig struct {
	Kind    string `json:"kind"` // metered, custom
	Project string `json:"project"`
	APIKey  string `json:"apiKey"`
	URL     string `json:"url"`
	User    string `json:"user"`
	Pass    string `json:"pass"`
}

var (
	turnURL     = regexp.MustCompile(`(?i)^turns?:[a-z0-9._-]+(:[0-9]{1,5})?(\?transport=(tcp|udp))?$`)
	meteredName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	// meteredBase is replaced by tests.
	meteredBase = func(name string) string { return "https://" + name + ".metered.live" }
	turnMu      sync.Mutex
)

// clean checks the settings and returns them in the stored form.
func (t turnConfig) clean() (turnConfig, error) {
	t.Project = strings.ToLower(strings.TrimSpace(t.Project))
	t.Project = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSuffix(t.Project, "/"), "https://"), ".metered.live")
	t.APIKey, t.URL, t.User = strings.TrimSpace(t.APIKey), strings.TrimSpace(t.URL), strings.TrimSpace(t.User)
	switch t.Kind {
	case "metered":
		if !meteredName.MatchString(t.Project) || t.APIKey == "" || len(t.APIKey) > 256 {
			return t, errors.New("Укажите имя приложения Metered и TURN API Key.")
		}
		t.URL, t.User, t.Pass = "", "", ""
	case "custom":
		if !turnURL.MatchString(t.URL) || len(t.User) > 256 || len(t.Pass) > 256 {
			return t, errors.New("Проверьте адрес TURN. Например, turns:relay.example.org:443?transport=tcp")
		}
		t.Project, t.APIKey = "", ""
	default:
		return t, errors.New("Выберите Metered или свой TURN.")
	}
	return t, nil
}

// label is what Qt may show: the application or server, never a key.
func (t turnConfig) label() string {
	if t.Kind == "metered" {
		return t.Project + ".metered.live"
	}
	return t.URL
}

func turnFile() (string, error) {
	dir, err := togetherDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "guest-turn.json"), nil
}

func loadTurn() (turnConfig, bool) {
	turnMu.Lock()
	defer turnMu.Unlock()
	var t turnConfig
	p, err := turnFile()
	if err != nil {
		return t, false
	}
	raw, err := os.ReadFile(p)
	if err != nil || json.Unmarshal(raw, &t) != nil {
		return turnConfig{}, false
	}
	t, err = t.clean()
	return t, err == nil
}

// turnLabel is for the screens, which ask three times a second during a
// session: the file is read once in five seconds (16.3).
func turnLabel() string {
	turnMu.Lock()
	text, fresh := turnShown.text, time.Since(turnShown.at) < 5*time.Second
	turnMu.Unlock()
	if fresh {
		return text
	}
	text = ""
	if t, ok := loadTurn(); ok {
		text = t.label()
	}
	turnMu.Lock()
	turnShown.text, turnShown.at = text, time.Now()
	turnMu.Unlock()
	return text
}

var turnShown struct { // under turnMu
	text string
	at   time.Time
}

// saveTurn stores new settings; an empty kind forgets them.
func saveTurn(t turnConfig) error {
	turnMu.Lock()
	defer turnMu.Unlock()
	turnShown.at = time.Time{}
	p, err := turnFile()
	if err != nil {
		return errors.New("Не удалось сохранить настройки TURN.")
	}
	if t.Kind == "" {
		os.Remove(p)
		return nil
	}
	if t, err = t.clean(); err != nil {
		return err
	}
	raw, _ := json.Marshal(t)
	if os.MkdirAll(filepath.Dir(p), 0700) != nil || os.WriteFile(p, raw, 0600) != nil {
		return errors.New("Не удалось сохранить настройки TURN.")
	}
	return nil
}

// servers turns the settings into ICE servers (Metered: one HTTPS request).
func (t turnConfig) servers(ctx context.Context) ([]rtc.ICEServer, error) {
	if t.Kind == "custom" {
		return []rtc.ICEServer{{URLs: []string{t.URL}, Username: t.User, Credential: t.Pass}}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	failed := errors.New("Metered не выдал настройки TURN. Проверьте имя приложения, ключ и доступ к сервису.")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, meteredBase(t.Project)+"/api/v1/turn/credentials?apiKey="+url.QueryEscape(t.APIKey), nil)
	if err != nil {
		return nil, failed
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return nil, failed
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, failed
	}
	var items []struct {
		URLs       any    `json:"urls"`
		Username   string `json:"username"`
		Credential string `json:"credential"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&items) != nil {
		return nil, failed
	}
	var out []rtc.ICEServer
	for i, it := range items {
		if i == 20 {
			break
		}
		var urls []string
		switch u := it.URLs.(type) {
		case string:
			urls = []string{u}
		case []any:
			for _, x := range u {
				if s, ok := x.(string); ok {
					urls = append(urls, s)
				}
			}
		}
		for _, u := range urls {
			if turnURL.MatchString(u) && it.Username != "" && it.Credential != "" {
				out = append(out, rtc.ICEServer{URLs: []string{u}, Username: it.Username, Credential: it.Credential})
			}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("Metered не вернул адреса TURN. Проверьте ключ TURN в кабинете.")
	}
	return out, nil
}
