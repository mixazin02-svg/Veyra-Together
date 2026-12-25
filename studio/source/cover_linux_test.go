package main

import (
	"context"
	"os/exec"
)

func testCoverTool(tool string) func(context.Context, ...string) *exec.Cmd {
	return func(ctx context.Context, args ...string) *exec.Cmd { return exec.CommandContext(ctx, tool, args...) }
}
