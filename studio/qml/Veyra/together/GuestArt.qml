// SPDX-License-Identifier: GPL-3.0-only
// 13.4: the other half of the pair (HeroArt.qml): a screen with a game on it
// and a dark gamepad, for the one who joins.
import QtQuick
import ".."
Item {
    id: art
    property bool lively: true
    property real sway: 0
    property real bob: 0
    readonly property real k: Math.min(width / 436, height / 303)
    SequentialAnimation on sway {
        running: art.visible && hub.ambient && art.lively; loops: Animation.Infinite
        NumberAnimation { to: -1.8; duration: 2300; easing.type: Easing.InOutSine }
        NumberAnimation { to: 1.8; duration: 4600; easing.type: Easing.InOutSine }
        NumberAnimation { to: 0; duration: 2300; easing.type: Easing.InOutSine }
    }
    SequentialAnimation on bob {
        running: art.visible && hub.ambient && art.lively; loops: Animation.Infinite
        NumberAnimation { to: -4; duration: 1900; easing.type: Easing.InOutSine }
        NumberAnimation { to: 0; duration: 1900; easing.type: Easing.InOutSine }
    }
    Canvas {
        anchors.fill: parent
        onWidthChanged: requestPaint()
        onHeightChanged: requestPaint()
        onPaint: {
            const c = getContext("2d")
            c.reset()
            c.translate(width / 2, height * 0.45); c.scale(art.k, art.k)
            const rr = (x, y, w, h, r) => { c.beginPath(); c.roundedRect(x, y, w, h, r, r) }
            c.save(); c.scale(1, 0.42)
            for (let i = 0; i < 4; i++) { c.lineWidth = 1.5; c.strokeStyle = "rgba(170,156,255,0.20)"; c.beginPath(); c.arc(0, 250, 120 + i * 26, 0, Math.PI * 2); c.stroke() }
            c.restore()
            // the stand and the frame
            c.fillStyle = "#8f98a8"; c.fillRect(-9, 74, 18, 26); rr(-52, 97, 104, 9, 4.5); c.fill()
            rr(-140, -92, 280, 170, 13); c.fillStyle = "#f3f5fa"; c.fill()
            rr(-132, -84, 264, 154, 8); c.save(); c.clip()
            const sky = c.createLinearGradient(0, -84, 0, 70)
            sky.addColorStop(0, "#2a2358"); sky.addColorStop(0.6, "#6b57c9"); sky.addColorStop(1, "#f0a9a0")
            c.fillStyle = sky; c.fillRect(-132, -84, 264, 154)
            c.fillStyle = "#ffe3c4"; c.beginPath(); c.arc(52, 4, 21, 0, Math.PI * 2); c.fill()
            const hill = (pts, col) => { c.beginPath(); c.moveTo(-132, 70); for (const p of pts) c.lineTo(p[0], p[1]); c.lineTo(132, 70); c.closePath(); c.fillStyle = col; c.fill() }
            hill([[-132, 20], [-88, -14], [-46, 24], [-8, -4], [40, 34], [86, 6], [132, 36]], "#4a3d92")
            hill([[-132, 48], [-70, 22], [-10, 50], [48, 30], [132, 58]], "#2d2560")
            c.fillStyle = "rgba(255,255,255,0.85)"
            for (const p of [[-104, -62], [-64, -44], [-20, -68], [22, -52], [98, -60], [-118, -30]]) { c.beginPath(); c.arc(p[0], p[1], 1.5, 0, Math.PI * 2); c.fill() }
            c.restore()
        }
    }
    Canvas {
        id: pad
        anchors.fill: parent
        transform: [
            Rotation { origin.x: art.width / 2 + 78 * art.k; origin.y: art.height * 0.45 + 82 * art.k; angle: art.sway },
            Translate { y: art.bob }
        ]
        onWidthChanged: requestPaint()
        onHeightChanged: requestPaint()
        onPaint: {
            const c = getContext("2d")
            c.reset()
            c.translate(width / 2, height * 0.45); c.scale(art.k, art.k)
            const dot = (x, y, r, col) => { c.fillStyle = col; c.beginPath(); c.arc(x, y, r, 0, Math.PI * 2); c.fill() }
            c.translate(78, 80); c.rotate(0.12)
            c.beginPath(); c.moveTo(-44, -36); c.bezierCurveTo(-68, -35, -82, 49, -62, 49); c.bezierCurveTo(-49, 50, -40, 21, -24, 20); c.lineTo(24, 20); c.bezierCurveTo(40, 21, 49, 50, 62, 49); c.bezierCurveTo(82, 49, 68, -35, 44, -36); c.closePath()
            const g = c.createLinearGradient(0, -36, 0, 50); g.addColorStop(0, "#39404d"); g.addColorStop(1, "#1d222b")
            c.fillStyle = g; c.fill(); c.strokeStyle = "#626c7d"; c.lineWidth = 1.6; c.stroke()
            for (const p of [[-43, -13], [19, 4]]) { dot(p[0], p[1], 11, "#5a6475"); dot(p[0], p[1], 8, "#12161c") }
            dot(0, -23, 6, "#a99cff")
            c.fillStyle = "#8d97a8"; c.fillRect(-24, -5, 7, 21); c.fillRect(-31, 2, 21, 7)
            dot(43, -22, 4.6, "#e6bd63"); dot(34, -13, 4.6, "#6aa7ea"); dot(52, -13, 4.6, "#f08a81"); dot(43, -4, 4.6, "#6fcb95")
        }
    }
}
