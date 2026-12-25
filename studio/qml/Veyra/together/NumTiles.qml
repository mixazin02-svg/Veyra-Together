// SPDX-License-Identifier: GPL-3.0-only
// 14.0: a short code in tiles that arrive one after another: the number to
// compare, the room code. 18.0: of dots.
import QtQuick
import Together 1.0
import ".."
Row {
    id: nt
    property string code
    property real tile: 84
    spacing: tile * 0.11
    Repeater {
        model: nt.code.length
        Item {
            width: nt.tile + (index === Math.floor(nt.code.length / 2) - 1 ? nt.tile * 0.22 : 0); height: nt.tile * 1.26
            Rectangle {
                id: box
                width: nt.tile; height: parent.height; radius: nt.tile * 0.24
                color: hub.paper
                DotLed { anchors.centerIn: parent; text: nt.code.charAt(index); pitch: Math.max(2, Math.floor(nt.tile * 0.128)); color: hub.ink; rest: "transparent" }
                transform: Translate { id: up }
                SequentialAnimation {
                    running: hub.motion && nt.visible
                    PropertyAction { target: box; property: "opacity"; value: 0 }
                    PauseAnimation { duration: 60 * index }
                    ParallelAnimation {
                        NumberAnimation { target: box; property: "opacity"; to: 1; duration: 200 }
                        NumberAnimation { target: up; property: "y"; from: 20; to: 0; duration: 380; easing.type: Easing.OutCubic }
                    }
                }
            }
        }
    }
}
