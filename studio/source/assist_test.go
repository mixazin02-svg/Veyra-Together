// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"archive/zip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAssistReleases(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `[{"tag_name":"v9.3.3-alpha.1","name":"9.3.3","body":"notes","html_url":"https://github.com/mixazin02-svg/Veyra-Together/releases/tag/v9.3.3-alpha.1","prerelease":true,"assets":[{"name":"a.zip","size":5}]},
		{"tag_name":"draft","draft":true,"html_url":"https://github.com/mixazin02-svg/Veyra-Together/releases/tag/draft"},
		{"tag_name":"evil","html_url":"https://evil.example/x"}]`)
	}))
	defer srv.Close()
	releasesURL = srv.URL
	defer func() { releasesURL = releasesAPI }()
	releaseCache.data = nil
	rec := httptest.NewRecorder()
	releases(rec)
	var out struct {
		Current  string        `json:"current"`
		Releases []releaseInfo `json:"releases"`
	}
	if json.Unmarshal(rec.Body.Bytes(), &out) != nil || out.Current != togetherVersion || len(out.Releases) != 1 || out.Releases[0].Tag != "v9.3.3-alpha.1" || out.Releases[0].Assets[0].Size != 5 {
		t.Fatalf("releases: %s", rec.Body)
	}
}

func TestAssistOpenReleaseRejectsOtherURLs(t *testing.T) {
	for _, u := range []string{"https://evil.example", "https://github.com/mixazin02-svg/Veyra-Together/releases/tag/v1 & calc", "file:///c:/x"} {
		rec := httptest.NewRecorder()
		openRelease(rec, httptest.NewRequest("POST", "/open-release", strings.NewReader(u)))
		if rec.Code != 400 {
			t.Fatalf("%q accepted", u)
		}
	}
}

func TestAssistViewAndReport(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	os.MkdirAll(filepath.Join(home, "Downloads"), 0700)
	bad := httptest.NewRecorder()
	saveView(bad, httptest.NewRequest("POST", "/view", strings.NewReader(`{"theme":"x","color":"zz"}`)))
	if bad.Code != 400 {
		t.Fatal("bad view accepted")
	}
	rec := httptest.NewRecorder()
	saveView(rec, httptest.NewRequest("POST", "/view", strings.NewReader(`{"theme":"light","accent":"blue","color":"9cc3ff","lang":"en"}`)))
	if rec.Code != 200 || !strings.Contains(strings.Join(playerEnv(), " "), "VT_ACCENT=9cc3ff") {
		t.Fatalf("view: %d", rec.Code)
	}
	if data, e := os.ReadFile(filepath.Join(home, "cache", "VeyraTogether", "view.json")); e != nil || !strings.Contains(string(data), `"lang":"en"`) {
		t.Fatalf("view.json: %s %v", data, e)
	}
	func() { defer guard("test"); panic("boom") }()
	logEvent("hello %d", 42)
	b := &bridge{}
	rep := httptest.NewRecorder()
	b.problemReport(rep, httptest.NewRequest("POST", "/report", strings.NewReader(`{"note":"тест","settings":{"apiKey":"SECRET1","turnPass":"SECRET2"}}`)))
	if rep.Code != 200 {
		t.Fatalf("report: %d %s", rep.Code, rep.Body)
	}
	path := rep.Body.String()
	if filepath.Dir(path) != filepath.Join(home, "Downloads") {
		t.Fatalf("report path %s", path)
	}
	z, e := zip.OpenReader(path)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	names := map[string]string{}
	for _, f := range z.File {
		r, _ := f.Open()
		data, _ := io.ReadAll(r)
		r.Close()
		names[f.Name] = string(data)
	}
	if !strings.Contains(names["events.txt"], "hello 42") || !strings.Contains(names["report.txt"], togetherVersion) || !strings.Contains(names["session.json"], "тест") {
		t.Fatalf("report contents: %v", names)
	}
	if strings.Contains(names["session.json"], "SECRET") {
		t.Fatal("secret leaked into report")
	}
	crash := false
	for n := range names {
		crash = crash || strings.HasPrefix(n, "crash/crash-")
	}
	if !crash {
		t.Fatal("crash note missing")
	}
}

// The Qt button: one report at a time, no codes or invitations inside.
func TestReportButton(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	os.MkdirAll(filepath.Join(home, "Downloads"), 0700)
	guest.update(func(s *guestState) { s.Room, s.Reply, s.Error = "482716", "VR3.SECRET", "проверка" })
	defer guest.update(func(s *guestState) { s.Room, s.Reply, s.Error = "", "", "" })
	var st struct {
		Busy        bool
		File, Error string
	}
	guest.command([]byte(`{"op":"report"}`))
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if json.Unmarshal(guest.command([]byte(`{"op":"report-state"}`)), &st); !st.Busy {
			break
		}
	}
	if st.Busy || st.Error != "" || !strings.HasPrefix(st.File, "VeyraTogether-report-") {
		t.Fatalf("%+v", st)
	}
	z, err := zip.OpenReader(filepath.Join(home, "Downloads", st.File))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	f, err := z.Open("session.json")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(f)
	if s := string(data); !strings.Contains(s, "проверка") || strings.Contains(s, "482716") || strings.Contains(s, "SECRET") {
		t.Fatal(s)
	}
}

// TestViewMotion (11.2): "Меньше анимаций" is kept in view.json next to the
// theme; the theme switch and the panel's view save keep it.
// 13.4: the accent is chosen on the Qt settings page; the rest of the view stays.
func TestViewAccent(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	setViewTheme("light")
	setViewAccent("b9a5ff")
	setViewAccent("red")
	if v := readView(); v.Color != "b9a5ff" || v.Theme != "light" {
		t.Fatal(v)
	}
}

func TestViewMotion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	if string(viewMotion("")) != `{"less":false}` {
		t.Fatal("default")
	}
	if string(viewMotion("less")) != `{"less":true}` {
		t.Fatal("set")
	}
	setViewTheme("light")
	rec := httptest.NewRecorder()
	saveView(rec, httptest.NewRequest("POST", "/view", strings.NewReader(`{"theme":"dark","color":"9cc3ff"}`)))
	if rec.Code != 200 || string(viewMotion("other")) != `{"less":true}` {
		t.Fatal("lost", rec.Code)
	}
	if string(viewMotion("full")) != `{"less":false}` {
		t.Fatal("unset")
	}
}
