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
        // 11.2: one highlight that travels to the chosen section
        Rectangle {
            id: pill
            readonly property int at: hub.sections.findIndex(x => x.k === hub.section)
            readonly property Item target: at >= 0 && navRep.count > at ? navRep.itemAt(at) : null
            visible: !!target
            x: menu.x; width: menu.width; height: 40; radius: 10
            y: target ? menu.y + target.y : 0
            color: Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, hub.light ? 0.2 : 0.14)
            Behavior on y { enabled: hub.motion && pill.visible; NumberAnimation { duration: 280; easing.type: Easing.OutCubic } }
            Rectangle {
                width: 3; height: 18; radius: 2; color: hub.mint
                anchors.verticalCenter: parent.verticalCenter
            }
        }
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
                id: navRep
                model: hub.sections
                Rectangle {
                    id: item
                    readonly property bool current: hub.section === modelData.k
                    readonly property bool marked: hub.sectionMark(modelData.k)
                    objectName: "nav-" + modelData.k
                    width: menu.width; height: 40; radius: 10
                    color: !current && (area.containsMouse || activeFocus) ? (hub.light ? "#eef1f4" : "#171a1e") : hub.light ? "#00eef1f4" : "#00171a1e"
                    Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } }
                    border.color: activeFocus ? hub.mint : "transparent"
                    activeFocusOnTab: true
                    Accessible.role: Accessible.Button
                    Accessible.name: hub.tr(modelData.t)
                    Keys.onReturnPressed: hub.go(modelData.k)
                    Keys.onSpacePressed: hub.go(modelData.k)
                    Keys.onDownPressed: nextItemInFocusChain(true).forceActiveFocus()
                    Keys.onUpPressed: nextItemInFocusChain(false).forceActiveFocus()
                    Row {
                        anchors.verticalCenter: parent.verticalCenter
                        x: side.compact ? Math.round((parent.width - 20) / 2) : 12
                        spacing: 11
                        NavIcon {
                            name: modelData.k; color: item.current ? hub.mintInk : hub.sub; anchors.verticalCenter: parent.verticalCenter
                            // the icon of the chosen section nudges once
                            scale: 1
                            SequentialAnimation on scale {
                                running: false; id: nudge
                                NumberAnimation { to: 1.18; duration: 110; easing.type: Easing.OutQuad }
                                NumberAnimation { to: 1; duration: 260; easing.type: Easing.OutBack }
                            }
                        }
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
                    onCurrentChanged: if (current && hub.motion) nudge.restart()
                    Rectangle {
                        id: mark
                        visible: item.marked
                        width: 8; height: 8; radius: 4; color: hub.mint
                        anchors.verticalCenter: side.compact ? undefined : parent.verticalCenter
                        anchors.right: parent.right; anchors.rightMargin: side.compact ? 5 : 12
                        y: side.compact ? 6 : 0
                        // 11.2: a ring spreads from the mark now and then
                        Rectangle {
                            id: halo
                            anchors.centerIn: parent
                            width: 8; height: 8; radius: 4
                            color: "transparent"; border.width: 1.5; border.color: hub.mint
                            opacity: 0
                            SequentialAnimation {
                                running: mark.visible && hub.ambient
                                loops: Animation.Infinite
                                ParallelAnimation {
                                    NumberAnimation { target: halo; property: "scale"; from: 1; to: 2.6; duration: 1500; easing.type: Easing.OutCubic }
                                    NumberAnimation { target: halo; property: "opacity"; from: 0.8; to: 0; duration: 1500; easing.type: Easing.OutCubic }
                                }
                                PauseAnimation { duration: 900 }
                            }
                        }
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
