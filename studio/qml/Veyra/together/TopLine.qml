// SPDX-License-Identifier: GPL-3.0-only
// 15.0: the line above every page: whose program this is and the way back on
// the left, you and whether friends can reach you on the right.
import QtQuick
import QtQuick.Controls
import ".."
Item {
    id: tl
    height: 74
    readonly property bool inside: hub.section === "play" && (hub.guesting || hub.owning) && !hub.sessionUp
    readonly property real edge: hub.narrow ? 16 : 26
    Row {
        x: tl.edge; anchors.verticalCenter: parent.verticalCenter; spacing: 13
        IconBtn { objectName: "backRoles"; visible: tl.inside; implicitWidth: 44; implicitHeight: 44; glyph: "left"; solid: true; tip: hub.tr("Назад"); onClicked: { hub.leaveRole(); hub.go("home") } }
        Canvas {
            visible: !tl.inside
            width: 30; height: 30; anchors.verticalCenter: parent.verticalCenter
            readonly property color c: hub.ink
            readonly property color d: hub.kinOf(hub.lookingAt).b
            onCChanged: requestPaint()
            onPaint: {
                const g = getContext("2d")
                g.reset(); g.scale(30 / 32, 30 / 32)
                g.fillStyle = c; g.beginPath(); g.moveTo(0, 4); g.lineTo(9, 4); g.lineTo(16, 18); g.lineTo(23, 4); g.lineTo(32, 4); g.lineTo(16, 32); g.closePath(); g.fill()
                g.beginPath(); g.arc(16, 5.6, 3.9, 0, Math.PI * 2); g.fill()
            }
        }
        Column {
            visible: !hub.narrow; anchors.verticalCenter: parent.verticalCenter; spacing: 0
            LabelText { text: "Veyra Together"; font.pixelSize: 14; font.weight: Font.DemiBold }
            LabelText { objectName: "version"; text: hub.versionText; font.pixelSize: 13; color: hub.dim }
        }
    }
    AbstractButton {
        id: me
        objectName: "sideMe"
        visible: hub.nativeGuest
        anchors { right: parent.right; rightMargin: tl.edge; verticalCenter: parent.verticalCenter }
        width: said.width + 58; height: 48
        hoverEnabled: true
        Accessible.name: hub.tr("Ваше имя и код для друзей")
        ToolTip.visible: hovered; ToolTip.delay: 500; ToolTip.text: hub.tr("Ваше имя и код для друзей")
        onClicked: hub.go("friends")
        background: Rectangle { radius: 24; color: me.hovered ? hub.raised : Qt.rgba(hub.raised.r, hub.raised.g, hub.raised.b, 0); border.width: me.visualFocus ? 2 : 0; border.color: hub.mintInk; Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } } }
        contentItem: Item {
            Column {
                id: said
                anchors { right: face.left; rightMargin: 11; verticalCenter: parent.verticalCenter }
                visible: !hub.narrow; width: visible ? Math.max(name.width, box.width) : 0
                LabelText { id: name; anchors.right: parent.right; width: Math.min(implicitWidth, 200); text: hub.fr.me || hub.tr("Вы"); font.pixelSize: 14; font.weight: Font.DemiBold }
                InboxState { id: box; anchors.right: parent.right; visible: hub.frLoaded }
            }
            Avatar { id: face; anchors { right: parent.right; rightMargin: 5; verticalCenter: parent.verticalCenter } size: 38; name: hub.fr.me || "V"; asleep: hub.frLoaded && !hub.fr.online }
        }
        HoverHandler { cursorShape: Qt.PointingHandCursor }
    }
}
