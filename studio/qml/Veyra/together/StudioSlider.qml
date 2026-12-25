// SPDX-License-Identifier: GPL-3.0-only
// 11.5: a slider. 18.0: a row of dots, lit up to the knob.
import QtQuick
import QtQuick.Controls.Basic
import Together 1.0
import ".."
Slider {
    id: sl
    implicitHeight: 34
    background: Item {
        x: sl.leftPadding; y: sl.topPadding + sl.availableHeight / 2 - height / 2
        width: sl.availableWidth; height: line.implicitHeight; implicitHeight: 12; implicitWidth: 200
        DotGrid {
            id: line
            pitch: 12; rows: 1; columns: Math.max(2, Math.floor(parent.width / pitch)); rest: hub.unlit
            anchors.horizontalCenter: parent.horizontalCenter
            palette: [String(sl.enabled ? hub.hue : hub.away)]
            cells: { const n = Math.round(sl.visualPosition * columns); return "0".repeat(n) + "-".repeat(columns - n) }
        }
    }
    handle: Rectangle {
        x: sl.leftPadding + sl.visualPosition * (sl.availableWidth - width)
        y: sl.topPadding + sl.availableHeight / 2 - height / 2
        width: 22; height: 22; radius: 11
        color: hub.solid
        border.width: sl.visualFocus ? 4 : 0
        border.color: hub.hue
        scale: sl.pressed && hub.motion ? 1.15 : 1
        Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 120 } }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
