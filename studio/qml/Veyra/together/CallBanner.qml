// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.3: a friend calls (friendcall.go): they share and wait for us, or they
// wait for us to share; and friend requests that came by code. One button,
// nothing to write in a chat.
ColumnLayout {
    id: cb
    spacing: 10
    readonly property var calls: hub.fr.calls || []
    readonly property var requests: hub.fr.requests || []
    // 14.0: on the start page the friend who calls stands in the middle already
    readonly property bool staged: hub.section === "home" && calls.length < 2
    visible: hub.nativeGuest && !hub.sessionUp && (!staged && calls.length > 0 || requests.length > 0)
    Repeater {
        model: cb.calls
        Card {
            id: bar
            objectName: "callBar"
            Layout.fillWidth: true
            Layout.preferredHeight: 112
            radius: 42
            visible: !cb.staged
            wash: hub.mint; washed: hub.light ? 0.4 : 0.24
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
                NumberAnimation { target: drop; property: "y"; to: 0; duration: 380; easing.type: Easing.OutBack }
            }
            RowLayout {
                anchors.fill: parent; anchors.leftMargin: 24; anchors.rightMargin: 24; spacing: 22
                Avatar { size: 72; name: modelData.name || "?"; ring: true; happy: true; look: 0.8 }
                Column {
                    Layout.fillWidth: true
                    spacing: 2
                    LabelText {
                        width: parent.width; elide: Text.ElideRight; font.pixelSize: cb.width < 900 ? 19 : 25; font.letterSpacing: -0.7; font.weight: Font.DemiBold; font.family: hub.display
                        text: "«" + modelData.name + "» " + (bar.host ? hub.tr("зовёт играть") : hub.tr("хочет поиграть"))
                    }
                    LabelText {
                        width: parent.width; elide: Text.ElideRight; font.pixelSize: 16; color: hub.sub
                        text: bar.host ? hub.tr("Друг уже показывает свою Veyra и ждёт вас.") : hub.tr("Друг ждёт, когда вы покажете свою Veyra.")
                    }
                }
                Btn {
                    objectName: bar.host ? "callJoin" : "callShow"
                    live: true; implicitHeight: 56
                    glyph: bar.host ? "right" : "cast"
                    text: bar.host ? hub.tr("Подключиться") : hub.tr("Позвать")
                    onClicked: bar.host ? hub.friendJoin(modelData.id) : hub.friendShow(modelData.id)
                }
                Btn { flat: true; implicitHeight: 56; text: hub.tr("Позже"); onClicked: hub.frCall({ op: "friend-hide", id: modelData.id }) }
            }
        }
    }
    Repeater {
        model: cb.requests
        Card {
            objectName: "requestBar"
            Layout.fillWidth: true
            Layout.preferredHeight: 92
            radius: 42
            wash: hub.violet; washed: hub.light ? 0.24 : 0.3
            RowLayout {
                anchors.fill: parent; anchors.leftMargin: 20; anchors.rightMargin: 20; spacing: 18
                Avatar { size: 56; name: modelData.name || "?"; look: 0.8 }
                LabelText {
                    Layout.fillWidth: true; elide: Text.ElideRight; font.weight: Font.DemiBold; font.pixelSize: 17; wrapMode: Text.Wrap; maximumLineCount: 2
                    text: "«" + modelData.name + "» " + hub.tr("хочет добавить вас в друзья")
                }
                Btn { objectName: "requestAccept"; highlight: true; implicitHeight: 48; glyph: "check"; text: hub.tr("Принять"); onClicked: hub.frCall({ op: "friend-request", id: modelData.id, on: true }) }
                Btn { flat: true; implicitHeight: 48; text: hub.tr("Нет"); onClicked: hub.frCall({ op: "friend-request", id: modelData.id, on: false }) }
            }
        }
    }
}
