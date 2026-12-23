package main

import (
	"os"
)

var focus = os.Getenv("VC_TEST_BLUR") != "1"

func veyraFocused() bool { return focus }

func focused() bool   { return focus }
func emergency() bool { return false }
func handChord() bool { return false }
func askKey() bool    { return false }
