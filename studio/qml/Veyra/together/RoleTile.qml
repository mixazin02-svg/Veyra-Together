// SPDX-License-Identifier: GPL-3.0-only
// 13.4: the two doors into a game: "Создать сеанс" and "Подключиться". The
// whole card is the button; its drawing wakes up under the pointer.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
AbstractButton {
    id: rt
    property string hint
    property bool host: true
    property string cta
    readonly property color tone: host ? hub.accent : hub.violet
    readonly property color toneInk: host ? hub.mintInk : hub.violetInk
    readonly property bool tight: width < 400
    readonly property bool tiny: width < 330
    Layout.fillWidth: true
    Layout.preferredWidth: 1
    Layout.preferredHeight: tight ? 216 : 236
    hoverEnabled: true
    property real rise: rt.hovered && rt.enabled && hub.motion ? (rt.down ? -1 : -4) : 0
    Behavior on rise { enabled: hub.motion; NumberAnimation { duration: 200; easing.type: Easing.OutCubic } }
    transform: Translate { y: rt.rise }
    background: Card {
        radius: 26
        wash: rt.tone; washed: hub.light ? (rt.hovered ? 0.34 : 0.24) : rt.hovered ? 0.2 : 0.13
        border.color: rt.visualFocus ? rt.toneInk : Qt.rgba(rt.tone.r, rt.tone.g, rt.tone.b, rt.hovered ? 0.55 : hub.light ? 0.35 : 0.22)
        border.width: rt.visualFocus ? 2 : 1
        Behavior on washed { enabled: hub.motion; NumberAnimation { duration: 180 } }
    }
    contentItem: Item {
        opacity: rt.enabled ? 1 : 0.5
        Loader {
            anchors { right: parent.right; top: parent.top; bottom: parent.bottom; rightMargin: rt.tight ? -26 : 4 }
            width: Math.min(rt.width * (rt.tiny ? 0.42 : 0.5), 300)
            opacity: rt.tight ? 0.8 : 1
            sourceComponent: rt.host ? hostArt : guestArt
            Component { id: hostArt; HeroArt { lively: rt.hovered } }
            Component { id: guestArt; GuestArt { lively: rt.hovered } }
        }
        Rectangle {
            x: 24; y: 24; width: 42; height: 42; radius: 14; color: Qt.rgba(rt.tone.r, rt.tone.g, rt.tone.b, hub.light ? 0.5 : 0.2)
            NavIcon { anchors.centerIn: parent; width: 21; height: 21; name: rt.host ? "cast" : "pad"; color: rt.toneInk }
        }
        Column {
            x: 24; width: parent.width * (rt.tiny ? 0.66 : rt.tight ? 0.56 : 0.52) - 18
            anchors.bottom: parent.bottom; anchors.bottomMargin: 24; spacing: 7
            LabelText { width: parent.width; text: rt.text; font.pixelSize: rt.tiny ? 19 : rt.tight ? 21 : 25; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.5 }
            LabelText { width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 3; text: rt.hint; color: hub.sub; font.pixelSize: 13; lineHeight: 1.15 }
            Row {
                spacing: 7
                LabelText { text: rt.cta; color: rt.toneInk; font.weight: Font.DemiBold; font.pixelSize: 13 }
                NavIcon {
                    name: "right"; color: rt.toneInk; width: 16; height: 16; anchors.verticalCenter: parent.verticalCenter
                    transform: Translate { x: rt.hovered && hub.motion ? 4 : 0; Behavior on x { NumberAnimation { duration: 180; easing.type: Easing.OutCubic } } }
                }
            }
        }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
