// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
AbstractButton {
    id: b
    property string glyph
    property bool highlight: false
    property bool flat: false
    property color tint: b.highlight ? "#0e2b1d" : hub.ink // 11.0: the text colour
    implicitWidth: row.implicitWidth + 32
    implicitHeight: 42
    hoverEnabled: true
    background: Rectangle {
        radius: 11
        color: b.highlight ? (b.hovered ? Qt.lighter(hub.mint, 1.12) : hub.mint) : b.hovered ? (hub.light ? "#e7eaee" : "#343a42") : b.flat ? "transparent" : (hub.light ? "#ffffff" : "#282c32")
        border.width: b.visualFocus ? 2 : 0
        border.color: "#95aaff"
        opacity: !b.enabled ? 0.45 : b.down ? 0.7 : 1
    }
    contentItem: Item {
        opacity: b.enabled ? 1 : 0.5
        Row {
            id: row
            anchors.centerIn: parent
            spacing: 9
            VIcon { visible: b.glyph !== ""; name: b.glyph; size: 18; color: label.color; anchors.verticalCenter: parent.verticalCenter }
            LabelText { id: label; visible: b.text !== ""; text: b.text; font.weight: Font.DemiBold; color: b.tint }
        }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
