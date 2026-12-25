// SPDX-License-Identifier: GPL-3.0-only
// 18.0: the menu, a pill in the middle on top of every page, a running game and
// you on the right. The upper twelve pixels stay free: Veyra's own dock
// comes from there.
import QtQuick
import QtQuick.Controls
import ".."
Item {
    id: tl
    objectName: "togetherSide"
    property bool ruled: false // the page has gone under it
    height: hub.narrow ? 76 : hub.height < 700 ? 82 : 90
    readonly property int words: hub.narrow ? 14 : 15
    Rectangle { anchors.bottom: parent.bottom; x: hub.side; width: parent.width - 2 * hub.side; height: 1; color: hub.hair; opacity: tl.ruled ? 1 : 0; Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 160 } } }
    Rectangle {
        id: box
        // in the middle of the window, or at the left when the right side needs the room
        readonly property real middle: (tl.width - width) / 2
        x: Math.max(Math.min(hub.side, middle), Math.min(middle, tl.width - hub.side - right.width - 16 - width)); y: 18
        width: list.width + 10; height: hub.narrow ? 46 : 52; radius: height / 2
        color: hub.tile
        // 11.2: one pill that travels to the open entry
        Rectangle {
            id: pill
            readonly property int at: hub.menu.findIndex(x => x.k === hub.menuAt)
            readonly property Item target: at >= 0 && navRep.count > at ? navRep.itemAt(at) : null
            visible: !!target
            x: target ? list.x + target.x : 5; y: 5; width: target ? target.width : 0; height: box.height - 10; radius: height / 2
            color: hub.raised
            Behavior on x { enabled: hub.motion && pill.visible; NumberAnimation { duration: 280; easing.type: Easing.OutCubic } }
            Behavior on width { enabled: hub.motion && pill.visible; NumberAnimation { duration: 280; easing.type: Easing.OutCubic } }
        }
        Row {
            id: list
            x: 5; y: 5
            Repeater {
                id: navRep
                model: hub.menu
                AbstractButton {
                    id: item
                    objectName: "nav-" + modelData.k
                    readonly property bool current: hub.menuAt === modelData.k
                    readonly property bool marked: modelData.k !== "home" && hub.sectionMark(modelData.k)
                    height: box.height - 10; width: word.implicitWidth + (hub.narrow ? 24 : 44)
                    hoverEnabled: true
                    Accessible.name: hub.tr(modelData.t)
                    onClicked: hub.openMenu(modelData.k)
                    onHoveredChanged: if (hovered) hub.nearing = modelData.k
                    onActiveFocusChanged: if (activeFocus) hub.nearing = modelData.k
                    Keys.onRightPressed: nextItemInFocusChain(true).forceActiveFocus(Qt.TabFocusReason)
                    Keys.onLeftPressed: nextItemInFocusChain(false).forceActiveFocus(Qt.BacktabFocusReason)
                    Keys.onReturnPressed: clicked()
                    background: Rectangle { radius: height / 2; color: "transparent"; border.width: item.visualFocus ? 3 : 0; border.color: hub.ink }
                    contentItem: Item {
                        LabelText { id: word; anchors.centerIn: parent; text: hub.tr(modelData.t); font.pixelSize: tl.words; font.weight: Font.DemiBold; color: item.current || item.hovered ? hub.ink : hub.sub; elide: Text.ElideNone; Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } } }
                        // a friend request or a new version
                        Rectangle { visible: item.marked; x: word.x + word.width + 4; y: 7; width: 8; height: 8; radius: 4; color: hub.fine }
                    }
                    HoverHandler { cursorShape: Qt.PointingHandCursor }
                }
            }
        }
    }
    Row {
        id: right
        anchors { right: parent.right; rightMargin: hub.side }
        y: box.y + (box.height - 44) / 2; spacing: 18
        // the running game, seen from any other page
        AbstractButton {
            id: game
            objectName: "sideGame"
            visible: hub.sessionUp && hub.section !== "play"
            width: time.implicitWidth + 62; height: 44
            hoverEnabled: true
            Accessible.name: hub.tr("Вернуться к игре")
            Tip { on: game.hovered; text: hub.tr("Вернуться к игре") }
            onClicked: hub.go("play")
            background: Rectangle { radius: 22; color: hub.wrong || hub.trouble ? hub.warnInk : game.hovered ? Qt.lighter(hub.accent, 1.08) : hub.accent; border.width: game.visualFocus ? 3 : 0; border.color: hub.ink }
            contentItem: Item {
                NavIcon { x: 16; anchors.verticalCenter: parent.verticalCenter; width: 20; height: 20; name: "start"; color: time.color }
                LabelText { id: time; x: 45; anchors.verticalCenter: parent.verticalCenter; text: hub.liveNow ? hub.liveTime : hub.tr("ждём"); font.pixelSize: 15; font.weight: Font.DemiBold; color: (hub.wrong || hub.trouble) && hub.light ? "#ffffff" : hub.wrong || hub.trouble ? "#10131f" : hub.onAccent }
            }
            HoverHandler { cursorShape: Qt.PointingHandCursor }
        }
        AbstractButton {
            id: me
            objectName: "sideMe"
            readonly property int st: !hub.frLoaded || hub.fr.online && hub.fr.inbox ? 2 : hub.fr.online ? 1 : 0
            visible: hub.nativeGuest && tl.width - box.width - 2 * hub.side - (game.visible ? game.width + 18 : 0) > 150
            width: name.width + (st < 2 ? 20 : 0); height: 44
            hoverEnabled: true
            Accessible.name: hub.tr("Ваше имя и код для друзей")
            Tip { on: me.hovered; text: me.st === 2 ? hub.tr("Ваше имя и код для друзей") : me.st === 1 ? hub.tr("подключаемся…") : hub.tr("нет связи") }
            onClicked: hub.go("friends")
            background: Rectangle { visible: me.visualFocus; anchors.fill: parent; anchors.leftMargin: -10; anchors.rightMargin: -10; radius: 22; color: "transparent"; border.width: 3; border.color: hub.ink }
            contentItem: Item {
                // only when friends cannot reach you
                Rectangle { visible: me.st < 2; anchors.verticalCenter: parent.verticalCenter; width: 9; height: 9; radius: 4.5; color: me.st === 1 ? hub.warnInk : hub.badInk }
                LabelText { id: name; anchors { right: parent.right; verticalCenter: parent.verticalCenter } width: Math.min(implicitWidth, hub.width < 1000 ? 110 : 180); text: hub.fr.me || hub.tr("Вы"); font.pixelSize: tl.words; font.letterSpacing: -0.2; font.weight: Font.DemiBold; color: hub.ink }
            }
            HoverHandler { cursorShape: Qt.PointingHandCursor }
        }
    }
}
