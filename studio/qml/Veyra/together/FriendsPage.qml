// SPDX-License-Identifier: GPL-3.0-only
// 10.7 / 13.4: the friends, each a tile. 18.0: the wave in their colours around
// their sign (a line while they are away), the hours together as dots, and one
// button to call them or to go to them.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import Together 1.0
import ".."
ColumnLayout {
    id: fl
    objectName: "friendsCard"
    spacing: hub.gap
    readonly property var list: hub.fr.list || []
    // 11.2: ids already on screen: only a friend who was not there before rises
    // in, the first fill shows everyone still.
    property var known: null
    property string opened: "" // the tile whose extra actions are shown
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
    Grid {
        id: tiles
        visible: fl.list.length > 0
        Layout.fillWidth: true
        // as many as fit, but one or two friends do not stretch over the whole window
        columns: Math.max(1, Math.floor((width + spacing) / ((width < 640 ? 250 : 282) + spacing)))
        spacing: hub.gap
        readonly property real cell: Math.min(440, (width - (columns - 1) * spacing) / columns - 0.01)
        Repeater {
            model: fl.list.length
            Card {
                id: tile
                readonly property var f: fl.list[index] || ({ id: "", name: "" })
                readonly property string st: (hub.fr.status || {})[f.id] || ""
                readonly property string here: hub.friendHere(f)
                readonly property bool more: fl.opened === f.id
                readonly property int pad: hub.slim ? 18 : 22
                readonly property real top0: hub.height < 700 ? 150 : 190
                readonly property real hours: (f.total || 0) / 3600
                readonly property int each: { for (const n of [1, 2, 5, 10, 25]) if (hours <= 42 * n) return n; return 100 }
                width: tiles.cell; height: top0 + body.height + pad
                transform: Translate { id: slide }
                Component.onCompleted: if (hub.motion && fl.isNew(f.id)) arrive.start()
                ParallelAnimation {
                    id: arrive
                    NumberAnimation { target: tile; property: "opacity"; from: 0; to: 1; duration: 260; easing.type: Easing.OutCubic }
                    NumberAnimation { target: slide; property: "y"; from: 24; to: 0; duration: 360; easing.type: Easing.OutCubic }
                }
                Wave {
                    width: parent.width; height: tile.top0
                    who: tile.f.id; pitch: 9
                    flat: !!tile.f.blocked || !tile.here && !tile.st; lively: tile.st !== ""; middle: 0.5
                    hole: Qt.rect(face.x - 12, face.y - 12, face.width + 24, face.height + 24); soft: 26
                    below: Qt.point(0.86, 1)
                }
                Sign { id: face; size: tile.top0 * 0.6; x: (parent.width - width) / 2; y: (tile.top0 - height) / 2; f: tile.f; quiet: !!tile.f.blocked || !tile.here && !tile.st }
                Column {
                    id: body
                    x: tile.pad; y: tile.top0; width: parent.width - 2 * x; spacing: 0
                    Row {
                        spacing: 8
                        HeadText { width: Math.min(implicitWidth, body.width - (star.visible ? 26 : 0)); text: tile.f.name; size: 24; color: tile.f.blocked || !tile.here && !tile.st ? hub.sub : hub.ink }
                        NavIcon { id: star; visible: !!tile.f.fav; name: "starred"; width: 17; height: 17; color: hub.warnInk; anchors.verticalCenter: parent.verticalCenter }
                    }
                    // 13.4: the version when it is old
                    LabelText {
                        width: parent.width; topPadding: 3; font.pixelSize: 14
                        color: tile.f.old && !tile.st ? hub.warnInk : tile.st ? hub.ink : hub.sub
                        text: tile.f.blocked ? hub.tr("заблокирован") : tile.st === "host" ? hub.tr("зовёт играть") : tile.st === "want" ? hub.tr("хочет играть") : tile.f.old ? hub.tr("старая версия") + (tile.f.ver ? " · " + tile.f.ver : "") : tile.here ? hub.friendWhen(tile.f) + (hub.lastGame(tile.f) ? hub.tr(", играли ") + hub.dayOf(hub.lastGame(tile.f).at) : "") : hub.lastGame(tile.f) ? hub.tr("не в сети, играли ") + hub.dayOf(hub.lastGame(tile.f).at) : hub.tr("ещё не играли")
                    }
                    Item { width: 1; height: 18 }
                    DotBar {
                        columns: 14; rows: 3; lines: true; pitch: Math.max(8, Math.floor(body.width / 14)); one: tile.each
                        value: Math.ceil(tile.hours / tile.each - 0.3) * tile.each; color: tile.f.blocked || !tile.here && !tile.st ? hub.away : hub.toneOf(tile.f.id)
                    }
                    LabelText { width: parent.width; topPadding: 8; font.pixelSize: 13; color: hub.sub; text: !tile.f.total ? hub.tr("точка — час вместе") : tile.hours < 1 ? hub.spanOf(tile.f.total) + hub.tr(" вместе") : hub.hoursSaid(Math.round(tile.hours)) + (tile.each > 1 ? hub.tr(", точка — ") + tile.each + hub.tr(" ч") : "") }
                    Item { width: 1; height: 16 }
                    Row {
                        id: acts
                        width: parent.width; spacing: 8
                        readonly property bool two: !tile.more && !tile.f.blocked && tile.st === ""
                        Btn {
                            id: callIt; objectName: "friendShow"; visible: !tile.more && !tile.f.blocked && tile.st !== "host"; implicitHeight: 50
                            width: acts.two ? (acts.width - 8) * 0.52 : acts.width
                            live: tile.st === "want"; highlight: tile.here === "here"; text: hub.tr("Позвать")
                            Tip { on: callIt.hovered; wait: 700; text: hub.tr("Показать свою Veyra: у друга появится кнопка «Подключиться»") }
                            onClicked: hub.friendShow(tile.f.id)
                        }
                        Btn {
                            id: goThere; objectName: "friendJoin"; visible: !tile.more && !tile.f.blocked && tile.st !== "want"; implicitHeight: 50
                            width: acts.two ? (acts.width - 8) * 0.48 : acts.width
                            live: tile.st === "host"; text: tile.st === "host" ? hub.tr("Подключиться") : hub.tr("В гости")
                            Tip { on: goThere.hovered; wait: 700; text: hub.tr("Смотреть Veyra друга: если показа ещё нет, у друга появится «хочет играть»") }
                            onClicked: hub.friendJoin(tile.f.id)
                        }
                        Btn { visible: !tile.more && !!tile.f.blocked; width: acts.width; implicitHeight: 50; text: hub.tr("Разблокировать"); onClicked: hub.frCall({ op: "friend-block", id: tile.f.id, on: false }) }
                        IconBtn {
                            objectName: "friendFav"; visible: tile.more; solid: true; implicitWidth: 50; implicitHeight: 50
                            glyph: tile.f.fav ? "starred" : "star"; tint: tile.f.fav ? hub.warnInk : hub.ink
                            tip: tile.f.fav ? hub.tr("Убрать из избранного") : hub.tr("В избранное")
                            onClicked: hub.frCall({ op: "friend-fav", id: tile.f.id, on: !tile.f.fav })
                        }
                        IconBtn {
                            objectName: "friendBlock"; visible: tile.more; solid: true; implicitWidth: 50; implicitHeight: 50
                            glyph: "block"; tint: tile.f.blocked ? hub.badInk : hub.ink
                            tip: tile.f.blocked ? hub.tr("Разблокировать") : hub.tr("Заблокировать: друг не сможет подключиться, и вы к нему тоже")
                            onClicked: hub.frCall({ op: "friend-block", id: tile.f.id, on: !tile.f.blocked })
                        }
                        Btn {
                            objectName: "friendDelete"; visible: tile.more; danger: true; width: acts.width - 116; implicitHeight: 50
                            text: fl.sure === tile.f.id ? hub.tr("Точно?") : hub.tr("Удалить")
                            onClicked: if (fl.sure === tile.f.id) { fl.opened = ""; hub.frCall({ op: "friend-remove", id: tile.f.id }) } else { fl.sure = tile.f.id; sureTimer.restart() }
                        }
                    }
                }
                IconBtn { objectName: "friendMore"; anchors { right: parent.right; top: parent.top; margins: 10 } glyph: tile.more ? "x" : "more"; tip: tile.more ? hub.tr("Закрыть") : hub.tr("Ещё"); onClicked: { fl.sure = ""; fl.opened = tile.more ? "" : tile.f.id } }
            }
        }
    }
    Card {
        visible: !fl.list.length
        Layout.fillWidth: true; Layout.preferredHeight: 300
        clip: true
        Wave { anchors.fill: parent; pitch: 10; flat: true; middle: 0.26 }
        Column {
            anchors { left: parent.left; right: parent.right; bottom: parent.bottom; margins: hub.slim ? 20 : 30 }
            spacing: 12
            DotTitle { room: parent.width; most: 84; text: hub.tr("Пока никого") }
            LabelText {
                width: Math.min(parent.width, 720); wrapMode: Text.Wrap; color: hub.sub; font.pixelSize: 16; lineHeight: 1.25
                text: hub.tr("Введите код друга или отправьте ему свой. Это нужно один раз, дальше вы зовёте друг друга одной кнопкой.")
            }
        }
    }
    GridLayout {
        Layout.fillWidth: true
        columns: fl.width >= 1100 ? 3 : 1; columnSpacing: hub.gap; rowSpacing: hub.gap
        AddFriend { Layout.fillWidth: true; Layout.columnSpan: parent.columns > 1 ? 2 : 1; Layout.preferredWidth: 2 }
        Tile {
            id: meTile
            title: hub.tr("Вас видят так")
            Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.preferredHeight: 132
            Field {
                objectName: "friendMe"
                x: meTile.pad; y: meTile.top0 + Math.max(0, (meTile.height - meTile.top0 - meTile.pad - height) / 2)
                width: Math.min(meTile.width - 2 * meTile.pad, 460); implicitHeight: 50
                font.pixelSize: 17
                placeholderText: hub.tr("Ваше имя")
                text: hub.fr.me || ""
                maximumLength: 32
                onEditingFinished: if (text.trim() && text.trim() !== hub.fr.me) hub.frCall({ op: "friend-name", name: text.trim() })
            }
        }
    }
}
