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
    property color tint: b.highlight ? hub.paper : hub.ink // 11.0: the text colour
    implicitWidth: row.implicitWidth + 32
    implicitHeight: 40
    hoverEnabled: true
    // 11.2: pressed buttons give a little, colours change smoothly
    scale: b.down && hub.motion ? 0.965 : 1
    Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 110; easing.type: Easing.OutQuad } }
    background: Rectangle {
        // 11.5: pills: the main action in ink, the rest white with a hairline
        radius: height / 2
        color: b.highlight ? (b.hovered ? Qt.lighter(hub.ink, hub.light ? 1.6 : 0.88) : hub.ink) : b.hovered ? hub.raised : b.flat ? Qt.rgba(hub.raised.r, hub.raised.g, hub.raised.b, 0) : hub.paper
        Behavior on color { enabled: hub.motion; ColorAnimation { duration: 130 } }
        border.width: b.visualFocus ? 2 : b.highlight || b.flat ? 0 : 1
        border.color: b.visualFocus ? hub.mint : hub.hair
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
