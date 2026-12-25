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

// testHome moves the user's folders of Linux and Windows into a temporary one.
func testHome(t *testing.T) string {
	home := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE"} {
		t.Setenv(k, home)
	}
	for _, k := range []string{"XDG_CACHE_HOME", "LOCALAPPDATA"} {
		t.Setenv(k, filepath.Join(home, "cache"))
	}
	return home
}

func TestAssistReleases(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `[{"tag_name":"v9.3.3-alpha.1","name":"9.3.3","body":"notes","html_url":"https://github.com/mixazin02-svg/Veyra-Together/releases/tag/v9.3.3-alpha.1","prerelease":true,"assets":[{"name":"a.zip","size":5}]},
		{"tag_name":"draft","draft":true,"html_url":"https://github.com/mixazin02-svg/Veyra-Together/releases/tag/draft"},
		{"tag_name":"evil","html_url":"https://evil.example/x"}]`)
	}))
	defer srv.Close()
	releasesURL = srv.URL
	defer func() { releasesURL = releasesAPI }()
	data, err := fetchReleases()
	var out struct {
		Current  string        `json:"current"`
		Releases []releaseInfo `json:"releases"`
	}
	if err != nil || json.Unmarshal(data, &out) != nil || out.Current != togetherVersion || len(out.Releases) != 1 || out.Releases[0].Tag != "v9.3.3-alpha.1" || out.Releases[0].Assets[0].Size != 5 {
		t.Fatalf("releases: %s %v", data, err)
	}
}

func TestAssistViewAndReport(t *testing.T) {
	home := testHome(t)
	os.MkdirAll(filepath.Join(home, "Downloads"), 0700)
	setViewTheme("light")
	setViewLang("en")
	setViewAccent("9cc3ff")
	if !strings.Contains(strings.Join(playerEnv(), " "), "VT_ACCENT=9cc3ff") {
		t.Fatal("the player does not get the accent")
	}
	if data, e := os.ReadFile(filepath.Join(home, "cache", "VeyraTogether", "view.json")); e != nil || !strings.Contains(string(data), `"lang":"en"`) {
		t.Fatalf("view.json: %s %v", data, e)
	}
	func() { defer guard("test"); panic("boom") }()
	logEvent("hello %d", 42)
	path, e := writeReport([]byte(`{"note":"тест","settings":{"apiKey":"SECRET1","turnPass":"SECRET2"}}`))
	if e != nil {
		t.Fatal(e)
	}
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
	home := testHome(t)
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
// theme; the theme switch and the accent keep it.
// 13.4: the accent is chosen on the Qt settings page; the rest of the view stays.
func TestViewAccent(t *testing.T) {
	testHome(t)
	setViewTheme("light")
	setViewAccent("b9a5ff")
	setViewAccent("red")
	if v := readView(); v.Color != "b9a5ff" || v.Theme != "light" {
		t.Fatal(v)
	}
}

func TestViewDraw(t *testing.T) {
	testHome(t)
	for _, c := range []struct{ code, want string }{{"", `{"keep":false}`}, {"keep", `{"keep":true}`}, {"", `{"keep":true}`}, {"other", `{"keep":true}`}, {"ask", `{"keep":false}`}} {
		if got := string(viewDraw(c.code)); got != c.want {
			t.Fatalf("%q: %s, not %s", c.code, got, c.want)
		}
	}
}

func TestViewMotion(t *testing.T) {
	testHome(t)
	if string(viewMotion("")) != `{"calm":false,"less":false}` {
		t.Fatal("default")
	}
	if string(viewMotion("less")) != `{"calm":false,"less":true}` {
		t.Fatal("set")
	}
	setViewTheme("light")
	setViewAccent("9cc3ff")
	if string(viewMotion("other")) != `{"calm":false,"less":true}` {
		t.Fatal("lost")
	}
	if string(viewMotion("full")) != `{"calm":false,"less":false}` {
		t.Fatal("unset")
	}
}
