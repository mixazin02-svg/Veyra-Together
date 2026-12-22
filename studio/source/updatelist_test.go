// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakeRelease serves files as a GitHub release of the given tag.
type fakeRelease struct {
	tag    string
	files  map[string][]byte
	notes  string
	noList bool         // the server ignores Range
	cut    atomic.Int32 // so many answers break off in the middle
	sent   atomic.Int64 // bytes of file data sent
}

func hexSum(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func (f *fakeRelease) serve(t *testing.T) {
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	mux.HandleFunc("/api/"+f.tag, func(w http.ResponseWriter, r *http.Request) {
		var assets []map[string]any
		for n, b := range f.files {
			assets = append(assets, map[string]any{"name": n, "size": len(b), "digest": "sha256:" + hexSum(b), "browser_download_url": srv.URL + "/dl/" + f.tag + "/" + n})
		}
		json.NewEncoder(w).Encode(map[string]any{"tag_name": f.tag, "body": f.notes, "assets": assets})
	})
	mux.HandleFunc("/dl/", func(w http.ResponseWriter, r *http.Request) {
		b := f.files[filepath.Base(r.URL.Path)]
		if f.noList {
			r.Header.Del("Range")
		}
		if f.cut.Load() > 0 && len(b) > 1000 {
			f.cut.Add(-1)
			var from, to int
			if _, err := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &from, &to); err == nil {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, to, len(b)))
				b = b[from : to+1]
				w.Header().Set("Content-Length", fmt.Sprint(len(b)))
				w.WriteHeader(206)
			} else {
				w.Header().Set("Content-Length", fmt.Sprint(len(b)))
			}
			n, _ := w.Write(b[:len(b)/3])
			f.sent.Add(int64(n))
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		}
		c := &countWriter{ResponseWriter: w, n: &f.sent}
		http.ServeContent(c, r, "", time.Time{}, bytes.NewReader(b))
	})
	t.Cleanup(srv.Close)
	a, b := releaseTagAPI, downloadPrefix
	t.Cleanup(func() { releaseTagAPI, downloadPrefix = a, b })
	releaseTagAPI, downloadPrefix = srv.URL+"/api/", srv.URL+"/dl/"
}

type countWriter struct {
	http.ResponseWriter
	n *atomic.Int64
}

func (c *countWriter) Write(p []byte) (int, error) {
	n, err := c.ResponseWriter.Write(p)
	c.n.Add(int64(n))
	return n, err
}

func makeList(t *testing.T, tag string, packs ...string) []byte {
	t.Helper()
	out := filepath.Join(t.TempDir(), "l.json")
	cmd := exec.Command("go", append([]string{"run", "-mod=mod", "./tools/filelist", tag, out}, packs...)...)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("filelist: %v %s", err, b)
	}
	b, _ := os.ReadFile(out)
	return b
}

func runUpdate(t *testing.T, root, tag string) updateState {
	t.Helper()
	saved, pause := updateRoot, fetchPause
	defer func() { updateRoot, fetchPause = saved, pause }()
	updateRoot = func() (string, error) { return root, nil }
	fetchPause = 5 * time.Millisecond
	updater.Lock()
	updater.st = updateState{}
	updater.Unlock()
	if err := startUpdate(tag); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(60 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if st := updateStatus(); st.Phase == "ready" || st.Phase == "error" {
			return st
		}
	}
	t.Fatalf("the update hangs: %+v", updateStatus())
	return updateState{}
}

func noise(n int, seed uint64) string {
	r := rand.New(rand.NewPCG(seed, 1))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return string(b)
}

func TestSmallUpdate(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const tag = "v99.0.0-alpha.1"
	big := noise(400_000, 1)
	link := noise(60_000, 2)
	pack := makePack(t, map[string]string{
		"Veyra-Together/app/VeyraLink.dll":           link,
		"Veyra-Together/app/Native6/avfilter-12.dll": big,
		"Veyra-Together/app/veyra_qml_ui.exe":        "official player",
		"Veyra-Together/app/qml/Veyra/Home.qml":      strings.Repeat("Item {}\n", 900),
		"Veyra-Together/START-RU.txt":                "start",
	})
	engine := makePack(t, map[string]string{"Veyra-Together/app/veyra_qml_ui.exe": "player with together-stream, new"})
	dir := t.TempDir()
	packName, engineName := "Veyra-Together-99-Alpha-update.zip", "Veyra-Together-99-Alpha-engine-overlay.zip"
	os.WriteFile(filepath.Join(dir, packName), pack, 0o644)
	os.WriteFile(filepath.Join(dir, engineName), engine, 0o644)
	list := makeList(t, tag, filepath.Join(dir, packName), filepath.Join(dir, engineName))
	listName := "Veyra-Together-99-Alpha-files.json"
	release := func() *fakeRelease {
		return &fakeRelease{tag: tag, notes: "SHA-256 пакета обновления · " + hexSum(pack) + "\nSHA-256 списка файлов · " + hexSum(list),
			files: map[string][]byte{packName: pack, engineName: engine, listName: list}}
	}
	install := func(player string) string {
		root := t.TempDir()
		for name, body := range map[string]string{"app/VeyraLink.dll": "old", "app/Native6/avfilter-12.dll": big, "app/veyra_qml_ui.exe": player,
			"app/qml/Veyra/Home.qml": "old", "START-RU.txt": "start", "mine.txt": "mine"} {
			p := filepath.Join(root, filepath.FromSlash(name))
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.WriteFile(p, []byte(body), 0o644)
		}
		return root
	}
	read := func(root, p string) string {
		b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		return string(b)
	}
	good := func(root, player string) {
		t.Helper()
		if read(root, "app/VeyraLink.dll") != link || read(root, "app/Native6/avfilter-12.dll") != big || read(root, "app/veyra_qml_ui.exe") != player ||
			!strings.HasPrefix(read(root, "app/qml/Veyra/Home.qml"), "Item") || read(root, "mine.txt") != "mine" {
			t.Fatal("wrong files after the update")
		}
		if left, _ := filepath.Glob(filepath.Join(root, "app", ".vt-update-*")); len(left) != 0 {
			t.Fatal("staging left behind")
		}
	}

	t.Run("changed files only", func(t *testing.T) {
		r := release()
		r.serve(t)
		root := install("official player")
		st := runUpdate(t, root, tag)
		if st.Phase != "ready" || st.Files != 2 || st.Full != int64(len(pack)) || st.Got != st.Total || st.Total > 70_000 {
			t.Fatalf("%+v", st)
		}
		good(root, "official player")
		if n := r.sent.Load(); n > 70_000+int64(len(list)) {
			t.Fatalf("%d bytes sent", n)
		}
	})
	t.Run("the connection breaks", func(t *testing.T) {
		r := release()
		r.cut.Store(4)
		r.serve(t)
		root := install("official player")
		if st := runUpdate(t, root, tag); st.Phase != "ready" || st.Files != 2 {
			t.Fatalf("%+v", st)
		}
		good(root, "official player")
	})
	t.Run("the engine is kept", func(t *testing.T) {
		release().serve(t)
		root := install("player with together-stream, old")
		if st := runUpdate(t, root, tag); st.Phase != "ready" || st.Files != 3 {
			t.Fatalf("%+v", st)
		}
		good(root, "player with together-stream, new")
	})
	t.Run("no ranges: the full pack", func(t *testing.T) {
		r := release()
		r.noList = true
		r.cut.Store(2)
		r.serve(t)
		root := install("official player")
		if st := runUpdate(t, root, tag); st.Phase != "ready" || st.Files != 5 || st.Full != 0 || st.Got != int64(len(pack)) {
			t.Fatalf("%+v", st)
		}
		good(root, "official player")
	})
	t.Run("a changed byte", func(t *testing.T) {
		r := release()
		bad := bytes.Clone(pack)
		z, _ := zip.NewReader(bytes.NewReader(pack), int64(len(pack)))
		for _, f := range z.File {
			if strings.HasSuffix(f.Name, "VeyraLink.dll") {
				at, _ := f.DataOffset()
				bad[at+30_000] ^= 1
			}
		}
		r.files[packName] = bad
		r.notes = "SHA-256 списка файлов · " + hexSum(list)
		r.serve(t)
		root := install("official player")
		if st := runUpdate(t, root, tag); st.Phase != "error" || !strings.Contains(st.Error, "VeyraLink.dll") || read(root, "app/VeyraLink.dll") != "old" {
			t.Fatalf("%+v", st)
		}
	})
	t.Run("a changed list", func(t *testing.T) {
		r := release()
		r.notes = "SHA-256 списка файлов · " + strings.Repeat("0", 64)
		r.serve(t)
		root := install("official player")
		// the notes and GitHub disagree: the list is not used, the pack is
		if st := runUpdate(t, root, tag); st.Phase != "ready" || st.Files != 5 {
			t.Fatalf("%+v", st)
		}
	})
	t.Run("bad lists", func(t *testing.T) {
		all := map[string]packAsset{packName: {Name: packName, Size: int64(len(pack))}, engineName: {Name: engineName, Size: int64(len(engine))}}
		if _, err := readList(list, tag, all); err != nil {
			t.Fatal(err)
		}
		for _, change := range [][2]string{
			{`"app/VeyraLink.dll"`, `"app/../../VeyraLink.dll"`}, {`"START-RU.txt"`, `"app/veyralink.dll"`}, {tag, "v98.0.0"},
			{packName, "other-update.zip"}, {`"START-RU.txt"`, `"C:/x"`}, {`"app/VeyraLink.dll"`, `"app/Other.dll"`}, {`"at":`, `"at":9`},
		} {
			if _, err := readList(bytes.ReplaceAll(list, []byte(change[0]), []byte(change[1])), tag, all); err == nil {
				t.Fatal("accepted", change)
			}
		}
	})
}

// With VT_PACKS="old.zip new.zip overlay.zip" the real packs go through it.
func TestRealPacks(t *testing.T) {
	names := strings.Fields(os.Getenv("VT_PACKS"))
	if len(names) != 3 {
		t.Skip("VT_PACKS is not set")
	}
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const tag = "v99.0.0-alpha.1"
	for _, engine := range []bool{false, true} {
		root := t.TempDir()
		for i, name := range names {
			if i == 1 || i == 2 && !engine {
				continue
			}
			z, err := zip.OpenReader(name)
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range z.File {
				if f.FileInfo().IsDir() {
					continue
				}
				p := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(f.Name, packPrefix)))
				os.MkdirAll(filepath.Dir(p), 0o755)
				r, _ := f.Open()
				b, _ := io.ReadAll(r)
				r.Close()
				os.WriteFile(p, b, 0o644)
			}
			z.Close()
		}
		dir := t.TempDir()
		a, b := filepath.Join(dir, "x-update.zip"), filepath.Join(dir, "x-engine-overlay.zip")
		files := map[string][]byte{}
		for from, to := range map[string]string{names[1]: a, names[2]: b} {
			data, err := os.ReadFile(from)
			if err != nil {
				t.Fatal(err)
			}
			os.WriteFile(to, data, 0o644)
			files[filepath.Base(to)] = data
		}
		list := makeList(t, tag, a, b)
		files["x-files.json"] = list
		r := &fakeRelease{tag: tag, files: files, notes: "SHA-256 списка файлов · " + hexSum(list)}
		r.serve(t)
		st := runUpdate(t, root, tag)
		t.Logf("engine %v: %+v, sent %.1f MB, list %d KB", engine, st, float64(r.sent.Load())/1e6, len(list)>>10)
		if st.Phase != "ready" || r.sent.Load() > 12_000_000 {
			t.Fatal("not a small update")
		}
		l, _ := readList(list, tag, map[string]packAsset{"x-update.zip": {Size: int64(len(files["x-update.zip"]))}, "x-engine-overlay.zip": {Size: int64(len(files["x-engine-overlay.zip"]))}})
		if left := changedFiles(root, l, engine); len(left) != 0 {
			t.Fatalf("%d files differ after the update: %v", len(left), left[0].file.Path)
		}
	}
}
