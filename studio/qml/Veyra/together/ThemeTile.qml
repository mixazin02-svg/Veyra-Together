// SPDX-License-Identifier: GPL-3.0-only
// 15.0: a theme is chosen by its picture: the window in small.
import QtQuick
import QtQuick.Controls
import Together 1.0
import ".."
AbstractButton {
    id: tt
    property bool day: false
    readonly property bool on: hub.light === day
    height: Math.round(width * 0.5) + 36
    hoverEnabled: true
    Accessible.role: Accessible.RadioButton
    Accessible.name: tt.text
    Accessible.checked: on
    onClicked: hub.guestCall({ op: "theme", code: day ? "light" : "dark" })
    contentItem: Item {
        Rectangle {
            id: mini
            readonly property color tile: tt.day ? "#ffffff" : "#0f0f13"
            readonly property color ink: tt.day ? "#10101a" : "#ffffff"
            width: parent.width; height: parent.height - 36; radius: 18
            color: tt.day ? "#ececf1" : "#050507"
            border.width: tt.on || tt.visualFocus ? 3 : 1; border.color: tt.on ? hub.hue : tt.hovered || tt.visualFocus ? hub.ink : hub.hair
            Rectangle {
                id: big
                x: 12; y: 12; width: (parent.width - 32) * 0.6; height: parent.height - 24; radius: 10; color: mini.tile
                DotWave { anchors.fill: parent; pitch: 5; colors: hub.waveOf(hub.withId); light: tt.day; rest: tt.day ? "#e9e9ef" : "#1c1c22"; radius: 10; below: Qt.point(0.5, 0.8) }
                LabelText { x: 12; y: parent.height - height - 8; width: parent.width - 24; text: hub.fr.me || "Veyra"; font.family: hub.faceDots; font.weight: Font.Bold; font.pixelSize: Math.max(16, parent.height * 0.17); color: mini.ink }
            }
            Repeater {
                model: 2
                Rectangle { x: big.x + big.width + 8; y: 12 + index * (height + 8); width: parent.width - x - 12; height: (big.height - 8) / 2; radius: 10; color: mini.tile
                    DotLed { anchors.centerIn: parent; text: index ? "60" : "24"; pitch: Math.max(2, Math.floor(parent.height / 14)); color: mini.ink; rest: "transparent" } }
            }
        }
        LabelText { x: 4; y: mini.height + 12; text: tt.text; font.pixelSize: 15; font.weight: Font.DemiBold; color: tt.on ? hub.ink : hub.sub }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
