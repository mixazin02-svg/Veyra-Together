// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
// 14.0: one answer in the middle: is this the newest version or not.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
ColumnLayout {
    spacing: 34
    Card {
        id: info
        objectName: "updInfo"
        readonly property string phase: hub.up.state.phase || "idle"
        readonly property string tag: (hub.up.state.tag || "").replace(/^v/, "")
        readonly property color toneInk: phase === "error" ? hub.badInk : next && phase !== "ready" || hub.upBusy ? hub.violetInk : hub.mintInk
        readonly property string next: (hub.up.latest || "").replace(/^v/, "")
        Layout.fillWidth: true; Layout.preferredHeight: col.implicitHeight + 70
        Column {
            id: col
            anchors.centerIn: parent; width: parent.width; spacing: 6
            Item {
                anchors.horizontalCenter: parent.horizontalCenter; width: 132; height: 132
                Canvas {
                    id: dial
                    anchors.fill: parent
                    property real p: info.phase !== "downloading" ? 1 : hub.up.state.total ? hub.up.state.got / hub.up.state.total : 0
                    Behavior on p { enabled: hub.motion; NumberAnimation { duration: 450; easing.type: Easing.OutCubic } }
                    readonly property color c: info.toneInk
                    onPChanged: requestPaint()
                    onCChanged: requestPaint()
                    onPaint: {
                        const g = getContext("2d")
                        g.reset(); g.lineCap = "round"
                        // a ring of the wire: the filled part is what has come
                        g.strokeStyle = hub.wireEdge; g.lineWidth = 21; g.beginPath(); g.arc(66, 66, 54, 0, Math.PI * 2); g.stroke()
                        g.strokeStyle = hub.paper; g.lineWidth = 15; g.beginPath(); g.arc(66, 66, 54, 0, Math.PI * 2); g.stroke()
                        if (p > 0 && !hub.upBusy || info.phase === "downloading") {
                            const f = g.createLinearGradient(0, 0, 132, 132); f.addColorStop(0, c); f.addColorStop(1, info.phase === "error" ? c : hub.wireA)
                            g.strokeStyle = f; g.beginPath(); g.arc(66, 66, 54, -Math.PI / 2, -Math.PI / 2 + Math.PI * 2 * Math.max(0.01, p)); g.stroke()
                            g.strokeStyle = "rgba(255,255,255,0.5)"; g.lineWidth = 3; g.beginPath(); g.arc(65, 64, 57, Math.PI * 1.02, Math.PI * 1.45); g.stroke()
                        }
                    }
                }
                NavIcon { visible: !hub.upBusy; anchors.centerIn: parent; width: 46; height: 46; name: info.phase === "error" ? "warn" : info.phase === "ready" || !info.next ? "check" : "updates"; color: info.toneInk }
                Spinner { anchors.centerIn: parent; on: info.phase === "installing"; size: 54; color: info.toneInk }
                RollText { visible: info.phase === "downloading"; anchors.centerIn: parent; size: 30; text: Math.floor(100 * dial.p) + "%" }
            }
            Item { width: 1; height: 16 }
            LabelText {
                width: parent.width; horizontalAlignment: Text.AlignHCenter; font.pixelSize: hub.narrow ? 26 : 36; wrapMode: Text.Wrap; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -1.1
                text: info.phase === "ready" ? hub.tr("Перезапустите Veyra") : info.phase === "downloading" ? hub.tr("Загрузка обновления ") + info.tag : info.phase === "installing" ? hub.tr("Установка обновления…")
                    : info.next ? hub.tr("Вышла версия ") + info.next : hub.tr("У вас последняя версия")
            }
            LabelText {
                width: parent.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; color: info.phase === "error" || hub.up.startError ? hub.badInk : hub.sub; font.pixelSize: 16
                text: info.phase === "error" ? hub.trGo(hub.up.state.error) : hub.up.startError ? hub.trGo(hub.up.startError)
                    : info.phase === "ready" ? hub.tr("Версия ") + info.tag + " · " + hub.tr("Заменено файлов: ") + hub.up.state.files
                    : hub.tr("Установлена") + " " + hub.ver(hub.up.current) + " · " + hub.tr("Альфа (GitHub)")
            }
            // 13.4: a small update instead of the whole package (updatelist.go)
            LabelText { visible: !!hub.up.state.full; width: parent.width; horizontalAlignment: Text.AlignHCenter; color: hub.mintInk; text: hub.mb(hub.up.state.total) + hub.tr(" вместо ") + hub.mb(hub.up.state.full) + hub.tr(": только изменённые файлы") }
            Item { width: 1; height: 18 }
            Row {
                anchors.horizontalCenter: parent.horizontalCenter; spacing: 10
                Btn { implicitHeight: 52; objectName: "updNow"; visible: !hub.upBusy && info.phase !== "ready" && info.next !== ""; highlight: true; glyph: "updates"; text: info.phase === "error" ? hub.tr("Повторить") : hub.tr("Обновить"); onClicked: hub.upCall({ op: "update-start", tag: hub.up.state.tag && info.phase === "error" ? hub.up.state.tag : hub.up.latest }) }
                Btn { implicitHeight: 52; objectName: "updRestart"; visible: info.phase === "ready" && !!hub.vyView && typeof hub.vyView.restart === "function"; highlight: true; glyph: "reset"; text: hub.tr("Перезапустить"); onClicked: hub.vyView.restart() }
                Btn { implicitHeight: 52; objectName: "updCheck"; visible: !hub.upBusy && info.phase !== "ready"; glyph: "reset"; text: hub.tr("Проверить сейчас"); onClicked: hub.upCall({ op: "update-check" }) }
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
