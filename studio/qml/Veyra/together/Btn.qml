// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
// 13.4: the main action carries the accent, the rest are quiet surfaces; the
// icons are the shell's own (NavIcon), so every screen speaks one language.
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
    property bool danger: false
    readonly property bool lit: highlight && enabled // a main action that cannot be pressed yet stays quiet
    property color tint: b.lit ? hub.onAccent : b.danger ? hub.badInk : hub.ink // 11.0: the text colour
    readonly property bool tiny: height < 36
    implicitWidth: row.implicitWidth + (b.text === "" ? 24 : tiny ? 26 : 34)
    implicitHeight: 42
    hoverEnabled: true
    // 11.2: pressed buttons give a little, colours change smoothly
    scale: b.down && hub.motion ? 0.97 : 1
    Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 110; easing.type: Easing.OutQuad } }
    background: Item {
        opacity: !b.enabled ? 0.6 : b.down ? 0.85 : 1
        Rectangle {
            anchors.fill: parent
            radius: Math.min(height / 2, 14)
            color: b.flat ? (b.hovered ? hub.raised : Qt.rgba(hub.raised.r, hub.raised.g, hub.raised.b, 0)) : b.hovered ? hub.lift : hub.raised
            Behavior on color { enabled: hub.motion; ColorAnimation { duration: 130 } }
            border.width: b.visualFocus ? 2 : b.lit || b.flat ? 0 : 1
            border.color: b.visualFocus ? (b.lit ? hub.ink : hub.mint) : hub.hair
            Rectangle {
                visible: b.lit
                anchors.fill: parent; radius: parent.radius
                border.width: b.visualFocus ? 2 : 0; border.color: hub.ink
                gradient: Gradient {
                    orientation: Gradient.Horizontal
                    GradientStop { position: 0; color: b.hovered ? Qt.lighter(hub.accent, 1.06) : hub.accent }
                    GradientStop { position: 1; color: b.hovered ? Qt.lighter(hub.accent2, 1.06) : hub.accent2 }
                }
            }
        }
    }
    contentItem: Item {
        opacity: b.enabled ? 1 : 0.5
        Row {
            id: row
            anchors.centerIn: parent
            spacing: b.tiny ? 7 : 9
            NavIcon {
                visible: b.glyph !== ""; name: b.glyph === "play" ? "start" : b.glyph; color: label.color
                width: b.tiny ? 16 : 18; height: width; anchors.verticalCenter: parent.verticalCenter
            }
            LabelText {
                id: label
                visible: b.text !== ""; text: b.text; font.weight: Font.DemiBold; font.pixelSize: b.tiny ? 13 : 14; color: b.tint
                // a button made narrower than its text cuts it, not its neighbour
                width: Math.min(implicitWidth, Math.max(20, b.width - (b.glyph !== "" ? 27 : 0) - 16))
                anchors.verticalCenter: parent.verticalCenter
            }
        }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
