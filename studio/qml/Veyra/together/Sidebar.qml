// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: the side menu. Narrow windows keep only the icons (names in tooltips).
// 13.4: three groups instead of one long list, and at the bottom who you are:
// your name and the code friends add you by.
Item {
    id: side
    objectName: "togetherSide"
    readonly property bool compact: width < 120
    Rectangle { anchors.fill: parent; color: hub.light ? "#66ffffff" : "#33000000" }
    Rectangle { anchors { right: parent.right; top: parent.top; bottom: parent.bottom } width: 1; color: hub.hair; opacity: 0.7 }
    Flickable {
        anchors { fill: parent; rightMargin: 1; bottomMargin: me.visible ? me.height + 12 : 0 }
        contentHeight: menu.implicitHeight + 24
        clip: true
        boundsBehavior: Flickable.StopAtBounds
        // 11.2: one highlight that travels to the chosen section
        Rectangle {
            id: pill
            readonly property int at: hub.sections.findIndex(x => x.k === hub.section)
            readonly property Item target: at >= 0 && navRep.count > at ? navRep.itemAt(at) : null
            visible: !!target
            x: menu.x; width: menu.width; height: 40; radius: 13
            y: target ? menu.y + target.y + target.gap : 0
            color: hub.light ? "#ffffff" : hub.raised
            border.color: hub.light ? "#0d000000" : "#12ffffff"
            Behavior on y { enabled: hub.motion && pill.visible; NumberAnimation { duration: 280; easing.type: Easing.OutCubic } }
            Rectangle { width: 3; height: 18; radius: 1.5; y: 11; x: 0; color: hub.light ? hub.mintInk : hub.mint }
        }
        Column {
            id: menu
            x: side.compact ? 10 : 14
            y: 16
            width: parent.width - x * 2
            spacing: 2
            Row {
                spacing: 11
                height: 44
                leftPadding: side.compact ? 10 : 6
                Canvas {
                    width: 28; height: 28
                    anchors.verticalCenter: parent.verticalCenter
                    onPaint: {
                        const c = getContext("2d")
                        c.scale(28 / 32, 28 / 32)
                        const g = c.createLinearGradient(0, 4, 32, 32); g.addColorStop(0, "#9af4c0"); g.addColorStop(1, "#5fd6c4")
                        c.fillStyle = g; c.beginPath(); c.moveTo(0,4); c.lineTo(9,4); c.lineTo(16,18); c.lineTo(23,4); c.lineTo(32,4); c.lineTo(16,32); c.closePath(); c.fill()
                        c.fillStyle = "#a99cff"; c.beginPath(); c.arc(16,6,3.8,0,Math.PI*2); c.fill()
                    }
                }
                Column {
                    visible: !side.compact
                    anchors.verticalCenter: parent.verticalCenter
                    LabelText { text: "Veyra Together"; font.pixelSize: 15; font.weight: Font.DemiBold; font.family: hub.display }
                    LabelText { objectName: "version"; text: hub.versionText; font.pixelSize: 11; color: hub.dim }
                }
            }
            Item { width: 1; height: 8 }
            Repeater {
                id: navRep
                model: hub.sections
                Item {
                    id: item
                    readonly property bool current: hub.section === modelData.k
                    readonly property bool marked: hub.sectionMark(modelData.k)
                    readonly property bool first: index > 0 && hub.sections[index - 1].g !== modelData.g
                    readonly property int gap: !first ? 0 : side.compact ? 13 : 32
                    width: menu.width; height: 40 + gap
                    LabelText { visible: item.first && !side.compact; x: 14; y: 12; text: hub.tr(hub.groups[modelData.g] || ""); font.pixelSize: 11; font.weight: Font.DemiBold; color: hub.dim; opacity: 0.8 }
                    Rectangle { visible: item.first && side.compact; x: 10; y: 6; width: parent.width - 20; height: 1; color: hub.hair }
                    Rectangle {
                        id: hit
                        objectName: "nav-" + modelData.k
                        y: item.gap; width: parent.width; height: 40; radius: 13
                        color: !item.current && (area.containsMouse || activeFocus) ? Qt.rgba(hub.ink.r, hub.ink.g, hub.ink.b, 0.05) : "transparent"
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
                            x: side.compact ? Math.round((parent.width - 20) / 2) : 14
                            spacing: 12
                            NavIcon {
                                name: modelData.k; color: item.current ? hub.mintInk : hub.dim; anchors.verticalCenter: parent.verticalCenter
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
                                width: item.width - 66; elide: Text.ElideRight
                                anchors.verticalCenter: parent.verticalCenter
                                text: hub.tr(modelData.t); font.pixelSize: 14
                                font.weight: item.current ? Font.DemiBold : Font.Normal
                                color: item.current ? hub.ink : hub.sub
                            }
                        }
                        // a live session, a friend request or a new version
                        Rectangle {
                            id: mark
                            visible: item.marked
                            width: 8; height: 8; radius: 4; color: hub.mint
                            anchors.verticalCenter: side.compact ? undefined : parent.verticalCenter
                            anchors.right: parent.right; anchors.rightMargin: side.compact ? 7 : 14
                            y: side.compact ? 7 : 0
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
                    onCurrentChanged: if (current && hub.motion) nudge.restart()
                }
            }
        }
    }
    AbstractButton {
        id: me
        objectName: "sideMe"
        property bool copied: false
        visible: hub.nativeGuest && side.height > 560
        anchors { left: parent.left; right: parent.right; bottom: parent.bottom; margins: side.compact ? 8 : 12 }
        height: side.compact ? 52 : 60
        hoverEnabled: true
        Accessible.name: hub.tr("Скопировать ваш код друга")
        ToolTip.visible: hovered; ToolTip.delay: 300; ToolTip.text: hub.tr("Скопировать ваш код друга") + (hub.fr.code ? ": " + hub.fr.code : "")
        onClicked: if (hub.fr.code) { hub.copyText(hub.fr.code); copied = true; meTimer.restart() }
        Timer { id: meTimer; interval: 1800; onTriggered: me.copied = false }
        background: Rectangle { radius: 16; color: me.hovered ? hub.raised : hub.light ? "#aaffffff" : hub.paper; border.color: hub.light ? "#0d000000" : hub.hair; Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } } }
        contentItem: Item {
            Avatar { id: face; x: side.compact ? (parent.width - width) / 2 : 12; anchors.verticalCenter: parent.verticalCenter; size: 36; name: hub.fr.me || "V"; dot: hub.fr.online ? (hub.fr.inbox ? hub.mint : "#e0a33a") : "#6b7480" }
            Column {
                visible: !side.compact
                anchors { left: face.right; leftMargin: 11; right: parent.right; rightMargin: 34; verticalCenter: parent.verticalCenter }
                spacing: 1
                LabelText { width: parent.width; text: hub.fr.me || hub.tr("Вы"); font.weight: Font.DemiBold; font.pixelSize: 14 }
                LabelText { width: parent.width; text: me.copied ? hub.tr("Скопировано") : hub.fr.code || "…"; font.pixelSize: 12; color: me.copied ? hub.mintInk : hub.dim }
            }
            NavIcon { visible: !side.compact; name: me.copied ? "check" : "copy"; color: me.copied ? hub.mintInk : hub.dim; width: 16; height: 16; anchors { right: parent.right; rightMargin: 14; verticalCenter: parent.verticalCenter } }
        }
        HoverHandler { cursorShape: Qt.PointingHandCursor }
    }
}
