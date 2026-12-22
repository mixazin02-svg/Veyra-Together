// SPDX-License-Identifier: GPL-3.0-only
// 10.7: the friends. 13.4: a face, a state and the one button that fits it;
// the rest (favourite, block, delete) is behind "···".
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Column {
    id: fl
    property bool brief: false // on the first page: the list and the code field only
    spacing: 14
    // 11.2: ids already on screen. The list is read again every few seconds
    // and its rows are built anew; only a friend who was not there before
    // slides in (and glows once), the first fill shows everyone still.
    property var known: null
    property string opened: "" // the row whose extra actions are shown
    property string sure: ""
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
    Timer { id: sureTimer; interval: 2500; onTriggered: fl.sure = "" }
    RowLayout {
        width: parent.width; spacing: 10
        LabelText { text: hub.tr("Друзья"); font.pixelSize: 17; font.weight: Font.DemiBold; font.family: hub.display }
        // 12.1: whether friend requests to this code can arrive right now
        Row {
            objectName: "friendInbox"
            visible: hub.frLoaded
            Layout.fillWidth: true; spacing: 7
            readonly property int st: !hub.fr.online ? 0 : hub.fr.inbox ? 2 : 1
            Rectangle { width: 7; height: 7; radius: 3.5; anchors.verticalCenter: parent.verticalCenter; color: parent.st === 2 ? hub.mint : parent.st === 1 ? "#e0a33a" : hub.dim }
            LabelText { text: parent.st === 2 ? hub.tr("вы в сети") : parent.st === 1 ? hub.tr("подключаемся…") : hub.tr("нет связи"); font.pixelSize: 12; color: hub.dim }
        }
        Btn { visible: fl.brief && (hub.fr.list || []).length > 0; flat: true; implicitHeight: 32; text: hub.tr("Все"); glyph: "right"; onClicked: hub.go("friends") }
    }
    // the code of this PC and the name friends see
    GridLayout {
        visible: !fl.brief
        width: parent.width; columns: width < 620 ? 1 : 2; columnSpacing: 12; rowSpacing: 12
        Rectangle {
            Layout.fillWidth: true; Layout.preferredWidth: 1; implicitHeight: 84; radius: 18; color: hub.raised
            Column {
                anchors { left: parent.left; leftMargin: 18; verticalCenter: parent.verticalCenter } spacing: 5
                LabelText { text: hub.tr("Ваш код"); color: hub.dim; font.pixelSize: 12 }
                LabelText { objectName: "friendCode"; text: hub.fr.code || "…"; font.pixelSize: 24; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: 1.5; color: hub.mintInk }
            }
            Btn {
                anchors { right: parent.right; rightMargin: 14; verticalCenter: parent.verticalCenter }
                implicitHeight: 38; glyph: copied ? "check" : "copy"; text: copied ? hub.tr("Скопировано") : hub.tr("Копировать")
                property bool copied: false
                enabled: !!hub.fr.code
                onClicked: { hub.copyText(hub.fr.code); copied = true; copiedTimer.restart() }
                Timer { id: copiedTimer; interval: 1800; onTriggered: parent.copied = false }
            }
        }
        Rectangle {
            Layout.fillWidth: true; Layout.preferredWidth: 1; implicitHeight: 84; radius: 18; color: hub.raised
            Avatar { id: mine; x: 16; anchors.verticalCenter: parent.verticalCenter; size: 48; name: hub.fr.me || "V" }
            Column {
                anchors { left: mine.right; leftMargin: 14; right: parent.right; rightMargin: 16; verticalCenter: parent.verticalCenter } spacing: 4
                LabelText { text: hub.tr("Ваше имя"); color: hub.dim; font.pixelSize: 12 }
                Field {
                    id: meField
                    objectName: "friendMe"
                    height: 36
                    text: hub.fr.me || ""
                    maximumLength: 32
                    onEditingFinished: if (text.trim() && text.trim() !== hub.fr.me) hub.frCall({ op: "friend-name", name: text.trim() })
                }
            }
        }
    }
    Note {
        visible: !fl.brief && hub.frLoaded && !(hub.fr.online && hub.fr.inbox)
        kind: "warn"
        title: hub.fr.online ? hub.tr("Запросы по вашему коду пока не доходят") : hub.tr("Нет связи с сервером встреч")
        text: hub.fr.online ? hub.tr("Восстанавливаю код у сервера встреч, обычно это до минуты. Если открыта вторая копия Together, закройте её.") : hub.tr("Запросы в друзья и «Позвать» сейчас не работают. Можно играть по приглашению.")
    }
    Column {
        visible: !(hub.fr.list || []).length
        width: parent.width; spacing: 5; topPadding: 4; bottomPadding: 4
        LabelText { width: parent.width; text: hub.tr("Пока никого"); font.weight: Font.DemiBold }
        LabelText { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 13; color: hub.dim; lineHeight: 1.15; text: hub.tr("Введите код друга или отправьте ему свой. Это нужно один раз: дальше вы зовёте друг друга одной кнопкой.") }
    }
    Column {
        width: parent.width; spacing: 6
        visible: (hub.fr.list || []).length > 0
        Repeater {
            model: fl.brief ? (hub.fr.list || []).filter(f => !f.blocked).slice(0, 4) : hub.fr.list || []
            Rectangle {
                id: row
                readonly property string st: (hub.fr.status || {})[modelData.id] || ""
                readonly property bool more: fl.opened === modelData.id
                width: parent.width; height: 62; radius: 18
                color: st ? Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, hub.light ? 0.22 : 0.1) : over.hovered || more ? hub.raised : Qt.rgba(hub.raised.r, hub.raised.g, hub.raised.b, 0.5)
                border.color: hub.mintInk; border.width: 0
                Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } }
                HoverHandler { id: over }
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
                    anchors.fill: parent; anchors.leftMargin: 12; anchors.rightMargin: 8; spacing: 6
                    Avatar { size: 40; name: modelData.name; quiet: !!modelData.blocked; ring: row.st !== ""; dot: row.st ? hub.mint : "transparent"; Layout.rightMargin: 7 }
                    Column {
                        Layout.fillWidth: true
                        spacing: 2
                        Row {
                            width: parent.width; spacing: 6
                            LabelText { width: Math.min(implicitWidth, parent.width - 22); text: modelData.name; font.weight: Font.DemiBold; font.pixelSize: 15; color: modelData.blocked ? hub.dim : hub.ink }
                            NavIcon { visible: !!modelData.fav; name: "starred"; width: 13; height: 13; color: hub.warnInk; anchors.verticalCenter: parent.verticalCenter }
                        }
                        // 11.0: how many sessions and when the last one was; 13.4: the version when it is old
                        LabelText {
                            width: parent.width; font.pixelSize: 12
                            color: row.st ? hub.mintInk : modelData.old ? hub.warnInk : hub.dim
                            font.weight: row.st ? Font.DemiBold : Font.Normal
                            text: modelData.blocked ? hub.tr("заблокирован") : row.st === "host" ? hub.tr("зовёт играть") : row.st === "want" ? hub.tr("хочет поиграть") : modelData.old ? hub.tr("старая версия Together") + (modelData.ver ? " · " + modelData.ver : "") : hub.friendSeen(modelData)
                        }
                    }
                    Btn {
                        objectName: "friendShow"; visible: !row.more && !modelData.blocked && !(fl.brief && row.st === "host"); implicitHeight: 38
                        highlight: row.st === "want"
                        glyph: "cast"; text: hub.narrow ? "" : hub.tr("Позвать"); Accessible.name: hub.tr("Позвать")
                        ToolTip.visible: hovered; ToolTip.delay: 400; ToolTip.text: hub.tr("Показать свою Veyra: у друга появится кнопка «Подключиться»")
                        onClicked: hub.friendShow(modelData.id)
                    }
                    Btn {
                        objectName: "friendJoin"; visible: !row.more && !modelData.blocked && !(fl.brief && row.st === "want"); implicitHeight: 38
                        highlight: row.st === "host"
                        glyph: "right"; text: hub.narrow ? "" : hub.tr("Подключиться"); Accessible.name: hub.tr("Подключиться")
                        ToolTip.visible: hovered; ToolTip.delay: 400; ToolTip.text: hub.tr("Смотреть Veyra друга: если он ещё не показывает, у него появится «хочет поиграть»")
                        onClicked: hub.friendJoin(modelData.id)
                    }
                    IconBtn {
                        objectName: "friendFav"; visible: row.more
                        glyph: modelData.fav ? "starred" : "star"; tint: modelData.fav ? hub.warnInk : hub.sub
                        tip: modelData.fav ? hub.tr("Убрать из избранного") : hub.tr("В избранное")
                        onClicked: hub.frCall({ op: "friend-fav", id: modelData.id, on: !modelData.fav })
                    }
                    IconBtn {
                        objectName: "friendBlock"; visible: row.more
                        glyph: "block"; tint: modelData.blocked ? hub.badInk : hub.sub
                        tip: modelData.blocked ? hub.tr("Разблокировать") : hub.tr("Заблокировать: друг не сможет подключиться, и вы к нему тоже")
                        onClicked: hub.frCall({ op: "friend-block", id: modelData.id, on: !modelData.blocked })
                    }
                    Btn {
                        objectName: "friendDelete"; visible: row.more; flat: true; danger: true; implicitHeight: 38; glyph: "trash"
                        text: fl.sure === modelData.id ? hub.tr("Удалить?") : ""
                        Accessible.name: hub.tr("Удалить")
                        onClicked: if (fl.sure === modelData.id) { fl.opened = ""; hub.frCall({ op: "friend-remove", id: modelData.id }) } else { fl.sure = modelData.id; sureTimer.restart() }
                    }
                    IconBtn { objectName: "friendMore"; visible: !fl.brief; glyph: row.more ? "x" : "more"; tip: row.more ? hub.tr("Закрыть") : hub.tr("Ещё"); onClicked: { fl.sure = ""; fl.opened = row.more ? "" : modelData.id } }
                }
            }
        }
    }
    // 11.3: add a friend by code, no session needed (friendcall.go)
    RowLayout {
        width: parent.width; spacing: 9
        Field {
            id: codeField
            objectName: "friendCodeIn"
            Layout.fillWidth: true; Layout.maximumWidth: 360; implicitHeight: 42; Layout.preferredHeight: 42
            placeholderText: hub.tr("Код друга")
            maximumLength: 12
            font.capitalization: text ? Font.AllUppercase : Font.MixedCase
            font.pixelSize: 14; font.weight: text ? Font.DemiBold : Font.Normal; font.letterSpacing: text ? 1.5 : 0
            onAccepted: if (addBtn.enabled) addBtn.clicked()
        }
        Btn {
            id: addBtn
            objectName: "friendAdd"
            glyph: "plus"; text: hub.tr("Добавить"); highlight: enabled
            enabled: codeField.text.replace(/[\s-]/g, "").length === 8 && !hub.fr.asking
            onClicked: { hub.frCall({ op: "friend-add", code: codeField.text }); codeField.text = "" }
        }
        Item { Layout.fillWidth: true }
    }
    LabelText {
        visible: !!hub.fr.callNote
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 13; color: hub.mintInk
        text: hub.trGo(hub.fr.callNote || "")
    }
    LabelText {
        visible: !fl.brief && (hub.fr.list || []).length > 0
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim; lineHeight: 1.15
        text: hub.tr("«Позвать» — вы показываете игру, у друга сразу появляется кнопка «Подключиться». «Подключиться» — вы идёте к другу; если он ещё не показывает, он увидит, что вы хотите поиграть. Писать в чат не нужно, важно только, чтобы Veyra Together была открыта у обоих.")
    }
}
