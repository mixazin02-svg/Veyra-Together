// SPDX-License-Identifier: GPL-3.0-only

// Command filelist (13.4) writes the list of files the updater compares an
// installation with (updatelist.go), in the release workflow:
//
//	go run ./tools/filelist TAG OUT.json UPDATE.zip [ENGINE-OVERLAY.zip]
//
// Each file has its SHA-256 and the place of its data in the ZIP, so the
// updater can take one file out of the release without the rest.
package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type file struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	At     int64  `json:"at"`
	Packed int64  `json:"packed"`
	Stored bool   `json:"stored,omitempty"`
}

type pack struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Engine bool   `json:"engine,omitempty"`
	Files  []file `json:"files"`
}

func main() {
	if len(os.Args) != 4 && len(os.Args) != 5 {
		fail(fmt.Errorf("usage: filelist TAG OUT.json UPDATE.zip [ENGINE-OVERLAY.zip]"))
	}
	var packs []pack
	for i, name := range os.Args[3:] {
		p, err := read(name)
		if err != nil {
			fail(fmt.Errorf("%s: %w", name, err))
		}
		p.Engine = i > 0
		packs = append(packs, p)
	}
	data, _ := json.Marshal(map[string]any{"tag": os.Args[1], "packs": packs})
	if err := os.WriteFile(os.Args[2], data, 0o644); err != nil {
		fail(err)
	}
	for _, p := range packs {
		fmt.Printf("%s: %d files\n", p.Name, len(p.Files))
	}
}

func read(name string) (pack, error) {
	p := pack{Name: filepath.Base(name)}
	info, err := os.Stat(name)
	if err != nil {
		return p, err
	}
	p.Size = info.Size()
	z, err := zip.OpenReader(name)
	if err != nil {
		return p, err
	}
	defer z.Close()
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rel, ok := strings.CutPrefix(f.Name, "Veyra-Together/")
		if !ok || f.Method != zip.Deflate && f.Method != zip.Store {
			return p, fmt.Errorf("%s: path or method %d", f.Name, f.Method)
		}
		at, err := f.DataOffset()
		if err != nil {
			return p, err
		}
		r, err := f.Open()
		if err != nil {
			return p, err
		}
		h := sha256.New()
		n, err := io.Copy(h, r) // the CRC is checked here too
		r.Close()
		if err != nil {
			return p, err
		}
		p.Files = append(p.Files, file{rel, n, hex.EncodeToString(h.Sum(nil)), at, int64(f.CompressedSize64), f.Method == zip.Store})
	}
	if len(p.Files) == 0 {
		return p, fmt.Errorf("empty")
	}
	return p, nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "filelist:", err)
	os.Exit(1)
}
