// SPDX-License-Identifier: GPL-3.0-only
package main

import "errors"

func reveal(string) error { return errors.New("not supported") }
func osVersion() string   { return "Linux (test)" }
