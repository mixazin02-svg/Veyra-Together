// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: axis history and stick range check for the local gamepad. Each chart
// holds two series (blue X / left, orange Y / right) so they stay apart for
// colour-blind readers too; the names are drawn at the line ends.
Column {
    id: pg
    objectName: "padGraphs"
    property var pad: visible ? hub.localPad : null
    readonly property int keep: 120 // ~4 s at 30 updates a second
    property var hist: []           // [lx, ly, rx, ry, lt, rt] per sample
    property var range: [[], []]    // per stick: furthest reach in 32 sectors
    property int tick: 0
    property double drawn: 0
    readonly property color c1: hub.light ? "#257de0" : "#338ced"
    readonly property color c2: hub.light ? "#f47230" : "#e76624"
    spacing: 18
    onPadChanged: {
        if (!pad) return
        const a = pad.ax || [0, 0, 0, 0]
        const h = hist.length >= keep ? hist.slice(1) : hist.slice()
        h.push([a[0], a[1], a[2], a[3], pad.lt || 0, pad.rt || 0])
        hist = h
        const r = [range[0].slice(), range[1].slice()]
        for (let j = 0; j < 2; j++) {
            const x = a[j * 2], y = a[j * 2 + 1], m = Math.min(1.2, Math.hypot(x, y))
            if (m < 0.5) continue
            const s = Math.floor(((Math.atan2(y, x) + Math.PI) / (2 * Math.PI)) * 32) % 32
            if (!(r[j][s] >= m)) r[j][s] = m
        }
        range = r
        // 16.3: a chart is painted by the processor; ten times a second reads the same
        const now = Date.now()
        if (now - drawn < 95) return
        drawn = now
        tick++
    }
    function reach(j) {
        const v = range[j].filter(x => x !== undefined)
        return { n: v.length, avg: v.length ? v.reduce((p, q) => p + q, 0) / v.length : 0 }
    }
    LabelText { text: hub.tr("Оси за 4 секунды"); font.pixelSize: 20; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.4 }
    Flow {
        width: parent.width; spacing: 20
        Repeater {
            model: [
                { t: "Левый стик", i: 0, j: 1, n: ["X", "Y"], lo: -1 },
                { t: "Правый стик", i: 2, j: 3, n: ["X", "Y"], lo: -1 },
                { t: "Курки", i: 4, j: 5, n: ["L", "R"], lo: 0 }
            ]
            Column {
                id: chartCol
                width: Math.max(220, Math.floor((pg.width - 40) / 3))
                spacing: 8
                LabelText { text: hub.tr(modelData.t); color: hub.sub; font.pixelSize: 15 }
                Canvas {
                    id: chart
                    objectName: "axisChart" + index
                    width: parent.width; height: 130
                    readonly property int t: pg.tick
                    onTChanged: requestPaint()
                    onPaint: {
                        const c = getContext("2d"), w = width - 18, h = height, lo = modelData.lo
                        c.reset()
                        const y = v => (1 - (Math.max(lo, Math.min(1, v)) - lo) / (1 - lo)) * (h - 8) + 4
                        // recessive grid: the limits and the centre
                        c.strokeStyle = hub.line; c.lineWidth = 1
                        for (const g of lo < 0 ? [-1, 0, 1] : [0, 1]) { c.beginPath(); c.moveTo(0, y(g)); c.lineTo(w, y(g)); c.stroke() }
                        const hs = pg.hist
                        const cols = [pg.c1, pg.c2]
                        const keys = [modelData.i, modelData.j]
                        c.lineWidth = 2.6; c.lineJoin = "round"
                        for (let s = 0; s < 2; s++) {
                            if (hs.length < 2) break
                            c.strokeStyle = cols[s]; c.beginPath()
                            for (let k = 0; k < hs.length; k++) {
                                const x = w * (k + pg.keep - hs.length) / (pg.keep - 1)
                                k ? c.lineTo(x, y(hs[k][keys[s]])) : c.moveTo(x, y(hs[k][keys[s]]))
                            }
                            c.stroke()
                        }
                        // names at the line ends, in the text colour
                        if (hs.length > 1) {
                            c.font = "13px sans-serif"; c.fillStyle = hub.sub; c.textBaseline = "middle"
                            const last = hs[hs.length - 1]
                            let a = y(last[keys[0]]), b = y(last[keys[1]])
                            if (Math.abs(a - b) < 12) { if (a <= b) b = a + 12; else a = b + 12 }
                            c.fillText(modelData.n[0], w + 5, Math.min(h - 6, a)); c.fillText(modelData.n[1], w + 5, Math.min(h - 6, b))
                        }
                    }
                }
                Row {
                    spacing: 12
                    Repeater {
                        model: 2
                        Row {
                            spacing: 5
                            Rectangle { width: 14; height: 5; radius: 2.5; color: index ? pg.c2 : pg.c1; anchors.verticalCenter: parent.verticalCenter }
                            LabelText { text: chartCol.valueText(index, pg.tick); font.pixelSize: 14; color: hub.sub }
                        }
                    }
                }
                function valueText(k) {
                    const last = pg.hist.length ? pg.hist[pg.hist.length - 1] : null
                    const v = last ? last[k ? modelData.j : modelData.i] : undefined
                    return modelData.n[k] + (v === undefined ? " —" : " " + (modelData.lo < 0 ? (v < -0.005 ? "−" : "") + Math.abs(v).toFixed(2) : Math.round(v * 100) + "%"))
                }
            }
        }
    }
    RowLayout {
        width: parent.width; spacing: 10
        LabelText { text: hub.tr("Диапазон стиков"); font.pixelSize: 20; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.4 }
        Item { Layout.fillWidth: true }
        Btn { objectName: "rangeReset"; flat: true; implicitHeight: 44; text: hub.tr("Сбросить"); onClicked: { pg.range = [[], []]; pg.tick++ } }
    }
    LabelText {
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 15; color: hub.sub; lineHeight: 1.15
        text: hub.tr("Медленно покрутите каждый стик по кругу до упора. Ровный круг — стик исправен; провалы — износ или грязь, тогда помогает внешняя мёртвая зона.")
    }
    Flow {
        width: parent.width; spacing: 24
        Repeater {
            model: 2
            Row {
                spacing: 14
                Canvas {
                    objectName: "stickRange" + index
                    width: 160; height: 160
                    readonly property int t: pg.tick
                    onTChanged: requestPaint()
                    onPaint: {
                        const c = getContext("2d"), r = 68, cx = 80, cy = 80
                        c.reset()
                        c.strokeStyle = hub.line; c.lineWidth = 1
                        c.beginPath(); c.arc(cx, cy, r, 0, Math.PI * 2); c.stroke()
                        c.beginPath(); c.moveTo(cx - r, cy); c.lineTo(cx + r, cy); c.moveTo(cx, cy - r); c.lineTo(cx, cy + r); c.stroke()
                        // the reach found so far, sector by sector
                        const rg = pg.range[index]
                        c.fillStyle = Qt.rgba(pg.c1.r, pg.c1.g, pg.c1.b, 0.22); c.strokeStyle = pg.c1; c.lineWidth = 2
                        c.beginPath()
                        let any = false
                        for (let s = 0; s <= 32; s++) {
                            const m = rg[s % 32]
                            if (m === undefined) continue
                            const ang = (s % 32 + 0.5) / 32 * Math.PI * 2 - Math.PI
                            const px = cx + Math.cos(ang) * m * r, py = cy + Math.sin(ang) * m * r
                            any ? c.lineTo(px, py) : c.moveTo(px, py); any = true
                        }
                        if (any) { c.closePath(); c.fill(); c.stroke() }
                        // where the stick is now
                        const p = pg.pad
                        if (p && p.ax) {
                            const x = p.ax[index * 2], y = p.ax[index * 2 + 1]
                            c.fillStyle = hub.ink; c.strokeStyle = hub.light ? "#ffffff" : "#15141d"; c.lineWidth = 2
                            c.beginPath(); c.arc(cx + x * r, cy + y * r, 7, 0, Math.PI * 2); c.fill(); c.stroke()
                        }
                    }
                }
                Column {
                    anchors.verticalCenter: parent.verticalCenter
                    spacing: 6
                    readonly property var info: { pg.tick; return pg.reach(index) }
                    LabelText { text: index ? hub.tr("Правый стик") : hub.tr("Левый стик"); font.pixelSize: 17; font.weight: Font.DemiBold }
                    LabelText { font.pixelSize: 14; color: hub.sub; text: hub.tr("Пройдено секторов: ") + parent.info.n + " / 32" }
                    LabelText { font.pixelSize: 14; color: hub.sub; text: hub.tr("Средний охват: ") + (parent.info.n ? Math.round(parent.info.avg * 100) + " %" : "—") }
                    LabelText {
                        visible: parent.info.n >= 28
                        font.pixelSize: 14; color: parent.info.avg >= 0.95 ? hub.mintInk : hub.warnInk
                        text: parent.info.avg >= 0.95 ? hub.tr("Круг ровный") : hub.tr("Стик не доходит до края: увеличьте внешнюю мёртвую зону")
                    }
                }
            }
        }
    }
}
