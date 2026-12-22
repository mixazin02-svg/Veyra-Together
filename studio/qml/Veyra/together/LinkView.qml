// SPDX-License-Identifier: GPL-3.0-only
// 14.0: two people and the line between them. While we wait the friend's face
// breathes and dots knock at it; in a game the ping stands in a ring in the
// middle and the dots run the way the picture does, both ways when the friend
// holds the gamepad.
import QtQuick
import ".."
Item {
    id: lv
    property string near
    property string far
    property bool unknown: false
    property bool small: false
    property bool up: false // the picture runs
    property bool back: false // the friend holds the gamepad
    property var ping
    property color tone: hub.mint
    property color ink: tone
    property string note
    readonly property real face: small ? 68 : 100
    implicitHeight: small ? 128 : 152
    height: implicitHeight
    component Person: Column {
        property alias name: av.name
        property alias unknown: av.unknown
        property alias ring: av.ring
        property string label
        width: lv.face + 20; spacing: 10
        Avatar { id: av; anchors.horizontalCenter: parent.horizontalCenter; size: lv.face; pulseTone: lv.tone }
        LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: parent.label; font.weight: Font.DemiBold; color: hub.sub }
    }
    Person { id: a; y: (lv.height - lv.face) / 2 - (lv.small ? 12 : 8); name: lv.near; label: lv.near }
    Person { id: b; anchors.right: parent.right; y: a.y; name: lv.far; unknown: lv.unknown; label: lv.unknown ? hub.tr("Друг") : lv.far; ring: !lv.up }
    Item {
        id: way
        anchors { left: a.right; right: b.left; leftMargin: lv.small ? -6 : 0; rightMargin: lv.small ? -6 : 0 }
        y: a.y + lv.face / 2 - 1; height: 2
        readonly property real hole: ring.visible ? ring.size / 2 + (lv.small ? 3 : 10) : 0
        Repeater {
            model: 2
            Rectangle {
                height: 2; radius: 1; color: lv.ink; opacity: lv.up ? 0.4 : 0.22
                width: way.hole ? way.width / 2 - way.hole : index ? 0 : way.width
                x: index ? way.width - width : 0
            }
        }
        Repeater {
            model: lv.up && lv.small ? 0 : 4
            Rectangle {
                id: bit
                readonly property bool turn: lv.back && index % 2 === 1
                readonly property real from0: index / 4
                property real p: (index + 0.5) / 4
                readonly property real at: turn ? 1 - p : p
                width: 7; height: 7; radius: 3.5; y: -2.5; color: lv.ink
                x: at * (way.width - 7)
                // it goes behind the ring
                visible: !way.hole || Math.abs(x + 3.5 - way.width / 2) > way.hole
                opacity: Math.min(1, 6 * p, 6 * (1 - p))
                SequentialAnimation on p {
                    running: lv.visible && hub.ambient; loops: Animation.Infinite
                    NumberAnimation { from: bit.from0; to: 1; duration: 2200 * (1 - bit.from0) }
                    NumberAnimation { from: 0; to: bit.from0; duration: 2200 * bit.from0 }
                }
            }
        }
    }
    PingRing {
        id: ring
        visible: lv.up
        anchors.horizontalCenter: parent.horizontalCenter
        y: way.y + 1 - size / 2
        size: lv.small ? 104 : 144
        value: lv.ping; tone: lv.ink; note: lv.note
    }
}
