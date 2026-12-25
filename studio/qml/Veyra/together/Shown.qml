// SPDX-License-Identifier: GPL-3.0-only
// 18.0: over a tile of the running game: a press puts its number into the graph,
// a frame marks the one that is there.
import QtQuick
import QtQuick.Controls
import ".."
AbstractButton {
    id: sh
    property string of
    readonly property bool on: hub.liveShown === of
    visible: of !== ""
    anchors.fill: parent
    objectName: of ? "live-" + of : ""
    hoverEnabled: true
    Accessible.name: parent.parent && parent.parent.says || ""
    onClicked: hub.liveShown = of
    background: Rectangle { radius: hub.curve; color: "transparent"; border.width: sh.visualFocus ? 3 : sh.on ? 2 : sh.hovered ? 1 : 0; border.color: sh.visualFocus ? hub.ink : sh.on ? hub.hue : hub.dim }
    contentItem: Item { }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
