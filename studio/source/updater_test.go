// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func makePack(t *testing.T, files map[string]string) []byte {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	z.Close()
	return buf.Bytes()
}

func TestVersionOrder(t *testing.T) {
	for _, c := range [][2]string{{"v10.2.0-alpha.1", "10.1.0-alpha.1"}, {"v10.1.0", "10.1.0-alpha.9"}, {"v10.1.0-alpha.2", "10.1.0-alpha.1"}, {"v11.0.0-alpha.1", "10.9.9"}} {
		if !newerVersion(c[0], c[1]) || newerVersion(c[1], c[0]) {
			t.Fatal(c)
		}
	}
	if newerVersion("v10.1.0-alpha.1", "10.1.0-alpha.1") {
		t.Fatal("same version")
	}
}

func TestPackPaths(t *testing.T) {
	for _, bad := range []string{"Veyra-Together/../x.dll", "other/app/VeyraLink.dll", "Veyra-Together/app/../../x", "Veyra-Together/C:/x", "Veyra-Together/app\\x.dll", "Veyra-Together/app/a.vtold"} {
		data := makePack(t, map[string]string{"Veyra-Together/app/VeyraLink.dll": "x", bad: "y"})
		z, _ := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if _, err := packFiles(z); err == nil {
			t.Fatal("accepted", bad)
		}
	}
	data := makePack(t, map[string]string{"Veyra-Together/START-RU.txt": "x"})
	z, _ := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if _, err := packFiles(z); err == nil {
		t.Fatal("pack without VeyraLink.dll accepted")
	}
}

func TestOneClickUpdate(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "app", "Native6"), 0o755)
	os.WriteFile(filepath.Join(root, "app", "VeyraLink.dll"), []byte("old link"), 0o644)
	os.WriteFile(filepath.Join(root, "app", "VeyraLink.dll.vtold"), []byte("older"), 0o644)
	os.WriteFile(filepath.Join(root, "keep.txt"), []byte("mine"), 0o644)
	pack := makePack(t, map[string]string{
		"Veyra-Together/app/VeyraLink.dll":          "new link",
		"Veyra-Together/app/Native6/VTPlay.exe":     "new player",
		"Veyra-Together/app/qml/Veyra/HomePage.qml": "qml",
		"Veyra-Together/START-RU.txt":               "start",
	})
	sum := sha256.Sum256(pack)
	tag := "v99.0.0-alpha.1"
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	defer srv.Close()
	hash := hex.EncodeToString(sum[:])
	mux.HandleFunc("/api/"+tag, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"tag_name": tag, "body": "notes\nSHA-256 пакета обновления · " + hash, "assets": []map[string]any{
			{"name": "Veyra-Together-99-Alpha-NVIDIA-win64-portable.zip", "size": 10, "browser_download_url": srv.URL + "/dl/" + tag + "/full.zip"},
			{"name": "Veyra-Together-99-Alpha-update.zip", "size": len(pack), "browser_download_url": srv.URL + "/dl/" + tag + "/Veyra-Together-99-Alpha-update.zip"},
		}})
	})
	mux.HandleFunc("/dl/", func(w http.ResponseWriter, r *http.Request) { w.Write(pack) })
	defer func(a, b string, c func() (string, error)) { releaseTagAPI, downloadPrefix, updateRoot = a, b, c }(releaseTagAPI, downloadPrefix, updateRoot)
	releaseTagAPI, downloadPrefix = srv.URL+"/api/", srv.URL+"/dl/"
	updateRoot = func() (string, error) { return root, nil }
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	if err := startUpdate("v1.0.0"); err == nil {
		t.Fatal("older version accepted")
	}
	if err := startUpdate(tag); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for st := updateStatus(); st.Phase != "ready"; st = updateStatus() {
		if st.Phase == "error" || time.Now().After(deadline) {
			t.Fatalf("%+v", st)
		}
		time.Sleep(20 * time.Millisecond)
	}
	read := func(p string) string { b, _ := os.ReadFile(filepath.Join(root, p)); return string(b) }
	if read("app/VeyraLink.dll") != "new link" || read("app/Native6/VTPlay.exe") != "new player" || read("START-RU.txt") != "start" || read("keep.txt") != "mine" {
		t.Fatal("files not replaced")
	}
	if read("app/VeyraLink.dll.vtold") != "old link" {
		t.Fatal("old copy not kept for the running process")
	}
	if st := updateStatus(); st.Files != 4 || st.Got != int64(len(pack)) {
		t.Fatalf("%+v", st)
	}
	stages, _ := filepath.Glob(filepath.Join(root, "app", ".vt-update-*"))
	if len(stages) != 0 {
		t.Fatal("staging left behind")
	}
	cleanupOld(root)
	if _, err := os.Stat(filepath.Join(root, "app", "VeyraLink.dll.vtold")); err == nil {
		t.Fatal("old copy not cleaned")
	}

	// a corrupted download is refused and changes nothing
	pack[len(pack)/2] ^= 0xff
	updater.st = updateState{}
	if err := startUpdate(tag); err != nil {
		t.Fatal(err)
	}
	for st := updateStatus(); st.Phase != "error"; st = updateStatus() {
		if st.Phase == "ready" {
			t.Fatal("corrupted pack installed")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(updateStatus().Error, "Контрольная сумма") || read("app/VeyraLink.dll") != "new link" {
		t.Fatalf("%+v", updateStatus())
	}
}
