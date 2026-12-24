// SPDX-License-Identifier: GPL-3.0-only
// 14.0: two people and the line between them. 15.0: large faces that look at
// each other, the ping between them, and the gamepad beside the one who plays:
// it flies over when control changes hands.
import QtQuick
import ".."
Item {
    id: lv
    property string near
    property string far
    property bool unknown: false
    property bool up: false // the picture runs
    property bool back: false // control is not with the console's owner
    property bool mine: false // the gamepad is on this side
    property bool glad: false
    property var ping
    property color ink: hub.ink
    property string note
    property real face: 180
    readonly property bool small: width < 620
    height: face + 44
    component Person: Item {
        property alias name: av.name
        property alias unknown: av.unknown
        property alias ring: av.ring
        property alias look: av.look
        property alias happy: av.happy
        property alias asleep: av.asleep
        property string label
        width: lv.face; height: lv.face + 44
        Avatar { id: av; size: lv.face }
        LabelText { width: parent.width + 60; x: -30; y: lv.face + 18; horizontalAlignment: Text.AlignHCenter; text: parent.label; font.pixelSize: lv.small ? 15 : 18; font.weight: Font.DemiBold }
    }
    Person { id: a; name: lv.near; label: lv.near; look: 1; happy: lv.up && (lv.mine || lv.glad) }
    Person { id: b; anchors.right: parent.right; name: lv.far; unknown: lv.unknown; label: lv.unknown ? hub.tr("Друг") : lv.far; ring: !lv.up; look: -1; happy: lv.up && (!lv.mine || lv.glad) }
    Item {
        id: way
        anchors { left: a.right; right: b.left; leftMargin: lv.small ? 8 : 26; rightMargin: lv.small ? 8 : 26 }
        y: lv.face / 2
        readonly property real hole: lv.up ? number.width / 2 + (lv.small ? 8 : 26) : 0
        Repeater {
            model: lv.up && way.width / 2 - way.hole < 24 ? 0 : 5
            Rectangle {
                id: bit
                readonly property bool turn: lv.back && index % 2 === 1
                readonly property real from0: index / 5
                property real p: (index + 0.5) / 5
                readonly property real at: turn ? 1 - p : p
                width: lv.small ? 8 : 12; height: width; radius: width / 2; y: -height / 2; color: lv.ink
                x: at * (way.width - width)
                // it goes behind the number
                visible: !way.hole || Math.abs(x + width / 2 - way.width / 2) > way.hole
                opacity: Math.min(1, 5 * p, 5 * (1 - p)) * 0.9
                scale: 0.55 + 0.45 * Math.sin(p * Math.PI)
                SequentialAnimation on p {
                    running: lv.visible && hub.ambient; loops: Animation.Infinite
                    NumberAnimation { from: bit.from0; to: 1; duration: 2600 * (1 - bit.from0) }
                    NumberAnimation { from: 0; to: bit.from0; duration: 2600 * bit.from0 }
                }
            }
        }
        Column {
            id: number
            visible: lv.up
            anchors.horizontalCenter: parent.horizontalCenter; y: -height / 2; spacing: 0
            RollText { anchors.horizontalCenter: parent.horizontalCenter; text: typeof lv.ping === "number" ? String(Math.round(lv.ping)) : "—"; size: lv.small ? 40 : Math.min(84, lv.face * 0.46); color: lv.ink }
            LabelText { anchors.horizontalCenter: parent.horizontalCenter; text: hub.tr("мс") + (lv.note ? " · " + lv.note : ""); font.pixelSize: lv.small ? 13 : 15; font.weight: Font.Medium; color: hub.sub }
        }
    }
    Rectangle {
        id: pad
        visible: lv.up
        width: lv.face * 0.36; height: width; radius: width / 2; color: hub.ink; border.width: 5; border.color: hub.bg
        y: lv.face * 0.68
        x: lv.mine ? lv.face * 0.70 : lv.width - lv.face * 0.70 - width
        Behavior on x { enabled: hub.motion && pad.visible; NumberAnimation { duration: 760; easing.type: Easing.InOutBack; easing.overshoot: 0.8 } }
        NavIcon { anchors.centerIn: parent; name: "pad"; width: parent.width * 0.52; height: width; color: hub.bg }
    }
}
