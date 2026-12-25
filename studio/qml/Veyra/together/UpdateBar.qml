// SPDX-License-Identifier: GPL-3.0-only
// 10.2: the one-click update (updater.go). 13.4: a file of its own. 17.0: one
// line under the menu of the start page.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Card {
    id: updateBar
    objectName: "updateBar"
    readonly property string phase: hub.up.state.phase
    visible: hub.section === "home" && !hub.guestLive && !hub.summaryUp && (phase === "ready" || hub.upBusy || !!hub.up.latest)
    Layout.fillWidth: true; Layout.maximumWidth: 860
    Layout.preferredHeight: more.visible || bar.visible ? 76 : 64
    color: hub.pane
    RowLayout {
        anchors.fill: parent; anchors.leftMargin: 20; anchors.rightMargin: 9; spacing: 16
        NavIcon { implicitWidth: 24; implicitHeight: 24; name: updateBar.phase === "ready" ? "check" : updateBar.phase === "error" ? "warn" : "updates"; color: updateBar.phase === "ready" ? hub.mintInk : updateBar.phase === "error" ? hub.badInk : hub.ink }
        Column {
            Layout.fillWidth: true
            spacing: 4
            LabelText {
                width: parent.width; elide: Text.ElideRight; font.weight: Font.Bold; font.pixelSize: 17
                text: updateBar.phase === "ready" ? hub.tr("Версия ") + hub.ver(hub.up.state.tag) + hub.tr(" установлена — перезапустите Veyra")
                    : updateBar.phase === "downloading" ? hub.tr("Загрузка обновления ") + hub.ver(hub.up.state.tag) + (hub.up.state.total ? " · " + Math.floor(100 * hub.up.state.got / hub.up.state.total) + "%" : "…")
                    : updateBar.phase === "installing" ? hub.tr("Установка обновления…")
                    : hub.tr("Вышла версия ") + hub.ver(hub.up.latest)
            }
            LabelText {
                id: more
                width: parent.width; elide: Text.ElideRight; font.pixelSize: 14
                color: updateBar.phase === "error" ? hub.badInk : hub.sub
                visible: text !== ""
                text: updateBar.phase === "error" ? hub.trGo(hub.up.state.error) : hub.up.startError ? hub.trGo(hub.up.startError) : ""
            }
            Rectangle {
                id: bar
                visible: updateBar.phase === "downloading"
                width: parent.width; height: 6; radius: 3; color: hub.lift
                Rectangle {
                    height: 6; radius: 3; color: hub.solid
                    width: hub.up.state.total ? Math.max(6, parent.width * hub.up.state.got / hub.up.state.total) : 0
                    Behavior on width { enabled: hub.motion; NumberAnimation { duration: 450; easing.type: Easing.OutCubic } }
                }
            }
        }
        Btn {
            objectName: "updateNow"
            visible: updateBar.phase === "idle" || updateBar.phase === "error"
            implicitHeight: 46; highlight: true
            text: updateBar.phase === "error" ? hub.tr("Повторить") : hub.tr("Обновить")
            onClicked: hub.upCall({ op: "update-start", tag: hub.up.state.tag && updateBar.phase === "error" ? hub.up.state.tag : hub.up.latest })
        }
        Btn {
            objectName: "restartVeyra"
            visible: updateBar.phase === "ready" && !!hub.vyView && typeof hub.vyView.restart === "function"
            implicitHeight: 46; highlight: true; glyph: "reset"; text: hub.tr("Перезапустить")
            onClicked: hub.vyView.restart()
        }
    }
}
