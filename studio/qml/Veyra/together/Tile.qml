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
    // 11.2: the tile rises a little under the pointer and its drawing comes
    // alive (waves spread, the link runs, the gamepad rocks); at rest it is
    // the same still drawing as before. live goes 0..1 while hovered.
    readonly property bool lively: t.hovered && t.enabled && hub.ambient
    property real live: 0
    property real lift: t.hovered && t.enabled && hub.motion ? (t.down ? -1 : -4) : 0
    Behavior on lift { enabled: hub.motion; NumberAnimation { duration: 180; easing.type: Easing.OutCubic } }
    transform: Translate { y: t.lift }
    NumberAnimation on live {
        running: t.lively
        from: 0; to: 1; duration: 1600; loops: Animation.Infinite
    }
    onLivelyChanged: if (!lively) live = 0
    background: Rectangle {
        color: hub.light ? (t.down ? "#e6ebe9" : t.hovered ? "#f7f9fa" : "#ffffff") : (t.down ? "#202a29" : t.hovered ? "#22272c" : "#181b1f")
        radius: 16
        border.color: t.hovered || t.visualFocus ? t.ink : t.primary ? Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.45) : hub.line
        Behavior on border.color { enabled: hub.motion; ColorAnimation { duration: 160 } }
        Behavior on color { enabled: hub.motion; ColorAnimation { duration: 160 } }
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
            property real live: t.live
            onCChanged: requestPaint()
            onLiveChanged: requestPaint()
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
                const L = live, wave = Math.sin(L * Math.PI * 2)
                const waves = (x, y, n) => {
                    for (let i = 1; i <= n; i++) {
                        // while alive each arc lights up in turn, travelling outward
                        const a = L > 0 ? 0.35 + 0.65 * Math.max(0, 1 - Math.abs(((L * (n + 1)) % (n + 1)) - i)) : 1
                        g.globalAlpha = a
                        g.beginPath(); g.arc(x, y, 7 * i, -0.8, 0.8); g.stroke()
                    }
                    g.globalAlpha = 1
                }
                if (t.art === "owner") {
                    rr(16, 22, 38, 64, 7); g.beginPath(); g.arc(35, 46, 10, 0, 7); g.stroke()
                    screen(70, 18, 70, 46)
                    g.beginPath(); g.moveTo(58, 56); g.lineTo(68, 52); g.stroke()
                    if (L > 0) {
                        // the picture on the screen "plays": a triangle that breathes
                        g.globalAlpha = 0.5 + 0.5 * Math.abs(wave)
                        g.beginPath(); g.moveTo(99, 31); g.lineTo(99, 51); g.lineTo(115, 41); g.closePath(); g.fill()
                        g.globalAlpha = 1
                    }
                } else if (t.art === "guest") {
                    g.save(); g.translate(90, 60); g.rotate(wave * 0.05); g.translate(-90, -60)
                    pad(52, 44, 1.2)
                    g.restore()
                    waves(128, 34, 3)
                } else if (t.art === "invite") {
                    screen(6, 20, 54, 38); screen(90, 20, 54, 38)
                    g.setLineDash([5, 6]); g.lineDashOffset = -L * 22; g.beginPath(); g.moveTo(64, 39); g.lineTo(86, 39); g.stroke(); g.setLineDash([]); g.lineDashOffset = 0
                    // the dot travels from one screen to the other
                    g.beginPath(); g.arc(L > 0 ? 64 + 22 * L : 75, 39, 4, 0, 7); g.fill()
                } else if (t.art === "join") {
                    rr(80, 12, 54, 80, 8)
                    const dx = L > 0 ? 6 * Math.abs(wave) : 0
                    g.beginPath(); g.moveTo(20 + dx, 52); g.lineTo(96 + dx, 52); g.moveTo(84 + dx, 40); g.lineTo(98 + dx, 52); g.lineTo(84 + dx, 64); g.stroke()
                } else if (t.art === "pad") {
                    // rocks like a gamepad in the hands
                    g.save(); g.translate(84, 54); g.rotate(wave * 0.09); g.translate(-84, -54)
                    pad(36, 34, 1.5)
                    g.restore()
                } else if (t.art === "image") {
                    rr(18, 12, 116, 78, 9)
                    g.beginPath(); g.moveTo(26, 82); g.lineTo(58, 46); g.lineTo(80, 68); g.lineTo(96, 54); g.lineTo(126, 82); g.stroke()
                    g.beginPath(); g.arc(104, 32 - (L > 0 ? 4 * Math.abs(wave) : 0), 8, 0, 7); g.stroke()
                }
            }
        }
        VIcon { x: 18; y: 17; size: 23; name: t.glyph; color: t.ink }
        VIcon {
            anchors.right: parent.right; anchors.rightMargin: t.hovered && hub.motion ? 11 : 15; y: 19; size: 17; name: "right"; color: t.hovered ? t.ink : "#888f99"
            Behavior on anchors.rightMargin { enabled: hub.motion; NumberAnimation { duration: 180; easing.type: Easing.OutCubic } }
        }
        Column {
            x: 18; width: parent.width - 30; anchors.bottom: parent.bottom; anchors.bottomMargin: 17; spacing: 5
            LabelText { width: parent.width; text: t.text; font.weight: Font.DemiBold; font.pixelSize: 17 }
            LabelText { width: parent.width; text: t.hint; color: hub.dim; font.pixelSize: 13 }
        }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
