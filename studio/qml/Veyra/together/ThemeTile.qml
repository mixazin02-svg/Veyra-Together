// SPDX-License-Identifier: GPL-3.0-only
// 15.0: a theme is chosen by its picture: the window in small.
import QtQuick
import QtQuick.Controls
import ".."
AbstractButton {
    id: tt
    property bool day: false
    readonly property bool on: hub.light === day
    height: 170
    hoverEnabled: true
    Accessible.role: Accessible.RadioButton
    Accessible.name: tt.text
    Accessible.checked: on
    onClicked: hub.guestCall({ op: "theme", code: day ? "light" : "dark" })
    background: Rectangle {
        radius: 26; color: tt.hovered ? hub.raised : Qt.rgba(hub.raised.r, hub.raised.g, hub.raised.b, 0)
        border.width: tt.on || tt.visualFocus ? 2.5 : 0; border.color: tt.visualFocus ? hub.mintInk : hub.ink
    }
    contentItem: Item {
        Rectangle {
            x: 10; y: 10; width: parent.width - 20; height: 112; radius: 18
            gradient: Gradient {
                GradientStop { position: 0; color: tt.day ? "#c9c1ff" : "#4a37a8" }
                GradientStop { position: 0.8; color: tt.day ? "#f5f4f9" : "#0d0c14" }
            }
            Avatar { anchors.horizontalCenter: parent.horizontalCenter; y: 16; size: 46; name: hub.fr.me || "V"; still: true }
            Rectangle { anchors.horizontalCenter: parent.horizontalCenter; y: 72; width: 54; height: 8; radius: 4; color: tt.day ? "#12111a" : "#ffffff" }
            Rectangle {
                anchors.horizontalCenter: parent.horizontalCenter; y: 90; width: 82; height: 14; radius: 7; color: tt.day ? "#ffffff" : "#2a2737"
                Rectangle { x: 2; y: 2; width: 24; height: 10; radius: 5; color: tt.day ? "#12111a" : "#ffffff" }
            }
        }
        LabelText { anchors.horizontalCenter: parent.horizontalCenter; y: 134; text: tt.text; font.pixelSize: 16; font.weight: tt.on ? Font.DemiBold : Font.Medium; color: tt.on ? hub.ink : hub.sub }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
