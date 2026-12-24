// SPDX-License-Identifier: GPL-3.0-only
// 10.2: the one-click update (updater.go). 13.4: a file of its own.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Card {
    id: updateBar
    objectName: "updateBar"
    readonly property string phase: hub.up.state.phase
    visible: hub.section === "home" && !hub.guestLive && (phase === "ready" || hub.upBusy || !!hub.up.latest)
    Layout.fillWidth: true
    Layout.preferredHeight: 82
    wash: hub.violet; washed: hub.light ? 0.13 : 0.26
    RowLayout {
        anchors.fill: parent; anchors.leftMargin: 28; anchors.rightMargin: 15; spacing: 18
        Item {
            implicitWidth: 22; implicitHeight: 22
            NavIcon { anchors.centerIn: parent; visible: updateBar.phase !== "ready"; name: "updates"; color: hub.violetInk }
            // 11.2: installed: a tick draws itself in a ring
            Canvas {
                id: tick
                anchors.fill: parent
                visible: updateBar.phase === "ready"
                property real p: 1
                property color c: hub.mintInk
                onPChanged: requestPaint()
                onCChanged: requestPaint()
                onVisibleChanged: if (visible && hub.motion) drawTick.restart()
                NumberAnimation { id: drawTick; target: tick; property: "p"; from: 0; to: 1; duration: 650; easing.type: Easing.OutCubic }
                onPaint: {
                    const g = getContext("2d")
                    g.reset()
                    g.strokeStyle = c; g.lineWidth = 2; g.lineCap = "round"; g.lineJoin = "round"
                    g.beginPath(); g.arc(11, 11, 9.5, -Math.PI / 2, -Math.PI / 2 + Math.PI * 2 * Math.min(1, p * 1.6)); g.stroke()
                    const q = Math.max(0, (p - 0.45) / 0.55)
                    if (q > 0) {
                        g.beginPath(); g.moveTo(6.5, 11.5)
                        if (q < 0.4) g.lineTo(6.5 + 3 * q / 0.4, 11.5 + 3 * q / 0.4)
                        else { g.lineTo(9.5, 14.5); g.lineTo(9.5 + 6.5 * (q - 0.4) / 0.6, 14.5 - 7 * (q - 0.4) / 0.6) }
                        g.stroke()
                    }
                }
            }
        }
        Column {
            Layout.fillWidth: true
            spacing: 4
            LabelText {
                width: parent.width; elide: Text.ElideRight; font.weight: Font.DemiBold; font.pixelSize: 17
                text: updateBar.phase === "ready" ? hub.tr("Версия ") + (hub.up.state.tag || "").replace(/^v/, "") + hub.tr(" установлена — перезапустите Veyra")
                    : updateBar.phase === "downloading" ? hub.tr("Загрузка обновления ") + (hub.up.state.tag || "").replace(/^v/, "") + (hub.up.state.total ? " · " + Math.floor(100 * hub.up.state.got / hub.up.state.total) + "%" : "…")
                    : updateBar.phase === "installing" ? hub.tr("Установка обновления…")
                    : hub.tr("Вышла версия ") + (hub.up.latest || "").replace(/^v/, "") + hub.tr(" · обновление в один клик")
            }
            LabelText {
                width: parent.width; elide: Text.ElideRight; font.pixelSize: 14
                color: updateBar.phase === "error" ? hub.badInk : hub.sub
                visible: text !== ""
                text: updateBar.phase === "error" ? hub.trGo(hub.up.state.error)
                    : hub.up.startError ? hub.trGo(hub.up.startError)
                    : updateBar.phase === "ready" ? hub.tr("Заменено файлов: ") + hub.up.state.files + hub.tr(". Настройки и друзья сохранятся.")
                    : updateBar.phase === "downloading" && hub.up.state.full ? hub.mb(hub.up.state.total) + hub.tr(" вместо ") + hub.mb(hub.up.state.full) + hub.tr(": только изменённые файлы")
                    : updateBar.phase === "idle" ? hub.tr("Скачаем только то, что изменилось, и проверим контрольную сумму.") : ""
            }
            Rectangle {
                visible: updateBar.phase === "downloading"
                width: parent.width; height: 12; radius: 6; color: hub.paper; border.width: 2; border.color: hub.edge
                Rectangle {
                    id: fill
                    height: 12; radius: 6; color: hub.kinOf("").b; border.width: 2; border.color: hub.edge; clip: true
                    width: hub.up.state.total ? Math.max(12, parent.width * hub.up.state.got / hub.up.state.total) : 0
                    Behavior on width { enabled: hub.motion; NumberAnimation { duration: 450; easing.type: Easing.OutCubic } }
                    // 11.2: a glint runs along the filled part
                    Rectangle {
                        id: glint
                        width: 46; height: 8; y: 2; x: -width
                        gradient: Gradient {
                            orientation: Gradient.Horizontal
                            GradientStop { position: 0; color: "#00ffffff" }
                            GradientStop { position: 0.5; color: "#aaffffff" }
                            GradientStop { position: 1; color: "#00ffffff" }
                        }
                        NumberAnimation on x {
                            running: fill.visible && fill.width > 20 && hub.ambient
                            from: -46; to: fill.width; duration: 1300; loops: Animation.Infinite
                        }
                    }
                }
            }
        }
        Btn {
            objectName: "updateNow"
            visible: updateBar.phase === "idle" || updateBar.phase === "error"
            implicitHeight: 52; highlight: true; glyph: "right"
            text: updateBar.phase === "error" ? hub.tr("Повторить") : hub.tr("Обновить")
            onClicked: hub.upCall({ op: "update-start", tag: hub.up.state.tag && updateBar.phase === "error" ? hub.up.state.tag : hub.up.latest })
        }
        Btn {
            objectName: "restartVeyra"
            visible: updateBar.phase === "ready" && !!hub.vyView && typeof hub.vyView.restart === "function"
            implicitHeight: 52; highlight: true; glyph: "play"; text: hub.tr("Перезапустить")
            onClicked: hub.vyView.restart()
        }
    }
}
