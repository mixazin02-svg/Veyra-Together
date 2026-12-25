// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
// 11.3: a friend calls (friendcall.go): they share and wait for us, or they
// wait for us to share; and friend requests that came by code. One button,
// nothing to write in a chat.
ColumnLayout {
    id: cb
    spacing: 10
    readonly property var calls: hub.fr.calls || []
    readonly property var requests: hub.fr.requests || []
    // 14.0: on the start page the friend who calls is already the chosen one, and
    // the list of friends shows a call in its own line
    readonly property bool staged: hub.section === "friends" ? calls.every(c => hub.friendById(c.id)) : hub.choosesNow && calls.length < 2
    visible: hub.nativeGuest && !hub.sessionUp && !hub.summaryUp && (!staged && calls.length > 0 || requests.length > 0)
    Repeater {
        model: cb.calls
        Card {
            id: bar
            objectName: "callBar"
            Layout.fillWidth: true; Layout.maximumWidth: 1000
            Layout.preferredHeight: 104
            visible: !cb.staged
            color: hub.pane
            readonly property bool host: modelData.kind === "host"
            opacity: 0
            transform: Translate { id: drop; y: -10 }
            Component.onCompleted: {
                if (hub.motion) arrive.start()
                else { opacity = 1; drop.y = 0 }
            }
            ParallelAnimation {
                id: arrive
                NumberAnimation { target: bar; property: "opacity"; to: 1; duration: 220 }
                NumberAnimation { target: drop; property: "y"; to: 0; duration: 320; easing.type: Easing.OutCubic }
            }
            RowLayout {
                anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 20; spacing: 18
                FriendTile { visible: cb.width > 620; implicitWidth: 135; implicitHeight: 76; f: hub.friendById(modelData.id) || modelData }
                Column {
                    Layout.fillWidth: true
                    spacing: 3
                    HeadText {
                        width: parent.width; elide: Text.ElideRight; size: cb.width < 900 ? 20 : 24
                        text: modelData.name + (bar.host ? hub.tr(" зовёт играть") : hub.tr(" хочет играть"))
                    }
                    LabelText {
                        width: parent.width; elide: Text.ElideRight; font.pixelSize: 16; color: hub.sub
                        text: bar.host ? hub.tr("Игра уже идёт, вас ждут.") : hub.tr("Друг ждёт, когда вы покажете свою игру.")
                    }
                }
                Btn {
                    objectName: bar.host ? "callJoin" : "callShow"
                    live: true; implicitHeight: 54
                    glyph: bar.host ? "pad" : "phone"
                    text: bar.host ? hub.tr("Подключиться") : hub.tr("Позвать")
                    onClicked: bar.host ? hub.friendJoin(modelData.id) : hub.friendShow(modelData.id)
                }
                Btn { flat: true; implicitHeight: 54; text: hub.tr("Позже"); onClicked: hub.frCall({ op: "friend-hide", id: modelData.id }) }
            }
        }
    }
    Repeater {
        model: cb.requests
        Card {
            objectName: "requestBar"
            Layout.fillWidth: true; Layout.maximumWidth: 1000
            Layout.preferredHeight: 72
            color: hub.pane
            RowLayout {
                anchors.fill: parent; anchors.leftMargin: 20; anchors.rightMargin: 14; spacing: 14
                NavIcon { implicitWidth: 24; implicitHeight: 24; name: "friends" }
                LabelText {
                    Layout.fillWidth: true; elide: Text.ElideRight; font.weight: Font.Bold; font.pixelSize: 17; wrapMode: Text.Wrap; maximumLineCount: 2
                    text: "«" + modelData.name + "» " + hub.tr("хочет добавить вас в друзья")
                }
                Btn { objectName: "requestAccept"; highlight: true; implicitHeight: 46; glyph: "check"; text: hub.tr("Принять"); onClicked: hub.frCall({ op: "friend-request", id: modelData.id, on: true }) }
                Btn { flat: true; implicitHeight: 46; text: hub.tr("Нет"); onClicked: hub.frCall({ op: "friend-request", id: modelData.id, on: false }) }
            }
        }
    }
}
