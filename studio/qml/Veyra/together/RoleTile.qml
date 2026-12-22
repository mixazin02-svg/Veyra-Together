// SPDX-License-Identifier: GPL-3.0-only
// 13.4: the two doors into a game: show yours or join another one. The whole
// card is the button; its drawing wakes up under the pointer. 14.0: the
// drawing is the only colour; beside the friends' stage they are lower.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
AbstractButton {
    id: rt
    property string hint
    property bool host: true
    property bool slim: false
    readonly property bool tight: width < 400
    Layout.fillWidth: true
    Layout.preferredWidth: 1
    Layout.preferredHeight: slim ? 148 : tight ? 210 : 260
    hoverEnabled: true
    background: Card {
        radius: rt.slim ? 24 : 30
        color: rt.hovered && rt.enabled ? hub.raised : hub.paper
        border.color: hub.mintInk; border.width: rt.visualFocus ? 2 : 0
        Behavior on color { enabled: hub.motion; ColorAnimation { duration: 160 } }
    }
    contentItem: Item {
        opacity: rt.enabled ? 1 : 0.5
        Loader {
            anchors { right: parent.right; verticalCenter: parent.verticalCenter; rightMargin: rt.slim || rt.tight ? -8 : 6 }
            width: rt.slim ? Math.min(178, rt.width * 0.44) : Math.min(rt.width * 0.5, 300); height: parent.height - (rt.slim ? 14 : 0)
            scale: rt.hovered && rt.enabled && hub.motion ? 1.05 : 1
            Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 260; easing.type: Easing.OutCubic } }
            sourceComponent: rt.host ? hostArt : guestArt
            Component { id: hostArt; HeroArt { lively: rt.hovered } }
            Component { id: guestArt; GuestArt { lively: rt.hovered } }
        }
        Column {
            x: rt.slim ? 24 : 30; width: rt.width * (rt.slim ? 0.58 : 0.52) - x
            y: rt.slim ? (parent.height - height) / 2 : parent.height - height - 28
            spacing: 6
            LabelText { width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2; text: rt.text; font.pixelSize: rt.slim || rt.tight ? 18 : 27; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.4; lineHeight: 1.05 }
            LabelText { width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 4; text: rt.hint; color: hub.dim; font.pixelSize: 13; lineHeight: 1.15 }
        }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
