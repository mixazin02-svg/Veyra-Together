// SPDX-License-Identifier: GPL-3.0-only
// 13.4: a friend chosen by one press: call them, or join them (FriendsPage.qml
// has the rest: favourites, blocking, deleting). 17.0: their pictures.
import QtQuick
import QtQuick.Controls
import ".."
Flow {
    id: fp
    objectName: "friendPick"
    property bool host: true
    readonly property var list: (hub.fr.list || []).filter(f => !f.blocked)
    readonly property int fit: Math.max(2, Math.min(Math.max(3, list.length), Math.floor((width + spacing) / (122 + spacing))))
    readonly property int cell: Math.min(196, Math.floor((width - (fit - 1) * spacing) / fit))
    visible: list.length > 0
    width: parent ? parent.width : 0
    spacing: 16
    Repeater {
        model: fp.list.slice(0, fp.fit * 2)
        AbstractButton {
            id: one
            readonly property string st: (hub.fr.status || {})[modelData.id] || ""
            readonly property bool waits: st === (fp.host ? "want" : "host")
            objectName: fp.host ? "pickShow" : "pickJoin"
            width: fp.cell; height: Math.round(fp.cell * 9 / 16) + 54
            hoverEnabled: true
            Accessible.name: (fp.host ? hub.tr("Позвать") : hub.tr("Подключиться")) + " " + modelData.name
            onClicked: fp.host ? hub.friendShow(modelData.id) : hub.friendJoin(modelData.id)
            contentItem: Item {
                Rectangle {
                    anchors { fill: tile; margins: -6 } radius: 16; color: "transparent"; border.width: 3; border.color: hub.ink
                    opacity: one.hovered || one.visualFocus ? 1 : 0; visible: opacity > 0
                    Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 140 } }
                }
                FriendTile { id: tile; width: parent.width; height: Math.round(width * 9 / 16); f: modelData; calling: one.waits && !one.hovered }
                LabelText { y: tile.height + 10; width: parent.width; text: modelData.name; font.weight: Font.Bold; font.pixelSize: 16 }
                LabelText { y: tile.height + 31; width: parent.width; font.pixelSize: 14; font.weight: one.hovered || one.st ? Font.Bold : Font.Medium; color: one.st || hub.friendHere(modelData) === "here" ? hub.mintInk : one.hovered ? hub.ink : hub.sub; text: one.hovered ? (fp.host ? hub.tr("Позвать") : hub.tr("Подключиться")) : one.st === "host" ? hub.tr("зовёт играть") : one.st === "want" ? hub.tr("хочет играть") : hub.friendWhen(modelData) }
            }
            HoverHandler { cursorShape: Qt.PointingHandCursor }
        }
    }
}
