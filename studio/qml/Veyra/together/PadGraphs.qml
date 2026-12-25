// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import Together 1.0
import ".."
// 11.0: axis history and stick range check for the local gamepad. Each chart
// holds two series (blue X / left, orange Y / right) so they stay apart for
// colour-blind readers too. 18.0: of dots, two samples in a column.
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
    HeadText { text: hub.tr("Оси за 4 секунды"); size: 19 }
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
                DotGrid {
                    id: chart
                    objectName: "axisChart" + index
                    pitch: Math.max(4, Math.floor(parent.width / 60)); columns: 60; rows: 21
                    rest: hub.unlit; palette: [String(pg.c1), String(pg.c2), String(hub.ink)]
                    cells: {
                        pg.tick
                        const hs = pg.hist, lo = modelData.lo, at = [[], []], n = Math.ceil(hs.length / 2)
                        for (let c = 0; c < 60; c++) for (let k = 0; k < 2; k++) {
                            const h = hs[hs.length - 1 - (59 - c) * 2], v = h ? h[k ? modelData.j : modelData.i] : 0
                            at[k].push(h ? Math.round((Math.max(lo, Math.min(1, v)) - lo) / (1 - lo) * (rows - 1)) : -1)
                        }
                        let s = ""
                        for (let r = rows - 1; r >= 0; r--) for (let c = 0; c < 60; c++) { const x = at[0][c] === r, y = at[1][c] === r; s += x && y ? "2" : x ? "0" : y ? "1" : "-" }
                        return s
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
        HeadText { text: hub.tr("Диапазон стиков"); size: 19 }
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
                DotGrid {
                    objectName: "stickRange" + index
                    pitch: 10; columns: 17; rows: 17
                    rest: hub.unlit; palette: [String(pg.c1), String(hub.ink)]
                    cells: {
                        pg.tick
                        // the circle; the reach found so far, sector by sector; where the stick is now
                        const rg = pg.range[index], p = pg.pad && pg.pad.ax ? [pg.pad.ax[index * 2], pg.pad.ax[index * 2 + 1]] : null
                        let s = ""
                        for (let r = 0; r < 17; r++) for (let c = 0; c < 17; c++) {
                            const x = (c - 8) / 8, y = (r - 8) / 8, m = Math.hypot(x, y)
                            const near = p && Math.round(p[0] * 8) === c - 8 && Math.round(p[1] * 8) === r - 8
                            const far = rg[Math.floor(((Math.atan2(y, x) + Math.PI) / (2 * Math.PI)) * 32) % 32]
                            s += near ? "1" : m > 1.06 ? "." : far !== undefined && m <= far + 0.06 ? "0" : "-"
                        }
                        return s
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
                        font.pixelSize: 14; color: parent.info.avg >= 0.95 ? hub.fine : hub.warnInk
                        text: parent.info.avg >= 0.95 ? hub.tr("Круг ровный") : hub.tr("Стик не доходит до края: увеличьте внешнюю мёртвую зону")
                    }
                }
            }
        }
    }
}
