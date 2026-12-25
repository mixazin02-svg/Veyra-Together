// SPDX-License-Identifier: GPL-3.0-only
package main

// 9.3.2 helpers for the panel: release check, problem report, a short event
// log, the panel's look for the Qt screen and VTPlay, and crash notes.
// Every route here sits behind the same loopback POST gate as /apps.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const togetherVersion = "18.0.0-alpha.1"

const releasesAPI = "https://api.github.com/repos/mixazin02-svg/Veyra-Together/releases?per_page=8"
const releasesPage = "https://github.com/mixazin02-svg/Veyra-Together/releases"

// ---- event log -------------------------------------------------------------

var eventLog struct {
	sync.Mutex
	lines []string
}

const eventLogSize = 400

// logEvent keeps the newest lines for the problem report. Nothing goes to disk.
func logEvent(format string, args ...any) {
	line := time.Now().Format("15:04:05.000 ") + fmt.Sprintf(format, args...)
	eventLog.Lock()
	eventLog.lines = append(eventLog.lines, line)
	if n := len(eventLog.lines); n > eventLogSize {
		eventLog.lines = append([]string(nil), eventLog.lines[n-eventLogSize:]...)
	}
	eventLog.Unlock()
}
func eventLines() []string {
	eventLog.Lock()
	defer eventLog.Unlock()
	return append([]string(nil), eventLog.lines...)
}

// ---- crash notes -----------------------------------------------------------

func togetherDir() (string, error) {
	base, e := os.UserCacheDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(base, "VeyraTogether"), nil
}

// guard ends a background goroutine that panicked without taking Veyra down
// with it, and leaves a crash note for the problem report.
func guard(name string) {
	r := recover()
	if r == nil {
		return
	}
	stack := debug.Stack()
	logEvent("panic in %s: %v", name, r)
	if dir, e := togetherDir(); e == nil && os.MkdirAll(dir, 0700) == nil {
		note := fmt.Sprintf("Veyra Together %s\n%s\npanic in %s: %v\n\n%s", togetherVersion, time.Now().Format(time.RFC3339), name, r, stack)
		os.WriteFile(filepath.Join(dir, "crash-"+time.Now().Format("20060102-150405")+"-"+name+".txt"), []byte(note), 0600)
	}
}

// ---- release check -----------------------------------------------------------

type releaseInfo struct {
	Tag        string `json:"tag"`
	Name       string `json:"name"`
	Body       string `json:"body"`
	URL        string `json:"url"`
	Published  string `json:"published"`
	Prerelease bool   `json:"prerelease"`
	Assets     []struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
	} `json:"assets"`
}

var releaseCache struct {
	sync.Mutex
	at   time.Time
	data []byte
}

var releasesURL = releasesAPI

func fetchReleases() ([]byte, error) {
	req, _ := http.NewRequest("GET", releasesURL, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "VeyraTogether/"+togetherVersion)
	res, e := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("status %d", res.StatusCode)
	}
	var raw []struct {
		Tag        string `json:"tag_name"`
		Name       string `json:"name"`
		Body       string `json:"body"`
		URL        string `json:"html_url"`
		Published  string `json:"published_at"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Assets     []struct {
			Name string `json:"name"`
			Size int64  `json:"size"`
		} `json:"assets"`
	}
	if e = json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&raw); e != nil {
		return nil, e
	}
	out := []releaseInfo{}
	for _, r := range raw {
		if r.Draft || !strings.HasPrefix(r.URL, releasesPage+"/") {
			continue
		}
		body := r.Body
		if len(body) > 6000 {
			body = body[:6000]
		}
		info := releaseInfo{Tag: r.Tag, Name: r.Name, Body: body, URL: r.URL, Published: r.Published, Prerelease: r.Prerelease}
		for _, a := range r.Assets {
			info.Assets = append(info.Assets, struct {
				Name string `json:"name"`
				Size int64  `json:"size"`
			}{a.Name, a.Size})
		}
		out = append(out, info)
	}
	return json.Marshal(map[string]any{"current": togetherVersion, "releases": out})
}

// ---- look: theme and accent for the Qt screen and VTPlay ---------------------

var accentPattern = regexp.MustCompile(`^[0-9a-f]{6}$`)

type viewFile struct {
	Theme   string `json:"theme"`
	Accent  string `json:"accent"`
	Color   string `json:"color"`
	Lang    string `json:"lang"`
	Motion  string `json:"motion,omitempty"`  // 11.2: "less" = fewer animations on the Qt screens
	PadMenu string `json:"padMenu,omitempty"` // 14.2: "off" = View+Menu do not open the menu over the game
	Frames  string `json:"frames,omitempty"`  // 17.0: "off" = no frames of the games are kept (cover.go)
	Draw    string `json:"draw,omitempty"`    // 17.1: "keep" = the processor may go on drawing the screens (DrawOffer.qml)
	Hear    string `json:"hear,omitempty"`    // 11.4: "off" = the owner does not hear the game while sharing
}

func writeView(v viewFile) {
	dir, e := togetherDir()
	if e == nil && os.MkdirAll(dir, 0700) == nil {
		data, _ := json.Marshal(v)
		tmp := filepath.Join(dir, ".view.json")
		if os.WriteFile(tmp, data, 0600) == nil {
			os.Rename(tmp, filepath.Join(dir, "view.json"))
		}
	}
}

// setViewTheme (11.0) switches between the dark and the light theme from the
// Qt settings page; language and accent are kept.
func setViewTheme(theme string) {
	if theme != "light" {
		theme = "dark"
	}
	v := readView()
	v.Theme = theme
	writeView(v)
}

// setViewAccent (13.4) keeps the accent colour chosen on the Qt settings page.
func setViewAccent(color string) {
	if !accentPattern.MatchString(color) {
		return
	}
	v := readView()
	v.Color, v.Accent = color, ""
	writeView(v)
}

func readView() viewFile {
	v := viewFile{Theme: "dark", Color: "9af4c0"}
	if dir, e := togetherDir(); e == nil {
		if raw, e := os.ReadFile(filepath.Join(dir, "view.json")); e == nil {
			json.Unmarshal(raw, &v)
		}
	}
	return v
}

// viewMotion (11.2) reads and, with a code, sets how much of the Qt screens
// moves: "less" nothing, 18.0 "calm" all but the wave, "wave" (or "full") all.
func viewMotion(code string) []byte {
	v := readView()
	if m, ok := map[string]string{"less": "less", "calm": "calm", "wave": "", "full": ""}[code]; ok {
		v.Motion = m
		writeView(v)
	}
	out, _ := json.Marshal(map[string]bool{"less": v.Motion == "less", "calm": v.Motion == "calm"})
	return out
}

// viewDraw (17.1) reads and, with code "keep" or "ask", sets whether the offer
// to draw the screens with the video card has been declined.
func viewDraw(code string) []byte {
	v := readView()
	if code == "keep" || code == "ask" {
		v.Draw = map[string]string{"keep": "keep"}[code]
		writeView(v)
	}
	out, _ := json.Marshal(map[string]bool{"keep": v.Draw == "keep"})
	return out
}

// setViewLang switches the language from the Qt screen (10.2): a guest who
// never opens the panel can still choose English. Theme and accent are kept.
func setViewLang(lang string) {
	if lang != "en" {
		lang = "ru"
	}
	v := readView()
	v.Lang = lang
	writeView(v)
}

// playerEnv hands the accent colour to VTPlay.
func playerEnv() []string {
	env := os.Environ()
	if c := readView().Color; accentPattern.MatchString(c) {
		env = append(env, "VT_ACCENT="+c)
	}
	return env
}

// ---- problem report -------------------------------------------------------

var lastReport atomic.Value // path of the newest report

func reportDir() string {
	home, _ := os.UserHomeDir()
	for _, d := range []string{filepath.Join(home, "Downloads"), filepath.Join(home, "Desktop")} {
		if st, e := os.Stat(d); e == nil && st.IsDir() {
			return d
		}
	}
	if d, e := togetherDir(); e == nil && os.MkdirAll(d, 0700) == nil {
		return d
	}
	return os.TempDir()
}

var secretKeys = regexp.MustCompile(`(?i)"(apiKey|turnPass|turnUser|credential|password|secret|resume|sdp|invite|proof|key)"\s*:\s*"[^"]*"`)

// readTail returns at most limit bytes from the end of a file.
func readTail(path string, limit int64) ([]byte, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if st.Size() > limit {
		f.Seek(st.Size()-limit, io.SeekStart)
	}
	return io.ReadAll(io.LimitReader(f, limit))
}
