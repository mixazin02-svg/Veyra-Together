# Сборка Veyra Together

Veyra Together — неофициальное дополнение к [Veyra](https://github.com/Likely7/Veyra-NRVideo) 2.2.6 (GPL-3.0-only). Основа — официальная портативная сборка: CI скачивает её, сверяет SHA-256 и добавляет наши файлы. Исходники дополнения лежат в этой ветке, лицензии компонентов — в [studio/licenses](studio/licenses).

## Что где

| Каталог | Что это |
|---|---|
| studio/source | VeyraLink.dll на Go: соединение, видео, звук, ввод, обновления |
| studio/VTBell.cpp | VTBell.exe: значок у часов, вся работа в VeyraLink.dll (`bell.go`) |
| studio/qml, studio/plugin | экраны Together и модуль Qt |
| studio/media8, studio/media9 | кодировщик VTEncode и плеер VTPlay |
| studio/veyra-patch | патч движка Veyra для Zero Copy (пробный) |
| studio/repair | утилита восстановления 3.0.2; `patch.zip` ещё нужен при сборке пакета |
| notes | заметки прошлых версий |

## Как собирает CI

* `.github/workflows/portable9.yml` — программа целиком: библиотека, плеер, модуль Qt, проверка запуском настоящего Veyra.exe, архив. Запускается при изменении файла `portable*-notes.md` в корне или вручную. Публикует выпуск только ветка `release/video9`; рабочая ветка складывает архив в артефакты.
* `.github/workflows/veyra-engine.yml` — движок Veyra с патчем из studio/veyra-patch. portable9.yml берёт его последний артефакт.

## Библиотека отдельно

Нужны Go 1.24.4 и MinGW-w64 x64. Зависимости Go скачивает сам по `go.mod` и сверяет по `go.sum`. Из каталога studio/source:

    CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc go build -trimpath -buildmode=c-shared -ldflags="-s -w" -o VeyraLink.dll .

В PowerShell на Windows то же самое с `$env:CGO_ENABLED = "1"` и `$env:CC = "gcc"`.

## Тесты

    go test .

Часть тестов работает только в Windows, часть только в Linux. Стенд с плохой сетью в обычном прогоне короткий. Полный: `VT_NETSIM=1 go test -run TestNetSim -v -timeout 20m .`, один сценарий: `-run 'TestNetSim/^loss3$'`.
