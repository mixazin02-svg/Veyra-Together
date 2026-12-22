// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"path/filepath"
)

// soundTestTool is the packed ffmpeg.exe in CI (VT6_TEST).
func soundTestTool(name string) string {
	if dir := os.Getenv("VT6_TEST"); dir != "" {
		return filepath.Join(dir, name+".exe")
	}
	return name
}
