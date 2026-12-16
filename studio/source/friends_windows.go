// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"encoding/base64"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 11.0: friend keys are sealed with DPAPI for the current Windows user, so a
// copied friends-v10.json opens nowhere else.

const keySealing = true

var keyEntropy = []byte("Veyra Together friend key v11")

func blob(b []byte) *windows.DataBlob {
	if len(b) == 0 {
		return &windows.DataBlob{}
	}
	return &windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
}

func takeBlob(b *windows.DataBlob) []byte {
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(b.Data)))
	return append([]byte(nil), unsafe.Slice(b.Data, b.Size)...)
}

func sealKey(key string) (string, bool) {
	if key == "" {
		return "", false
	}
	var out windows.DataBlob
	if windows.CryptProtectData(blob([]byte(key)), nil, blob(keyEntropy), 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out) != nil {
		return "", false
	}
	return base64.StdEncoding.EncodeToString(takeBlob(&out)), true
}

func openKey(sealed string) (string, bool) {
	raw, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil || len(raw) == 0 {
		return "", false
	}
	var out windows.DataBlob
	if windows.CryptUnprotectData(blob(raw), nil, blob(keyEntropy), 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out) != nil {
		return "", false
	}
	return string(takeBlob(&out)), true
}
