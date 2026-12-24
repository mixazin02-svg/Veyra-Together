// SPDX-License-Identifier: GPL-3.0-only
// 13.4: the two doors into a game: show yours or join another one. 16.0: a line
// of large words across the page, ruled off from the next; the whole line is
// the button and turns to ink under the pointer.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
AbstractButton {
    id: rt
    property string hint
    property bool host: true
    readonly property bool tight: width < 560
    readonly property bool lit: (hovered || visualFocus) && enabled
    Layout.fillWidth: true
    Layout.preferredHeight: said.implicitHeight + (tight ? 36 : 48)
    hoverEnabled: true
    background: Item {
        Rectangle { width: parent.width; height: 4; radius: 2; color: hub.edge }
        Rectangle {
            x: -20; y: 4; width: parent.width + 40; height: rt.lit ? parent.height : 0; radius: 24; color: hub.ink; opacity: rt.lit ? 1 : 0
            Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 120 } }
            Behavior on height { enabled: hub.motion; NumberAnimation { duration: 220; easing.type: Easing.OutCubic } }
        }
    }
    contentItem: Item {
        opacity: rt.enabled ? 1 : 0.45
        Column {
            id: said
            y: (parent.height - height) / 2 + 2; width: parent.width - (rt.tight ? 64 : 110); spacing: 8
            LabelText { width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 3; text: rt.text; color: rt.lit ? hub.bg : hub.ink; font.pixelSize: rt.tight ? 25 : 42; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: rt.tight ? -0.8 : -1.5; lineHeight: 1.02 }
            LabelText { width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 3; text: rt.hint; color: rt.lit ? Qt.rgba(hub.bg.r, hub.bg.g, hub.bg.b, 0.75) : hub.sub; font.pixelSize: rt.tight ? 14 : 16; lineHeight: 1.15 }
        }
        Socket {
            // the console stands here, or there
            property real shift: rt.lit && hub.motion ? 8 : 0
            anchors { right: parent.right; rightMargin: 6 - shift; verticalCenter: parent.verticalCenter }
            Behavior on shift { enabled: hub.motion; NumberAnimation { duration: 220; easing.type: Easing.OutBack } }
            size: rt.tight ? 46 : 74; kind: rt.host ? 6 : 1; tone: hub.kins[rt.host ? 0 : 6][1]; edge: rt.lit ? "#14131a" : hub.edge
        }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
