// SPDX-License-Identifier: GPL-3.0-only
// 11.0: the friends: call one or go to one; the rest (favourite, block,
// delete) is behind "···". 14.0: the list on the left, on the right how to add
// one and the name they see.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
GridLayout {
    id: fl
    objectName: "friendsCard"
    columns: width < 760 ? 1 : 2
    columnSpacing: 16; rowSpacing: 16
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
    Card {
        Layout.fillWidth: true; Layout.preferredWidth: 1.45; Layout.alignment: Qt.AlignTop
        Layout.preferredHeight: Math.max(fl.columns > 1 ? 300 : 0, rows.implicitHeight + 24)
        Column {
            visible: !fl.list.length
            anchors.centerIn: parent; width: parent.width - 60; spacing: 8
            Row { anchors.horizontalCenter: parent.horizontalCenter; spacing: -14; Repeater { model: 3; Rectangle { width: 56; height: 56; radius: 28; color: [hub.raised, hub.lift, hub.raised][index]; border.width: 3; border.color: hub.paper; z: index === 1 ? 1 : 0; NavIcon { anchors.centerIn: parent; name: index === 1 ? "plus" : "friends"; color: index === 1 ? hub.ink : hub.dim } } } }
            Item { width: 1; height: 4 }
            LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: hub.tr("Пока никого"); font.pixelSize: 20; font.weight: Font.DemiBold; font.family: hub.display }
            LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; color: hub.dim; lineHeight: 1.15; text: hub.tr("Введите код друга или отправьте ему свой. Это нужно один раз: дальше вы зовёте друг друга одной кнопкой.") }
        }
        Column {
            id: rows
            visible: fl.list.length > 0
            x: 12; y: 12; width: parent.width - 24; spacing: 2
            Repeater {
                model: fl.list
                Rectangle {
                    id: row
                    readonly property string st: (hub.fr.status || {})[modelData.id] || ""
                    readonly property bool more: fl.opened === modelData.id
                    readonly property bool tight: width < 520
                    width: rows.width; height: 72; radius: 18
                    color: st ? Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, hub.light ? 0.22 : 0.1) : over.hovered || more ? hub.raised : Qt.rgba(hub.raised.r, hub.raised.g, hub.raised.b, 0)
                    Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } }
                    HoverHandler { id: over }
                    transform: Translate { id: slide }
                    Component.onCompleted: if (hub.motion && fl.isNew(modelData.id)) arrive.start()
                    ParallelAnimation {
                        id: arrive
                        NumberAnimation { target: row; property: "opacity"; from: 0; to: 1; duration: 260; easing.type: Easing.OutCubic }
                        NumberAnimation { target: slide; property: "x"; from: -26; to: 0; duration: 380; easing.type: Easing.OutBack }
                    }
                    RowLayout {
                        anchors.fill: parent; anchors.leftMargin: 12; anchors.rightMargin: 8; spacing: 6
                        Avatar { size: 46; name: modelData.name; quiet: !!modelData.blocked; ring: row.st !== ""; dot: hub.friendDot(modelData); Layout.rightMargin: 9 }
                        Column {
                            Layout.fillWidth: true
                            spacing: 2
                            Row {
                                width: parent.width; spacing: 6
                                LabelText { width: Math.min(implicitWidth, parent.width - 22); text: modelData.name; font.weight: Font.DemiBold; font.pixelSize: 16; color: modelData.blocked ? hub.dim : hub.ink }
                                NavIcon { visible: !!modelData.fav; name: "starred"; width: 13; height: 13; color: hub.warnInk; anchors.verticalCenter: parent.verticalCenter }
                            }
                            // 11.0: how many sessions and when the last one was; 13.4: the version when it is old
                            LabelText {
                                width: parent.width; font.pixelSize: 13
                                color: row.st || hub.friendHere(modelData) === "here" && !modelData.old ? hub.mintInk : modelData.old ? hub.warnInk : hub.dim
                                font.weight: row.st ? Font.DemiBold : Font.Normal
                                text: modelData.blocked ? hub.tr("заблокирован") : row.st === "host" ? hub.tr("зовёт играть") : row.st === "want" ? hub.tr("хочет поиграть") : modelData.old ? hub.tr("старая версия") + (modelData.ver ? " · " + modelData.ver : "") : hub.friendSeen(modelData)
                            }
                        }
                        Btn {
                            objectName: "friendShow"; visible: !row.more && !modelData.blocked && row.st !== "host"; implicitHeight: 40
                            live: row.st === "want"
                            glyph: "cast"; text: row.tight ? "" : hub.tr("Позвать"); Accessible.name: hub.tr("Позвать")
                            ToolTip.visible: hovered; ToolTip.delay: 400; ToolTip.text: hub.tr("Показать свою Veyra: у друга появится кнопка «Подключиться»")
                            onClicked: hub.friendShow(modelData.id)
                        }
                        Btn {
                            objectName: "friendJoin"; visible: !row.more && !modelData.blocked && row.st !== "want"; implicitHeight: 40
                            live: row.st === "host"
                            glyph: "pad"; text: row.tight ? "" : hub.tr("Подключиться"); Accessible.name: hub.tr("Подключиться")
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
                            objectName: "friendDelete"; visible: row.more; danger: true; flat: fl.sure !== modelData.id; implicitHeight: 38; glyph: "trash"
                            text: fl.sure === modelData.id ? hub.tr("Удалить?") : ""
                            Accessible.name: hub.tr("Удалить")
                            onClicked: if (fl.sure === modelData.id) { fl.opened = ""; hub.frCall({ op: "friend-remove", id: modelData.id }) } else { fl.sure = modelData.id; sureTimer.restart() }
                        }
                        IconBtn { objectName: "friendMore"; glyph: row.more ? "x" : "more"; tip: row.more ? hub.tr("Закрыть") : hub.tr("Ещё"); onClicked: { fl.sure = ""; fl.opened = row.more ? "" : modelData.id } }
                    }
                }
            }
        }
    }
    ColumnLayout {
        Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.alignment: Qt.AlignTop
        spacing: 16
        AddFriend { }
        BellOffer { }
        SectionCard {
            title: hub.tr("Вас видят так")
            RowLayout {
                width: parent.width; spacing: 14
                Avatar { size: 48; name: hub.fr.me || "V" }
                Field {
                    objectName: "friendMe"
                    Layout.fillWidth: true; Layout.preferredHeight: 44
                    font.pixelSize: 15; font.weight: Font.DemiBold
                    placeholderText: hub.tr("Ваше имя")
                    text: hub.fr.me || ""
                    maximumLength: 32
                    onEditingFinished: if (text.trim() && text.trim() !== hub.fr.me) hub.frCall({ op: "friend-name", name: text.trim() })
                }
            }
        }
        Note {
            visible: hub.frLoaded && !(hub.fr.online && hub.fr.inbox)
            Layout.fillWidth: true; Layout.preferredHeight: visible ? implicitHeight : 0
            kind: "warn"
            title: hub.fr.online ? hub.tr("Запросы по вашему коду пока не доходят") : hub.tr("Нет связи с серверами встреч")
            text: hub.fr.online ? hub.tr("Восстанавливаю код у сервера встреч, обычно это до минуты. Если открыта вторая копия Together, закройте её.") : hub.tr("Запросы в друзья и «Позвать» сейчас не работают. Проверьте интернет, VPN и прокси; связь появится сама.")
        }
    }
}
