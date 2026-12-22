// SPDX-License-Identifier: GPL-3.0-only
// 13.4: a person: the first letter on a colour of their own. The colour comes
// from the name, so a friend looks the same on every screen.
import QtQuick
import ".."
Item {
    id: av
    property string name
    property real size: 40
    property bool quiet: false // blocked, away
    property color dot: "transparent" // a small mark at the edge: here, calling
    property bool ring: false // pulses while something waits for this person
    readonly property real hue: { let h = 7; for (let i = 0; i < name.length; i++) h = (h * 31 + name.charCodeAt(i)) % 360; return h / 360 }
    implicitWidth: size; implicitHeight: size
    width: size; height: size
    Rectangle {
        id: pulse
        visible: av.ring
        anchors.centerIn: parent; width: av.size; height: av.size; radius: width / 2
        color: "transparent"; border.color: hub.mint; border.width: 2
        SequentialAnimation {
            running: av.ring && hub.ambient && av.visible; loops: Animation.Infinite
            ParallelAnimation {
                NumberAnimation { target: pulse; property: "scale"; from: 1; to: 1.45; duration: 1200; easing.type: Easing.OutCubic }
                NumberAnimation { target: pulse; property: "opacity"; from: 0.9; to: 0; duration: 1200; easing.type: Easing.OutCubic }
            }
            PauseAnimation { duration: 350 }
        }
    }
    Rectangle {
        anchors.fill: parent; radius: width / 2
        opacity: av.quiet ? 0.45 : 1
        gradient: Gradient {
            GradientStop { position: 0; color: Qt.hsla(av.hue, av.quiet ? 0.1 : 0.62, hub.light ? 0.66 : 0.62, 1) }
            GradientStop { position: 1; color: Qt.hsla((av.hue + 0.09) % 1, av.quiet ? 0.1 : 0.55, hub.light ? 0.52 : 0.44, 1) }
        }
        LabelText { anchors.centerIn: parent; text: (av.name || "?").slice(0, 1).toUpperCase(); color: "#ffffff"; font.weight: Font.Bold; font.pixelSize: av.size * 0.42; font.family: hub.display }
    }
    Rectangle {
        visible: av.dot.a > 0
        anchors { right: parent.right; bottom: parent.bottom }
        width: Math.max(10, av.size * 0.27); height: width; radius: width / 2
        color: av.dot; border.color: hub.paper; border.width: 2
    }
}
