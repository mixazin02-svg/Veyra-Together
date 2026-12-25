// SPDX-License-Identifier: GPL-3.0-only
// 16.1: a finished response test (response.go): the time from a press to the
// picture, each part in its own colour. 18.0: a dot is one millisecond.
import QtQuick
import Together 1.0
import ".."
Column {
    id: rw
    property var r: null
    property var prev: null
    property bool own: false // the owner looks at it
    readonly property var parts: r ? [
        { t: hub.tr("Сеть туда и обратно"), v: r.net, c: hub.light ? "#5b5bd6" : "#8c8cff" },
        { t: own ? hub.tr("Ваш ПК") : hub.tr("ПК друга"), v: r.owner, c: hub.light ? "#c27803" : "#ffc24d" },
        { t: own ? hub.tr("ПК друга") : hub.tr("Ваш ПК"), v: r.here, c: hub.light ? "#0c8a9e" : "#45cfe4" },
        { t: hub.tr("Xbox, игра и захват"), v: r.rest, c: hub.light ? "#d2502a" : "#ff8f6b" }
    ] : []
    readonly property real sum: Math.max(1, parts.reduce((s, x) => s + x.v, 0))
    spacing: 14
    Row {
        spacing: 14
        Digits { id: big; objectName: "responseMs"; text: rw.r ? String(rw.r.ms) : ""; unit: hub.tr("мс"); size: 49 }
        Column {
            anchors.verticalCenter: big.verticalCenter; spacing: 1
            LabelText { text: rw.r ? hub.tr("от ") + rw.r.low + hub.tr(" до ") + rw.r.high + (rw.r.fps ? " · " + rw.r.fps + hub.tr(" к/с") : "") : ""; font.pixelSize: 15; color: hub.sub }
            LabelText {
                readonly property int d: rw.r && rw.prev ? rw.r.ms - rw.prev.ms : 0
                visible: !!rw.prev; font.pixelSize: 15; font.weight: Font.DemiBold
                color: d <= -5 ? hub.fine : d >= 5 ? hub.warnInk : hub.sub
                text: Math.abs(d) < 5 ? hub.tr("как в прошлый раз") : hub.tr("в прошлый раз ") + (rw.prev ? rw.prev.ms : "")
            }
        }
    }
    DotGrid {
        id: line
        readonly property var all: rw.parts.map((p, i) => String(i).repeat(p.v)).join("")
        readonly property int each: Math.max(1, Math.ceil(all.length / (columns * 8))) // a very slow one: two or more ms in a dot
        pitch: 11; columns: Math.max(10, Math.floor(rw.width / pitch)); rows: Math.max(1, Math.ceil(all.length / each / columns))
        rest: hub.unlit; palette: rw.parts.map(p => p.c)
        cells: { let s = ""; for (let k = 0; k < all.length; k += each) s += all[k]; return s + "-".repeat(Math.max(0, rows * columns - s.length)) }
    }
    Grid {
        width: parent.width; columns: width < 420 ? 1 : 2; rowSpacing: 7; columnSpacing: 18
        Repeater {
            model: rw.parts
            Row {
                spacing: 9; width: parent.columns > 1 ? (parent.width - 18) / 2 : parent.width
                Rectangle { width: 11; height: 11; radius: 5.5; color: modelData.c; anchors.verticalCenter: parent.verticalCenter }
                LabelText { width: parent.width - 70; text: modelData.t; font.pixelSize: 15; color: hub.sub }
                LabelText { text: modelData.v; font.pixelSize: 15; font.weight: Font.DemiBold }
            }
        }
    }
}
