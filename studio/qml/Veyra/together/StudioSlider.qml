// SPDX-License-Identifier: GPL-3.0-only
// 11.5: a slider; 16.0: the filled part is a piece of the wire, the knob is
// outlined like everything that can be pressed.
import QtQuick
import QtQuick.Controls.Basic
import ".."
Slider {
    id: sl
    implicitHeight: 34
    background: Rectangle {
        x: sl.leftPadding; y: sl.topPadding + sl.availableHeight / 2 - 5
        width: sl.availableWidth; height: 10; radius: 5; color: hub.paper; border.width: 2; border.color: hub.edge
        Rectangle { width: Math.max(10, sl.visualPosition * parent.width); height: 10; radius: 5; color: hub.wireA; border.width: 2; border.color: hub.edge }
    }
    handle: Rectangle {
        x: sl.leftPadding + sl.visualPosition * (sl.availableWidth - width)
        y: sl.topPadding + sl.availableHeight / 2 - height / 2
        width: 26; height: 26; radius: 13
        color: hub.paper
        border.width: sl.activeFocus ? 4 : 3
        border.color: hub.edge
        scale: sl.pressed && hub.motion ? 1.15 : 1
        Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 120 } }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
