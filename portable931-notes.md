**ZIP для Windows x64 на базе Veyra 2.2.5 NVIDIA, теперь без встроенного WebView2.** Скачайте Veyra-Together-9.3.1-Alpha-NVIDIA-win64-portable.zip из Assets, распакуйте на обоих ПК в отдельные папки и запустите Veyra.exe. Сборка сделана GitHub Actions из исходников ветки `release/video9`.

### Что изменилось по сравнению с 9.3
- **WebView2 больше не входит в архив (−~400 МБ).** Together и плеер Xbox V2 используют Microsoft WebView2 Runtime из Windows. В Windows 11 он есть всегда, в Windows 10 обычно ставится с Edge. Microsoft обновляет его сама.
- Если WebView2 Runtime в системе нет, вместо панели появится ссылка на установщик Microsoft (около 2 МБ). Установите его и перезапустите Veyra.
- **Убрана вторая копия FFmpeg.** `ffmpeg.exe` и `ffplay.exe` теперь используют те же библиотеки FFmpeg, что и VTEncode и VTPlay.
- Архив сжат сильнее.
- Функции не менялись: всё из 9.3 (мёртвые зоны, режим LAN, новый дизайн) на месте.

> Полная сборка со встроенным WebView2 — релиз 9.3 Alpha. Если рядом с Veyra.exe осталась папка WebView2 от старой версии, Together использует её.
