// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
Row {
    id: ch
    property string label
    property var options: []
    property var current
    signal picked(var v)
    spacing: 6
    LabelText { text: ch.label; color: hub.dim; font.pixelSize: 13; width: 92; anchors.verticalCenter: parent.verticalCenter }
    Rectangle {
        width: opts.width + 6; height: opts.height + 6
        radius: height / 2
        color: hub.raised
        anchors.verticalCenter: parent.verticalCenter
        // 11.2: the chosen option's background slides to the new choice
        Rectangle {
            id: pill
            readonly property int at: ch.options.findIndex(o => o.v === ch.current)
            readonly property Item target: at >= 0 && rep.count > at ? rep.itemAt(at) : null
            visible: !!target
            x: target ? target.x + 3 : 0; y: 3; width: target ? target.width : 0
            height: opts.height; radius: height / 2
            color: hub.paper
            border.color: hub.light ? "#00ffffff" : hub.hair
            Rectangle { z: -1; anchors.fill: parent; anchors.topMargin: 1.5; anchors.bottomMargin: -1.5; radius: parent.radius; color: Qt.rgba(0, 0, 0, hub.light ? 0.08 : 0.25) }
            Behavior on x { enabled: hub.motion && pill.visible; NumberAnimation { duration: 240; easing.type: Easing.OutCubic } }
            Behavior on width { enabled: hub.motion && pill.visible; NumberAnimation { duration: 240; easing.type: Easing.OutCubic } }
        }
        Row {
            id: opts
            x: 3; y: 3
            spacing: 2
            Repeater {
                id: rep
                model: ch.options
                Btn { flat: true; text: modelData.t; implicitHeight: 30; tint: modelData.v === ch.current ? hub.ink : hub.dim; onClicked: ch.picked(modelData.v); background.opacity: modelData.v === ch.current ? 0 : 1 }
            }
        }
    }
}
