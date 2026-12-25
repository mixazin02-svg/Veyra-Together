// SPDX-License-Identifier: GPL-3.0-only
// 14.0: the last minute of the game; pointing at the graph tells the value of
// that second. 18.0: of dots, one column is one second.
import QtQuick
import Together 1.0
import ".."
Tile {
    id: lc
    readonly property var one: hub.liveNumbers.find(m => m.k === hub.liveShown) || hub.liveNumbers[1]
    readonly property var points: hub.hist[one.k] || []
    readonly property int n: points.length
    readonly property color tone: one.g === "bad" ? hub.badInk : one.g === "warn" ? hub.warnInk : hub.hue
    // the second under the pointer, or -1
    readonly property int at: { if (!point.hovered || n < 2) return -1; const i = n - 60 + Math.floor((point.point.position.x) / grid.width * 60); return i < 0 || i >= n ? -1 : i }
    title: at < 0 ? hub.tr("Последняя минута") + ", " + one.t : hub.dec(points[at], one.d) + " " + (one.u || one.t)
    aside: at < 0 && width < 430 ? "" : at < 0 ? (n > 1 ? hub.tr("от ") + hub.dec(Math.min.apply(null, points), one.d) + hub.tr(" до ") + hub.dec(Math.max.apply(null, points), one.d) + " " + one.u : hub.tr("собираю…")) : at === n - 1 ? hub.tr("сейчас") : (n - 1 - at) + hub.tr(" с назад")
    DotGrid {
        id: grid
        readonly property var span: {
            const p = lc.points
            if (p.length < 2) return [0, 1]
            let lo = Math.min.apply(null, p), hi = Math.max.apply(null, p)
            if (hi - lo < lc.one.least) { const mid = (hi + lo) / 2; lo = Math.max(0, mid - lc.one.least / 2); hi = lo + lc.one.least }
            return [lo, hi]
        }
        pitch: Math.max(4, Math.min(18, Math.floor((lc.width - 2 * lc.pad) / 60)))
        columns: 60; rows: Math.max(4, Math.floor((lc.height - lc.top0 - lc.pad) / pitch))
        x: (lc.width - width) / 2; y: lc.height - lc.pad - height + 4
        rest: hub.unlit; palette: [String(lc.tone), String(Qt.tint(hub.tile, Qt.rgba(lc.tone.r, lc.tone.g, lc.tone.b, 0.4))), String(hub.ink)]
        cells: {
            const p = lc.points, n = p.length, top = []
            for (let c = 0; c < 60; c++) { const i = n - 60 + c; top.push(i < 0 ? -1 : Math.round((p[i] - span[0]) / (span[1] - span[0]) * (rows - 1))) }
            const mark = lc.at < 0 ? -1 : lc.at - n + 60
            let s = ""
            for (let r = rows - 1; r >= 0; r--) for (let c = 0; c < 60; c++) s += top[c] < r ? "-" : c === mark ? "2" : top[c] === r ? "0" : "1"
            return s
        }
        HoverHandler { id: point }
    }
}
