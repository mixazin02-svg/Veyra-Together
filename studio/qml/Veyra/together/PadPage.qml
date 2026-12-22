// SPDX-License-Identifier: GPL-3.0-only
// 11.0: "Проверка геймпада": every button, the sticks, the profile, the graphs
import QtQuick
import QtQuick.Layouts
import ".."
ColumnLayout {
    spacing: 16
    readonly property var pads: hub.padLocal.pads || []
    SectionCard {
        objectName: "padCheckCard"
        PadCheck { id: look; width: parent.width }
        Timer { id: rumbleCheck; interval: 450; onTriggered: hub.guestCall({ op: "state" }) }
        Flow {
            width: parent.width; spacing: 9
            Btn { glyph: "pad"; text: hub.tr("Тест вибрации"); enabled: !!hub.localPad; onClicked: { hub.guestCall({ op: "rumble" }); look.shake(); rumbleCheck.restart() } }
            Btn {
                visible: (hub.padLocal.pads || []).length > 1 || (!hub.localPad && (hub.padLocal.pads || []).length > 0); flat: true; glyph: "swap"; text: hub.tr("Другой геймпад")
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
