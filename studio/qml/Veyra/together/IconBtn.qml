// SPDX-License-Identifier: GPL-3.0-only
// 11.5: a round icon button of the studio look (NavIcon glyphs).
import QtQuick
import QtQuick.Controls
import ".."
AbstractButton {
    id: ib
    property string glyph
    property string tip
    property bool on: false
    implicitWidth: 36; implicitHeight: 36
    hoverEnabled: true
    focusPolicy: Qt.StrongFocus
    Accessible.name: ib.tip
    ToolTip.visible: hovered && tip !== ""; ToolTip.text: tip; ToolTip.delay: 400
    scale: ib.down && hub.motion ? 0.92 : 1
    Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 110 } }
    background: Rectangle {
        radius: width / 2
        color: ib.on ? hub.ink : ib.hovered ? hub.raised : hub.glass
        border.color: ib.visualFocus ? hub.mint : hub.hair
        border.width: ib.visualFocus ? 2 : 1
        Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } }
    }
    contentItem: Item {
        NavIcon { anchors.centerIn: parent; width: 18; height: 18; name: ib.glyph; color: ib.on ? hub.paper : hub.ink }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
