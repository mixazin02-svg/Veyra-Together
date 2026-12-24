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
        radius: 24; color: tt.hovered ? hub.raised : Qt.rgba(hub.raised.r, hub.raised.g, hub.raised.b, 0)
        border.width: tt.on || tt.visualFocus ? 3 : 0; border.color: tt.visualFocus ? hub.mintInk : hub.edge
    }
    contentItem: Item {
        Rectangle {
            id: mini
            readonly property color ink: tt.day ? "#14131a" : "#f6f3ea"
            x: 10; y: 10; width: parent.width - 20; height: 112; radius: 16; clip: true
            color: tt.day ? "#f1efe8" : "#15141a"; border.width: 2; border.color: hub.edge
            Rectangle { x: 18; y: 20; width: 62; height: 13; radius: 4; color: mini.ink }
            Rectangle { x: 18; y: 40; width: 40; height: 8; radius: 4; color: mini.ink; opacity: 0.4 }
            Cable {
                anchors.fill: parent; anchors.margins: 2; thick: 9; shaded: false; edge: tt.day ? "#14131a" : "#08070b"
                a: hub.kinOf(hub.fr.me || "").b; b: hub.kinOf("").b
                way: { const w = width; return [-10, 84, 0.3 * w, 104, 0.52 * w, 100, 0.60 * w, 66, 0.66 * w, 40, 0.70 * w, 38, w - 50, 38] }
            }
            Socket { anchors { right: parent.right; rightMargin: 16 } y: 22; size: 36; name: ""; edge: tt.day ? "#14131a" : "#f6f3ea" }
        }
        LabelText { anchors.horizontalCenter: parent.horizontalCenter; y: 134; text: tt.text; font.pixelSize: 16; font.weight: tt.on ? Font.DemiBold : Font.Medium; color: tt.on ? hub.ink : hub.sub }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
