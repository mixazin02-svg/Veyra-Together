// SPDX-License-Identifier: GPL-3.0-only
// 13.4: friends as faces: one click calls a friend, or goes to them.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Column {
    id: fp
    objectName: "friendPick"
    property bool host: true
    readonly property var list: (hub.fr.list || []).filter(f => !f.blocked)
    visible: list.length > 0
    width: parent ? parent.width : 0
    spacing: 8
    Repeater {
        model: fp.list.slice(0, 4)
        AbstractButton {
            id: one
            readonly property string st: (hub.fr.status || {})[modelData.id] || ""
            readonly property bool waits: st === (fp.host ? "want" : "host")
            objectName: fp.host ? "pickShow" : "pickJoin"
            width: fp.width; height: 58
            hoverEnabled: true
            Accessible.name: (fp.host ? hub.tr("Позвать") : hub.tr("Подключиться")) + " " + modelData.name
            onClicked: fp.host ? hub.friendShow(modelData.id) : hub.friendJoin(modelData.id)
            background: Rectangle {
                radius: 17; color: one.waits ? Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, hub.light ? 0.25 : 0.12) : one.hovered ? hub.lift : hub.raised
                border.width: one.visualFocus ? 2 : 1; border.color: one.waits || one.visualFocus ? hub.mintInk : hub.hair
                Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } }
            }
            contentItem: Item {
                Avatar { id: face; x: 12; anchors.verticalCenter: parent.verticalCenter; size: 36; name: modelData.name; ring: one.waits }
                Column {
                    anchors { left: face.right; leftMargin: 12; right: act.left; rightMargin: 10; verticalCenter: parent.verticalCenter }
                    spacing: 1
                    LabelText { width: parent.width; text: modelData.name; font.weight: Font.DemiBold }
                    LabelText { width: parent.width; font.pixelSize: 12; color: one.st ? hub.mintInk : hub.dim; text: one.st === "host" ? hub.tr("зовёт играть") : one.st === "want" ? hub.tr("хочет поиграть") : hub.friendSeen(modelData) }
                }
                Row {
                    id: act
                    anchors { right: parent.right; rightMargin: 16; verticalCenter: parent.verticalCenter }
                    spacing: 7
                    LabelText { text: fp.host ? hub.tr("Позвать") : hub.tr("Подключиться"); color: hub.mintInk; font.weight: Font.DemiBold; font.pixelSize: 13 }
                    NavIcon { name: fp.host ? "cast" : "right"; width: 16; height: 16; color: hub.mintInk; anchors.verticalCenter: parent.verticalCenter }
                }
            }
            HoverHandler { cursorShape: Qt.PointingHandCursor }
        }
    }
}
