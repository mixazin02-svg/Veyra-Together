// SPDX-License-Identifier: GPL-3.0-only
// 14.0: two people and the line between them. 16.0: two sockets and the wire;
// while there is no picture the plug feels for the friend's socket, then it
// sits in. The light runs from the one who shows to the one who watches, and
// both ways when the guest plays. The gamepad stands by the one who has it.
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
    property bool shows: true // this PC shows the game
    property bool broken: false
    property var ping
    property color ink: hub.ink
    property string note
    property real face: 180
    readonly property bool small: width < 620
    readonly property real mid: face * 0.64 // the axis of the two sockets
    height: Math.max(mid + face / 2 + 44, mid + dip + 34)
    readonly property real dip: face * (small ? 0.66 : 0.58)
    component Person: Item {
        property alias name: av.name
        property alias unknown: av.unknown
        property alias ring: av.ring
        property string label
        width: lv.face; height: lv.face + 44; y: lv.mid - lv.face / 2
        Socket { id: av; size: lv.face }
        LabelText { width: parent.width + 60; x: -30; y: lv.face + 16; horizontalAlignment: Text.AlignHCenter; text: parent.label; font.pixelSize: lv.small ? 15 : 19; font.weight: Font.DemiBold }
    }
    Cable {
        id: wire
        readonly property real x0: lv.face - 10
        readonly property real x1: lv.width - lv.face + 8
        readonly property real d: x1 - x0
        anchors.fill: parent; anchors.margins: -20
        thick: lv.small ? 15 : Math.max(20, Math.min(28, lv.face * 0.15))
        a: hub.wireA; b: hub.wireB
        kind: hub.kinOf(lv.unknown ? "" : lv.far).kind
        // when the line is up it hangs loose, before that the plug is held out
        property real sag: lv.up ? 1 : 0.45
        Behavior on sag { enabled: hub.motion; NumberAnimation { duration: 700; easing.type: Easing.OutBack } }
        way: { const m = lv.mid + 20, s = 20 + x0, e = 20 + x1, b = m + lv.dip * sag; return [s, m, s + 0.14 * d, m, s + 0.24 * d, b, s + 0.42 * d, b, s + 0.47 * d, b, s + 0.53 * d, b, s + 0.58 * d, b, e - 0.24 * d, b, e - 0.14 * d, m, e, m] }
        twin: true
        out: lv.up ? 0 : lv.broken ? 1.4 : feel
        property real feel: 0.7
        Behavior on out { enabled: hub.motion && lv.up; NumberAnimation { duration: 260; easing.type: Easing.InCubic } }
        SequentialAnimation on feel {
            running: lv.visible && !lv.up && !lv.broken && hub.ambient; loops: Animation.Infinite
            NumberAnimation { to: 0.25; duration: 420; easing.type: Easing.InOutQuad }
            NumberAnimation { to: 1; duration: 520; easing.type: Easing.InOutQuad }
            PauseAnimation { duration: 700 }
        }
        flow: !lv.up ? 0 : lv.back ? 2 : lv.shows ? 1 : -1
    }
    Person { id: a; name: lv.near; label: lv.near }
    Person { id: b; anchors.right: parent.right; name: lv.far; unknown: lv.unknown; label: lv.unknown ? hub.tr("Друг") : lv.far; ring: !lv.up && !lv.broken }
    Column {
        id: number
        opacity: lv.up ? 1 : 0
        anchors.horizontalCenter: parent.horizontalCenter; y: lv.mid + lv.dip - wire.thick - 10 - height; spacing: -2
        RollText { anchors.horizontalCenter: parent.horizontalCenter; text: typeof lv.ping === "number" ? String(Math.round(lv.ping)) : "—"; size: Math.min(96, Math.max(36, Math.min(lv.face * 0.52, wire.d * 0.16))); color: lv.ink }
        LabelText { anchors.horizontalCenter: parent.horizontalCenter; text: hub.tr("мс") + (lv.note ? " · " + lv.note : ""); font.pixelSize: lv.small ? 13 : 16; font.weight: Font.Medium; color: hub.sub }
    }
    Rectangle {
        id: pad
        visible: lv.up
        width: Math.max(44, lv.face * 0.36); height: width; radius: width / 2; color: hub.ink; border.width: 4; border.color: hub.bg
        y: lv.mid - lv.face / 2 - width * 0.34
        x: lv.mine ? -width * 0.22 : lv.width - width * 0.78
        Behavior on x { enabled: hub.motion && pad.visible; NumberAnimation { duration: 760; easing.type: Easing.InOutBack; easing.overshoot: 0.8 } }
        NavIcon { anchors.centerIn: parent; name: "pad"; width: parent.width * 0.52; height: width; color: hub.bg }
    }
}
