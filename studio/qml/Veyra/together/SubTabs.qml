// SPDX-License-Identifier: GPL-3.0-only
// 14.0: the pages of one menu entry, side by side under its title.
import QtQuick
import QtQuick.Controls
import ".."
Item {
    id: st
    objectName: "subTabs"
    property var pages: []
    implicitHeight: 46
    Flickable {
        id: view
        anchors.fill: parent; contentWidth: line.width; clip: contentWidth > width; boundsBehavior: Flickable.StopAtBounds; interactive: contentWidth > width
        Rectangle {
            id: pill
            readonly property int at: st.pages.findIndex(p => p.k === hub.section)
            readonly property Item target: at >= 0 && rep.count > at ? rep.itemAt(at) : null
            visible: !!target
            onTargetChanged: if (target && view.interactive) view.contentX = Math.max(0, Math.min(target.x - 30, view.contentWidth - view.width))
            x: target ? target.x : 0; width: target ? target.width : 0; height: 46; radius: 23
            color: hub.ink
            Behavior on x { enabled: hub.motion && pill.visible; NumberAnimation { duration: 260; easing.type: Easing.OutCubic } }
            Behavior on width { enabled: hub.motion && pill.visible; NumberAnimation { duration: 260; easing.type: Easing.OutCubic } }
        }
        Row {
            id: line
            spacing: 4
            Repeater {
                id: rep
                model: st.pages
                AbstractButton {
                    id: tab
                    objectName: "nav-" + modelData.k
                    readonly property bool on: hub.section === modelData.k
                    readonly property bool marked: hub.sectionMark(modelData.k)
                    height: 46; width: name.implicitWidth + (marked ? 54 : 40)
                    hoverEnabled: true
                    Accessible.name: hub.tr(modelData.t)
                    onClicked: hub.go(modelData.k)
                    background: Rectangle { radius: 23; color: !tab.on && tab.hovered ? hub.raised : "transparent"; border.width: tab.visualFocus ? 2 : 0; border.color: hub.mintInk }
                    contentItem: Item {
                        LabelText { id: name; x: 20; anchors.verticalCenter: parent.verticalCenter; text: hub.tr(modelData.t); font.weight: Font.DemiBold; font.pixelSize: 16; color: tab.on ? hub.bg : tab.hovered ? hub.ink : hub.sub }
                        Rectangle { visible: tab.marked; anchors { right: parent.right; rightMargin: 18; verticalCenter: parent.verticalCenter } width: 7; height: 7; radius: 3.5; color: tab.on ? hub.bg : hub.mint }
                    }
                    HoverHandler { cursorShape: Qt.PointingHandCursor }
                }
            }
        }
    }
}
