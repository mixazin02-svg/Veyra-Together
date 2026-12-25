// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestOneClickPrune (17.1): files of older versions go from Together's own
// folders, and only with a list of the package that can be trusted.
func TestOneClickPrune(t *testing.T) {
	root := t.TempDir()
	write := func(p, s string) {
		p = filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	there := func(p string) bool { _, err := os.Stat(filepath.Join(root, filepath.FromSlash(p))); return err == nil }
	q := "app/qml/Veyra/"
	for _, p := range []string{"Main.qml", "Mine.qml", "together/Shell.qml", "together/Shell.qmlc", "together/Old.qmlc", "together/pad3d/big.mesh", "pads/series/base.png", "pads/my/own.png"} {
		write(q+p, p)
	}
	write("app/qml/Together/art/scenes/lake-dark.jpg", "17.0") // 18.0
	write("app/note.txt", "a file of the person")
	for _, bad := range []string{"", "{", `{"files":[]}`, `{"files":[{"path":"qml/Veyra/Main.qml"}]}`} {
		if bad != "" {
			write("app/package-manifest.json", bad)
		}
		if n := pruneScreens(root); n != 0 {
			t.Fatalf("%q removed %d files", bad, n)
		}
	}
	write("app/package-manifest.json", `{"files":[{"path":"qml/Veyra/Main.qml"},{"path":"qml\\Veyra\\together\\Shell.qml"},{"path":"qml/veyra/together/shell.qmlc"}]}`)
	if n := pruneScreens(root); n != 5 {
		t.Fatalf("removed %d files, not 5", n)
	}
	for p, want := range map[string]bool{q + "Main.qml": true, q + "Mine.qml": true, q + "together/Shell.qml": true, q + "together/Shell.qmlc": true, "app/note.txt": true,
		q + "together/Old.qmlc": false, q + "together/pad3d": false, q + "pads": false, "app/qml/Together/art/scenes": false} {
		if there(p) != want {
			t.Fatalf("%s: there %v, not %v", p, !want, want)
		}
	}
	if n := pruneScreens(root); n != 0 {
		t.Fatalf("a second pass removed %d files", n)
	}
}
