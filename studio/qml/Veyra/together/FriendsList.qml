// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 10.7: the friends on the start screen
Column {
    spacing: 10
    RowLayout {
        width: parent.width; spacing: 10
        LabelText { text: hub.tr("Друзья"); font.pixelSize: 16; font.weight: Font.DemiBold }
        Item { Layout.fillWidth: true }
        LabelText { text: hub.tr("Ваше имя"); color: hub.dim; font.pixelSize: 12 }
        Field {
            id: meField
            objectName: "friendMe"
            Layout.preferredWidth: 160; width: 160; height: 32
            text: hub.fr.me || ""
            maximumLength: 32
            onEditingFinished: if (text.trim() && text.trim() !== hub.fr.me) hub.frCall({ op: "friend-name", name: text.trim() })
        }
    }
    LabelText {
        visible: !(hub.fr.list || []).length
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
        text: hub.tr("Пока никого. Во время сеанса нажмите «Добавить в друзья» — дальше подключайтесь одной кнопкой, без кода и сверки.")
    }
    Repeater {
        model: hub.fr.list || []
        Rectangle {
            width: parent.width; height: 52; radius: 12
            color: hub.light ? "#f4f6f8" : "#111417"
            RowLayout {
                anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 8; spacing: 8
                Rectangle {
                    width: 30; height: 30; radius: 15; color: Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.22)
                    LabelText { anchors.centerIn: parent; text: (modelData.name || "?").slice(0, 1).toUpperCase(); color: hub.mintInk; font.weight: Font.DemiBold }
                }
                LabelText { Layout.fillWidth: true; text: modelData.name; font.weight: Font.DemiBold }
                Btn { objectName: "friendShow"; implicitHeight: 36; highlight: true; glyph: "cast"; text: hub.tr("Показать"); onClicked: hub.friendShow(modelData.id) }
                Btn { objectName: "friendJoin"; implicitHeight: 36; glyph: "right"; text: hub.tr("Подключиться"); onClicked: hub.friendJoin(modelData.id) }
                Btn {
                    flat: true; implicitHeight: 36; glyph: "x"; text: sure ? hub.tr("Удалить?") : ""
                    property bool sure: false
                    onClicked: sure ? hub.frCall({ op: "friend-remove", id: modelData.id }) : (sure = true, sureTimer.restart())
                    Timer { id: sureTimer; interval: 2500; onTriggered: parent.sure = false }
                }
            }
        }
    }
    LabelText {
        visible: !!(hub.fr.list || []).length
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
        text: hub.tr("«Показать» — вы делитесь своей Veyra. «Подключиться» — вы смотрите Veyra друга. Второй нажимает противоположную кнопку у себя; кто нажал первым, тот ждёт.")
    }
}
