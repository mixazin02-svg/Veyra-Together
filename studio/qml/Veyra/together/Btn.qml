// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
// 17.0: a plain rounded block. The main action is solid, the one a friend waits
// for (live) carries the accent, the rest are glass over the picture.
import QtQuick
import QtQuick.Controls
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
    property color tint: b.live && b.lit ? hub.onAccent : b.lit ? hub.solidInk : b.danger ? hub.badInk : hub.ink // 11.0: the text colour
    readonly property bool tiny: height < 38
    readonly property bool big: height >= 52
    readonly property color face: b.live && b.lit ? (b.hovered ? Qt.lighter(hub.accent, 1.08) : hub.accent)
        : b.lit ? (b.hovered ? hub.solidOver : hub.solid)
        : b.danger ? Qt.rgba(hub.badInk.r, hub.badInk.g, hub.badInk.b, b.hovered ? 0.26 : 0.15)
        : b.flat ? (b.hovered ? hub.raised : Qt.rgba(hub.raised.r, hub.raised.g, hub.raised.b, 0)) : b.hovered ? hub.lift : hub.raised
    implicitWidth: row.implicitWidth + (b.text === "" ? 24 : tiny ? 24 : big ? 56 : 36)
    implicitHeight: b.caption ? 64 : 44
    hoverEnabled: true
    // 11.2: pressed buttons give a little, colours change smoothly
    scale: b.down && hub.motion ? 0.97 : 1
    Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 110; easing.type: Easing.OutQuad } }
    background: Item {
        opacity: !b.enabled ? 0.55 : 1
        Rectangle {
            id: plate
            anchors.fill: parent
            radius: b.tiny ? 9 : b.big ? 14 : 12
            color: b.face
            Behavior on color { enabled: hub.motion; ColorAnimation { duration: 130 } }
            // the part already held, drawn under the words
            Item {
                visible: b.fill > 0
                width: parent.width * b.fill; height: parent.height; clip: true
                Rectangle { width: plate.width; height: plate.height; radius: plate.radius; color: hub.accent }
            }
        }
        Rectangle { visible: b.visualFocus; anchors.fill: parent; anchors.margins: -5; radius: plate.radius + 5; color: "transparent"; border.width: 3; border.color: hub.ink }
    }
    contentItem: Item {
        opacity: b.enabled ? 1 : 0.5
        Row {
            id: row
            anchors.centerIn: parent
            spacing: b.tiny ? 7 : b.big ? 13 : 9
            NavIcon {
                visible: b.glyph !== ""; name: b.glyph === "play" ? "start" : b.glyph; color: b.fill > 0.12 ? hub.onAccent : b.tint
                width: b.tiny ? 16 : b.big ? 24 : 19; height: width; anchors.verticalCenter: parent.verticalCenter
            }
            Column {
                id: words
                visible: b.text !== ""
                spacing: 0; anchors.verticalCenter: parent.verticalCenter
                // a button made narrower than its text cuts it, not its neighbour
                readonly property real room: Math.max(20, b.width - (b.glyph !== "" ? (b.big ? 37 : 28) : 0) - (b.big ? 28 : 18))
                LabelText { width: Math.min(implicitWidth, words.room); text: b.text; font.weight: Font.Bold; font.pixelSize: b.tiny ? 13 : b.height >= 60 ? 19 : b.big ? 17 : 15; font.letterSpacing: b.big ? -0.2 : 0; color: b.fill > 0.3 ? hub.onAccent : b.tint }
                LabelText { visible: b.caption !== ""; width: Math.min(implicitWidth, words.room); text: b.caption; font.pixelSize: 13; color: b.tint; opacity: 0.7 }
            }
        }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
