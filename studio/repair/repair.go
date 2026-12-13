// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed patch.zip
var payload []byte

func check(root string) error {
	data, err := os.ReadFile(filepath.Join(root, "app", "package-manifest.json"))
	if err != nil {
		return err
	}
	switch fmt.Sprintf("%x", sha256.Sum256(data)) {
	case "20486982a0c9c30c0e9640485592ace7aaab91ced644e372350c2b5ae42a73cb", "454b0b585c929170fcc9708cfeb5ae25152355c194ffa884c7d63ec1d25ad3a6", "4ca8ac61d0be47012fad497b821f2f47cbc16d51ad51073d94ffd85604d6380b", "a64f4485621d5b6f65928f348b0bb57e006044aca32a4dfdada3528544c5a9b6":
	default:
		return fmt.Errorf("Неизвестный состав пакета. Используйте отдельную папку с Veyra Together 2.2.5 NVIDIA")
	}

	for name, want := range map[string]string{
		"Veyra.exe":            "c339aeed23088c2266fa3cf1b9ee9903586fb68d25de70012ebdaa4ea8f62325",
		"app/veyra_qml_ui.exe": "a7a554dac84f3c83cd5e8262502dfa6fb90d8c5fb67a9be60951c58c99a47fdb",
	} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return err
		}
		if fmt.Sprintf("%x", sha256.Sum256(data)) != want {
			return fmt.Errorf("Другая версия %s. Нужна Veyra Together 2.2.5 NVIDIA.", name)
		}
	}
	return nil
}

func restore(root string) (string, error) {
	if err := check(root); err != nil {
		return "", err
	}
	z, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return "", err
	}
	backup, err := os.MkdirTemp(root, "Backup-Together-")
	if err != nil {
		return "", err
	}
	type entry struct {
		path string
		data []byte
	}
	var files []entry
	for _, f := range z.File {
		n := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(n) {
			return backup, fmt.Errorf("Некорректный путь")
		}
		path := filepath.Join(root, n)
		r, err := f.Open()
		if err != nil {
			return backup, err
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return backup, err
		}
		old, err := os.ReadFile(path)
		if err == nil {
			if bytes.Equal(old, data) {
				continue
			}
			save := filepath.Join(backup, n)
			if err = os.MkdirAll(filepath.Dir(save), 0755); err != nil {
				return backup, err
			}
			if err = os.WriteFile(save, old, 0644); err != nil {
				return backup, err
			}
		} else if !os.IsNotExist(err) {
			return backup, err
		}
		files = append(files, entry{path, data})
	}
	for _, e := range files {
		dir := filepath.Dir(e.path)
		if err = os.MkdirAll(dir, 0755); err != nil {
			return backup, err
		}
		temp, err := os.CreateTemp(dir, ".together-*.tmp")
		if err != nil {
			return backup, err
		}
		_, err = temp.Write(e.data)
		closeErr := temp.Close()
		if err == nil {
			err = closeErr
		}
		if err == nil {
			err = os.Rename(temp.Name(), e.path)
		}
		if err != nil {
			os.Remove(temp.Name())
			return backup, err
		}
	}
	for _, f := range z.File {
		name := filepath.Join(root, f.Name)
		data, err := os.ReadFile(name)
		if err != nil {
			return backup, err
		}
		ref, err := fs.ReadFile(z, f.Name)
		if err != nil {
			return backup, err
		}
		if !bytes.Equal(ref, data) {
			return backup, fmt.Errorf("Ошибка проверки %s", name)
		}
	}
	return backup, nil
}
