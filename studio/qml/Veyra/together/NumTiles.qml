// SPDX-License-Identifier: GPL-3.0-only
// 14.0: a short code in tiles that arrive one after another: the number to
// compare, the room code. Large enough to be read out at a glance.
import QtQuick
import ".."
Row {
    id: nt
    property string code
    property color tint: hub.ink
    property real tile: 50
    spacing: 7
    Repeater {
        model: nt.code.length
        Item {
            width: nt.tile + (index === Math.floor(nt.code.length / 2) - 1 ? 9 : 0); height: nt.tile * 1.34
            Rectangle {
                id: box
                width: nt.tile; height: parent.height; radius: nt.tile * 0.3
                color: hub.light ? "#ccffffff" : "#24ffffff"
                LabelText { anchors.centerIn: parent; text: nt.code.charAt(index); font.pixelSize: nt.tile * 0.66; font.weight: Font.DemiBold; font.family: hub.display; color: nt.tint }
                transform: Translate { id: up }
                SequentialAnimation {
                    running: hub.motion && nt.visible
                    PropertyAction { target: box; property: "opacity"; value: 0 }
                    PauseAnimation { duration: 90 * index }
                    ParallelAnimation {
                        NumberAnimation { target: box; property: "opacity"; to: 1; duration: 180 }
                        NumberAnimation { target: up; property: "y"; from: 16; to: 0; duration: 340; easing.type: Easing.OutBack }
                    }
                }
            }
        }
    }
}
