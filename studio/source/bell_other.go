//go:build !windows

package main

import "time"

func bellCan() bool               { return false }
func bellExe() string             { return "" }
func bellAuto() (bool, string)    { return false, "" }
func setBellAuto(bool) error      { return nil }
func bellRunning() bool           { return false }
func bellQuit(time.Duration) bool { return true }
func bellStart() error            { return nil }
func bellHush(time.Duration)      {}
func bellHold()                   {}
func bellMain() int               { return 0 }
