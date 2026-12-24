// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
// 15.0: a pill. The main action is solid ink, the one that answers a friend
// (live) carries the accent; 16.0: the rest are drawn with an outline.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
AbstractButton {
    id: b
    property string glyph
    property string caption // a second, quieter line
    property bool highlight: false
    property bool live: false // a friend waits for exactly this
    property bool flat: false
    property bool danger: false
    property real fill: 0 // how far a held button has come (HoldBtn.qml)
    readonly property bool lit: (highlight || live) && enabled // a main action that cannot be pressed yet stays quiet
    property color tint: b.live && b.lit ? hub.onAccent : b.lit ? hub.bg : b.danger ? hub.badInk : hub.ink // 11.0: the text colour
    readonly property bool tiny: height < 38
    readonly property bool big: height >= 52
    readonly property color face: b.live && b.lit ? (b.hovered ? Qt.lighter(hub.accent, 1.08) : hub.accent)
        : b.lit ? (b.hovered ? (hub.light ? "#37343f" : "#ffffff") : hub.ink)
        : b.danger ? Qt.rgba(hub.badInk.r, hub.badInk.g, hub.badInk.b, b.hovered ? 0.2 : 0)
        : b.flat ? (b.hovered ? hub.raised : Qt.rgba(hub.raised.r, hub.raised.g, hub.raised.b, 0)) : b.hovered ? Qt.tint(hub.paper, hub.raised) : hub.paper
    implicitWidth: row.implicitWidth + (b.text === "" ? 24 : tiny ? 28 : big ? 56 : 40)
    implicitHeight: b.caption ? 64 : 44
    hoverEnabled: true
    // 11.2: pressed buttons give a little, colours change smoothly
    scale: b.down && hub.motion ? 0.965 : 1
    Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 110; easing.type: Easing.OutQuad } }
    background: Item {
        opacity: !b.enabled ? 0.55 : 1
        Rectangle {
            id: plate
            anchors.fill: parent
            radius: height / 2
            color: b.face
            border.width: b.flat ? 0 : b.tiny ? 2 : 2.5; border.color: b.live && b.lit || !b.danger ? hub.edge : hub.badInk
            Behavior on color { enabled: hub.motion; ColorAnimation { duration: 130 } }
            // the part already held, drawn under the words
            Item {
                visible: b.fill > 0
                width: parent.width * b.fill; height: parent.height; clip: true
                Rectangle { width: plate.width; height: plate.height; border.width: 2.5; border.color: hub.edge; radius: plate.radius; color: b.live ? Qt.darker(hub.accent, 1.25) : hub.accent }
            }
        }
        Rectangle { visible: b.visualFocus; anchors.fill: parent; anchors.margins: -4; radius: plate.radius + 4; color: "transparent"; border.width: 2; border.color: hub.mintInk }
    }
    contentItem: Item {
        opacity: b.enabled ? 1 : 0.5
        Row {
            id: row
            anchors.centerIn: parent
            spacing: b.tiny ? 7 : b.big ? 12 : 9
            NavIcon {
                visible: b.glyph !== ""; name: b.glyph === "play" ? "start" : b.glyph; color: b.tint
                width: b.tiny ? 16 : b.big ? 22 : 18; height: width; anchors.verticalCenter: parent.verticalCenter
            }
            Column {
                id: words
                visible: b.text !== ""
                spacing: 0; anchors.verticalCenter: parent.verticalCenter
                // a button made narrower than its text cuts it, not its neighbour
                readonly property real room: Math.max(20, b.width - (b.glyph !== "" ? (b.big ? 36 : 27) : 0) - (b.big ? 28 : 18))
                LabelText { width: Math.min(implicitWidth, words.room); text: b.text; font.weight: Font.DemiBold; font.pixelSize: b.tiny ? 13 : b.big ? 17 : 15; color: b.tint }
                LabelText { visible: b.caption !== ""; width: Math.min(implicitWidth, words.room); text: b.caption; font.pixelSize: 13; color: b.tint; opacity: 0.66 }
            }
        }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
