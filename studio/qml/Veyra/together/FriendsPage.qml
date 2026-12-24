// SPDX-License-Identifier: GPL-3.0-only
// 11.0: the friends: call one or go to one; the rest (favourite, block,
// delete) is behind "···". 15.0: every friend is a tile with a face; under them
// how to add one and the name they see.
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
    Grid {
        id: tiles
        visible: fl.list.length > 0
        Layout.fillWidth: true
        columns: Math.max(1, Math.floor((fl.width + 18) / 308))
        spacing: 18
        readonly property real cell: Math.floor((fl.width - (columns - 1) * spacing) / columns)
        Repeater {
            model: fl.list
            Rectangle {
                id: row
                readonly property string st: (hub.fr.status || {})[modelData.id] || ""
                readonly property bool more: fl.opened === modelData.id
                readonly property bool flat: tiles.columns === 1 // one column: a low tile, the face on the left
                width: tiles.cell; height: flat ? 168 : 292; radius: 38
                color: st ? Qt.tint(hub.paper, Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, hub.light ? 0.4 : 0.22)) : over.hovered || more ? hub.raised : hub.paper
                Behavior on color { enabled: hub.motion; ColorAnimation { duration: 160 } }
                HoverHandler { id: over }
                transform: Translate { id: slide }
                Component.onCompleted: if (hub.motion && fl.isNew(modelData.id)) arrive.start()
                ParallelAnimation {
                    id: arrive
                    NumberAnimation { target: row; property: "opacity"; from: 0; to: 1; duration: 260; easing.type: Easing.OutCubic }
                    NumberAnimation { target: slide; property: "y"; from: 30; to: 0; duration: 420; easing.type: Easing.OutBack }
                }
                Avatar {
                    id: face
                    x: row.flat ? 24 : (row.width - width) / 2; y: row.flat ? 20 : 26
                    size: row.flat ? 64 : 104; name: modelData.name; quiet: !!modelData.blocked; ring: row.st !== ""; happy: ring; asleep: !ring && !hub.friendHere(modelData); dot: hub.friendDot(modelData)
                }
                Column {
                    x: row.flat ? face.x + face.width + 18 : 20; width: row.width - x - (row.flat ? 70 : 20)
                    y: row.flat ? face.y + (face.height - height) / 2 : face.y + face.height + 14
                    spacing: 2
                    Row {
                        x: row.flat ? 0 : (parent.width - width) / 2; spacing: 7
                        LabelText { width: Math.min(implicitWidth, row.width - 90); text: modelData.name; font.weight: Font.DemiBold; font.pixelSize: 20; font.family: hub.display; font.letterSpacing: -0.4; color: modelData.blocked ? hub.dim : hub.ink }
                        NavIcon { visible: !!modelData.fav; name: "starred"; width: 15; height: 15; color: hub.warnInk; anchors.verticalCenter: parent.verticalCenter }
                    }
                    // 11.0: how many sessions and when the last one was; 13.4: the version when it is old
                    LabelText {
                        width: parent.width; font.pixelSize: 14; horizontalAlignment: row.flat ? Text.AlignLeft : Text.AlignHCenter
                        color: row.st || hub.friendHere(modelData) === "here" && !modelData.old ? hub.mintInk : modelData.old ? hub.warnInk : hub.dim
                        font.weight: row.st ? Font.DemiBold : Font.Normal
                        text: modelData.blocked ? hub.tr("заблокирован") : row.st === "host" ? hub.tr("зовёт играть") : row.st === "want" ? hub.tr("хочет поиграть") : modelData.old ? hub.tr("старая версия") + (modelData.ver ? " · " + modelData.ver : "") : hub.friendSeen(modelData)
                    }
                }
                IconBtn { objectName: "friendMore"; anchors { right: parent.right; top: parent.top; margins: 14 } glyph: row.more ? "x" : "more"; tip: row.more ? hub.tr("Закрыть") : hub.tr("Ещё"); onClicked: { fl.sure = ""; fl.opened = row.more ? "" : modelData.id } }
                RowLayout {
                    x: 20; width: row.width - 40; height: 48; y: row.height - 68; spacing: 8
                    Btn {
                        objectName: "friendShow"; visible: !row.more && !modelData.blocked && row.st !== "host"; implicitHeight: 48; Layout.fillWidth: true
                        live: row.st === "want"
                        text: hub.tr("Позвать")
                        ToolTip.visible: hovered; ToolTip.delay: 400; ToolTip.text: hub.tr("Показать свою Veyra: у друга появится кнопка «Подключиться»")
                        onClicked: hub.friendShow(modelData.id)
                    }
                    Btn {
                        objectName: "friendJoin"; visible: !row.more && !modelData.blocked && row.st !== "want"; implicitHeight: 48; Layout.fillWidth: true
                        live: row.st === "host"
                        text: hub.tr("Подключиться")
                        ToolTip.visible: hovered; ToolTip.delay: 400; ToolTip.text: hub.tr("Смотреть Veyra друга: если он ещё не показывает, у него появится «хочет поиграть»")
                        onClicked: hub.friendJoin(modelData.id)
                    }
                    Btn { visible: !row.more && !!modelData.blocked; implicitHeight: 48; Layout.fillWidth: true; text: hub.tr("Разблокировать"); onClicked: hub.frCall({ op: "friend-block", id: modelData.id, on: false }) }
                    Item { visible: row.more; Layout.fillWidth: true }
                    IconBtn {
                        objectName: "friendFav"; visible: row.more; solid: true; implicitWidth: 48; implicitHeight: 48
                        glyph: modelData.fav ? "starred" : "star"; tint: modelData.fav ? hub.warnInk : hub.ink
                        tip: modelData.fav ? hub.tr("Убрать из избранного") : hub.tr("В избранное")
                        onClicked: hub.frCall({ op: "friend-fav", id: modelData.id, on: !modelData.fav })
                    }
                    IconBtn {
                        objectName: "friendBlock"; visible: row.more; solid: true; implicitWidth: 48; implicitHeight: 48
                        glyph: "block"; tint: modelData.blocked ? hub.badInk : hub.ink
                        tip: modelData.blocked ? hub.tr("Разблокировать") : hub.tr("Заблокировать: друг не сможет подключиться, и вы к нему тоже")
                        onClicked: hub.frCall({ op: "friend-block", id: modelData.id, on: !modelData.blocked })
                    }
                    Btn {
                        objectName: "friendDelete"; visible: row.more; danger: true; implicitHeight: 48; glyph: "trash"
                        text: fl.sure === modelData.id ? hub.tr("Удалить?") : ""
                        Accessible.name: hub.tr("Удалить")
                        onClicked: if (fl.sure === modelData.id) { fl.opened = ""; hub.frCall({ op: "friend-remove", id: modelData.id }) } else { fl.sure = modelData.id; sureTimer.restart() }
                    }
                    Item { visible: row.more; Layout.fillWidth: true }
                }
            }
        }
    }
    // nobody yet: three who sleep
    Column {
        visible: !fl.list.length
        Layout.fillWidth: true; Layout.topMargin: 10; Layout.bottomMargin: 14; spacing: 10
        Row {
            anchors.horizontalCenter: parent.horizontalCenter; spacing: -14
            Avatar { size: 84; name: "Ж"; asleep: true; anchors.bottom: parent.bottom }
            Avatar { size: 112; name: "Лев"; asleep: true; z: 1 }
            Avatar { size: 84; name: "Аня"; asleep: true; anchors.bottom: parent.bottom }
        }
        Item { width: 1; height: 4 }
        LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: hub.tr("Пока никого"); font.pixelSize: 30; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.9 }
        LabelText { anchors.horizontalCenter: parent.horizontalCenter; width: Math.min(parent.width, 560); horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; color: hub.sub; font.pixelSize: 16; lineHeight: 1.2; text: hub.tr("Введите код друга или отправьте ему свой. Это нужно один раз: дальше вы зовёте друг друга одной кнопкой.") }
    }
    GridLayout {
        Layout.fillWidth: true
        columns: fl.width < 760 ? 1 : 2; columnSpacing: 18; rowSpacing: 18
        AddFriend { Layout.preferredWidth: 1.45; Layout.alignment: Qt.AlignTop }
        SectionCard {
            Layout.preferredWidth: 1; Layout.fillHeight: parent.columns > 1; Layout.alignment: Qt.AlignTop
            title: hub.tr("Вас видят так")
            Item {
                width: parent.width; height: 150
                Avatar { anchors.horizontalCenter: parent.horizontalCenter; size: 144; name: nameField.text.trim() || hub.fr.me || "V"; happy: nameField.activeFocus }
            }
            Field {
                id: nameField
                objectName: "friendMe"
                width: parent.width; implicitHeight: 56
                font.pixelSize: 18; font.weight: Font.DemiBold; horizontalAlignment: Text.AlignHCenter
                placeholderText: hub.tr("Ваше имя")
                text: hub.fr.me || ""
                maximumLength: 32
                onEditingFinished: if (text.trim() && text.trim() !== hub.fr.me) hub.frCall({ op: "friend-name", name: text.trim() })
            }
        }
    }
}
