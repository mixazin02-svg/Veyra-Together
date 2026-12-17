// SPDX-License-Identifier: GPL-3.0-only
// 11.5: a slider of the studio look: a hairline track, the filled part in ink
// and a white knob with a soft shadow.
import QtQuick
import QtQuick.Controls.Basic
import ".."
Slider {
    id: sl
    implicitHeight: 28
    background: Rectangle {
        x: sl.leftPadding; y: sl.topPadding + sl.availableHeight / 2 - 2
        width: sl.availableWidth; height: 4; radius: 2; color: hub.raised
        Rectangle { width: sl.visualPosition * parent.width; height: 4; radius: 2; color: hub.ink }
    }
    handle: Rectangle {
        x: sl.leftPadding + sl.visualPosition * (sl.availableWidth - width)
        y: sl.topPadding + sl.availableHeight / 2 - height / 2
        width: 20; height: 20; radius: 10
        color: hub.light ? "#ffffff" : "#e9ebee"
        border.width: sl.activeFocus ? 2 : 1
        border.color: sl.activeFocus ? hub.mint : Qt.rgba(0, 0, 0, 0.12)
        scale: sl.pressed && hub.motion ? 1.15 : 1
        Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 120 } }
        Rectangle { z: -1; anchors.fill: parent; anchors.topMargin: 2; anchors.bottomMargin: -2; radius: 10; color: Qt.rgba(0, 0, 0, 0.12) }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
