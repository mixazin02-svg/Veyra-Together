package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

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
func xboxEco(w http.ResponseWriter, r *http.Request) {
	choice, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8))
	p := ecoFile()
	if err != nil || p == "" {
		http.Error(w, "Настройка недоступна", 400)
		return
	}
	switch string(choice) {
	case "on":
		if err = os.MkdirAll(filepath.Dir(p), 0700); err == nil {
			var f *os.File
			f, err = os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err == nil {
				err = f.Close()
			} else if os.IsExist(err) && ecoEnabled() {
				err = nil
			}
		}
	case "off":
		err = os.Remove(p)
		if os.IsNotExist(err) {
			err = nil
		}
	case "":
	default:
		http.Error(w, "on/off", 400)
		return
	}
	if err != nil {
		http.Error(w, "Не удалось сохранить выбор", 500)
		return
	}
	fmt.Fprint(w, ecoEnabled())
}
