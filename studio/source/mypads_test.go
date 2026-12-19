// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMyPads(t *testing.T) {
	dir := t.TempDir()
	if got := myPadsIn(dir); len(got.Models) != 0 || !strings.HasPrefix(got.Dir, "file:///") || !strings.HasSuffix(got.Dir, "/") {
		t.Fatalf("empty folder: %+v", got)
	}
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("Pad_series.qml", "PadParts {}")
	write("series.js", "var pad = {}")
	write("Pad_ps4.qml", "PadParts {}") // no data: not offered
	write("Pad_ps5.qml", "")
	write("ps5.js", "var pad = {}")
	write("Pad_evil.qml", "PadParts {}")
	write("evil.js", "var pad = {}")
	got := myPadsIn(dir)
	if !got.Models["series"] || got.Models["ps4"] || got.Models["evil"] || len(got.Models) != 1 {
		t.Fatalf("models: %+v", got.Models)
	}
	if b := string(myPadsJSON()); !strings.Contains(b, `"models":`) {
		t.Fatalf("json: %s", b)
	}
}
