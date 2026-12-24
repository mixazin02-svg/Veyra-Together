// SPDX-License-Identifier: GPL-3.0-only
// 15.0: the menu: a dock at the bottom with four entries, the same on every
// page. A running game sits beside them, one press away. 16.0: a power strip
// of ink; the open entry is the key that is pressed.
import QtQuick
import QtQuick.Controls
import ".."
Item {
    id: dock
    objectName: "togetherSide"
    height: hub.dockH
    readonly property bool wordy: hub.width >= 720
    readonly property color strip: hub.light ? "#14131a" : "#24222c"
    readonly property color key: "#f6f3ea"
    // the page leaves softly under the dock
    Rectangle {
        anchors { left: parent.left; right: parent.right; bottom: parent.bottom } height: 132
        gradient: Gradient {
            GradientStop { position: 0; color: Qt.rgba(hub.bg.r, hub.bg.g, hub.bg.b, 0) }
            GradientStop { position: 0.62; color: Qt.rgba(hub.bg.r, hub.bg.g, hub.bg.b, 0.9) }
            GradientStop { position: 1; color: hub.bg }
        }
    }
    Row {
        anchors { horizontalCenter: parent.horizontalCenter; bottom: parent.bottom; bottomMargin: 20 }
        spacing: 10
        Rectangle {
            id: plate
            width: list.width + 12; height: 60; radius: 30
            color: dock.strip; border.width: 2.5; border.color: hub.edge
            // 11.2: one highlight that travels to the chosen entry
            Rectangle {
                id: pill
                readonly property int at: hub.menu.findIndex(x => x.k === hub.menuAt)
                readonly property Item target: at >= 0 && navRep.count > at ? navRep.itemAt(at) : null
                visible: !!target
                x: target ? list.x + target.x : 0; y: 6; width: target ? target.width : 0; height: 48; radius: 24
                color: dock.key
                Behavior on x { enabled: hub.motion && pill.visible; NumberAnimation { duration: 320; easing.type: Easing.OutBack; easing.overshoot: 0.9 } }
                Behavior on width { enabled: hub.motion && pill.visible; NumberAnimation { duration: 260; easing.type: Easing.OutCubic } }
            }
            Row {
                id: list
                x: 6; y: 6; spacing: 2
                Repeater {
                    id: navRep
                    model: hub.menu
                    AbstractButton {
                        id: item
                        objectName: "nav-" + modelData.k
                        readonly property bool current: hub.menuAt === modelData.k
                        readonly property bool said: dock.wordy || current
                        height: 48; width: said ? face.width + word.implicitWidth + 47 : 56
                        hoverEnabled: true
                        Accessible.name: hub.tr(modelData.t)
                        ToolTip.visible: hovered && !said; ToolTip.delay: 300; ToolTip.text: hub.tr(modelData.t)
                        onClicked: hub.openMenu(modelData.k)
                        Keys.onRightPressed: nextItemInFocusChain(true).forceActiveFocus(Qt.TabFocusReason)
                        Keys.onLeftPressed: nextItemInFocusChain(false).forceActiveFocus(Qt.BacktabFocusReason)
                        Keys.onReturnPressed: clicked()
                        background: Rectangle { radius: 24; color: !item.current && item.hovered ? "#26f6f3ea" : "transparent"; border.width: item.visualFocus ? 2 : 0; border.color: hub.mintInk }
                        contentItem: Item {
                            NavIcon {
                                id: face
                                name: ({ home: "play" })[modelData.k] || modelData.k; width: 21; height: 21
                                x: item.said ? 18 : (parent.width - width) / 2; anchors.verticalCenter: parent.verticalCenter
                                color: item.current ? "#14131a" : item.hovered ? "#ffffff" : "#d2cfc8"
                                SequentialAnimation on scale {
                                    running: false; id: nudge
                                    NumberAnimation { to: 1.18; duration: 110; easing.type: Easing.OutQuad }
                                    NumberAnimation { to: 1; duration: 260; easing.type: Easing.OutBack }
                                }
                            }
                            LabelText { id: word; visible: item.said; x: face.x + face.width + 9; anchors.verticalCenter: parent.verticalCenter; text: hub.tr(modelData.t); font.pixelSize: 15; font.weight: Font.DemiBold; color: face.color }
                            // a friend request or a new version
                            Rectangle { visible: modelData.k !== "home" && hub.sectionMark(modelData.k); x: face.x + 14; y: face.y - 3; width: 10; height: 10; radius: 5; color: hub.kinOf("").b; border.width: 2; border.color: item.current ? dock.key : dock.strip }
                        }
                        onCurrentChanged: if (current && hub.motion) nudge.restart()
                        HoverHandler { cursorShape: Qt.PointingHandCursor }
                    }
                }
            }
        }
        // the running game, seen from any other page
        AbstractButton {
            id: game
            objectName: "sideGame"
            visible: hub.sessionUp && hub.section !== "play"
            width: 72 + time.implicitWidth; height: 60
            hoverEnabled: true
            Accessible.name: hub.tr("Вернуться к игре")
            ToolTip.visible: hovered; ToolTip.delay: 300; ToolTip.text: hub.tr("Вернуться к игре")
            onClicked: hub.go("play")
            background: Rectangle { radius: 30; color: hub.sheet; border.width: game.visualFocus ? 4 : 3; border.color: hub.trouble || hub.wrong ? hub.wireB : hub.edge }
            contentItem: Item {
                Socket { x: 10; anchors.verticalCenter: parent.verticalCenter; size: 40; back: hub.sheet; name: hub.partner; unknown: !hub.partner; ring: !hub.liveNow }
                LabelText { id: time; x: 58; anchors.verticalCenter: parent.verticalCenter; text: hub.liveNow ? hub.liveTime : hub.tr("ждём"); font.pixelSize: 15; font.weight: Font.DemiBold }
            }
            HoverHandler { cursorShape: Qt.PointingHandCursor }
        }
    }
}
