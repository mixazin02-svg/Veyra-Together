// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package main

import "context"

func homeRun(ctx context.Context, link *homeLink) { <-ctx.Done() }
