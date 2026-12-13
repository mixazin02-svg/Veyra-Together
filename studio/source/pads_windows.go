package main

import (
	"path/filepath"
	"sync"
	"syscall"
)

var nativeDLL struct {
	sync.Once
	h   syscall.Handle
	err error
}

func openSDL(dir string) (uintptr, error) {
	nativeDLL.Do(func() { nativeDLL.h, nativeDLL.err = syscall.LoadLibrary(filepath.Join(dir, "SDL3.dll")) })
	return uintptr(nativeDLL.h), nativeDLL.err
}
func padFocused() bool {
	pid := owner.Load()
	fg := foregroundPID()
	return fg != 0 && (fg == pid || fg == nativeViewer.Load())
}
