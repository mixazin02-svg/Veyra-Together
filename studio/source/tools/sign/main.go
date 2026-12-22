// SPDX-License-Identifier: GPL-3.0-only

// Command sign (11.0) writes and signs the update manifest in the release
// workflow, and makes the key pair once:
//
//	go run ./tools/sign keygen            prints the secret seed and the public key
//	go run ./tools/sign TAG PACK.zip [FILES.json]  writes update-manifest.json and .sig
//
// The seed comes from VT_SIGN_KEY (base64, 32 bytes); it never leaves the
// GitHub secret. The public key goes into updateSignKey (updater.go).
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "keygen" {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			fail(err)
		}
		fmt.Println("VT_SIGN_KEY (secret):", base64.StdEncoding.EncodeToString(priv.Seed()))
		fmt.Println("updateSignKey (public):", base64.StdEncoding.EncodeToString(pub))
		return
	}
	if len(os.Args) != 3 && len(os.Args) != 4 {
		fail(fmt.Errorf("usage: sign keygen | sign TAG PACK.zip [FILES.json]"))
	}
	seed, err := base64.StdEncoding.DecodeString(os.Getenv("VT_SIGN_KEY"))
	if err != nil || len(seed) != ed25519.SeedSize {
		fail(fmt.Errorf("VT_SIGN_KEY is not a base64 seed of 32 bytes"))
	}
	f, err := os.Open(os.Args[2])
	if err != nil {
		fail(err)
	}
	h := sha256.New()
	n, err := io.Copy(h, f)
	f.Close()
	if err != nil {
		fail(err)
	}
	m := map[string]any{"tag": os.Args[1], "pack": filepath.Base(os.Args[2]), "size": n, "sha256": hex.EncodeToString(h.Sum(nil))}
	if len(os.Args) == 4 { // 13.4: the list of files for small updates
		b, err := os.ReadFile(os.Args[3])
		if err != nil {
			fail(err)
		}
		s := sha256.Sum256(b)
		m["files"] = hex.EncodeToString(s[:])
	}
	data, _ := json.MarshalIndent(m, "", " ")
	sig := ed25519.Sign(ed25519.NewKeyFromSeed(seed), data)
	dir := filepath.Dir(os.Args[2])
	if err := os.WriteFile(filepath.Join(dir, "update-manifest.json"), data, 0o644); err != nil {
		fail(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "update-manifest.json.sig"), []byte(base64.StdEncoding.EncodeToString(sig)), 0o644); err != nil {
		fail(err)
	}
	fmt.Println("signed", filepath.Base(os.Args[2]))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "sign:", err)
	os.Exit(1)
}
