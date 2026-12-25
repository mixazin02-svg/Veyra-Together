// SPDX-License-Identifier: GPL-3.0-only
// 17.0: a friend is the picture of the last game with them.
import QtQuick
import ".."
Item {
    id: ft
    property var f: null
    property real round: 10
    property bool calling: false // waits for an answer
    property bool quiet: false   // blocked
    implicitWidth: 160; implicitHeight: Math.round(width * 9 / 16)
    RoundPic { anchors.fill: parent; src: hub.artOf(ft.f) + "-tile.jpg"; spare: hub.sceneOf(ft.f ? ft.f.id : "") + "-tile.jpg"; round: ft.round; veil: ft.quiet ? 0.68 : 0 }
    Rectangle {
        visible: ft.calling
        anchors.fill: parent; anchors.margins: -5; radius: ft.round + 5
        color: "transparent"; border.width: 3; border.color: hub.accent
        SequentialAnimation on opacity {
            running: ft.calling && hub.ambient && ft.visible; loops: Animation.Infinite
            NumberAnimation { to: 0.25; duration: 800; easing.type: Easing.InOutQuad }
            NumberAnimation { to: 1; duration: 800; easing.type: Easing.InOutQuad }
        }
    }
}
