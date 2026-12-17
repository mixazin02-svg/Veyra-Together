// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 10.7: the friends on the start screen
Column {
    id: fl
    spacing: 10
    // 11.2: ids already on screen. The list is read again every few seconds
    // and its rows are built anew; only a friend who was not there before
    // slides in (and glows once), the first fill shows everyone still.
    property var known: null
    function isNew(id) {
        if (known === null) return false
        return known[id] !== true
    }
    function remember() {
        if (!hub.frLoaded) return
        const k = {}
        for (const f of (hub.fr.list || [])) k[f.id] = true
        known = k
    }
    Connections { target: hub; function onFrChanged() { Qt.callLater(fl.remember) } }
    Component.onCompleted: Qt.callLater(remember)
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
            id: row
            width: parent.width; height: 52; radius: 12
            color: hub.light ? "#f4f6f8" : "#111417"
            border.color: hub.mint; border.width: 0
            transform: Translate { id: slide }
            Component.onCompleted: if (hub.motion && fl.isNew(modelData.id)) arrive.start()
            SequentialAnimation {
                id: arrive
                ParallelAnimation {
                    NumberAnimation { target: row; property: "opacity"; from: 0; to: 1; duration: 260; easing.type: Easing.OutCubic }
                    NumberAnimation { target: slide; property: "x"; from: -26; to: 0; duration: 380; easing.type: Easing.OutBack }
                    ScriptAction { script: row.border.width = 2 }
                }
                PauseAnimation { duration: 500 }
                NumberAnimation { target: row; property: "border.width"; to: 0; duration: 600 }
            }
            RowLayout {
                anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 8; spacing: 8
                Rectangle {
                    width: 30; height: 30; radius: 15; color: Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.22)
                    LabelText { anchors.centerIn: parent; text: (modelData.name || "?").slice(0, 1).toUpperCase(); color: hub.mintInk; font.weight: Font.DemiBold }
                }
                Column {
                    Layout.fillWidth: true
                    spacing: 1
                    LabelText { width: parent.width; elide: Text.ElideRight; text: modelData.name; font.weight: Font.DemiBold; color: modelData.blocked ? hub.dim : hub.ink }
                    // 11.0: how many sessions and when the last one was
                    LabelText {
                        width: parent.width; elide: Text.ElideRight; font.pixelSize: 11; color: hub.dim
                        text: modelData.blocked ? hub.tr("заблокирован") : hub.friendSeen(modelData)
                    }
                }
                Btn { objectName: "friendShow"; enabled: !modelData.blocked; implicitHeight: 36; highlight: true; glyph: "cast"; text: hub.narrow ? "" : hub.tr("Показать"); Accessible.name: hub.tr("Показать"); onClicked: hub.friendShow(modelData.id) }
                Btn { objectName: "friendJoin"; enabled: !modelData.blocked; implicitHeight: 36; glyph: "right"; text: hub.narrow ? "" : hub.tr("Подключиться"); Accessible.name: hub.tr("Подключиться"); onClicked: hub.friendJoin(modelData.id) }
                Btn {
                    objectName: "friendFav"
                    flat: true; implicitHeight: 36; implicitWidth: 40
                    text: modelData.fav ? "★" : "☆"
                    tint: modelData.fav ? "#e8b64c" : hub.dim
                    Accessible.name: modelData.fav ? hub.tr("Убрать из избранного") : hub.tr("В избранное")
                    ToolTip.visible: hovered; ToolTip.text: Accessible.name; ToolTip.delay: 400
                    onClicked: hub.frCall({ op: "friend-fav", id: modelData.id, on: !modelData.fav })
                }
                Btn {
                    objectName: "friendBlock"
                    flat: true; implicitHeight: 36
                    text: modelData.blocked ? hub.tr("Разблокировать") : hub.tr("Блок")
                    Accessible.name: modelData.blocked ? hub.tr("Разблокировать") : hub.tr("Заблокировать")
                    ToolTip.visible: hovered && !modelData.blocked; ToolTip.text: hub.tr("Заблокированный друг не сможет подключиться, и вы к нему тоже"); ToolTip.delay: 400
                    onClicked: hub.frCall({ op: "friend-block", id: modelData.id, on: !modelData.blocked })
                }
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
