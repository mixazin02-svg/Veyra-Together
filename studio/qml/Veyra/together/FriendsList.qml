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
    // 11.3: add a friend by code, no session needed (friendcall.go)
    Rectangle {
        width: parent.width; height: codeRow.implicitHeight + 20; radius: 18
        color: hub.raised
        Flow {
            id: codeRow
            anchors { left: parent.left; right: parent.right; verticalCenter: parent.verticalCenter; leftMargin: 14; rightMargin: 10 }
            spacing: 10
            Row {
                spacing: 8; height: 36
                LabelText { anchors.verticalCenter: parent.verticalCenter; text: hub.tr("Ваш код"); color: hub.dim; font.pixelSize: 12 }
                LabelText {
                    objectName: "friendCode"
                    anchors.verticalCenter: parent.verticalCenter
                    text: hub.fr.code || "…"; font.pixelSize: 17; font.weight: Font.DemiBold; font.family: "Consolas"; font.letterSpacing: 1.5; color: hub.mintInk
                }
                Btn {
                    flat: true; implicitHeight: 32; text: copied ? hub.tr("Скопировано") : hub.tr("Копировать")
                    property bool copied: false
                    enabled: !!hub.fr.code
                    onClicked: { hub.copyText(hub.fr.code); copied = true; copiedTimer.restart() }
                    Timer { id: copiedTimer; interval: 1800; onTriggered: parent.copied = false }
                }
            }
            Item { width: 12; height: 36 }
            Row {
                spacing: 8; height: 36
                Field {
                    id: codeField
                    objectName: "friendCodeIn"
                    width: 150; height: 34
                    placeholderText: hub.tr("Код друга")
                    maximumLength: 12
                    font.family: "Consolas"; font.capitalization: Font.AllUppercase
                    onAccepted: addBtn.clicked()
                }
                Btn {
                    id: addBtn
                    objectName: "friendAdd"
                    implicitHeight: 34; glyph: "right"; text: hub.tr("Добавить")
                    enabled: codeField.text.replace(/[\s-]/g, "").length === 8 && !hub.fr.asking
                    onClicked: { hub.frCall({ op: "friend-add", code: codeField.text }); codeField.text = "" }
                }
            }
        }
    }
    // 12.1: whether friend requests to this code can arrive right now
    Row {
        objectName: "friendInbox"
        visible: hub.frLoaded
        width: parent.width; spacing: 8
        readonly property int st: !hub.fr.online ? 0 : hub.fr.inbox ? 2 : 1
        Rectangle { width: 8; height: 8; radius: 4; y: 5; color: parent.st === 2 ? hub.mint : parent.st === 1 ? "#e0a33a" : hub.dim }
        LabelText {
            width: parent.width - 16; wrapMode: Text.Wrap; font.pixelSize: 12
            color: parent.st === 2 ? hub.mintInk : hub.sub
            text: parent.st === 2 ? hub.tr("В сети: запросы в друзья по вашему коду доходят")
                : parent.st === 1 ? hub.tr("Восстанавливаю код у сервера встреч: запросы по нему пока не доходят, обычно это до минуты. Если открыта вторая копия Together, закройте её")
                : hub.tr("Не в сети: нет связи с сервером встреч, запросы в друзья не доходят")
        }
    }
    LabelText {
        visible: !!hub.fr.callNote
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.mintInk
        text: hub.trGo(hub.fr.callNote || "")
    }
    LabelText {
        visible: !(hub.fr.list || []).length
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
        text: hub.tr("Пока никого. Отправьте другу свой код (один раз) или введите его код — дальше «Позвать» и «Подключиться» работают одной кнопкой, без кода и сообщений.")
    }
    Repeater {
        model: hub.fr.list || []
        Rectangle {
            id: row
            width: parent.width; height: 56; radius: 18
            color: hub.raised
            border.color: hub.ink; border.width: 0
            transform: Translate { id: slide }
            Component.onCompleted: if (hub.motion && fl.isNew(modelData.id)) arrive.start()
            SequentialAnimation {
                id: arrive
                ParallelAnimation {
                    NumberAnimation { target: row; property: "opacity"; from: 0; to: 1; duration: 260; easing.type: Easing.OutCubic }
                    NumberAnimation { target: slide; property: "x"; from: -26; to: 0; duration: 380; easing.type: Easing.OutBack }
                    ScriptAction { script: row.border.width = 1.5 }
                }
                PauseAnimation { duration: 500 }
                NumberAnimation { target: row; property: "border.width"; to: 0; duration: 600 }
            }
            RowLayout {
                anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 8; spacing: 8
                Rectangle {
                    width: 34; height: 34; radius: 17; color: hub.paper
                    LabelText { anchors.centerIn: parent; text: (modelData.name || "?").slice(0, 1).toUpperCase(); color: hub.mintInk; font.weight: Font.DemiBold }
                }
                Column {
                    Layout.fillWidth: true
                    spacing: 1
                    LabelText { width: parent.width; elide: Text.ElideRight; text: modelData.name; font.weight: Font.DemiBold; color: modelData.blocked ? hub.dim : hub.ink }
                    // 11.0: how many sessions and when the last one was
                    LabelText {
                        width: parent.width; elide: Text.ElideRight; font.pixelSize: 11
                        readonly property string st: (hub.fr.status || {})[modelData.id] || ""
                        color: st ? hub.mintInk : hub.dim
                        font.weight: st ? Font.DemiBold : Font.Normal
                        text: modelData.blocked ? hub.tr("заблокирован") : st === "host" ? hub.tr("зовёт играть — нажмите «Подключиться»") : st === "want" ? hub.tr("хочет поиграть — нажмите «Позвать»") : hub.friendSeen(modelData)
                    }
                }
                Btn {
                    objectName: "friendShow"; enabled: !modelData.blocked; implicitHeight: 36
                    highlight: (hub.fr.status || {})[modelData.id] !== "host"
                    glyph: "cast"; text: hub.narrow ? "" : hub.tr("Позвать"); Accessible.name: hub.tr("Позвать")
                    ToolTip.visible: hovered; ToolTip.delay: 400; ToolTip.text: hub.tr("Показать свою Veyra: у друга появится кнопка «Подключиться»")
                    onClicked: hub.friendShow(modelData.id)
                }
                Btn {
                    objectName: "friendJoin"; enabled: !modelData.blocked; implicitHeight: 36
                    highlight: (hub.fr.status || {})[modelData.id] === "host"
                    glyph: "right"; text: hub.narrow ? "" : hub.tr("Подключиться"); Accessible.name: hub.tr("Подключиться")
                    ToolTip.visible: hovered; ToolTip.delay: 400; ToolTip.text: hub.tr("Смотреть Veyra друга: если он ещё не показывает, у него появится «хочет поиграть»")
                    onClicked: hub.friendJoin(modelData.id)
                }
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
        text: hub.tr("«Позвать» — вы показываете свою Veyra, а у друга сразу появляется «зовёт играть» и кнопка «Подключиться». «Подключиться» — вы смотрите Veyra друга; если он ещё не показывает, у него появится «хочет поиграть». Писать друг другу не нужно, достаточно, чтобы Veyra Together была открыта.")
    }
}
