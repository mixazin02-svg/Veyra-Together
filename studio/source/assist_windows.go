// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func systemTool(name string, args ...string) *exec.Cmd {
	sys := os.Getenv("SystemRoot")
	if sys == "" {
		sys = `C:\Windows`
	}
	path := filepath.Join(sys, "System32", name)
	if name == "explorer.exe" {
		path = filepath.Join(sys, name)
	}
	return exec.Command(path, args...)
}

func openURL(url string) error {
	return systemTool("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
}

func reveal(path string) error {
	cmd := systemTool("explorer.exe")
	// explorer parses its own command line: /select,"path"
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + path + `"`}
	return cmd.Start()
}

func osVersion() string {
	var v [284 / 4]uint32
	v[0] = 284
	ok, _, _ := syscall.NewLazyDLL("ntdll.dll").NewProc("RtlGetVersion").Call(uintptr(unsafe.Pointer(&v[0])))
	if ok != 0 {
		return "Windows"
	}
	return fmt.Sprintf("Windows %d.%d.%d", v[1], v[2], v[3])
}
