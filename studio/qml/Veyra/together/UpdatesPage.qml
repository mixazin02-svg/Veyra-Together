// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
// 14.0: one answer first: is this the newest version or not.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import Together 1.0
import ".."
ColumnLayout {
    spacing: hub.gap
    Card {
        id: info
        objectName: "updInfo"
        readonly property string phase: hub.up.state.phase || "idle"
        readonly property string tag: (hub.up.state.tag || "").replace(/^v/, "")
        readonly property string next: (hub.up.latest || "").replace(/^v/, "")
        readonly property bool bad: phase === "error" || !!hub.up.startError
        Layout.fillWidth: true; Layout.preferredHeight: col.implicitHeight + 2 * inset + 8
        Column {
            id: col
            x: info.inset + 4; y: info.inset + 4; width: parent.width - 2 * x; spacing: 10
            // which one it is, in dots
            Digits { size: hub.narrow ? 42 : 63; room: parent.width; text: (info.next || info.tag && hub.upBusy && info.tag || hub.ver(hub.up.current)).replace(/^v/, "").split("-")[0].split(" ")[0]; color: info.bad ? hub.badInk : info.next || info.phase === "ready" ? hub.hue : hub.ink }
            HeadText {
                width: parent.width; size: hub.narrow ? 22 : 26; wrapMode: Text.Wrap
                text: info.phase === "ready" ? hub.tr("Перезапустите Veyra") : info.phase === "downloading" ? hub.tr("Загрузка обновления ") + info.tag : info.phase === "installing" ? hub.tr("Установка обновления…")
                    : info.next ? hub.tr("Вышла версия ") + info.next : hub.tr("У вас последняя версия")
            }
            LabelText {
                width: parent.width; wrapMode: Text.Wrap; color: info.bad ? hub.badInk : hub.sub; font.pixelSize: 17; lineHeight: 1.2
                text: info.phase === "error" ? hub.trGo(hub.up.state.error) : hub.up.startError ? hub.trGo(hub.up.startError)
                    : info.phase === "ready" ? hub.tr("Версия ") + info.tag + " · " + hub.tr("Заменено файлов: ") + hub.up.state.files
                    : hub.tr("Установлена") + " " + hub.ver(hub.up.current) + " · " + hub.tr("Альфа (GitHub)")
            }
            // 13.4: a small update instead of the whole package (updatelist.go)
            LabelText { visible: !!hub.up.state.full; width: parent.width; font.pixelSize: 15; color: hub.fine; text: hub.mb(hub.up.state.total) + hub.tr(" вместо ") + hub.mb(hub.up.state.full) + hub.tr(": только изменённые файлы") }
            RowLayout {
                visible: hub.upBusy
                width: parent.width; spacing: 16; height: 44
                Item {
                    id: way
                    Layout.fillWidth: true; Layout.preferredHeight: 28
                    property real p: info.phase === "installing" ? 1 : hub.up.state.total ? hub.up.state.got / hub.up.state.total : 0
                    // two rows of dots fill up
                    DotGrid {
                        rows: 2; pitch: 14; columns: Math.max(10, Math.floor(way.width / pitch)); rest: hub.unlit; palette: [String(hub.hue)]
                        cells: { const n = Math.round(columns * way.p); const row = "0".repeat(n) + "-".repeat(columns - n); return row + row }
                    }
                }
                LabelText { text: info.phase === "installing" ? "" : Math.floor(100 * way.p) + "%"; visible: text !== ""; font.pixelSize: 18; font.weight: Font.DemiBold }
                Spinner { on: info.phase === "installing"; size: 22; color: hub.ink }
            }
            Item { visible: acts.visible; width: 1; height: 10 }
            Row {
                id: acts
                visible: !hub.upBusy
                spacing: 10
                Btn { implicitHeight: 54; objectName: "updNow"; visible: !hub.upBusy && info.phase !== "ready" && info.next !== ""; highlight: true; text: info.phase === "error" ? hub.tr("Повторить") : hub.tr("Обновить"); onClicked: hub.upCall({ op: "update-start", tag: hub.up.state.tag && info.phase === "error" ? hub.up.state.tag : hub.up.latest }) }
                Btn { implicitHeight: 54; objectName: "updRestart"; visible: info.phase === "ready" && !!hub.vyView && typeof hub.vyView.restart === "function"; highlight: true; text: hub.tr("Перезапустить"); onClicked: hub.vyView.restart() }
                Btn { implicitHeight: 54; objectName: "updCheck"; visible: !hub.upBusy && info.phase !== "ready"; text: hub.tr("Проверить сейчас"); onClicked: hub.upCall({ op: "update-check" }) }
            }
        }
    }
    SetGroup {
        title: hub.tr("Как это устроено")
        SetRow { label: hub.tr("Скачивается только изменённое"); hint: hub.tr("Если связь оборвётся, загрузка продолжится с того же места.") }
        SetRow { label: hub.tr("Каждый файл проверяется"); hint: hub.tr("По сумме SHA-256 до установки. Если что-то не сошлось, вернутся прежние файлы. Настройки и друзья сохраняются.") }
        SetRow { label: hub.tr("Обновитесь на обоих ПК"); hint: hub.tr("Одинаковые версии лучше держат плохую сеть.") }
    }
}
