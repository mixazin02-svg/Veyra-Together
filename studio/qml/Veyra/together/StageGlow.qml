// SPDX-License-Identifier: GPL-3.0-only
// 14.0: the light of a stage: its colour is the state of the game. Two layers,
// painted once each; a new state fades in over the old one.
import QtQuick
import ".."
Item {
    id: gl
    property color tone: "transparent"
    property real strength: 1
    property real cx: 0.5 // where it comes from, in parts of the stage
    property real cy: 0.42
    property real radius: 28
    onToneChanged: {
        old.c = now.c; now.c = tone
        if (hub.motion) swap.restart(); else now.opacity = 1
    }
    Component.onCompleted: { now.c = tone; old.c = tone }
    NumberAnimation { id: swap; target: now; property: "opacity"; from: 0; to: 1; duration: 600; easing.type: Easing.InOutQuad }
    component Layer: Canvas {
        property color c: "transparent"
        anchors.fill: parent
        onCChanged: requestPaint()
        onWidthChanged: requestPaint()
        onHeightChanged: requestPaint()
        onPaint: {
            const g = getContext("2d")
            g.reset()
            if (c.a === 0 || width < 4) return
            g.beginPath(); g.roundedRect(0, 0, width, height, gl.radius, gl.radius); g.clip()
            const x = width * gl.cx, y = height * gl.cy, r = Math.max(width * 0.55, height * 0.95)
            const k = g.createRadialGradient(x, y, 0, x, y, r), a = (hub.light ? 0.24 : 0.26) * gl.strength
            // a smooth fall, many small steps: three straight ones showed as rings
            for (let i = 0; i <= 16; i++) { const t = i / 16; k.addColorStop(t, Qt.rgba(c.r, c.g, c.b, a * Math.pow(Math.cos(t * Math.PI / 2), 2.4))) }
            g.fillStyle = k; g.fillRect(0, 0, width, height)
        }
    }
    Layer { id: old; opacity: 1 - now.opacity }
    Layer { id: now }
}
