// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
// 13.4: fits the width it has: the label moves above the options when the row
// is too long, and the options share the width when they still do not fit.
// 14.0: the label stands on the left, the options at the right edge.
import QtQuick
import QtQuick.Controls
import ".."
Item {
    id: ch
    property string label
    property string hint
    property var options: []
    property var current
    property int labelWidth: 130
    signal picked(var v)
    width: parent ? parent.width : implicitWidth
    implicitWidth: (label ? labelWidth + 12 : 0) + natural
    implicitHeight: (stacked ? name.height + 12 : 0) + box.height
    opacity: enabled ? 1 : 0.5
    property int made: 0 // itemAt() alone does not tell that an option has come
    readonly property real natural: { let n = 6 * (made >= 0); for (let i = 0; i < rep.count; i++) n += (rep.itemAt(i) ? rep.itemAt(i).implicitWidth : 0) + 2; return n }
    readonly property bool stacked: label !== "" && natural + labelWidth + 12 > width
    readonly property bool shared: natural > width
    LabelText {
        id: name
        visible: ch.label !== ""
        text: ch.label; font.pixelSize: 16; font.weight: Font.DemiBold
        width: ch.stacked ? ch.width : ch.width - box.width - 12
        y: ch.stacked ? 0 : (box.height - height) / 2
    }
    Rectangle {
        id: box
        x: ch.label === "" || ch.stacked ? 0 : ch.width - width
        y: ch.stacked ? name.height + 12 : 0
        width: Math.min(ch.natural, ch.width); height: 46
        radius: 14
        color: hub.paper
        // 11.2: the chosen option's background slides to the new choice
        Rectangle {
            id: pill
            readonly property int at: ch.options.findIndex(o => o.v === ch.current)
            readonly property Item target: at >= 0 && ch.made > at ? rep.itemAt(at) : null
            visible: !!target
            x: target ? target.x + 3 : 3; y: 3; width: target ? target.width : 0; height: 40; radius: 11
            color: hub.solid
            Behavior on x { enabled: hub.motion && pill.visible; NumberAnimation { duration: 220; easing.type: Easing.OutCubic } }
            Behavior on width { enabled: hub.motion && pill.visible; NumberAnimation { duration: 220; easing.type: Easing.OutCubic } }
        }
        Row {
            id: opts
            x: 3; y: 3
            spacing: 2
            Repeater {
                id: rep
                onItemAdded: ch.made++
                model: ch.options
                AbstractButton {
                    id: opt
                    readonly property bool on: modelData.v === ch.current
                    text: modelData.t
                    implicitWidth: optText.implicitWidth + 30; implicitHeight: 40
                    width: ch.shared ? (ch.width - 6 - (ch.options.length - 1) * 2) / ch.options.length : implicitWidth
                    hoverEnabled: true
                    Accessible.role: Accessible.RadioButton
                    Accessible.checked: on
                    onClicked: ch.picked(modelData.v)
                    background: Rectangle {
                        radius: 11; color: !opt.on && opt.hovered ? hub.raised : "transparent"
                        border.width: opt.visualFocus ? 3 : 0; border.color: opt.on ? hub.accent : hub.ink
                    }
                    contentItem: Item {
                        LabelText {
                            id: optText
                            anchors.centerIn: parent; width: Math.min(implicitWidth, opt.width - 8)
                            text: opt.text; font.pixelSize: 15; font.weight: Font.DemiBold
                            color: opt.on ? hub.solidInk : opt.hovered ? hub.ink : hub.sub
                        }
                    }
                    HoverHandler { cursorShape: Qt.PointingHandCursor }
                }
            }
        }
    }
}
