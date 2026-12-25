// SPDX-License-Identifier: GPL-3.0-only
// 11.5: a slider: a thin line, solid up to the knob.
import QtQuick
import QtQuick.Controls.Basic
import ".."
Slider {
    id: sl
    implicitHeight: 34
    background: Rectangle {
        x: sl.leftPadding; y: sl.topPadding + sl.availableHeight / 2 - 3
        width: sl.availableWidth; height: 6; radius: 3; color: hub.lift
        Rectangle { width: Math.max(6, sl.visualPosition * parent.width); height: 6; radius: 3; color: hub.solid }
    }
    handle: Rectangle {
        x: sl.leftPadding + sl.visualPosition * (sl.availableWidth - width)
        y: sl.topPadding + sl.availableHeight / 2 - height / 2
        width: 22; height: 22; radius: 11
        color: hub.solid
        border.width: sl.visualFocus ? 4 : 0
        border.color: hub.accent
        scale: sl.pressed && hub.motion ? 1.15 : 1
        Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 120 } }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
