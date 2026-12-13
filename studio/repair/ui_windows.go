// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func msg(text string, flags uintptr) bool {
	caption, _ := syscall.UTF16PtrFromString("Veyra Together · 3.0.2")
	body, _ := syscall.UTF16PtrFromString(text)
	r, _, _ := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(caption)), flags)
	return r == 6
}
func main() {
	exe, err := os.Executable()
	if err != nil {
		msg(err.Error(), 16)
		return
	}
	root := filepath.Dir(exe)
	if err = check(root); err != nil {
		msg("Помести Veyra-Repair.exe рядом с Veyra.exe в папке Veyra-Together и запусти оттуда.\n\n"+err.Error(), 16)
		return
	}
	if !msg("Закрой Veyra перед продолжением. Восстановить интерфейс и модуль Together в папке\n"+root+"?\n\nЗаменяемые файлы будут сохранены в Backup-Together.", 36) {
		return
	}
	backup, err := restore(root)
	if err != nil {
		msg("Не удалось завершить восстановление.\n"+err.Error()+"\n\nРезервная папка: "+backup, 16)
		return
	}
	if msg("Проверены все 12 файлов.\nРезервная папка: "+backup+"\n\nЗапустить Veyra?", 68) {
		cmd := exec.Command(filepath.Join(root, "Veyra.exe"))
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "QML_DISABLE_DISK_CACHE=1", "QML_IMPORT_PATH="+filepath.Join(root, "app", "qml"))
		if err := cmd.Start(); err != nil {
			msg(err.Error(), 16)
		}
	}
}
