// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
)

// 11.5: 3D gamepads of your own. studio/pads3d/cad_pads.py turns a CAD model
// into my-pads/Pad_<model>.qml + <model>.js next to Veyra.exe; the gamepad
// check then shows it in place of the built-in one. The folder is outside
// app/, so updates keep it.
var myPadModels = []string{"series", "one", "x360", "ps5", "ps4", "ps3", "switch"}

type myPads struct {
	Dir    string          `json:"dir"`
	Models map[string]bool `json:"models"`
}

func myPadsDir() string {
	if root, err := installRoot(); err == nil {
		return filepath.Join(root, "my-pads")
	}
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(filepath.Dir(exe)), "my-pads")
	}
	return ""
}

func myPadsIn(dir string) myPads {
	out := myPads{Models: map[string]bool{}}
	if dir == "" {
		return out
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(dir) + "/"}
	if filepath.VolumeName(dir) != "" {
		u.Path = "/" + u.Path // file:///C:/...
	}
	out.Dir = u.String()
	for _, m := range myPadModels {
		qml, js := filepath.Join(dir, "Pad_"+m+".qml"), filepath.Join(dir, m+".js")
		if a, err := os.Stat(qml); err == nil && a.Mode().IsRegular() && a.Size() > 0 {
			if b, err := os.Stat(js); err == nil && b.Mode().IsRegular() && b.Size() > 0 {
				out.Models[m] = true
			}
		}
	}
	return out
}

func myPadsJSON() []byte {
	b, _ := json.Marshal(myPadsIn(myPadsDir()))
	return b
}
