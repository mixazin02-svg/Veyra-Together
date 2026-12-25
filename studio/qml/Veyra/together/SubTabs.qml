// SPDX-License-Identifier: GPL-3.0-only
// 14.0: the pages of one menu entry. 17.0: a list beside the page on a wide
// window (upright), a line of words over it on a narrow one.
import QtQuick
import QtQuick.Controls
import ".."
Item {
    id: st
    objectName: "subTabs"
    property var pages: []
    property bool upright: false
    implicitHeight: upright ? line.height : 50
    Flickable {
        id: view
        anchors.fill: parent; contentWidth: line.width; clip: !st.upright && contentWidth > width; boundsBehavior: Flickable.StopAtBounds; interactive: !st.upright && contentWidth > width
        Rectangle {
            id: pill
            readonly property int at: st.pages.findIndex(p => p.k === hub.section)
            readonly property Item target: at >= 0 && rep.count > at ? rep.itemAt(at) : null
            visible: !!target
            onTargetChanged: if (target && view.interactive) view.contentX = Math.max(0, Math.min(target.x - 30, view.contentWidth - view.width))
            x: target ? target.x : 0; width: target ? (st.upright ? target.width : target.width - 28) : 0
            y: st.upright ? (target ? target.y : 0) : 41; height: st.upright ? 46 : 3; radius: st.upright ? 12 : 1.5
            color: st.upright ? hub.raised : hub.ink
            Behavior on x { enabled: hub.motion && pill.visible; NumberAnimation { duration: 240; easing.type: Easing.OutCubic } }
            Behavior on y { enabled: hub.motion && pill.visible && st.upright; NumberAnimation { duration: 240; easing.type: Easing.OutCubic } }
            Behavior on width { enabled: hub.motion && pill.visible && !st.upright; NumberAnimation { duration: 240; easing.type: Easing.OutCubic } }
        }
        Grid {
            id: line
            columns: st.upright ? 1 : Math.max(1, st.pages.length)
            spacing: st.upright ? 4 : 0
            Repeater {
                id: rep
                model: st.pages
                AbstractButton {
                    id: tab
                    objectName: "nav-" + modelData.k
                    readonly property bool on: hub.section === modelData.k
                    readonly property bool marked: hub.sectionMark(modelData.k)
                    height: 46; width: st.upright ? st.width : name.implicitWidth + 28
                    hoverEnabled: true
                    Accessible.name: hub.tr(modelData.t)
                    onClicked: hub.go(modelData.k)
                    onHoveredChanged: if (hovered) hub.nearing = modelData.k
                    onActiveFocusChanged: if (activeFocus) hub.nearing = modelData.k
                    background: Rectangle { x: st.upright ? 0 : -8; width: st.upright ? tab.width : tab.width - 12; radius: 12; color: "transparent"; border.width: tab.visualFocus ? 3 : 0; border.color: hub.ink }
                    contentItem: Item {
                        LabelText { id: name; x: st.upright ? 16 : 0; anchors.verticalCenter: parent.verticalCenter; width: st.upright ? parent.width - 40 : implicitWidth; text: hub.tr(modelData.t); font.weight: tab.on ? Font.Bold : Font.DemiBold; font.pixelSize: 17; font.letterSpacing: -0.2; color: tab.on || tab.hovered ? hub.ink : hub.sub }
                        Rectangle { visible: tab.marked; x: st.upright ? parent.width - 24 : name.width + 4; y: st.upright ? 19 : 11; width: 8; height: 8; radius: 4; color: hub.mintInk }
                    }
                    HoverHandler { cursorShape: Qt.PointingHandCursor }
                }
            }
        }
    }
}
