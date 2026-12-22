package main

import (
	"os"
	"path/filepath"
)

// The old panel wrote this flag ("Xbox Eco": 1.5 Mbit/s from the console in
// control-only mode). Nothing sets it since 10.5; one left there still counts.
func ecoFile() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "VeyraTogether", "xbox-eco.flag")
}
func ecoEnabled() bool {
	file, err := os.Stat(ecoFile())
	return err == nil && file.Mode().IsRegular()
}
