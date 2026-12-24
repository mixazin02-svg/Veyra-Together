// SPDX-License-Identifier: GPL-3.0-only
// 14.0: a short code in tiles that arrive one after another: the number to
// compare, the room code. 15.0: large enough to read from across the room.
import QtQuick
import ".."
Row {
    id: nt
    property string code
    property color tint: hub.ink
    property real tile: 84
    spacing: tile * 0.12
    Repeater {
        model: nt.code.length
        Item {
            width: nt.tile + (index === Math.floor(nt.code.length / 2) - 1 ? nt.tile * 0.24 : 0); height: nt.tile * 1.28
            Rectangle {
                id: box
                width: nt.tile; height: parent.height; radius: nt.tile * 0.24
                color: hub.ink
                LabelText { anchors.centerIn: parent; text: nt.code.charAt(index); font.pixelSize: nt.tile * 0.6; font.weight: Font.DemiBold; font.family: hub.display; color: hub.bg }
                transform: Translate { id: up }
                SequentialAnimation {
                    running: hub.motion && nt.visible
                    PropertyAction { target: box; property: "opacity"; value: 0 }
                    PauseAnimation { duration: 80 * index }
                    ParallelAnimation {
                        NumberAnimation { target: box; property: "opacity"; to: 1; duration: 180 }
                        NumberAnimation { target: up; property: "y"; from: 26; to: 0; duration: 460; easing.type: Easing.OutBack }
                    }
                }
            }
        }
    }
}
