// SPDX-License-Identifier: GPL-3.0-only
// 15.0: the light of the whole window: it takes the colour of the friend, and
// amber when something is in the way. Painted small and stretched, two layers:
// a new colour comes in over the old one.
import QtQuick
import ".."
Item {
    id: au
    property color tone: "transparent"
    property real power: 1
    property bool dark: !hub.light // over a game it is dark on both themes
    Behavior on power { enabled: hub.motion; NumberAnimation { duration: 700; easing.type: Easing.OutCubic } }
    onToneChanged: {
        old.c = now.c; now.c = tone
        if (hub.motion) swap.restart(); else now.opacity = 1
    }
    Component.onCompleted: { now.c = tone; old.c = tone }
    NumberAnimation { id: swap; target: now; property: "opacity"; from: 0; to: 1; duration: 650; easing.type: Easing.InOutQuad }
    component Layer: Canvas {
        property color c: "transparent"
        width: 200; height: 125
        smooth: true
        transform: Scale { xScale: au.width / 200; yScale: au.height / 125 }
        onCChanged: requestPaint()
        Connections { target: au; function onDarkChanged() { requestPaint() } }
        onPaint: {
            const g = getContext("2d"), w = width, h = height
            g.reset()
            if (c.a === 0) return
            const a = au.dark ? 0.66 : 0.62
            const spot = (x, y, r, col, k) => {
                const f = g.createRadialGradient(x, y, 0, x, y, r)
                for (let i = 0; i <= 14; i++) { const t = i / 14; f.addColorStop(t, Qt.rgba(col.r, col.g, col.b, k * Math.pow(Math.cos(t * Math.PI / 2), 2.2))) }
                g.fillStyle = f; g.fillRect(0, 0, w, h)
            }
            // the neighbour colours on both sides keep it from being one flat lamp
            const hue = Math.max(0, c.hslHue), near = Qt.hsla((hue + 0.07) % 1, c.hslSaturation, c.hslLightness, 1), far = Qt.hsla((hue + 0.92) % 1, c.hslSaturation, c.hslLightness * 0.92, 1)
            spot(w * 0.5, -h * 0.02, h * 1.05, c, a)
            spot(w * 0.1, -h * 0.12, h * 0.95, near, a * 0.62)
            spot(w * 0.92, -h * 0.08, h * 0.9, far, a * 0.55)
        }
    }
    Layer { id: old; opacity: (1 - now.opacity) * au.power }
    Item { anchors.fill: parent; opacity: au.power; Layer { id: now } }
}
