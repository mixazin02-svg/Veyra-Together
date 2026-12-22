// SPDX-License-Identifier: GPL-3.0-only
// 13.4: a friend chosen by one press: call them, or join them (FriendsPage.qml
// has the rest: favourites, blocking, deleting)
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
    spacing: 4
    Repeater {
        model: fp.list.slice(0, 4)
        AbstractButton {
            id: one
            readonly property string st: (hub.fr.status || {})[modelData.id] || ""
            readonly property bool waits: st === (fp.host ? "want" : "host")
            objectName: fp.host ? "pickShow" : "pickJoin"
            x: -10; width: fp.width + 20; height: 64
            hoverEnabled: true
            Accessible.name: (fp.host ? hub.tr("Позвать") : hub.tr("Подключиться")) + " " + modelData.name
            onClicked: fp.host ? hub.friendShow(modelData.id) : hub.friendJoin(modelData.id)
            background: Rectangle {
                radius: 18; color: one.waits ? Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, hub.light ? 0.25 : 0.12) : one.hovered ? hub.raised : Qt.rgba(hub.raised.r, hub.raised.g, hub.raised.b, 0)
                border.width: one.visualFocus ? 2 : 0; border.color: hub.mintInk
                Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } }
            }
            contentItem: Item {
                Avatar { id: face; x: 10; anchors.verticalCenter: parent.verticalCenter; size: 42; name: modelData.name; ring: one.waits; dot: hub.friendDot(modelData) }
                Column {
                    anchors { left: face.right; leftMargin: 13; right: act.left; rightMargin: 10; verticalCenter: parent.verticalCenter }
                    spacing: 1
                    LabelText { width: parent.width; text: modelData.name; font.weight: Font.DemiBold; font.pixelSize: 15 }
                    LabelText { width: parent.width; font.pixelSize: 12; color: one.st || hub.friendHere(modelData) === "here" ? hub.mintInk : hub.dim; text: one.st === "host" ? hub.tr("зовёт играть") : one.st === "want" ? hub.tr("хочет поиграть") : hub.friendSeen(modelData) }
                }
                Rectangle {
                    id: act
                    anchors { right: parent.right; rightMargin: 12; verticalCenter: parent.verticalCenter }
                    width: 40; height: 40; radius: 20; color: one.waits ? hub.accent : one.hovered ? hub.ink : hub.raised
                    Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } }
                    NavIcon { anchors.centerIn: parent; name: fp.host ? "cast" : "right"; width: 18; height: 18; color: one.waits ? hub.onAccent : one.hovered ? hub.bg : hub.sub }
                }
            }
            HoverHandler { cursorShape: Qt.PointingHandCursor }
        }
    }
}
