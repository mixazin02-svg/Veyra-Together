package main

import (
	"github.com/ebitengine/purego"
	"path/filepath"
)

func openSDL(dir string) (uintptr, error) {
	return purego.Dlopen(filepath.Join(dir, "libSDL3.so.0"), purego.RTLD_NOW|purego.RTLD_LOCAL)
}
func padFocused() bool { return focused() }
