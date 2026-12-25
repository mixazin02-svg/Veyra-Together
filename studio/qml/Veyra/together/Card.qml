// SPDX-License-Identifier: GPL-3.0-only
// 18.0: a tile: everything on a page lies on one. What calls for an answer has a
// wash of colour.
import QtQuick
import ".."
Rectangle {
    id: card
    property color wash: "transparent"
    property real washed: 0
    readonly property bool boxed: washed > 0
    readonly property int inset: hub.narrow ? 18 : 24 // from the sides to the words
    radius: hub.curve
    color: boxed ? Qt.tint(hub.tile, Qt.rgba(wash.r, wash.g, wash.b, washed)) : hub.tile
}
