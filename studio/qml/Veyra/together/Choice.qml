// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
// 13.4: fits the width it has: the label moves above the options when the row
// is too long, and the options share the width when they still do not fit.
// 14.0: the label stands on the left, the options at the right edge.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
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
    readonly property real natural: { let n = 6; for (let i = 0; i < rep.count; i++) n += (rep.itemAt(i) ? rep.itemAt(i).implicitWidth : 0) + 2; return n }
    readonly property bool stacked: label !== "" && natural + labelWidth + 12 > width
    readonly property bool shared: natural > width
    LabelText {
        id: name
        visible: ch.label !== ""
        text: ch.label; font.pixelSize: 16; font.weight: Font.Medium
        width: ch.stacked ? ch.width : ch.width - box.width - 12
        y: ch.stacked ? 0 : (box.height - height) / 2
    }
    Rectangle {
        id: box
        x: ch.label === "" || ch.stacked ? 0 : ch.width - width
        y: ch.stacked ? name.height + 12 : 0
        width: Math.min(ch.natural, ch.width); height: 46
        radius: 23
        color: hub.paper
        border.width: 2.5; border.color: hub.edge
        // 11.2: the chosen option's background slides to the new choice
        Rectangle {
            id: pill
            readonly property int at: ch.options.findIndex(o => o.v === ch.current)
            readonly property Item target: at >= 0 && rep.count > at ? rep.itemAt(at) : null
            visible: !!target
            readonly property real from: !target || at === 0 ? 0 : target.x + 1
            x: from; y: 0; width: !target ? 0 : (at === rep.count - 1 ? box.width : target.x + target.width + 5) - from
            height: 46; radius: 23
            color: hub.ink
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
                AbstractButton {
                    id: opt
                    readonly property bool on: modelData.v === ch.current
                    text: modelData.t
                    implicitWidth: optText.implicitWidth + 32; implicitHeight: 40
                    width: ch.shared ? (ch.width - 6 - (ch.options.length - 1) * 2) / ch.options.length : implicitWidth
                    hoverEnabled: true
                    onClicked: ch.picked(modelData.v)
                    background: Rectangle {
                        radius: 20; color: !opt.on && opt.hovered ? Qt.rgba(hub.ink.r, hub.ink.g, hub.ink.b, 0.05) : "transparent"
                        border.width: opt.visualFocus ? 2 : 0; border.color: hub.mintInk
                    }
                    contentItem: Item {
                        LabelText {
                            id: optText
                            anchors.centerIn: parent; width: Math.min(implicitWidth, opt.width - 8)
                            text: opt.text; font.pixelSize: 14; font.weight: opt.on ? Font.DemiBold : Font.Medium
                            color: opt.on ? hub.bg : opt.hovered ? hub.ink : hub.sub
                        }
                    }
                    HoverHandler { cursorShape: Qt.PointingHandCursor }
                }
            }
        }
    }
}
