// SPDX-License-Identifier: GPL-3.0-only
// 14.0: the pages of one menu entry, side by side under its title. 16.0: a
// piece of the wire lies under the open one.
import QtQuick
import QtQuick.Controls
import ".."
Item {
    id: st
    objectName: "subTabs"
    property var pages: []
    implicitHeight: 50
    Flickable {
        id: view
        anchors.fill: parent; contentWidth: line.width; clip: contentWidth > width; boundsBehavior: Flickable.StopAtBounds; interactive: contentWidth > width
        Rectangle {
            id: pill
            readonly property int at: st.pages.findIndex(p => p.k === hub.section)
            readonly property Item target: at >= 0 && rep.count > at ? rep.itemAt(at) : null
            visible: !!target
            onTargetChanged: if (target && view.interactive) view.contentX = Math.max(0, Math.min(target.x - 30, view.contentWidth - view.width))
            x: target ? target.x : 0; width: target ? target.width - 26 : 0; y: 38; height: 9; radius: 4.5
            color: hub.wireA; border.width: 2; border.color: hub.edge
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
                    height: 46; width: name.implicitWidth + (marked ? 40 : 26)
                    hoverEnabled: true
                    Accessible.name: hub.tr(modelData.t)
                    onClicked: hub.go(modelData.k)
                    background: Rectangle { x: -8; width: tab.width - 10; radius: 14; color: "transparent"; border.width: tab.visualFocus ? 2 : 0; border.color: hub.mintInk }
                    contentItem: Item {
                        LabelText { id: name; y: 8; text: hub.tr(modelData.t); font.weight: Font.DemiBold; font.pixelSize: 17; color: tab.on || tab.hovered ? hub.ink : hub.dim }
                        Rectangle { visible: tab.marked; x: name.width + 5; y: 8; width: 10; height: 10; radius: 5; color: hub.wireB; border.width: 2; border.color: hub.edge }
                    }
                    HoverHandler { cursorShape: Qt.PointingHandCursor }
                }
            }
        }
    }
}
