// SPDX-License-Identifier: GPL-3.0-only
// F3: the numbers over the game, a window of its own (the video is one too).
// 13.4: the four that matter large, the rest small under them.
import QtQuick
import QtQuick.Window
import ".."
Window {
    id: overlay
    transientParent: hub.Window.window
    flags: Qt.Tool | Qt.FramelessWindowHint | Qt.WindowTransparentForInput | Qt.WindowDoesNotAcceptFocus
    color: "transparent"
    visible: hub.gameHud && hub.watching && hub.visible && !!transientParent && transientParent.active
    width: col.implicitWidth + 44; height: col.implicitHeight + 34
    x: transientParent ? transientParent.x + 22 : 0
    y: transientParent ? transientParent.y + 44 : 0
    readonly property color ink: "#ffffff"
    readonly property color dim: "#b4b9ca"
    readonly property var g: hub.gs
    function tone(k) { return k === "bad" ? "#ff9184" : k === "warn" ? "#ffc24d" : "#ffffff" }
    Rectangle {
        anchors.fill: parent; radius: 16; color: "#e60b0d1a"
        Column {
            id: col; anchors.centerIn: parent; spacing: 9
            Row {
                spacing: 26
                Repeater {
                    model: [
                        { v: hub.nowFps, d: 0, u: hub.tr("к/с"), k: hub.grade(-(hub.nowFps || 0), -50, -28) },
                        { v: hub.nowPing, d: 0, u: hub.tr("мс пинг"), k: hub.grade(hub.nowPing, 45, 90) },
                        { v: hub.nowRate, d: 1, u: hub.tr("Мбит/с"), k: "" },
                        { v: hub.nowLoss, d: 1, u: hub.tr("% потерь"), k: hub.grade(hub.nowLoss, 1.5, 5) }
                    ]
                    Row {
                        spacing: 5
                        Text { id: n; text: typeof modelData.v === "number" ? hub.dec(modelData.v, modelData.d) : "—"; font.family: hub.face; font.pixelSize: 28; font.letterSpacing: -0.8; font.weight: Font.ExtraBold; color: modelData.k ? overlay.tone(modelData.k) : overlay.ink }
                        Text { text: modelData.u; font.family: hub.face; font.pixelSize: 14; font.weight: Font.DemiBold; color: overlay.dim; anchors.baseline: n.baseline }
                    }
                }
            }
            Text {
                id: hudText; font.family: hub.face; font.pixelSize: 13; font.weight: Font.Medium; color: overlay.dim; lineHeight: 1.35
                text: [
                    // 13.0: what is really on screen: replaced frames, decode, frame gap median / P95
                    overlay.g.view ? hub.tr("Экран: вытеснено ") + Math.round(overlay.g.view.dropped) + hub.tr(" · раскодирование ") + hub.dec(overlay.g.view.decodeMs || 0, 1) + hub.tr(" мс · интервал ") + hub.dec(overlay.g.view.gap50 || 0, 1) + " / " + hub.dec(overlay.g.view.gap95 || 0, 1) + hub.tr(" мс") : "",
                    // 13.3: packets resent / rebuilt a second, frames lost (nethealth.go)
                    overlay.g.net ? hub.tr("Сеть: повтором ") + Math.round(overlay.g.net.resent) + hub.tr("/с · FEC ") + Math.round(overlay.g.net.rebuilt) + hub.tr("/с · кадров потеряно ") + overlay.g.net.broken : "",
                    (overlay.g.sound ? hub.tr("Звук: запас ") + Math.round(overlay.g.sound.wait) + hub.tr(" мс · потеряно ") + overlay.g.sound.lost + "   " : "") + (overlay.g.inputRtt ? hub.tr("Кнопки: ") + overlay.g.inputRtt + hub.tr(" мс") : "")
                ].filter(x => x !== "").join("\n")
            }
            Text {
                objectName: "hudVerdict"; visible: !!hub.gs.verdict
                width: Math.max(hudText.implicitWidth, 400); wrapMode: Text.Wrap
                font.family: hub.face; font.pixelSize: 15; font.weight: Font.Bold; color: hub.verdictColor(hub.gs.verdict, true); text: hub.trGo(hub.gs.verdict || "")
            }
        }
    }
}
