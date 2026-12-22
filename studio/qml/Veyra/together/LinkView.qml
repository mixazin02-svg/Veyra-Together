// SPDX-License-Identifier: GPL-3.0-only
// 13.4: you and the friend, and the line between: the packets run along it, its
// colour is how the network does, the ping stands in the middle.
import QtQuick
import ".."
Item {
    id: lv
    property string near
    property string far
    property bool up: false // the picture runs
    property bool back: false // the friend holds the gamepad: the dots run both ways
    property real ping: 0
    property color tone: hub.mint
    property string caption
    implicitHeight: 104
    Column {
        id: a
        anchors { left: parent.left; verticalCenter: parent.verticalCenter }
        width: 84; spacing: 9
        Avatar { anchors.horizontalCenter: parent.horizontalCenter; size: 62; name: lv.near }
        LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: lv.near; font.pixelSize: 13; font.weight: Font.Medium; color: hub.sub }
    }
    Column {
        id: b
        anchors { right: parent.right; verticalCenter: parent.verticalCenter }
        width: 84; spacing: 9
        Avatar { anchors.horizontalCenter: parent.horizontalCenter; size: 62; name: lv.far; quiet: !lv.up; ring: !lv.up }
        LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: lv.far; font.pixelSize: 13; font.weight: Font.Medium; color: hub.sub }
    }
    Item {
        id: way
        anchors { left: a.right; right: b.left; leftMargin: 2; rightMargin: 2 }
        y: a.y + 30; height: 2
        Rectangle { anchors.fill: parent; radius: 1; color: Qt.rgba(lv.tone.r, lv.tone.g, lv.tone.b, lv.up ? 0.35 : 0.16) }
        Repeater {
            model: lv.up ? 3 : 0
            Rectangle {
                id: bit
                readonly property bool turn: lv.back && index === 1
                property real p: (index + 0.5) / 3
                width: 7; height: 7; radius: 3.5; y: -2.5; color: lv.tone
                x: (turn ? 1 - p : p) * (way.width - 7)
                opacity: Math.min(1, 5 * p, 5 * (1 - p))
                SequentialAnimation on p {
                    running: lv.visible && hub.ambient; loops: Animation.Infinite
                    NumberAnimation { from: (index + 0.5) / 3; to: 1; duration: 1500 * (1 - (index + 0.5) / 3) }
                    NumberAnimation { from: 0; to: (index + 0.5) / 3; duration: 1500 * (index + 0.5) / 3 }
                }
            }
        }
    }
    Column {
        anchors { left: way.left; right: way.right; bottom: way.top; bottomMargin: 10 }
        LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; visible: lv.ping > 0; text: Math.round(lv.ping) + hub.tr(" мс"); font.pixelSize: 17; font.weight: Font.DemiBold; font.family: hub.display; color: lv.tone }
    }
    LabelText { anchors { left: way.left; right: way.right; top: way.bottom; topMargin: 10 } horizontalAlignment: Text.AlignHCenter; text: lv.caption; color: hub.dim; font.pixelSize: 12 }
}
