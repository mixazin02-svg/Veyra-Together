// SPDX-License-Identifier: GPL-3.0-only
// 11.0: the friends: call one or go to one; the rest (favourite, block,
// delete) is behind "···". 17.0: a line for a friend with the picture of your
// last game. Under them how to add one and the name they see.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
ColumnLayout {
    id: fl
    objectName: "friendsCard"
    spacing: 18
    readonly property var list: hub.fr.list || []
    // 11.2: ids already on screen. The list is read again every few seconds
    // and its rows are built anew; only a friend who was not there before
    // slides in, the first fill shows everyone still.
    property var known: null
    property string opened: "" // the row whose extra actions are shown
    property string sure: ""
    function isNew(id) { return known !== null && known[id] !== true }
    function remember() {
        if (!hub.frLoaded) return
        const k = {}
        for (const f of list) k[f.id] = true
        known = k
    }
    Connections { target: hub; function onFrChanged() { Qt.callLater(fl.remember) } }
    Component.onCompleted: Qt.callLater(remember)
    Timer { id: sureTimer; interval: 2500; onTriggered: fl.sure = "" }
    Note {
        visible: hub.frLoaded && !(hub.fr.online && hub.fr.inbox)
        Layout.fillWidth: true; Layout.preferredHeight: visible ? implicitHeight : 0
        kind: "warn"
        title: hub.fr.online ? hub.tr("Запросы по вашему коду пока не доходят") : hub.tr("Нет связи с серверами встреч")
        text: hub.fr.online ? hub.tr("Восстанавливаю код у сервера встреч, обычно это до минуты. Если открыта вторая копия Together, закройте её.") : hub.tr("Запросы в друзья и «Позвать» сейчас не работают. Проверьте интернет, VPN и прокси; связь появится сама.")
    }
    BellOffer { }
    Column {
        id: tiles
        visible: fl.list.length > 0
        Layout.fillWidth: true; Layout.leftMargin: -14; Layout.rightMargin: -14
        spacing: 4
        Repeater {
            model: fl.list
            Item {
                id: row
                readonly property string st: (hub.fr.status || {})[modelData.id] || ""
                readonly property bool more: fl.opened === modelData.id
                readonly property bool slim: fl.width < 760 // the buttons go under the name
                width: tiles.width; height: slim ? 148 : 112
                HoverHandler { id: over }
                Rectangle { anchors.fill: parent; radius: 16; color: hub.raised; opacity: row.st !== "" || over.hovered ? 1 : 0; Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 140 } } }
                transform: Translate { id: slide }
                Component.onCompleted: if (hub.motion && fl.isNew(modelData.id)) arrive.start()
                ParallelAnimation {
                    id: arrive
                    NumberAnimation { target: row; property: "opacity"; from: 0; to: 1; duration: 260; easing.type: Easing.OutCubic }
                    NumberAnimation { target: slide; property: "x"; from: -40; to: 0; duration: 360; easing.type: Easing.OutCubic }
                }
                FriendTile { id: face; x: 14; y: 14; width: row.slim ? 128 : 149; height: row.slim ? 72 : 84; f: modelData; quiet: !!modelData.blocked; calling: row.st !== "" }
                Column {
                    x: face.x + face.width + 22; width: row.slim ? row.width - x - 70 : acts.x - x - 18
                    y: face.y + (face.height - height) / 2
                    spacing: 2
                    Row {
                        spacing: 8
                        HeadText { width: Math.min(implicitWidth, row.width * 0.5); text: modelData.name; size: row.slim ? 21 : 24; color: modelData.blocked ? hub.dim : hub.ink }
                        NavIcon { visible: !!modelData.fav; name: "starred"; width: 17; height: 17; color: hub.warnInk; anchors.verticalCenter: parent.verticalCenter }
                    }
                    // 11.0: how many sessions and when the last one was; 13.4: the version when it is old
                    LabelText {
                        width: parent.width; font.pixelSize: 15
                        color: row.st || hub.friendHere(modelData) === "here" && !modelData.old ? hub.mintInk : modelData.old ? hub.warnInk : hub.sub
                        font.weight: row.st ? Font.Bold : Font.Medium
                        text: modelData.blocked ? hub.tr("заблокирован") : row.st === "host" ? hub.tr("зовёт играть") : row.st === "want" ? hub.tr("хочет играть") : modelData.old ? hub.tr("старая версия") + (modelData.ver ? " · " + modelData.ver : "") : hub.friendSeen(modelData)
                    }
                }
                IconBtn { objectName: "friendMore"; anchors { right: parent.right; rightMargin: 14 } y: face.y + (face.height - height) / 2; glyph: row.more ? "x" : "more"; tip: row.more ? hub.tr("Закрыть") : hub.tr("Ещё"); onClicked: { fl.sure = ""; fl.opened = row.more ? "" : modelData.id } }
                Row {
                    id: acts
                    readonly property int tall: row.slim ? 42 : 48
                    x: row.slim ? face.x : row.width - 72 - width; y: row.slim ? 96 : (row.height - height) / 2
                    height: tall; spacing: 8
                    Btn {
                        id: callIt; objectName: "friendShow"; visible: !row.more && !modelData.blocked && row.st !== "host"; implicitHeight: acts.tall
                        live: row.st === "want"; glyph: "phone"
                        text: hub.tr("Позвать")
                        Tip { on: callIt.hovered; wait: 700; text: hub.tr("Показать свою Veyra: у друга появится кнопка «Подключиться»") }
                        onClicked: hub.friendShow(modelData.id)
                    }
                    Btn {
                        id: goThere; objectName: "friendJoin"; visible: !row.more && !modelData.blocked && row.st !== "want"; implicitHeight: acts.tall
                        live: row.st === "host"; glyph: "pad"
                        text: hub.tr("Подключиться")
                        Tip { on: goThere.hovered; wait: 700; text: hub.tr("Смотреть Veyra друга: если он ещё не показывает, у него появится «хочет играть»") }
                        onClicked: hub.friendJoin(modelData.id)
                    }
                    Btn { visible: !row.more && !!modelData.blocked; implicitHeight: acts.tall; text: hub.tr("Разблокировать"); onClicked: hub.frCall({ op: "friend-block", id: modelData.id, on: false }) }
                    IconBtn {
                        objectName: "friendFav"; visible: row.more; solid: true; implicitWidth: acts.tall; implicitHeight: acts.tall
                        glyph: modelData.fav ? "starred" : "star"; tint: modelData.fav ? hub.warnInk : hub.ink
                        tip: modelData.fav ? hub.tr("Убрать из избранного") : hub.tr("В избранное")
                        onClicked: hub.frCall({ op: "friend-fav", id: modelData.id, on: !modelData.fav })
                    }
                    IconBtn {
                        objectName: "friendBlock"; visible: row.more; solid: true; implicitWidth: acts.tall; implicitHeight: acts.tall
                        glyph: "block"; tint: modelData.blocked ? hub.badInk : hub.ink
                        tip: modelData.blocked ? hub.tr("Разблокировать") : hub.tr("Заблокировать: друг не сможет подключиться, и вы к нему тоже")
                        onClicked: hub.frCall({ op: "friend-block", id: modelData.id, on: !modelData.blocked })
                    }
                    Btn {
                        objectName: "friendDelete"; visible: row.more; danger: true; implicitHeight: acts.tall; glyph: "trash"
                        text: fl.sure === modelData.id ? hub.tr("Удалить?") : ""
                        Accessible.name: hub.tr("Удалить")
                        onClicked: if (fl.sure === modelData.id) { fl.opened = ""; hub.frCall({ op: "friend-remove", id: modelData.id }) } else { fl.sure = modelData.id; sureTimer.restart() }
                    }
                }
            }
        }
    }
    LabelText {
        visible: !fl.list.length
        Layout.fillWidth: true; Layout.maximumWidth: 640; Layout.bottomMargin: 10
        wrapMode: Text.Wrap; color: hub.sub; font.pixelSize: 19; lineHeight: 1.25
        text: hub.tr("Пока никого. Введите код друга или отправьте ему свой: это нужно один раз, дальше вы зовёте друг друга одной кнопкой.")
    }
    AddFriend { Layout.topMargin: fl.list.length ? 14 : 0; title: fl.list.length ? hub.tr("Добавить друга") : ""; hint: "" }
    SectionCard {
        Layout.topMargin: 6
        title: hub.tr("Вас видят так")
        Field {
            id: nameField
            objectName: "friendMe"
            width: Math.min(parent.width, 420); implicitHeight: 56
            font.pixelSize: 19; font.weight: Font.Bold
            placeholderText: hub.tr("Ваше имя")
            text: hub.fr.me || ""
            maximumLength: 32
            onEditingFinished: if (text.trim() && text.trim() !== hub.fr.me) hub.frCall({ op: "friend-name", name: text.trim() })
        }
    }
}
