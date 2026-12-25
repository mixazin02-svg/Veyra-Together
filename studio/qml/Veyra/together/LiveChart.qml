// SPDX-License-Identifier: GPL-3.0-only
// 14.0: the last minute of the game; pointing at the graph tells the value of
// that second. 17.0: which number it shows is chosen here or by a press on the
// number itself (LiveNumbers.qml).
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
SectionCard {
    id: lc
    readonly property var one: hub.liveNumbers.find(m => m.k === hub.liveShown) || hub.liveNumbers[1]
    readonly property var points: hub.hist[one.k] || []
    readonly property color tone: one.g === "bad" ? hub.badInk : one.g === "warn" ? hub.warnInk : hub.light ? hub.ink : hub.accent
    title: hub.tr("Последняя минута")
    Choice { objectName: "liveShown"; options: hub.liveNumbers.map(m => ({ v: m.k, t: m.t })); current: lc.one.k; onPicked: v => hub.liveShown = v }
    Item {
        id: field
        width: parent.width; height: 168
        readonly property int n: lc.points.length
        // the second under the pointer, or -1
        readonly property int at: { if (!point.hovered || n < 2) return -1; const i = Math.round(n - 1 - (width - 14 - point.point.position.x) / step); return i < 0 || i >= n ? -1 : i }
        readonly property real step: (width - 14) / 59
        readonly property var span: {
            const p = lc.points
            if (p.length < 2) return [0, 1]
            let lo = Math.min.apply(null, p), hi = Math.max.apply(null, p)
            if (hi - lo < lc.one.least) { const mid = (hi + lo) / 2; lo = Math.max(0, mid - lc.one.least / 2); hi = lo + lc.one.least }
            return [lo, hi]
        }
        function px(i) { return width - 14 - (n - 1 - i) * step }
        function py(v) { return height - 12 - (v - span[0]) / (span[1] - span[0]) * (height - 26) }
        HoverHandler { id: point }
        Canvas {
            id: line
            anchors.fill: parent
            readonly property var p: lc.points
            readonly property color c: lc.tone
            onPChanged: requestPaint()
            onCChanged: requestPaint()
            onWidthChanged: requestPaint()
            onHeightChanged: requestPaint()
            onPaint: {
                const g = getContext("2d"), n = p.length, f = field
                g.reset()
                g.strokeStyle = hub.hair; g.lineWidth = 1
                for (const k of [0.5, Math.round(height / 2) + 0.5, height - 0.5]) { g.beginPath(); g.moveTo(0, k); g.lineTo(width, k); g.stroke() }
                if (n < 2 || width < 20) return
                const way = () => { g.moveTo(f.px(0), f.py(p[0])); for (let i = 1; i < n; i++) { const m = (f.px(i - 1) + f.px(i)) / 2; g.bezierCurveTo(m, f.py(p[i - 1]), m, f.py(p[i]), f.px(i), f.py(p[i])) } }
                const fall = g.createLinearGradient(0, 0, 0, height)
                fall.addColorStop(0, Qt.rgba(c.r, c.g, c.b, 0.26)); fall.addColorStop(1, Qt.rgba(c.r, c.g, c.b, 0))
                g.beginPath(); way(); g.lineTo(f.px(n - 1), height); g.lineTo(f.px(0), height); g.closePath(); g.fillStyle = fall; g.fill()
                g.lineCap = "round"; g.lineJoin = "round"
                g.beginPath(); way(); g.lineWidth = 3; g.strokeStyle = c; g.stroke()
            }
        }
        Rectangle { visible: field.at >= 0; width: 1; height: parent.height; color: hub.sub; opacity: 0.5; x: field.at >= 0 ? field.px(field.at) : 0 }
        Rectangle {
            readonly property int i: field.at >= 0 ? field.at : field.n - 1
            visible: field.n > 1
            width: 12; height: 12; radius: 6; color: hub.ink
            x: (visible ? field.px(i) : 0) - 6; y: (visible ? field.py(lc.points[i]) : 0) - 6
        }
        Rectangle {
            visible: field.at >= 0
            width: tip.implicitWidth + 22; height: 32; radius: 9; color: hub.solid; y: -8
            x: field.at >= 0 ? Math.max(0, Math.min(field.width - width, field.px(field.at) - width / 2)) : 0
            LabelText { id: tip; anchors.centerIn: parent; color: hub.solidInk; font.pixelSize: 14; font.weight: Font.Bold; text: field.at < 0 ? "" : hub.dec(lc.points[field.at], lc.one.d) + " " + (lc.one.u || lc.one.t) + (field.at === field.n - 1 ? "" : " · " + (field.n - 1 - field.at) + hub.tr(" с назад")) }
        }
        LabelText { visible: field.n < 2; anchors.centerIn: parent; text: hub.tr("Собираю последнюю минуту…"); color: hub.dim; font.pixelSize: 15 }
    }
}
