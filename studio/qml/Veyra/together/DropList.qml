// SPDX-License-Identifier: GPL-3.0-only
// 15.0: a short list that opens under its button (PadTuning.qml).
import QtQuick
import QtQuick.Controls.Basic
import ".."
ComboBox {
    id: dl
    implicitWidth: 140; implicitHeight: 48
    hoverEnabled: true
    background: Rectangle { radius: 24; color: dl.hovered || dl.popup.visible ? Qt.tint(hub.paper, hub.raised) : hub.paper; border.width: 2.5; border.color: dl.visualFocus ? hub.mintInk : hub.edge }
    contentItem: Item { LabelText { x: 20; width: parent.width - 52; anchors.verticalCenter: parent.verticalCenter; text: dl.displayText; font.pixelSize: 16; font.weight: Font.DemiBold } }
    indicator: NavIcon { x: dl.width - width - 16; anchors.verticalCenter: parent.verticalCenter; width: 18; height: 18; name: "chevron"; rotation: 90; color: hub.sub }
    delegate: ItemDelegate {
        id: line
        width: dl.width - 12; height: 40
        highlighted: dl.highlightedIndex === index
        background: Rectangle { radius: 20; color: line.highlighted ? hub.ink : "transparent" }
        contentItem: Item { LabelText { x: 8; width: parent.width - 8; anchors.verticalCenter: parent.verticalCenter; text: modelData; font.pixelSize: 15; font.weight: dl.currentIndex === index ? Font.DemiBold : Font.Medium; color: line.highlighted ? hub.bg : hub.ink } }
    }
    popup: Popup {
        y: dl.height + 6; width: dl.width; padding: 6
        height: Math.min(contentItem.implicitHeight + 12, 260)
        background: Rectangle { radius: 26; color: hub.sheet; border.width: 2.5; border.color: hub.edge }
        contentItem: ListView { clip: true; implicitHeight: contentHeight; model: dl.popup.visible ? dl.delegateModel : null; currentIndex: dl.highlightedIndex; ScrollIndicator.vertical: ScrollIndicator { } }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
