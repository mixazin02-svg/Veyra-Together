// SPDX-License-Identifier: GPL-3.0-only
// 15.0.1: the two drawings of the start page (RoleTile.qml), made like the
// faces of friends: soft shapes, one light, eyes. The console is glad to have a
// guest, the screen looks where the console is; between them goes the gamepad.
import QtQuick
import ".."
Item {
    id: art
    property bool host: true
    property bool lively: false // the pointer is over the tile
    readonly property real k: Math.min(width / 300, height / 262)
    property real sway: 0
    SequentialAnimation on sway {
        running: art.visible && hub.ambient && art.lively; loops: Animation.Infinite
        NumberAnimation { to: 1; duration: 900; easing.type: Easing.InOutSine }
        NumberAnimation { to: -1; duration: 1800; easing.type: Easing.InOutSine }
        NumberAnimation { to: 0; duration: 900; easing.type: Easing.InOutSine }
        onRunningChanged: if (!running) art.sway = 0
    }
    // one soft body: its colour, the light from above left, the shade below
    function fill(g, x, y, w, h, a, b) {
        const f = g.createLinearGradient(x + w * 0.3, y, x + w * 0.7, y + h); f.addColorStop(0, a); f.addColorStop(1, b)
        g.fillStyle = f; g.fill()
        g.save(); g.clip()
        const m = Math.max(w, h), l = g.createRadialGradient(x + w * 0.28, y + h * 0.12, 0, x + w * 0.28, y + h * 0.12, m * 0.62)
        l.addColorStop(0, "rgba(255,255,255,0.6)"); l.addColorStop(1, "rgba(255,255,255,0)")
        g.fillStyle = l; g.fillRect(x, y, w, h)
        const d = g.createRadialGradient(x + w * 0.5, y + h * 0.3, m * 0.36, x + w * 0.5, y + h * 0.3, m * 0.88)
        d.addColorStop(0, "rgba(10,8,30,0)"); d.addColorStop(1, "rgba(10,8,30,0.26)")
        g.fillStyle = d; g.fillRect(x, y, w, h); g.restore()
    }
    Item {
        id: board
        // drawn 300 x 262 and enlarged by k, not scaled: the edges stay sharp
        width: 300 * art.k; height: 262 * art.k
        anchors.centerIn: parent
        Canvas {
            id: body
            anchors.fill: parent
            onWidthChanged: requestPaint()
            onPaint: {
                const g = getContext("2d"); g.reset(); g.scale(art.k, art.k)
                if (art.host) {
                    g.beginPath(); g.roundedRect(46, 20, 150, 206, 42, 42)
                    art.fill(g, 46, 20, 150, 206, "#e9fff4", "#7fe6b6")
                    // the slot for a disc
                    g.fillStyle = "#15131f"; g.beginPath(); g.roundedRect(70, 186, 46, 8, 4, 4); g.fill()
                } else {
                    g.beginPath(); g.roundedRect(132, 172, 32, 36, 8, 8); g.fillStyle = "#8c63d8"; g.fill()
                    g.beginPath(); g.roundedRect(100, 200, 96, 20, 10, 10); art.fill(g, 100, 200, 96, 20, "#d9c2ff", "#a87bf2")
                    g.beginPath(); g.roundedRect(42, 26, 212, 156, 44, 44)
                    art.fill(g, 42, 26, 212, 156, "#f1e7ff", "#b48cf6")
                    g.beginPath(); g.roundedRect(55, 39, 186, 130, 32, 32)
                    const s = g.createLinearGradient(55, 39, 95, 169); s.addColorStop(0, "#2c2350"); s.addColorStop(1, "#120f20")
                    g.fillStyle = s; g.fill()
                }
            }
        }
        Eyes {
            readonly property real look: art.host ? 0.5 : -0.5
            size: (art.host ? 142 : 140) * art.k
            ink: art.host ? "#15131f" : "#ffffff"
            happy: size >= 44
            x: ((art.host ? 121 : 148) + (art.lively ? look * -10 : look * 22)) * art.k; y: (art.host ? 94 : 92) * art.k
            Behavior on x { enabled: hub.motion; NumberAnimation { duration: 420; easing.type: Easing.OutBack } }
        }
        Canvas {
            id: pad
            x: 126 * art.k; y: 128 * art.k; width: 172 * art.k; height: 132 * art.k
            onWidthChanged: requestPaint()
            rotation: (art.host ? -9 : 8) + art.sway * 3
            onPaint: {
                const g = getContext("2d"); g.reset(); g.scale(art.k, art.k)
                g.translate(86, 62)
                const line = () => {
                    g.beginPath(); g.moveTo(-34, -40)
                    g.bezierCurveTo(-66, -44, -88, 34, -70, 48); g.bezierCurveTo(-54, 60, -42, 28, -22, 27)
                    g.lineTo(22, 27); g.bezierCurveTo(42, 28, 54, 60, 70, 48); g.bezierCurveTo(88, 34, 66, -44, 34, -40)
                    g.quadraticCurveTo(0, -34, -34, -40); g.closePath()
                }
                line(); art.fill(g, -80, -42, 160, 96, "#ffd2a6", "#f4703f")
                g.fillStyle = "#15131f"
                g.beginPath(); g.roundedRect(-54, -9, 34, 11, 5.5, 5.5); g.fill()
                g.beginPath(); g.roundedRect(-42.5, -20.5, 11, 34, 5.5, 5.5); g.fill()
                for (const p of [[26, 3], [46, -11]]) { g.beginPath(); g.arc(p[0], p[1], 8.5, 0, Math.PI * 2); g.fill() }
            }
        }
    }
}
