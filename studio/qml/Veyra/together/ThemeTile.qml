// SPDX-License-Identifier: GPL-3.0-only
// 15.0: a theme is chosen by its picture: the window in small.
import QtQuick
import QtQuick.Controls
import ".."
AbstractButton {
    id: tt
    property bool day: false
    readonly property bool on: hub.light === day
    height: Math.round(width * 0.56) + 38
    hoverEnabled: true
    Accessible.role: Accessible.RadioButton
    Accessible.name: tt.text
    Accessible.checked: on
    onClicked: hub.guestCall({ op: "theme", code: day ? "light" : "dark" })
    contentItem: Item {
        Rectangle {
            anchors { fill: mini; margins: -6 } radius: 18; color: "transparent"; border.width: tt.on ? 3 : 2; border.color: hub.ink
            opacity: tt.on || tt.visualFocus ? 1 : tt.hovered ? 0.4 : 0; visible: opacity > 0
        }
        Item {
            id: mini
            readonly property color ink: tt.day ? "#10131f" : "#ffffff"
            x: 7; y: 7; width: parent.width - 14; height: Math.round(width * 9 / 16)
            RoundPic { anchors.fill: parent; wide: 1920; round: 12; src: hub.sceneOf("") + (tt.day ? "-light.jpg" : "-dark.jpg") }
            Row { x: parent.width * 0.06; y: parent.height * 0.09; spacing: 7; Repeater { model: 4; Rectangle { width: 18; height: 4; radius: 2; color: mini.ink; opacity: index ? 0.5 : 1 } } }
            Text { x: parent.width * 0.06; y: parent.height * 0.32; text: hub.fr.me || "Veyra"; width: parent.width * 0.6; elide: Text.ElideRight; font.family: hub.face; font.weight: Font.ExtraBold; font.pixelSize: Math.round(parent.height * 0.17); font.letterSpacing: -0.6; color: mini.ink }
            Rectangle { x: parent.width * 0.06; y: parent.height * 0.60; width: parent.width * 0.24; height: parent.height * 0.14; radius: 5; color: mini.ink }
            Rectangle { x: parent.width * 0.32; y: parent.height * 0.60; width: parent.width * 0.24; height: parent.height * 0.14; radius: 5; color: mini.ink; opacity: 0.18 }
        }
        LabelText { x: 7; y: mini.y + mini.height + 11; text: tt.text; font.pixelSize: 16; font.weight: tt.on ? Font.Bold : Font.DemiBold; color: tt.on ? hub.ink : hub.sub }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
