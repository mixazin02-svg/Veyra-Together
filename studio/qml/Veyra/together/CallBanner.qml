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
    spacing: hub.gap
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
            Layout.fillWidth: true
            Layout.preferredHeight: slim ? 158 : 106; clip: true
            readonly property bool slim: cb.width < 720 // the buttons go under the words
            visible: !cb.staged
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
            Wave { anchors.fill: parent; who: modelData.id; lively: true; pitch: 9; glow: 0.6; upTo: bar.slim ? 1 : 0.6; hole: Qt.rect(said.x - 10, -20, Math.min(said.width, 460), bar.height + 40); soft: 60 }
            GridLayout {
                id: row
                anchors.fill: parent; anchors.leftMargin: 20; anchors.rightMargin: 24; anchors.topMargin: bar.slim ? 18 : 0; anchors.bottomMargin: bar.slim ? 16 : 0
                columnSpacing: 18; rowSpacing: 12; columns: bar.slim ? 2 : 3
                Sign { size: bar.slim ? 48 : 66; f: hub.friendById(modelData.id) || modelData }
                Column {
                    id: said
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
                Row {
                    spacing: 8; Layout.columnSpan: bar.slim ? 2 : 1
                    Btn {
                        objectName: bar.host ? "callJoin" : "callShow"
                        live: true; implicitHeight: bar.slim ? 48 : 54
                        text: bar.host ? hub.tr("Подключиться") : hub.tr("Позвать")
                        onClicked: bar.host ? hub.friendJoin(modelData.id) : hub.friendShow(modelData.id)
                    }
                    Btn { implicitHeight: bar.slim ? 48 : 54; text: hub.tr("Позже"); onClicked: hub.frCall({ op: "friend-hide", id: modelData.id }) }
                }
            }
        }
    }
    Repeater {
        model: cb.requests
        Card {
            objectName: "requestBar"
            Layout.fillWidth: true
            Layout.preferredHeight: 78
            RowLayout {
                anchors.fill: parent; anchors.leftMargin: 24; anchors.rightMargin: 18; spacing: 14
                NavIcon { implicitWidth: 24; implicitHeight: 24; name: "friends" }
                LabelText {
                    Layout.fillWidth: true; elide: Text.ElideRight; font.weight: Font.DemiBold; font.pixelSize: 17; wrapMode: Text.Wrap; maximumLineCount: 2
                    text: "«" + modelData.name + "» " + hub.tr("хочет добавить вас в друзья")
                }
                Btn { objectName: "requestAccept"; highlight: true; implicitHeight: 46; glyph: "check"; text: hub.tr("Принять"); onClicked: hub.frCall({ op: "friend-request", id: modelData.id, on: true }) }
                Btn { flat: true; implicitHeight: 46; text: hub.tr("Нет"); onClicked: hub.frCall({ op: "friend-request", id: modelData.id, on: false }) }
            }
        }
    }
}
