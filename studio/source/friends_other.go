// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package main

// Outside Windows (tests) friend keys stay plain; friends_windows.go seals them.

const keySealing = false

func sealKey(string) (string, bool) { return "", false }

func openKey(string) (string, bool) { return "", false }
