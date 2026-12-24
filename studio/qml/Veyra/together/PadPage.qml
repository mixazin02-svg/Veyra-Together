// SPDX-License-Identifier: GPL-3.0-only
// 11.0: "Проверка геймпада": every button, the sticks, the profile, the graphs.
// 15.0: the drawing is large and has no card around it.
import QtQuick
import QtQuick.Layouts
import ".."
ColumnLayout {
    spacing: 18
    readonly property var pads: hub.padLocal.pads || []
    SectionCard {
        objectName: "padCheckCard"
        color: "transparent" // the gamepad stands in the light of the window
        PadCheck { id: look; width: parent.width; large: true }
        Timer { id: rumbleCheck; interval: 450; onTriggered: hub.guestCall({ op: "state" }) }
        Row {
            anchors.horizontalCenter: parent.horizontalCenter; spacing: 10
            Btn { implicitHeight: 52; glyph: "pad"; text: hub.tr("Тест вибрации"); enabled: !!hub.localPad; onClicked: { hub.guestCall({ op: "rumble" }); look.shake(); rumbleCheck.restart() } }
            Btn {
                visible: (hub.padLocal.pads || []).length > 1 || (!hub.localPad && (hub.padLocal.pads || []).length > 0); implicitHeight: 52; glyph: "swap"; text: hub.tr("Другой геймпад")
                onClicked: {
                    const pads = hub.padLocal.pads, cur = hub.localPad ? pads.findIndex(x => x.slot === hub.localPad.slot) : -1
                    hub.guestCall({ op: "slot", slot: pads[(cur + 1) % pads.length].slot })
                }
            }
        }
    }
    SectionCard {
        visible: !!hub.localPad
        PadTuning { width: parent.width }
    }
    SectionCard {
        visible: !!hub.localPad
        PadGraphs { width: parent.width }
    }
}
