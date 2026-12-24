// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package main

import "time"

var eyeBegan = time.Now()

func eyeName() string { return "" }

var eyeWatch = func(on bool) bool { return false } // the tests put their own in

func eyeClock() int64 { return time.Since(eyeBegan).Microseconds() + 1 }
