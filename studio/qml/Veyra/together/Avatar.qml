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
    property color pulseTone: hub.mint
    property bool unknown: false // somebody, not known yet
    readonly property real hue: { let h = 7; for (let i = 0; i < name.length; i++) h = (h * 31 + name.charCodeAt(i)) % 360; return h / 360 }
    implicitWidth: size; implicitHeight: size
    width: size; height: size
    Rectangle {
        id: pulse
        visible: av.ring
        anchors.centerIn: parent; width: av.size; height: av.size; radius: width / 2
        color: "transparent"; border.color: av.pulseTone; border.width: Math.max(2, av.size * 0.025)
        SequentialAnimation {
            running: av.ring && hub.ambient && av.visible; loops: Animation.Infinite
            ParallelAnimation {
                NumberAnimation { target: pulse; property: "scale"; from: 1; to: av.size > 60 ? 1.32 : 1.45; duration: 1200; easing.type: Easing.OutCubic }
                NumberAnimation { target: pulse; property: "opacity"; from: 0.9; to: 0; duration: 1200; easing.type: Easing.OutCubic }
            }
            PauseAnimation { duration: 350 }
        }
    }
    Rectangle {
        anchors.fill: parent; radius: width / 2
        opacity: av.quiet ? 0.45 : 1
        gradient: Gradient {
            GradientStop { position: 0; color: Qt.hsla(av.unknown ? 0.62 : av.hue, av.quiet || av.unknown ? 0.08 : 0.6, hub.light ? 0.66 : av.unknown ? 0.34 : 0.6, 1) }
            GradientStop { position: 1; color: Qt.hsla(av.unknown ? 0.62 : (av.hue + 0.09) % 1, av.quiet || av.unknown ? 0.08 : 0.55, hub.light ? 0.52 : av.unknown ? 0.24 : 0.44, 1) }
        }
        NavIcon { visible: av.unknown; anchors.centerIn: parent; width: av.size * 0.5; height: width; name: "person"; color: "#ffffff" }
        LabelText { visible: !av.unknown; anchors.centerIn: parent; text: (av.name || "?").slice(0, 1).toUpperCase(); color: "#ffffff"; font.weight: Font.Bold; font.pixelSize: av.size * 0.42; font.family: hub.display }
    }
    Rectangle {
        visible: av.dot.a > 0
        anchors { right: parent.right; bottom: parent.bottom; margins: av.size > 80 ? av.size * 0.05 : 0 }
        width: Math.max(10, Math.min(22, av.size * 0.27)); height: width; radius: width / 2
        color: av.dot; border.color: hub.bg; border.width: 2
    }
}
