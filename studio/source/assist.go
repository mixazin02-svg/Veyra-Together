// SPDX-License-Identifier: GPL-3.0-only
package main

// 9.3.2 helpers for the panel: release check, problem report, a short event
// log, the panel's look for the Qt screen and VTPlay, and crash notes.
// Every route here sits behind the same loopback POST gate as /apps.

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const togetherVersion = "11.10.1-alpha.1"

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

func releases(w http.ResponseWriter) {
	releaseCache.Lock()
	defer releaseCache.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if releaseCache.data != nil && time.Since(releaseCache.at) < time.Hour {
		w.Write(releaseCache.data)
		return
	}
	data, e := fetchReleases()
	if e != nil {
		logEvent("release check: %v", e)
		http.Error(w, "Не удалось проверить обновления: нет связи с GitHub.", 502)
		return
	}
	releaseCache.at, releaseCache.data = time.Now(), data
	w.Write(data)
}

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

// openRelease opens only pages of this project's releases in the default browser.
func openRelease(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 512))
	url := strings.TrimSpace(string(body))
	if url != releasesPage && !regexp.MustCompile(`^https://github\.com/mixazin02-svg/Veyra-Together/releases/tag/[A-Za-z0-9._-]+$`).MatchString(url) {
		http.Error(w, "Адрес не относится к релизам Veyra Together.", 400)
		return
	}
	if e := openURL(url); e != nil {
		http.Error(w, "Не удалось открыть браузер.", 500)
		return
	}
	fmt.Fprint(w, "ok")
}

// ---- look: theme and accent for the Qt screen and VTPlay ---------------------

var viewAccent atomic.Value // "rrggbb"

var accentPattern = regexp.MustCompile(`^[0-9a-f]{6}$`)

func saveView(w http.ResponseWriter, r *http.Request) {
	var v viewFile
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&v) != nil || !accentPattern.MatchString(v.Color) || (v.Theme != "dark" && v.Theme != "light") {
		http.Error(w, "Некорректные настройки вида.", 400)
		return
	}
	if v.Lang != "en" {
		v.Lang = "ru"
	}
	viewAccent.Store(v.Color)
	v.Motion = readView().Motion // the panel does not know this setting
	writeView(v)
	fmt.Fprint(w, "ok")
}

type viewFile struct {
	Theme  string `json:"theme"`
	Accent string `json:"accent"`
	Color  string `json:"color"`
	Lang   string `json:"lang"`
	Motion string `json:"motion,omitempty"` // 11.2: "less" = fewer animations on the Qt screens
	Hear   string `json:"hear,omitempty"`   // 11.4: "off" = the owner does not hear the game while sharing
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

func readView() viewFile {
	v := viewFile{Theme: "dark", Color: "9af4c0"}
	if dir, e := togetherDir(); e == nil {
		if raw, e := os.ReadFile(filepath.Join(dir, "view.json")); e == nil {
			json.Unmarshal(raw, &v)
		}
	}
	return v
}

// viewMotion (11.2) reads and, with code "less" or "full", sets whether the
// Qt screens keep their animations short and few.
func viewMotion(code string) []byte {
	v := readView()
	if code == "less" || code == "full" {
		v.Motion = map[string]string{"less": "less"}[code]
		writeView(v)
	}
	out, _ := json.Marshal(map[string]bool{"less": v.Motion == "less"})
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
	if c, _ := viewAccent.Load().(string); c != "" {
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

// problemReport writes one ZIP with what helps to understand a failure:
// versions, the event log, crash notes, Veyra logs and the panel's own data.
func (b *bridge) problemReport(w http.ResponseWriter, r *http.Request) {
	panel, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if e != nil || !json.Valid(panel) {
		http.Error(w, "Некорректные данные отчёта.", 400)
		return
	}
	// Belt and braces: the panel leaves secrets out, the bridge masks them too.
	panel = secretKeys.ReplaceAll(panel, []byte(`"$1":"…"`))
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	add := func(name string, data []byte) {
		if f, e := z.Create(name); e == nil {
			f.Write(data)
		}
	}
	var pretty bytes.Buffer
	if json.Indent(&pretty, panel, "", "  ") == nil {
		panel = pretty.Bytes()
	}
	b.Lock()
	status := b.status()
	armed, active := b.armed, b.active
	b.Unlock()
	info := fmt.Sprintf("Veyra Together %s\nВремя: %s\nСистема: %s/%s, %s, ЦП: %d\nGo: %s\nXbox V2: %s, управление передано: %v, ввод идёт: %v\n",
		togetherVersion, time.Now().Format(time.RFC3339), runtime.GOOS, runtime.GOARCH, osVersion(), runtime.NumCPU(), runtime.Version(), status, armed, active)
	add("report.txt", []byte(info))
	add("panel.json", panel)
	add("events.txt", []byte(strings.Join(eventLines(), "\n")+"\n"))
	if data, e := json.MarshalIndent(stats.snapshot(), "", "  "); e == nil {
		add("input-stats.json", data)
	}
	// crash notes and VTPlay dumps, newest first
	if dir, e := togetherDir(); e == nil {
		files, _ := filepath.Glob(filepath.Join(dir, "crash-*"))
		sort.Sort(sort.Reverse(sort.StringSlice(files)))
		for i, f := range files {
			if i >= 6 {
				break
			}
			if data, e := readTail(f, 8<<20); e == nil {
				add("crash/"+filepath.Base(f), data)
			}
		}
	}
	if exe, e := os.Executable(); e == nil {
		logs, _ := filepath.Glob(filepath.Join(filepath.Dir(exe), "..", "logs", "*.log"))
		for _, f := range logs {
			if data, e := readTail(f, 1<<20); e == nil {
				add("veyra-logs/"+filepath.Base(f), data)
			}
		}
	}
	if z.Close() != nil {
		http.Error(w, "Не удалось собрать отчёт.", 500)
		return
	}
	path := filepath.Join(reportDir(), "VeyraTogether-report-"+time.Now().Format("20060102-150405")+".zip")
	if e = os.WriteFile(path, buf.Bytes(), 0600); e != nil {
		http.Error(w, "Не удалось сохранить отчёт: "+e.Error(), 500)
		return
	}
	lastReport.Store(path)
	logEvent("report saved: %s", filepath.Base(path))
	fmt.Fprint(w, path)
}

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

func revealReport(w http.ResponseWriter) {
	path, _ := lastReport.Load().(string)
	if path == "" {
		http.Error(w, "Отчёт ещё не сохранён.", 409)
		return
	}
	if e := reveal(path); e != nil {
		http.Error(w, "Не удалось открыть папку.", 500)
		return
	}
	fmt.Fprint(w, "ok")
}

// assistRoutes serves the routes above; false when the path is not one of them.
func (b *bridge) assistRoutes(w http.ResponseWriter, r *http.Request) bool {
	switch r.URL.Path {
	case "/releases":
		releases(w)
	case "/open-release":
		openRelease(w, r)
	case "/view":
		saveView(w, r)
	case "/report":
		b.problemReport(w, r)
	case "/report-reveal":
		revealReport(w)
	case "/update":
		updateAPI(w, r)
	case "/ng":
		body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
		w.Header().Set("Content-Type", "application/json")
		w.Write(guest.command(body))
	case "/log":
		body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 2048))
		logEvent("panel: %s", strings.ToValidUTF8(string(body), "?"))
		fmt.Fprint(w, "ok")
	default:
		return false
	}
	return true
}
