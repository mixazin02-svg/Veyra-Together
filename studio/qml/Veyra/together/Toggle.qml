// SPDX-License-Identifier: GPL-3.0-only
// 18.0: on or off
import QtQuick
import QtQuick.Controls
import ".."
AbstractButton {
    id: tg
    property bool on: false
    property string says // for a screen reader
    signal picked(bool v)
    implicitWidth: 54; implicitHeight: 32
    hoverEnabled: true
    Accessible.role: Accessible.CheckBox
    Accessible.name: says
    Accessible.checked: on
    onClicked: picked(!on)
    background: Rectangle {
        radius: 16; color: tg.on ? hub.hue : tg.hovered ? hub.lift : hub.raised
        opacity: tg.enabled ? 1 : 0.5
        border.width: tg.visualFocus ? 3 : 0; border.color: hub.ink
        Behavior on color { enabled: hub.motion; ColorAnimation { duration: 160 } }
        Rectangle {
            x: tg.on ? 26 : 4; y: 4; width: 24; height: 24; radius: 12; color: tg.on || !hub.light ? "#ffffff" : "#8b8b97"
            Behavior on x { enabled: hub.motion; NumberAnimation { duration: 180; easing.type: Easing.OutCubic } }
        }
    }
    contentItem: Item { }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
