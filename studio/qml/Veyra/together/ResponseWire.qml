// SPDX-License-Identifier: GPL-3.0-only
// 16.1: a finished response test (response.go): the time from a press to the
// picture as one piece of wire, each part in its own colour and length.
import QtQuick
import ".."
Column {
    id: rw
    property var r: null
    property var prev: null
    property bool own: false // the owner looks at it
    readonly property var parts: r ? [
        { t: hub.tr("Сеть туда и обратно"), v: r.net, c: "#7a4bff" },
        { t: own ? hub.tr("Ваш ПК") : hub.tr("ПК друга"), v: r.owner, c: "#ffb224" },
        { t: own ? hub.tr("ПК друга") : hub.tr("Ваш ПК"), v: r.here, c: "#22b8d6" },
        { t: hub.tr("Xbox, игра и захват"), v: r.rest, c: "#ff6b3d" }
    ] : []
    readonly property real sum: Math.max(1, parts.reduce((s, x) => s + x.v, 0))
    spacing: 12
    Row {
        spacing: 12
        LabelText { id: big; objectName: "responseMs"; text: rw.r ? rw.r.ms + hub.tr(" мс") : ""; font.family: hub.display; font.pixelSize: 42; font.weight: Font.DemiBold; font.letterSpacing: -1.5 }
        Column {
            anchors.verticalCenter: big.verticalCenter; spacing: 1
            LabelText { text: rw.r ? hub.tr("от ") + rw.r.low + hub.tr(" до ") + rw.r.high + (rw.r.fps ? " · " + rw.r.fps + hub.tr(" к/с") : "") : ""; font.pixelSize: 14; color: hub.dim }
            LabelText {
                readonly property int d: rw.r && rw.prev ? rw.r.ms - rw.prev.ms : 0
                visible: !!rw.prev; font.pixelSize: 14; font.weight: Font.DemiBold
                color: d <= -5 ? hub.mintInk : d >= 5 ? hub.warnInk : hub.dim
                text: Math.abs(d) < 5 ? hub.tr("как в прошлый раз") : hub.tr("в прошлый раз ") + (rw.prev ? rw.prev.ms : "")
            }
        }
    }
    Rectangle {
        width: parent.width; height: 26; radius: 13
        color: hub.wireEdge
        Row {
            id: line
            x: 4; y: 4; spacing: 3
            readonly property real room: parent.width - 8 - spacing * (rw.parts.filter(x => x.v > 0).length - 1)
            Repeater {
                model: rw.parts
                Rectangle { visible: modelData.v > 0; width: Math.max(6, line.room * modelData.v / rw.sum - 1); height: 18; radius: 9; color: modelData.c }
            }
        }
    }
    Flow {
        width: parent.width; spacing: 16
        Repeater {
            model: rw.parts
            Row {
                spacing: 8
                Rectangle { width: 14; height: 14; radius: 7; color: modelData.c; border.width: 2; border.color: hub.wireEdge; anchors.verticalCenter: parent.verticalCenter }
                LabelText { text: modelData.t + "  " + modelData.v; font.pixelSize: 15; color: hub.sub }
            }
        }
    }
}
