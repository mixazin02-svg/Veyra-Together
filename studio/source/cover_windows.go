// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"os/exec"
)

// coverTool is the packed ffmpeg.exe, below everything the game needs
// (BELOW_NORMAL_PRIORITY_CLASS); the tests put their own here.
var coverTool = func(ctx context.Context, args ...string) *exec.Cmd {
	c := nativeExe(ctx, "ffmpeg", args...)
	c.SysProcAttr.CreationFlags |= 0x00004000
	return c
}
