// SPDX-License-Identifier: GPL-3.0-only
// 14.0: the pages of one menu entry. 18.0: pills over the page.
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
        readonly property int at: st.pages.findIndex(p => p.k === hub.section)
        readonly property Item target: at >= 0 && rep.count > at ? rep.itemAt(at) : null
        onTargetChanged: if (target && interactive) contentX = Math.max(0, Math.min(target.x - 30, contentWidth - width))
        Row {
            id: line
            spacing: hub.slim ? 6 : 8
            Repeater {
                id: rep
                model: st.pages
                AbstractButton {
                    id: tab
                    objectName: "nav-" + modelData.k
                    readonly property bool on: hub.section === modelData.k
                    readonly property bool marked: hub.sectionMark(modelData.k)
                    height: 44; width: name.implicitWidth + (hub.slim ? 28 : 40)
                    hoverEnabled: true
                    Accessible.name: hub.tr(modelData.t)
                    onClicked: hub.go(modelData.k)
                    onHoveredChanged: if (hovered) hub.nearing = modelData.k
                    onActiveFocusChanged: if (activeFocus) hub.nearing = modelData.k
                    background: Rectangle { radius: 22; color: tab.on ? hub.solid : tab.hovered ? hub.raised : hub.tile; border.width: tab.visualFocus ? 3 : 0; border.color: tab.on ? hub.hue : hub.ink; Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } } }
                    contentItem: Item {
                        LabelText { id: name; anchors.centerIn: parent; text: hub.tr(modelData.t); font.weight: Font.DemiBold; font.pixelSize: 15; color: tab.on ? hub.solidInk : tab.hovered ? hub.ink : hub.sub; elide: Text.ElideNone }
                        Rectangle { visible: tab.marked; x: name.x + name.width + 4; y: 9; width: 8; height: 8; radius: 4; color: hub.fine }
                    }
                    HoverHandler { cursorShape: Qt.PointingHandCursor }
                }
            }
        }
    }
}
