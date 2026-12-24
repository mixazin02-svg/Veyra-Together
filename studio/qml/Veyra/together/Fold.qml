// SPDX-License-Identifier: GPL-3.0-only
// 13.4: controls that are needed rarely: a line that opens on a click.
import QtQuick
import QtQuick.Controls
import ".."
Column {
    id: fold
    property string title
    property string note // what is chosen now, while it is closed
    property bool open: false
    property int gap: 18
    default property alias content: inner.data
    spacing: 0
    AbstractButton {
        id: head
        width: parent.width; implicitHeight: 50
        hoverEnabled: true
        Accessible.name: fold.title
        onClicked: fold.open = !fold.open
        background: Rectangle { radius: 25; color: head.hovered ? hub.raised : "transparent"; border.width: head.visualFocus ? 2 : 0; border.color: hub.mintInk; anchors.leftMargin: -16; anchors.rightMargin: -16; anchors.fill: parent }
        contentItem: Item {
            LabelText { id: t; anchors.verticalCenter: parent.verticalCenter; text: fold.title; font.weight: Font.DemiBold; font.pixelSize: 16 }
            LabelText { anchors { left: t.right; leftMargin: 12; right: chev.left; rightMargin: 10; verticalCenter: parent.verticalCenter } horizontalAlignment: Text.AlignRight; text: fold.open ? "" : fold.note; color: hub.dim; font.pixelSize: 14 }
            NavIcon {
                id: chev; name: "down"; color: hub.dim; width: 20; height: 20
                anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                rotation: fold.open ? 180 : 0
                Behavior on rotation { enabled: hub.motion; NumberAnimation { duration: 200; easing.type: Easing.OutCubic } }
            }
        }
        HoverHandler { cursorShape: Qt.PointingHandCursor }
    }
    Item {
        width: parent.width; clip: true
        height: fold.open ? inner.implicitHeight + 16 : 0
        visible: height > 0
        Behavior on height { enabled: hub.motion; NumberAnimation { duration: 220; easing.type: Easing.OutCubic } }
        Column { id: inner; y: 12; width: parent.width; spacing: fold.gap; opacity: fold.open ? 1 : 0; Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 220 } } }
    }
}
