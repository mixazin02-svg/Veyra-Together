// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSealKey (11.0): DPAPI seals the key, opens it again, and a 10.7 file
// with a plain key is sealed on its first load.
func TestSealKey(t *testing.T) {
	key := strings.Repeat("5a", 32)
	s, ok := sealKey(key)
	if !ok || s == "" || strings.Contains(s, key) {
		t.Fatalf("seal %v %q", ok, s)
	}
	if k, ok := openKey(s); !ok || k != key {
		t.Fatalf("open %v %q", ok, k)
	}
	if _, ok := openKey("AAAA" + s[4:]); ok {
		t.Fatal("a broken blob opened")
	}
	dir := t.TempDir()
	old := friendsDir
	friendsDir = func() (string, error) { return dir, nil }
	defer func() { friendsDir = old }()
	plain := `{"me":"Миша","friends":[{"id":"a1","name":"Петя","key":"` + key + `","added":1,"last":2}]}`
	os.WriteFile(filepath.Join(dir, "friends-v10.json"), []byte(plain), 0600)
	friendFileLock.Lock()
	f := loadFriends()
	friendFileLock.Unlock()
	if len(f.Friends) != 1 || f.Friends[0].Key != key {
		t.Fatalf("load %+v", f)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "friends-v10.json"))
	if strings.Contains(string(raw), key) || !strings.Contains(string(raw), `"sealed"`) {
		t.Fatalf("not sealed: %s", raw)
	}
	if x, ok := findFriend("a1"); !ok || x.Key != key {
		t.Fatal("sealed key does not open", x)
	}
}
