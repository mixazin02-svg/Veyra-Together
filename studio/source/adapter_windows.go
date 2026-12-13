package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// 3.0.2's Qt plugin also sets this variable after VeyraStart returns.
// Publish a fully closed file that the native read-only loader can reopen.
func installPlayer(port, key string) {
	playerFailed.Store(true)
	dir, err := os.UserCacheDir()
	if err != nil {
		return
	}
	dir = filepath.Join(dir, "VeyraTogether", "Players")
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	items, _ := os.ReadDir(dir)
	for _, item := range items {
		if info, e := item.Info(); e == nil && info.Mode().IsRegular() && strings.HasPrefix(item.Name(), "xbox-") && filepath.Ext(item.Name()) == ".js" && time.Since(info.ModTime()) > 24*time.Hour {
			os.Remove(filepath.Join(dir, item.Name()))
		}
	}
	f, err := os.CreateTemp(dir, "xbox-*.js")
	if err != nil {
		return
	}
	code := playerCode(port, key)
	_, err = f.WriteString(code)
	if f.Close() != nil || err != nil {
		os.Remove(f.Name())
		return
	}
	path := f.Name()
	ptr, err := syscall.UTF16PtrFromString(path)
	if err != nil || len(syscall.StringToUTF16(path)) > 520 {
		return
	}
	h, err := syscall.CreateFile(ptr, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return
	}
	locked := os.NewFile(uintptr(h), path)
	data, err := io.ReadAll(locked)
	if err != nil || string(data) != code {
		locked.Close()
		return
	}
	name := "VEYRA_XBOX_PLAYER_JS"
	publish := func() {
		if err := syscall.Setenv(name, path); err != nil {
			playerFailed.Store(true)
			return
		}
		playerFailed.Store(false)
	}
	publish()
	go func() {
		for _, delay := range []time.Duration{50 * time.Millisecond, 200 * time.Millisecond, time.Second, 3 * time.Second} {
			time.Sleep(delay)
			if actual, _ := syscall.Getenv(name); actual != path {
				publish()
			}
		}

	}()
	playerLock = locked
}

var playerLock *os.File
