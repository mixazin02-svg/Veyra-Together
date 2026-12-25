// SPDX-License-Identifier: GPL-3.0-only
// 14.2: a button over the video: always dark, whatever the theme (HandToast.qml).
import QtQuick
import QtQuick.Controls
import ".."
AbstractButton {
    id: hb
    property bool strong: false
    implicitWidth: t.implicitWidth + 40; implicitHeight: 46
    hoverEnabled: true
    focusPolicy: Qt.NoFocus
    scale: hb.down && hub.motion ? 0.96 : 1
    Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 110 } }
    background: Rectangle { radius: height / 2; color: hb.strong ? (hb.hovered ? Qt.lighter(hub.accent, 1.08) : hub.accent) : hb.hovered ? "#40ffffff" : "#26ffffff" }
    contentItem: Item { Text { id: t; anchors.centerIn: parent; text: hb.text; font.family: hub.face; font.pixelSize: 15; font.weight: Font.DemiBold; color: hb.strong ? hub.onAccent : "#ffffff" } }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
