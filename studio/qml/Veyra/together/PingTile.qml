// SPDX-License-Identifier: GPL-3.0-only
// 18.0: the line to a friend: a ring of dots, fuller is better, and the
// milliseconds in it. Before a game it is what the last one had.
import QtQuick
import Together 1.0
import ".."
Tile {
    id: pt
    property var ms // undefined: not known
    property string note
    property string shows // of hub.liveNumbers, while a game runs
    readonly property bool known: typeof ms === "number" && isFinite(ms) && ms > 0
    readonly property real side: Math.max(60, Math.min(width - 2 * pad, height - top0 - pad - 18, 230))
    title: hub.tr("Связь")
    says: title + ", " + (known ? Math.round(ms) + hub.tr(" мс") + ", " : "") + note
    DotRing {
        id: ring
        width: pt.side; height: width
        anchors.horizontalCenter: parent.horizontalCenter; y: pt.top0 + Math.max(0, (pt.height - pt.top0 - pt.pad - 18 - height) / 2)
        value: pt.known ? Math.max(0.06, Math.min(1, 1.06 - pt.ms / 160)) : -1
        color: hub.gradeInk(hub.grade(pt.ms, 45, 90)); rest: hub.unlit
    }
    DotLed { anchors.centerIn: ring; text: pt.known ? String(Math.round(pt.ms)) : "-"; pitch: Math.max(2, Math.floor(pt.side * (text.length > 2 ? 0.032 : 0.046))); color: pt.known ? hub.ink : hub.dim; rest: "transparent" }
    LabelText { anchors.horizontalCenter: parent.horizontalCenter; y: pt.height - pt.pad - height + 3; width: Math.min(implicitWidth, pt.width - 2 * 10); text: pt.note; font.pixelSize: 13; color: hub.sub }
    Shown { of: pt.shows }
}
