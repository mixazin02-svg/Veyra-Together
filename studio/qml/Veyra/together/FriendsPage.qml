// SPDX-License-Identifier: GPL-3.0-only
// 11.0: the friends: call one or go to one; the rest (favourite, block,
// delete) is behind "···". 16.0: a patch panel: a line for a friend with their
// socket; the wire comes from the edge of the window to the line you point at
// and to those who call. Under them how to add one and the name they see.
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
        Layout.fillWidth: true
        readonly property real edge: Math.max(0, (hub.width - fl.width) / 2)
        Repeater {
            model: fl.list
            Item {
                id: row
                readonly property string st: (hub.fr.status || {})[modelData.id] || ""
                readonly property bool more: fl.opened === modelData.id
                readonly property bool slim: fl.width < 700 // the buttons go under the name
                readonly property bool lit: st !== "" || over.hovered && !modelData.blocked
                width: tiles.width; height: slim ? 146 : 104
                Rectangle { width: parent.width; height: index ? 1.5 : 3; color: index ? hub.hair : hub.edge }
                HoverHandler { id: over }
                transform: Translate { id: slide }
                Component.onCompleted: if (hub.motion && fl.isNew(modelData.id)) arrive.start()
                ParallelAnimation {
                    id: arrive
                    NumberAnimation { target: row; property: "opacity"; from: 0; to: 1; duration: 260; easing.type: Easing.OutCubic }
                    NumberAnimation { target: slide; property: "x"; from: -60; to: 0; duration: 420; easing.type: Easing.OutBack }
                }
                Loader {
                    // the wire: painted only for the line that needs it
                    property real reach: row.lit ? 1 : 0
                    Behavior on reach { enabled: hub.motion; NumberAnimation { duration: 260; easing.type: Easing.OutCubic } }
                    active: reach > 0
                    x: -tiles.edge; y: 0; width: tiles.edge + face.x + 12; height: 104
                    sourceComponent: Cable {
                        thick: 13; a: hub.wireA; b: face.tone; kind: face.kind; shaded: false
                        readonly property real e: -50 + (width + 46) * parent.reach
                        way: [e - 420, 66, e - 260, 66, e - 180, 52, e, 52]
                        flow: row.st === "host" ? -1 : row.st === "want" ? 1 : 0; pace: 160
                    }
                }
                Socket {
                    id: face
                    x: row.slim ? 6 : 34; y: 16
                    size: 72; name: modelData.name; quiet: !!modelData.blocked; ring: row.st !== ""; asleep: !ring && !hub.friendHere(modelData); dot: hub.friendDot(modelData)
                }
                Column {
                    x: face.x + face.width + 22; width: row.slim ? row.width - x - 56 : acts.x - x - 18
                    y: face.y + (face.height - height) / 2
                    spacing: 3
                    Row {
                        spacing: 8
                        LabelText { width: Math.min(implicitWidth, row.width * 0.5); text: modelData.name; font.weight: Font.DemiBold; font.pixelSize: row.slim ? 21 : 26; font.family: hub.display; font.letterSpacing: -0.7; color: modelData.blocked ? hub.dim : hub.ink }
                        NavIcon { visible: !!modelData.fav; name: "starred"; width: 17; height: 17; color: hub.warnInk; anchors.verticalCenter: parent.verticalCenter }
                    }
                    // 11.0: how many sessions and when the last one was; 13.4: the version when it is old
                    LabelText {
                        width: parent.width; font.pixelSize: 15
                        color: row.st || hub.friendHere(modelData) === "here" && !modelData.old ? hub.mintInk : modelData.old ? hub.warnInk : hub.dim
                        font.weight: row.st ? Font.DemiBold : Font.Normal
                        text: modelData.blocked ? hub.tr("заблокирован") : row.st === "host" ? hub.tr("зовёт играть") : row.st === "want" ? hub.tr("хочет поиграть") : modelData.old ? hub.tr("старая версия") + (modelData.ver ? " · " + modelData.ver : "") : hub.friendSeen(modelData)
                    }
                }
                IconBtn { id: dots; objectName: "friendMore"; anchors.right: parent.right; y: 30; glyph: row.more ? "x" : "more"; tip: row.more ? hub.tr("Закрыть") : hub.tr("Ещё"); onClicked: { fl.sure = ""; fl.opened = row.more ? "" : modelData.id } }
                Row {
                    id: acts
                    x: row.slim ? face.x + face.width + 22 : row.width - 56 - width; y: row.slim ? 88 : 28
                    height: 48; spacing: 8
                    Btn {
                        objectName: "friendShow"; visible: !row.more && !modelData.blocked && row.st !== "host"; implicitHeight: row.slim ? 44 : 48
                        live: row.st === "want"
                        text: hub.tr("Позвать")
                        ToolTip.visible: hovered; ToolTip.delay: 400; ToolTip.text: hub.tr("Показать свою Veyra: у друга появится кнопка «Подключиться»")
                        onClicked: hub.friendShow(modelData.id)
                    }
                    Btn {
                        objectName: "friendJoin"; visible: !row.more && !modelData.blocked && row.st !== "want"; implicitHeight: row.slim ? 44 : 48
                        live: row.st === "host"
                        text: hub.tr("Подключиться")
                        ToolTip.visible: hovered; ToolTip.delay: 400; ToolTip.text: hub.tr("Смотреть Veyra друга: если он ещё не показывает, у него появится «хочет поиграть»")
                        onClicked: hub.friendJoin(modelData.id)
                    }
                    Btn { visible: !row.more && !!modelData.blocked; implicitHeight: row.slim ? 44 : 48; text: hub.tr("Разблокировать"); onClicked: hub.frCall({ op: "friend-block", id: modelData.id, on: false }) }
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
                }
            }
        }
    }
    // nobody yet: the wire has nowhere to go
    Column {
        visible: !fl.list.length
        Layout.fillWidth: true; Layout.bottomMargin: 18; spacing: 10
        LooseWire { width: parent.width; height: hub.narrow ? 110 : 160 }
        LabelText { width: parent.width; text: hub.tr("Пока никого"); font.pixelSize: 34; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.9 }
        LabelText { width: Math.min(parent.width, 620); wrapMode: Text.Wrap; color: hub.sub; font.pixelSize: 16; lineHeight: 1.2; text: hub.tr("Введите код друга или отправьте ему свой. Это нужно один раз: дальше вы зовёте друг друга одной кнопкой.") }
    }
    GridLayout {
        Layout.fillWidth: true
        Layout.topMargin: 10
        columns: fl.width < 760 ? 1 : 2; columnSpacing: 40; rowSpacing: 18
        AddFriend { Layout.preferredWidth: 1.45; Layout.alignment: Qt.AlignTop }
        SectionCard {
            Layout.preferredWidth: 1; Layout.fillHeight: parent.columns > 1; Layout.alignment: Qt.AlignTop
            title: hub.tr("Вас видят так")
            Item {
                width: parent.width; height: 118
                // your end of the wire
                Cable { readonly property real w: width; x: 0; width: hub.width; height: 150; thick: 18; a: hub.kinOf(nameField.text.trim() || hub.fr.me || "").b; b: hub.kinOf("").b; plug: false; way: [90, 59, 220, 59, 170, 112, 300, 104, 440, 96, 420, 40, w + 60, 62] }
                Socket { y: 4; size: 110; name: nameField.text.trim() || hub.fr.me || "V" }
            }
            Field {
                id: nameField
                objectName: "friendMe"
                width: parent.width; implicitHeight: 56
                font.pixelSize: 18; font.weight: Font.DemiBold
                placeholderText: hub.tr("Ваше имя")
                text: hub.fr.me || ""
                maximumLength: 32
                onEditingFinished: if (text.trim() && text.trim() !== hub.fr.me) hub.frCall({ op: "friend-name", name: text.trim() })
            }
        }
    }
}
