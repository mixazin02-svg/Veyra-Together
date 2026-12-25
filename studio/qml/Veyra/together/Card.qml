// SPDX-License-Identifier: GPL-3.0-only
// 17.0: a part of a page: nothing around it. Only what calls for an answer (a
// wash of colour) lies on a tinted pane.
import QtQuick
import ".."
Rectangle {
    id: card
    property color wash: "transparent"
    property real washed: 0
    readonly property bool boxed: washed > 0
    readonly property int inset: boxed ? 22 : 0 // from the sides to the words
    radius: 16
    color: boxed ? Qt.rgba(wash.r, wash.g, wash.b, washed) : "transparent"
}
