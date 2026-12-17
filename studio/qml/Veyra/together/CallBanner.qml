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
    visible: hub.nativeGuest && !hub.sessionUp && (calls.length > 0 || requests.length > 0)
    Repeater {
        model: cb.calls
        Rectangle {
            id: bar
            objectName: "callBar"
            Layout.fillWidth: true
            Layout.preferredHeight: 64
            radius: 14
            readonly property bool host: modelData.kind === "host"
            color: Qt.tint(hub.light ? "#ffffff" : "#16191c", Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.16))
            border.color: Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.5)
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
                anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 10; spacing: 12
                // a ringing dot
                Item {
                    implicitWidth: 34; implicitHeight: 34
                    Rectangle {
                        id: ring
                        anchors.centerIn: parent; width: 34; height: 34; radius: 17
                        color: "transparent"; border.color: hub.mint; border.width: 2
                        SequentialAnimation on scale {
                            running: hub.ambient; loops: Animation.Infinite
                            NumberAnimation { from: 0.7; to: 1.25; duration: 900; easing.type: Easing.OutCubic }
                            PauseAnimation { duration: 300 }
                        }
                        SequentialAnimation on opacity {
                            running: hub.ambient; loops: Animation.Infinite
                            NumberAnimation { from: 0.9; to: 0; duration: 900; easing.type: Easing.OutCubic }
                            PauseAnimation { duration: 300 }
                        }
                    }
                    Rectangle {
                        anchors.centerIn: parent; width: 30; height: 30; radius: 15; color: Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.25)
                        LabelText { anchors.centerIn: parent; text: (modelData.name || "?").slice(0, 1).toUpperCase(); color: hub.mintInk; font.weight: Font.DemiBold }
                    }
                }
                Column {
                    Layout.fillWidth: true
                    spacing: 2
                    LabelText {
                        width: parent.width; elide: Text.ElideRight; font.pixelSize: 15; font.weight: Font.DemiBold
                        text: "«" + modelData.name + "» " + (bar.host ? hub.tr("зовёт играть") : hub.tr("хочет поиграть"))
                    }
                    LabelText {
                        width: parent.width; elide: Text.ElideRight; font.pixelSize: 12; color: hub.dim
                        text: bar.host ? hub.tr("Друг уже показывает свою Veyra и ждёт вас.") : hub.tr("Друг ждёт, когда вы покажете свою Veyra.")
                    }
                }
                Btn {
                    objectName: bar.host ? "callJoin" : "callShow"
                    highlight: true; implicitHeight: 38
                    glyph: bar.host ? "right" : "cast"
                    text: bar.host ? hub.tr("Подключиться") : hub.tr("Позвать")
                    onClicked: bar.host ? hub.friendJoin(modelData.id) : hub.friendShow(modelData.id)
                }
                Btn { flat: true; implicitHeight: 38; text: hub.tr("Позже"); onClicked: hub.frCall({ op: "friend-hide", id: modelData.id }) }
            }
        }
    }
    Repeater {
        model: cb.requests
        Rectangle {
            objectName: "requestBar"
            Layout.fillWidth: true
            Layout.preferredHeight: 58
            radius: 14
            color: hub.light ? "#ffffff" : "#16191c"
            border.color: Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.45)
            RowLayout {
                anchors.fill: parent; anchors.leftMargin: 16; anchors.rightMargin: 10; spacing: 12
                NavIcon { name: "friends"; color: hub.mintInk }
                LabelText {
                    Layout.fillWidth: true; elide: Text.ElideRight; font.weight: Font.DemiBold
                    text: "«" + modelData.name + "» " + hub.tr("хочет добавить вас в друзья")
                }
                Btn { objectName: "requestAccept"; highlight: true; implicitHeight: 36; glyph: "right"; text: hub.tr("Принять"); onClicked: hub.frCall({ op: "friend-request", id: modelData.id, on: true }) }
                Btn { flat: true; implicitHeight: 36; text: hub.tr("Нет"); onClicked: hub.frCall({ op: "friend-request", id: modelData.id, on: false }) }
            }
        }
    }
}
