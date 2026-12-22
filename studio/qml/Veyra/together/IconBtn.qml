// SPDX-License-Identifier: GPL-3.0-only
// 11.5: an icon button (NavIcon glyphs); its name is in the tooltip.
import QtQuick
import QtQuick.Controls
import ".."
AbstractButton {
    id: ib
    property string glyph
    property string tip
    property bool on: false
    property color tint: ib.on ? hub.onAccent : ib.hovered ? hub.ink : hub.sub
    implicitWidth: 38; implicitHeight: 38
    hoverEnabled: true
    focusPolicy: Qt.StrongFocus
    Accessible.name: ib.tip
    ToolTip.visible: hovered && tip !== ""; ToolTip.text: tip; ToolTip.delay: 400
    scale: ib.down && hub.motion ? 0.92 : 1
    Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 110 } }
    background: Rectangle {
        radius: 12
        opacity: ib.enabled ? 1 : 0.5
        color: ib.on ? hub.accent : ib.hovered ? hub.raised : Qt.rgba(hub.raised.r, hub.raised.g, hub.raised.b, 0)
        border.color: ib.visualFocus ? hub.mint : "transparent"
        border.width: ib.visualFocus ? 2 : 0
        Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } }
    }
    contentItem: Item {
        opacity: ib.enabled ? 1 : 0.5
        NavIcon { anchors.centerIn: parent; width: 18; height: 18; name: ib.glyph; color: ib.tint }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
