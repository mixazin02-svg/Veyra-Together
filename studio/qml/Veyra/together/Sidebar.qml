// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: the side menu. Narrow windows keep only the icons (names in tooltips).
Rectangle {
    id: side
    objectName: "togetherSide"
    readonly property bool compact: width < 120
    color: hub.light ? "#ffffff" : "#0d0f11"
    Rectangle { anchors { top: parent.top; bottom: parent.bottom; right: parent.right } width: 1; color: hub.line }
    Flickable {
        anchors.fill: parent
        anchors.rightMargin: 1
        contentHeight: menu.implicitHeight + 24
        clip: true
        boundsBehavior: Flickable.StopAtBounds
        Column {
            id: menu
            x: side.compact ? 8 : 12
            y: 14
            width: parent.width - x * 2
            spacing: 3
            Row {
                spacing: 10
                height: 44
                leftPadding: side.compact ? 6 : 4
                Canvas {
                    width: 28; height: 28
                    anchors.verticalCenter: parent.verticalCenter
                    onPaint: {
                        const c = getContext("2d")
                        c.scale(28 / 32, 28 / 32)
                        c.fillStyle = "#9af4c0"; c.beginPath(); c.moveTo(0,4); c.lineTo(9,4); c.lineTo(16,18); c.lineTo(23,4); c.lineTo(32,4); c.lineTo(16,32); c.closePath(); c.fill()
                        c.fillStyle = "#afa7ff"; c.beginPath(); c.arc(16,6,3.8,0,Math.PI*2); c.fill()
                    }
                }
                Column {
                    visible: !side.compact
                    anchors.verticalCenter: parent.verticalCenter
                    LabelText { text: "Veyra Together"; font.pixelSize: 15; font.weight: Font.DemiBold }
                    LabelText { objectName: "version"; text: hub.versionText; font.pixelSize: 11; color: hub.dim }
                }
            }
            Item { width: 1; height: 8 }
            Repeater {
                model: hub.sections
                Rectangle {
                    id: item
                    readonly property bool current: hub.section === modelData.k
                    readonly property bool marked: hub.sectionMark(modelData.k)
                    objectName: "nav-" + modelData.k
                    width: menu.width; height: 40; radius: 10
                    color: current ? Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, hub.light ? 0.2 : 0.14)
                         : area.containsMouse || activeFocus ? (hub.light ? "#eef1f4" : "#171a1e") : "transparent"
                    border.color: activeFocus ? hub.mint : "transparent"
                    activeFocusOnTab: true
                    Accessible.role: Accessible.Button
                    Accessible.name: hub.tr(modelData.t)
                    Keys.onReturnPressed: hub.go(modelData.k)
                    Keys.onSpacePressed: hub.go(modelData.k)
                    Keys.onDownPressed: nextItemInFocusChain(true).forceActiveFocus()
                    Keys.onUpPressed: nextItemInFocusChain(false).forceActiveFocus()
                    Rectangle {
                        visible: item.current
                        width: 3; height: 18; radius: 2; color: hub.mint
                        anchors.verticalCenter: parent.verticalCenter
                    }
                    Row {
                        anchors.verticalCenter: parent.verticalCenter
                        x: side.compact ? Math.round((parent.width - 20) / 2) : 12
                        spacing: 11
                        NavIcon { name: modelData.k; color: item.current ? hub.mintInk : hub.sub; anchors.verticalCenter: parent.verticalCenter }
                        LabelText {
                            visible: !side.compact
                            width: item.width - 64; elide: Text.ElideRight
                            anchors.verticalCenter: parent.verticalCenter
                            text: hub.tr(modelData.t); font.pixelSize: 14
                            font.weight: item.current ? Font.DemiBold : Font.Normal
                            color: item.current ? hub.ink : hub.sub
                        }
                    }
                    // a live session, a friend request or a new version
                    Rectangle {
                        visible: item.marked
                        width: 8; height: 8; radius: 4; color: hub.mint
                        anchors.verticalCenter: side.compact ? undefined : parent.verticalCenter
                        anchors.right: parent.right; anchors.rightMargin: side.compact ? 5 : 12
                        y: side.compact ? 6 : 0
                    }
                    MouseArea {
                        id: area
                        anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                        onClicked: hub.go(modelData.k)
                    }
                    ToolTip.visible: side.compact && area.containsMouse
                    ToolTip.text: hub.tr(modelData.t)
                    ToolTip.delay: 300
                }
            }
        }
    }
}
