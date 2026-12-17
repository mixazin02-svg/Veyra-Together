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
    Item {
        width: opts.width; height: opts.height
        anchors.verticalCenter: parent.verticalCenter
        // 11.2: the chosen option's background slides to the new choice
        Rectangle {
            id: pill
            readonly property int at: ch.options.findIndex(o => o.v === ch.current)
            readonly property Item target: at >= 0 && rep.count > at ? rep.itemAt(at) : null
            visible: !!target
            x: target ? target.x : 0; width: target ? target.width : 0
            height: opts.height; radius: 11
            color: hub.light ? "#ffffff" : "#282c32"
            border.color: Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.35)
            Behavior on x { enabled: hub.motion && pill.visible; NumberAnimation { duration: 240; easing.type: Easing.OutCubic } }
            Behavior on width { enabled: hub.motion && pill.visible; NumberAnimation { duration: 240; easing.type: Easing.OutCubic } }
        }
        Row {
            id: opts
            spacing: 6
            Repeater {
                id: rep
                model: ch.options
                Btn { flat: true; text: modelData.t; implicitHeight: 32; tint: modelData.v === ch.current ? hub.ink : hub.sub; onClicked: ch.picked(modelData.v) }
            }
        }
    }
}
