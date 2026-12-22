// SPDX-License-Identifier: GPL-3.0-only
// 13.4: the last minute of one number as a line; painted only when it changes.
import QtQuick
import ".."
Canvas {
    id: sp
    property var points: []
    property color color: hub.mintInk
    property real least: 0 // the smallest full height, so a flat line stays flat
    onPointsChanged: requestPaint()
    onColorChanged: requestPaint()
    onWidthChanged: requestPaint()
    onHeightChanged: requestPaint()
    onPaint: {
        const c = getContext("2d")
        c.reset()
        const p = points || [], n = p.length
        if (n < 2 || width < 8) return
        let lo = Math.min.apply(null, p), hi = Math.max.apply(null, p)
        if (hi - lo < least) { const mid = (hi + lo) / 2; lo = Math.max(0, mid - least / 2); hi = lo + least }
        const x = i => width - 2 - (n - 1 - i) * (width - 4) / 59, y = v => height - 3 - (hi > lo ? (v - lo) / (hi - lo) : 0.5) * (height - 7)
        c.beginPath(); c.moveTo(x(0), y(p[0]))
        for (let i = 1; i < n; i++) { const m = (x(i - 1) + x(i)) / 2; c.bezierCurveTo(m, y(p[i - 1]), m, y(p[i]), x(i), y(p[i])) }
        c.lineWidth = 1.8; c.lineCap = "round"; c.strokeStyle = color; c.stroke()
        c.lineTo(x(n - 1), height); c.lineTo(x(0), height); c.closePath()
        const g = c.createLinearGradient(0, 0, 0, height)
        g.addColorStop(0, Qt.rgba(color.r, color.g, color.b, 0.28)); g.addColorStop(1, Qt.rgba(color.r, color.g, color.b, 0))
        c.fillStyle = g; c.fill()
        c.fillStyle = color; c.beginPath(); c.arc(x(n - 1), y(p[n - 1]), 2.4, 0, Math.PI * 2); c.fill()
    }
}
