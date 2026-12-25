// SPDX-License-Identifier: GPL-3.0-only
// 13.4: a friend chosen by one press: call them, or join them (FriendsPage.qml
// has the rest: favourites, blocking, deleting). 18.0: with their signs.
import QtQuick
import QtQuick.Controls
import ".."
Flow {
    id: fp
    objectName: "friendPick"
    property bool host: true
    readonly property var list: (hub.fr.list || []).filter(f => !f.blocked)
    readonly property int across: Math.max(1, Math.floor((width + spacing) / (188 + spacing)))
    visible: list.length > 0
    width: parent ? parent.width : 0
    spacing: 10
    Repeater {
        model: fp.list.slice(0, 8)
        AbstractButton {
            id: one
            readonly property string st: (hub.fr.status || {})[modelData.id] || ""
            readonly property string here: hub.friendHere(modelData)
            objectName: fp.host ? "pickShow" : "pickJoin"
            width: (fp.width - (fp.across - 1) * fp.spacing) / fp.across - 0.01; height: 76
            hoverEnabled: true
            Accessible.name: (fp.host ? hub.tr("Позвать") : hub.tr("Подключиться")) + " " + modelData.name
            onClicked: fp.host ? hub.friendShow(modelData.id) : hub.friendJoin(modelData.id)
            background: Rectangle { radius: 20; color: one.hovered ? hub.raised : hub.paper; border.width: one.visualFocus ? 3 : one.st === (fp.host ? "want" : "host") ? 2 : 0; border.color: one.visualFocus ? hub.ink : hub.toneOf(modelData.id); Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } } }
            contentItem: Item {
                Sign { id: face; x: 14; anchors.verticalCenter: parent.verticalCenter; size: 48; f: modelData; quiet: !one.here && !one.st }
                Column {
                    x: 74; width: parent.width - 86; anchors.verticalCenter: parent.verticalCenter; spacing: 1
                    LabelText { width: parent.width; text: modelData.name; font.weight: Font.DemiBold; font.pixelSize: 16 }
                    LabelText { width: parent.width; font.pixelSize: 13; color: one.hovered || one.st ? hub.ink : hub.sub; text: one.hovered ? (fp.host ? hub.tr("Позвать") : hub.tr("Подключиться")) : one.st === "host" ? hub.tr("зовёт играть") : one.st === "want" ? hub.tr("хочет играть") : hub.friendWhen(modelData) }
                }
            }
            HoverHandler { cursorShape: Qt.PointingHandCursor }
        }
    }
}
