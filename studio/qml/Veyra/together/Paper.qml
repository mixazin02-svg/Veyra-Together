// SPDX-License-Identifier: GPL-3.0-only
// 16.0: what everything lies on: a sheet with a quiet grid of dots
import QtQuick
import ".."
Canvas {
    id: pp
    property color dot: Qt.rgba(hub.ink.r, hub.ink.g, hub.ink.b, hub.light ? 0.2 : 0.14)
    onDotChanged: requestPaint()
    onWidthChanged: requestPaint()
    onHeightChanged: requestPaint()
    onPaint: {
        const g = getContext("2d"); g.reset(); g.fillStyle = dot
        for (let x = 20; x < width; x += 28) for (let y = 20; y < height; y += 28) { g.beginPath(); g.arc(x, y, 1.2, 0, Math.PI * 2); g.fill() }
    }
}
