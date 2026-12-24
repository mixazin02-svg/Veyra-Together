// SPDX-License-Identifier: GPL-3.0-only
// 13.4: a friend chosen by one press: call them, or join them (FriendsPage.qml
// has the rest: favourites, blocking, deleting). 15.0: faces in a row.
import QtQuick
import QtQuick.Controls
import ".."
Flow {
    id: fp
    objectName: "friendPick"
    property bool host: true
    readonly property var list: (hub.fr.list || []).filter(f => !f.blocked)
    readonly property int fit: Math.max(2, Math.floor((width + spacing) / (102 + spacing)))
    readonly property int cell: Math.min(118, Math.floor((width - (fit - 1) * spacing) / fit))
    visible: list.length > 0
    width: parent ? parent.width : 0
    spacing: 6
    Repeater {
        model: fp.list.slice(0, fp.fit * 2)
        AbstractButton {
            id: one
            readonly property string st: (hub.fr.status || {})[modelData.id] || ""
            readonly property bool waits: st === (fp.host ? "want" : "host")
            objectName: fp.host ? "pickShow" : "pickJoin"
            width: fp.cell; height: 148
            hoverEnabled: true
            Accessible.name: (fp.host ? hub.tr("Позвать") : hub.tr("Подключиться")) + " " + modelData.name
            onClicked: fp.host ? hub.friendShow(modelData.id) : hub.friendJoin(modelData.id)
            background: Rectangle {
                radius: 30; color: one.waits ? Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, hub.light ? 0.35 : 0.2) : one.hovered ? hub.raised : Qt.rgba(hub.raised.r, hub.raised.g, hub.raised.b, 0)
                border.width: one.visualFocus ? 2 : 0; border.color: hub.mintInk
                Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } }
            }
            contentItem: Item {
                Avatar {
                    anchors.horizontalCenter: parent.horizontalCenter; y: 12; size: 76; name: modelData.name; ring: one.waits; happy: one.waits || one.hovered; dot: hub.friendDot(modelData)
                    asleep: !one.hovered && !one.waits && !hub.friendHere(modelData)
                    scale: one.hovered && hub.motion ? 1.07 : 1
                    Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 260; easing.type: Easing.OutBack } }
                }
                LabelText { x: 4; width: parent.width - 8; y: 98; horizontalAlignment: Text.AlignHCenter; text: modelData.name; font.weight: Font.DemiBold; font.pixelSize: 15 }
                LabelText { x: 4; width: parent.width - 8; y: 119; horizontalAlignment: Text.AlignHCenter; font.pixelSize: 13; color: one.st || hub.friendHere(modelData) === "here" ? hub.mintInk : hub.dim; text: one.hovered ? (fp.host ? hub.tr("Позвать") : hub.tr("Подключиться")) : one.st === "host" ? hub.tr("зовёт играть") : one.st === "want" ? hub.tr("хочет поиграть") : hub.friendHere(modelData) ? hub.friendSeen(modelData) : hub.tr("не в сети") }
            }
            HoverHandler { cursorShape: Qt.PointingHandCursor }
        }
    }
}
