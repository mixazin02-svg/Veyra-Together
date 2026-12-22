package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNative6Eco(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("LOCALAPPDATA", temp)
	t.Setenv("XDG_CACHE_HOME", temp)
	if ecoEnabled() {
		t.Fatal("on without the flag")
	}
	if os.MkdirAll(filepath.Dir(ecoFile()), 0700) != nil || os.WriteFile(ecoFile(), nil, 0600) != nil || !ecoEnabled() {
		t.Fatal("flag of an older version ignored")
	}
	if strings.Count(adapter, "e.videoBitrate&&h.setVideoBitrate(e.videoBitrate)") != 1 {
		t.Fatal("Xbox SDK changed")
	}
}
