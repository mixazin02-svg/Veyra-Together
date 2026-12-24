// SPDX-License-Identifier: GPL-3.0-only
// 16.0: no more plates: a part of a page is ruled off by one thick line. Only
// what calls for an answer (a wash of colour) has an outline around it.
import QtQuick
import ".."
Rectangle {
    id: card
    property color wash: "transparent"
    property real washed: 0
    readonly property bool boxed: washed > 0
    property bool ruled: !boxed
    readonly property int inset: boxed ? 26 : 0 // from the sides to the words
    radius: 26
    color: boxed ? Qt.tint(hub.paper, Qt.rgba(wash.r, wash.g, wash.b, washed)) : "transparent"
    border.width: boxed ? 3 : 0; border.color: hub.edge
    Rectangle { visible: card.ruled; width: parent.width; height: 3; radius: 1.5; color: hub.edge }
}
