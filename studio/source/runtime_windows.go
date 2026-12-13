// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// Called once before the Qt action can open Connect or the Xbox V2 player.
// The loader reads the process environment. Never change the user's registry.
func portableWebView() {
	exe, err := os.Executable()
	if err != nil || !strings.EqualFold(filepath.Base(exe), "veyra_qml_ui.exe") {
		return
	}
	dir := filepath.Join(filepath.Dir(exe), "..", "WebView2")
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return
	}
	for _, name := range []string{"msedgewebview2.exe", "msedge.dll", "icudtl.dat"} {
		f, e := os.Stat(filepath.Join(dir, name))
		if e != nil || !f.Mode().IsRegular() || f.Size() == 0 {
			return
		}
	}
	// Microsoft requires AppContainer read/execute for unpackaged Fixed
	// Version 120+ on Windows 10. Only grant it on the public runtime files.
	var v [284]byte
	*(*uint32)(unsafe.Pointer(&v[0])) = uint32(len(v))
	ok, _, _ := syscall.NewLazyDLL("ntdll.dll").NewProc("RtlGetVersion").Call(uintptr(unsafe.Pointer(&v[0])))
	build := *(*uint32)(unsafe.Pointer(&v[12]))
	if ok == 0 && build >= 10240 && build < 22000 {
		var sys [260]uint16
		n, _, _ := kernel.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&sys[0])), uintptr(len(sys)))
		if n > 0 && n < uintptr(len(sys)) {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, filepath.Join(syscall.UTF16ToString(sys[:]), "icacls.exe"), dir, "/grant", "*S-1-15-2-1:(OI)(CI)(RX)", "*S-1-15-2-2:(OI)(CI)(RX)")
			cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
			_ = cmd.Run()
		}
	}
	_ = os.Setenv("WEBVIEW2_BROWSER_EXECUTABLE_FOLDER", dir)
}
