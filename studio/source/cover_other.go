// SPDX-License-Identifier: GPL-3.0-only
//go:build !windows

package main

import (
	"context"
	"os/exec"
)

var coverTool = func(ctx context.Context, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, "ffmpeg", args...)
}
