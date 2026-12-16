// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
AbstractButton {
    id: t
    property string glyph
    property string hint
    property color tint: hub.mint
    property bool primary: false
    property string art: ""
    readonly property color ink: hub.tone(tint)
    Layout.fillWidth: true
    Layout.preferredWidth: 1
    Layout.preferredHeight: hub.slim ? 112 : 140
    hoverEnabled: true
    background: Rectangle {
        color: hub.light ? (t.down ? "#e6ebe9" : t.hovered ? "#f7f9fa" : "#ffffff") : (t.down ? "#202a29" : t.hovered ? "#22272c" : "#181b1f")
        radius: 16
        border.color: t.hovered || t.visualFocus ? t.ink : t.primary ? Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.45) : hub.line
        gradient: t.primary ? primaryFill : null
        Gradient {
            id: primaryFill
            orientation: Gradient.Horizontal
            GradientStop { position: 0; color: Qt.tint(hub.light ? "#ffffff" : "#181b1f", Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, t.hovered ? 0.24 : 0.17)) }
            GradientStop { position: 1; color: Qt.tint(hub.light ? "#ffffff" : "#181b1f", Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.04)) }
        }
    }
    contentItem: Item {
        // 9.3.2: a line illustration in the tile's colour, behind the text
        Canvas {
            id: artCanvas
            visible: t.art !== ""
            // kept above the title and hint so the text never sits on the art
            height: Math.max(0, parent.height - 72); width: Math.min(height * 1.45, parent.width * 0.5)
            anchors.right: parent.right; anchors.rightMargin: 40
            anchors.top: parent.top; anchors.topMargin: 10
            opacity: t.hovered ? 0.7 : 0.42
            Behavior on opacity { NumberAnimation { duration: 140 } }
            property color c: t.ink
            onCChanged: requestPaint()
            onWidthChanged: requestPaint()
            onHeightChanged: requestPaint()
            onPaint: {
                const g = getContext("2d")
                g.reset()
                const s = Math.min(width / 150, height / 104)
                g.translate(width - 150 * s, height - 104 * s)
                g.scale(s, s)
                g.strokeStyle = c
                g.fillStyle = c
                g.lineWidth = 2.4
                g.lineCap = "round"
                g.lineJoin = "round"
                const rr = (x, y, w, h, r) => { g.beginPath(); g.roundedRect(x, y, w, h, r, r); g.stroke() }
                const pad = (x, y, k) => {
                    g.beginPath()
                    g.moveTo(x + 14 * k, y); g.lineTo(x + 46 * k, y)
                    g.bezierCurveTo(x + 58 * k, y, x + 62 * k, y + 8 * k, x + 64 * k, y + 20 * k)
                    g.bezierCurveTo(x + 66 * k, y + 34 * k, x + 58 * k, y + 40 * k, x + 50 * k, y + 32 * k)
                    g.lineTo(x + 44 * k, y + 26 * k); g.lineTo(x + 16 * k, y + 26 * k); g.lineTo(x + 10 * k, y + 32 * k)
                    g.bezierCurveTo(x + 2 * k, y + 40 * k, x - 6 * k, y + 34 * k, x - 4 * k, y + 20 * k)
                    g.bezierCurveTo(x - 2 * k, y + 8 * k, x + 2 * k, y, x + 14 * k, y)
                    g.closePath(); g.stroke()
                    g.beginPath(); g.moveTo(x + 10 * k, y + 13 * k); g.lineTo(x + 20 * k, y + 13 * k)
                    g.moveTo(x + 15 * k, y + 8 * k); g.lineTo(x + 15 * k, y + 18 * k); g.stroke()
                    g.beginPath(); g.arc(x + 44 * k, y + 10 * k, 2.4 * k, 0, 7); g.fill()
                    g.beginPath(); g.arc(x + 50 * k, y + 16 * k, 2.4 * k, 0, 7); g.fill()
                }
                const screen = (x, y, w, h) => {
                    rr(x, y, w, h, 6)
                    g.beginPath(); g.moveTo(x + w / 2, y + h); g.lineTo(x + w / 2, y + h + 9)
                    g.moveTo(x + w / 2 - 14, y + h + 9); g.lineTo(x + w / 2 + 14, y + h + 9); g.stroke()
                }
                const waves = (x, y, n) => {
                    for (let i = 1; i <= n; i++) { g.beginPath(); g.arc(x, y, 7 * i, -0.8, 0.8); g.stroke() }
                }
                if (t.art === "owner") {
                    rr(16, 22, 38, 64, 7); g.beginPath(); g.arc(35, 46, 10, 0, 7); g.stroke()
                    screen(70, 18, 70, 46)
                    g.beginPath(); g.moveTo(58, 56); g.lineTo(68, 52); g.stroke()
                } else if (t.art === "guest") {
                    pad(52, 44, 1.2)
                    waves(128, 34, 3)
                } else if (t.art === "invite") {
                    screen(6, 20, 54, 38); screen(90, 20, 54, 38)
                    g.setLineDash([5, 6]); g.beginPath(); g.moveTo(64, 39); g.lineTo(86, 39); g.stroke(); g.setLineDash([])
                    g.beginPath(); g.arc(75, 39, 4, 0, 7); g.fill()
                } else if (t.art === "join") {
                    rr(80, 12, 54, 80, 8)
                    g.beginPath(); g.moveTo(20, 52); g.lineTo(96, 52); g.moveTo(84, 40); g.lineTo(98, 52); g.lineTo(84, 64); g.stroke()
                } else if (t.art === "pad") {
                    pad(36, 34, 1.5)
                } else if (t.art === "image") {
                    rr(18, 12, 116, 78, 9)
                    g.beginPath(); g.moveTo(26, 82); g.lineTo(58, 46); g.lineTo(80, 68); g.lineTo(96, 54); g.lineTo(126, 82); g.stroke()
                    g.beginPath(); g.arc(104, 32, 8, 0, 7); g.stroke()
                }
            }
        }
        VIcon { x: 18; y: 17; size: 23; name: t.glyph; color: t.ink }
        VIcon { anchors.right: parent.right; anchors.rightMargin: 15; y: 19; size: 17; name: "right"; color: t.hovered ? t.ink : "#888f99" }
        Column {
            x: 18; width: parent.width - 30; anchors.bottom: parent.bottom; anchors.bottomMargin: 17; spacing: 5
            LabelText { width: parent.width; text: t.text; font.weight: Font.DemiBold; font.pixelSize: 17 }
            LabelText { width: parent.width; text: t.hint; color: hub.dim; font.pixelSize: 13 }
        }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
