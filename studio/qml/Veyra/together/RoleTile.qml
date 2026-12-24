// SPDX-License-Identifier: GPL-3.0-only
// 13.4: the two doors into a game: show yours or join another one. The whole
// tile is the button; its drawing wakes up under the pointer. 15.0: large,
// each in a colour of its own.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
AbstractButton {
    id: rt
    property string hint
    property bool host: true
    readonly property bool tight: width < 400
    readonly property var kin: hub.kins[host ? 3 : 7]
    Layout.fillWidth: true
    Layout.preferredWidth: 1
    Layout.preferredHeight: tight ? 220 : 300
    hoverEnabled: true
    scale: rt.down && hub.motion ? 0.985 : 1
    Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 120 } }
    background: Item {
        Rectangle {
            anchors.fill: parent; radius: 36; opacity: rt.enabled ? 1 : 0.4
            gradient: Gradient {
                GradientStop { position: 0; color: Qt.darker(rt.kin[1], hub.light ? 1.0 : 1.25) }
                GradientStop { position: 1; color: Qt.darker(rt.kin[1], hub.light ? 1.25 : 2.1) }
            }
        }
        Rectangle { visible: rt.visualFocus; anchors.fill: parent; anchors.margins: -4; radius: 40; color: "transparent"; border.width: 2; border.color: hub.mintInk }
    }
    contentItem: Item {
        opacity: rt.enabled ? 1 : 0.5
        Loader {
            anchors { right: parent.right; verticalCenter: parent.verticalCenter; rightMargin: rt.tight ? -8 : 10; verticalCenterOffset: rt.tight ? 0 : -14 }
            width: Math.min(rt.width * 0.54, 330); height: parent.height
            scale: rt.hovered && rt.enabled && hub.motion ? 1.06 : 1
            Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 320; easing.type: Easing.OutBack } }
            sourceComponent: rt.host ? hostArt : guestArt
            Component { id: hostArt; HeroArt { lively: rt.hovered } }
            Component { id: guestArt; GuestArt { lively: rt.hovered } }
        }
        Column {
            x: 30; width: rt.width * 0.56 - x
            y: parent.height - height - 28
            spacing: 8
            LabelText { width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 3; text: rt.text; color: "#ffffff"; font.pixelSize: rt.tight ? 21 : 30; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.9; lineHeight: 1.02 }
            LabelText { width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 4; text: rt.hint; color: "#e8ffffff"; font.pixelSize: 14; lineHeight: 1.15 }
        }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
