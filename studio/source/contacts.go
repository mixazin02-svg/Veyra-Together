package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

var profileLock sync.Mutex

// Only reached through the same authenticated loopback POST gate as /apps.
func contacts(w http.ResponseWriter, r *http.Request) {
	profileLock.Lock()
	defer profileLock.Unlock()
	w.Header().Set("Content-Type", "application/json")
	fail := func() {
		http.Error(w, "Не удалось открыть профиль друзей. Проверь доступ к LocalAppData.", 500)
	}
	base, e := os.UserCacheDir()
	if e != nil {
		fail()
		return
	}
	dir := filepath.Join(base, "VeyraTogether")
	path := filepath.Join(dir, "friends-v4.json")
	if r.URL.Path == "/friends-read" {
		data, e := os.ReadFile(path)
		if os.IsNotExist(e) {
			w.Write([]byte("null"))
			return
		}
		if e != nil || !json.Valid(data) {
			fail()
			return
		}
		w.Write(data)
		return
	}
	data, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 32768))
	if e != nil || !json.Valid(data) {
		http.Error(w, "Некорректный профиль.", 400)
		return
	}
	if os.MkdirAll(dir, 0700) != nil {
		fail()
		return
	}
	f, e := os.CreateTemp(dir, ".friends-*")
	if e != nil {
		fail()
		return
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	if f.Close() != nil || e != nil || os.Rename(f.Name(), path) != nil {
		fail()
		return
	}
	w.Write([]byte("true"))
}
