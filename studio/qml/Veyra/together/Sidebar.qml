// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
// 14.0: a narrow rail with four entries, the same at every window width; under
// them the running game, so it is one press away from any page, and you.
import QtQuick
import QtQuick.Controls
import ".."
Item {
    id: side
    objectName: "togetherSide"
    readonly property bool low: height < 520
    Rectangle { anchors { right: parent.right; top: parent.top; bottom: parent.bottom } width: 1; color: hub.hair }
    Column {
        id: brand
        anchors.horizontalCenter: parent.horizontalCenter
        y: 22; spacing: 5
        Canvas {
            width: 30; height: 30
            anchors.horizontalCenter: parent.horizontalCenter
            onPaint: {
                const c = getContext("2d")
                c.scale(30 / 32, 30 / 32)
                const g = c.createLinearGradient(0, 4, 32, 32); g.addColorStop(0, "#9af4c0"); g.addColorStop(1, "#5fd6c4")
                c.fillStyle = g; c.beginPath(); c.moveTo(0,4); c.lineTo(9,4); c.lineTo(16,18); c.lineTo(23,4); c.lineTo(32,4); c.lineTo(16,32); c.closePath(); c.fill()
                c.fillStyle = "#a99cff"; c.beginPath(); c.arc(16,6,3.8,0,Math.PI*2); c.fill()
            }
        }
        LabelText { objectName: "version"; anchors.horizontalCenter: parent.horizontalCenter; text: hub.versionText; font.pixelSize: 10; color: hub.dim }
    }
    // 11.2: one highlight that travels to the chosen entry
    Rectangle {
        id: pill
        readonly property int at: hub.menu.findIndex(x => x.k === hub.menuAt)
        readonly property Item target: at >= 0 && navRep.count > at ? navRep.itemAt(at) : null
        visible: !!target
        x: list.x; width: list.width; height: target ? target.height : 0; radius: 18
        y: target ? list.y + target.y : 0
        color: hub.light ? "#ffffff" : hub.raised
        Behavior on y { enabled: hub.motion && pill.visible; NumberAnimation { duration: 280; easing.type: Easing.OutCubic } }
    }
    Column {
        id: list
        x: 9; width: parent.width - 19
        y: brand.y + brand.height + (side.low ? 12 : 26)
        spacing: side.low ? 2 : 6
        Repeater {
            id: navRep
            model: hub.menu
            AbstractButton {
                id: item
                objectName: "nav-" + modelData.k
                readonly property bool current: hub.menuAt === modelData.k
                width: list.width; height: side.low ? 54 : 62
                hoverEnabled: true
                Accessible.name: hub.tr(modelData.t)
                onClicked: hub.openMenu(modelData.k)
                Keys.onDownPressed: nextItemInFocusChain(true).forceActiveFocus()
                Keys.onUpPressed: nextItemInFocusChain(false).forceActiveFocus()
                Keys.onReturnPressed: clicked()
                background: Rectangle { radius: 18; color: !item.current && item.hovered ? Qt.rgba(hub.ink.r, hub.ink.g, hub.ink.b, 0.05) : "transparent"; border.width: item.visualFocus ? 2 : 0; border.color: hub.mintInk }
                contentItem: Item {
                    NavIcon {
                        id: face
                        name: ({ home: "play" })[modelData.k] || modelData.k; width: 22; height: 22
                        anchors.horizontalCenter: parent.horizontalCenter; y: item.height / 2 - 20
                        color: item.current ? hub.ink : hub.dim
                        SequentialAnimation on scale {
                            running: false; id: nudge
                            NumberAnimation { to: 1.16; duration: 110; easing.type: Easing.OutQuad }
                            NumberAnimation { to: 1; duration: 260; easing.type: Easing.OutBack }
                        }
                    }
                    LabelText { anchors.horizontalCenter: parent.horizontalCenter; y: item.height / 2 + 6; text: hub.tr(modelData.t); font.pixelSize: 11; font.weight: Font.DemiBold; color: item.current ? hub.ink : hub.dim }
                    // a friend request or a new version
                    Rectangle { visible: modelData.k !== "home" && hub.sectionMark(modelData.k); x: face.x + 19; y: face.y - 3; width: 9; height: 9; radius: 4.5; color: hub.mint; border.width: 2; border.color: hub.bg }
                }
                onCurrentChanged: if (current && hub.motion) nudge.restart()
                HoverHandler { cursorShape: Qt.PointingHandCursor }
            }
        }
    }
    // the running game, seen from any other page
    AbstractButton {
        id: game
        objectName: "sideGame"
        visible: hub.sessionUp && hub.section !== "play"
        anchors { horizontalCenter: list.horizontalCenter; bottom: me.top; bottomMargin: 10 }
        width: list.width; height: 74
        hoverEnabled: true
        Accessible.name: hub.tr("Вернуться к игре")
        ToolTip.visible: hovered; ToolTip.delay: 300; ToolTip.text: hub.tr("Вернуться к игре")
        onClicked: hub.go("play")
        background: Rectangle { radius: 18; color: Qt.rgba(hub.stateTone.r, hub.stateTone.g, hub.stateTone.b, game.hovered ? 0.24 : 0.14); border.width: game.visualFocus ? 2 : 0; border.color: hub.mintInk }
        contentItem: Item {
            Avatar { anchors.horizontalCenter: parent.horizontalCenter; y: 9; size: 34; name: hub.partner || "?"; ring: !hub.liveNow }
            LabelText { anchors.horizontalCenter: parent.horizontalCenter; y: 50; text: hub.liveNow ? hub.liveTime : hub.tr("ждём"); font.pixelSize: 12; font.weight: Font.DemiBold }
        }
        HoverHandler { cursorShape: Qt.PointingHandCursor }
    }
    AbstractButton {
        id: me
        objectName: "sideMe"
        visible: hub.nativeGuest && side.height > 430
        anchors { horizontalCenter: list.horizontalCenter; bottom: parent.bottom; bottomMargin: 16 }
        width: 48; height: 48
        hoverEnabled: true
        Accessible.name: hub.tr("Ваше имя и код для друзей")
        ToolTip.visible: hovered; ToolTip.delay: 300; ToolTip.text: (hub.fr.me ? hub.fr.me + " · " : "") + hub.tr("Ваше имя и код для друзей")
        onClicked: hub.go("friends")
        background: Rectangle { radius: 24; color: me.hovered ? hub.raised : "transparent"; border.width: me.visualFocus ? 2 : 0; border.color: hub.mintInk }
        contentItem: Item { Avatar { anchors.centerIn: parent; size: 38; name: hub.fr.me || "V"; dot: hub.fr.online ? (hub.fr.inbox ? "#4cd08a" : "#e0a33a") : "#6b7480" } }
        HoverHandler { cursorShape: Qt.PointingHandCursor }
    }
}
