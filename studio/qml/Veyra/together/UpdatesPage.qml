// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: "Обновления": the installed and the newest version (updater.go)
ColumnLayout {
    spacing: 14
    SectionCard {
        objectName: "updInfo"
        title: hub.tr("Версии")
        hint: hub.tr("Обновление скачивает только файлы Together, сверяет контрольную сумму SHA-256 и при ошибке возвращает прежние файлы. Настройки и друзья сохраняются.")
        Flow {
            width: parent.width; spacing: 28
            Stat { label: hub.tr("Установлена"); value: (hub.up.current || "").replace(/^v/, "") || "—" }
            Stat { label: hub.tr("Последняя"); value: (hub.up.latest || "").replace(/^v/, "") || (hub.up.current ? hub.tr("эта же") : "—") }
            Stat { label: hub.tr("Канал"); value: hub.tr("Альфа (GitHub)") }
        }
        Btn { objectName: "updCheck"; glyph: "right"; text: hub.tr("Проверить сейчас"); enabled: !hub.upBusy; onClicked: hub.upCall({ op: "update-check" }) }
    }
}
