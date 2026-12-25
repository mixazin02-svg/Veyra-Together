// SPDX-License-Identifier: GPL-3.0-only
// 15.0: the start page is one friend: the one who calls, or the one you played
// with last. 17.0: the last game with them fills the window (Backdrop.qml), the
// friends stand along the bottom as pictures; the last place, a plus, is for a
// game by code. Without friends that is the whole page.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Item {
    id: fs
    property real tall: 480
    property string picked: "" // the id of a friend, or "+"
    readonly property var list: hub.nativeGuest ? (hub.fr.list || []).filter(f => !f.blocked) : []
    readonly property bool alone: list.length === 0
    readonly property bool byCode: alone || picked === "+"
    function call(f) { return f ? (hub.fr.status || {})[f.id] || "" : "" }
    readonly property string caller: { for (const f of list) if (call(f)) return f.id; return "" }
    readonly property var one: byCode ? ({ id: "", name: "" }) : list.find(f => f.id === picked) || list.find(f => f.id === caller) || list[0]
    readonly property int at: byCode ? list.length : Math.max(0, list.findIndex(f => f.id === one.id))
    readonly property string st: call(one)
    readonly property string who: one.id
    // the side you were on the last time is the likely one now
    readonly property bool visits: { const h = one.history || []; return h.length > 0 && h[h.length - 1].role === "guest" }
    onCallerChanged: if (caller) picked = "" // a call comes first by itself
    onWhoChanged: { if (who !== picked) moved.restart(); if (hub.motion) change.restart() }
    Timer { id: moved; interval: 500 } // a call has just taken the place: this click was meant for the friend before
    function pick(i) { picked = i >= list.length ? "+" : list[i].id }
    function step(n) { pick((at + n + list.length + 1) % (list.length + 1)) }
    Binding { target: hub; property: "lookingAt"; value: fs.who }
    Binding { target: hub; property: "visiting"; value: fs.visits }
    Layout.fillWidth: true
    Layout.preferredHeight: Math.max(alone ? 380 : 356, tall)
    readonly property bool wide: width >= 700
    // the row: one width for all, the chosen one stands taller
    // (as large as the height allows, but so that six places fit when there are six)
    readonly property int places: Math.min(6, list.length + 1)
    readonly property int small: Math.round(Math.max(139, Math.min(Math.max(78, Math.min(150, height * 0.165)) * 16 / 9, (rowRoom - gap * (places - 1)) / (places + 0.24))))
    readonly property int large: Math.round(small * 1.24)
    readonly property int gap: 20
    readonly property int ground: height - 54 // the line the pictures stand on
    readonly property bool roomy: width > 840 // the check stands beside the row, not over it
    readonly property int pillRoom: 250
    readonly property real rowRoom: width - (roomy ? pillRoom : 0)
    readonly property int fit: Math.max(2, Math.floor((rowRoom - (large - small) + gap + 1) / (small + gap)))
    readonly property int shown: Math.min(list.length, fit - 1)
    readonly property int first: Math.max(0, Math.min(at - Math.floor(shown / 2), list.length - shown))
    function spot(i) { return (i - first) * (small + gap) + (i > at ? large - small : 0) }
    Column {
        id: middle
        readonly property real room: fs.wide ? fs.width * 0.58 : fs.width
        width: room
        // the words stand between the menu and the row, a little nearer to the row
        y: Math.max(0, ((fs.alone ? fs.height - add.height : fs.ground - fs.large * 9 / 16) - height) * 0.60)
        spacing: 0
        transform: Translate { id: lift }
        ParallelAnimation {
            id: change
            NumberAnimation { target: middle; property: "opacity"; from: 0; to: 1; duration: 300; easing.type: Easing.OutCubic }
            NumberAnimation { target: lift; property: "x"; from: -18; to: 0; duration: 380; easing.type: Easing.OutCubic }
        }
        HeroTitle {
            objectName: "stageTitle"
            still: true
            room: middle.room; most: hub.titleSize; least: Math.min(40, hub.titleSize)
            text: fs.byCode ? (fs.alone ? hub.tr("С кем играем?") : hub.tr("Играть по коду"))
                : fs.one.name + (fs.st === "host" ? hub.tr(" зовёт играть") : fs.st === "want" ? hub.tr(" хочет играть") : hub.friendHere(fs.one) === "here" ? hub.tr(" в сети") : hub.friendHere(fs.one) === "play" ? hub.tr(" уже играет") : "")
        }
        Item { width: 1; height: fs.height < 560 ? 6 : 12 }
        LabelText {
            width: fs.wide ? Math.min(middle.room, 620) : parent.width; wrapMode: Text.Wrap; maximumLineCount: 3; lineHeight: 1.25
            font.pixelSize: fs.height < 560 || !fs.wide ? 17 : 22; color: fs.one.old && !fs.st ? hub.warnInk : hub.sub
            text: fs.byCode ? (fs.alone ? hub.tr("Позовите друга на свою консоль или зайдите к нему. Код из шести цифр нужен только в первый раз.") : hub.tr("Для тех, кого нет в друзьях: один говорит шесть цифр, другой их вводит."))
                : fs.st === "host" ? hub.tr("Игра уже идёт, вас ждут.") : fs.st === "want" ? hub.tr("Друг ждёт, когда вы покажете свою игру.")
                : fs.one.old ? hub.tr("У друга старая версия Together") + (fs.one.ver ? " · " + fs.one.ver : "")
                : (hub.friendHere(fs.one) === "bell" ? hub.tr("Veyra закрыта, но звонок услышит. ") : hub.friendHere(fs.one) ? "" : hub.tr("Сейчас не в сети. ")) + hub.friendLast(fs.one)
        }
        Item { width: 1; height: fs.height < 560 ? 18 : 30 }
        Flow {
            width: parent.width; spacing: 14
            readonly property int tall: fs.height < 520 ? 56 : 64
            Btn {
                id: show
                objectName: "stageShow"; implicitHeight: parent.tall
                visible: !fs.byCode && fs.st !== "host"
                glyph: "phone"; text: hub.tr("Позвать к себе")
                live: fs.st === "want"; highlight: !fs.visits
                onClicked: if (!moved.running) hub.friendShow(fs.who)
            }
            Btn {
                id: join
                objectName: "stageJoin"; implicitHeight: parent.tall
                visible: !fs.byCode && fs.st !== "want"
                glyph: "pad"; text: fs.st === "host" ? hub.tr("Подключиться") : hub.tr("Поиграть у друга")
                live: fs.st === "host"; highlight: fs.visits
                onClicked: if (!moved.running) hub.friendJoin(fs.who)
            }
            Btn { visible: fs.st !== ""; implicitHeight: parent.tall; text: hub.tr("Позже"); onClicked: hub.frCall({ op: "friend-hide", id: fs.who }) }
            Btn { objectName: visible ? "chooseHost" : ""; visible: fs.byCode; enabled: hub.nativeGuest; implicitHeight: parent.tall; highlight: true; glyph: "phone"; text: hub.tr("Позвать к себе"); onClicked: hub.startOwner() }
            Btn { objectName: visible ? "chooseGuest" : ""; visible: fs.byCode; enabled: hub.nativeGuest; implicitHeight: parent.tall; glyph: "keys"; text: hub.tr("У меня есть код"); onClicked: hub.startGuest() }
            Btn { objectName: visible ? "stageFriends" : ""; visible: fs.byCode && !fs.alone; implicitHeight: parent.tall; glyph: "friends"; text: hub.tr("Добавить друга"); onClicked: hub.go("friends") }
        }
    }
    // the plus is one more place in the row
    Repeater {
        model: fs.alone ? 0 : fs.list.length + 1
        AbstractButton {
            id: place
            readonly property bool plus: index >= fs.list.length
            objectName: plus ? "stageAdd" : "stagePick"
            readonly property var f: fs.list[index] || ({ id: "", name: "" })
            readonly property bool on: index === fs.at
            readonly property bool fits: plus || index >= fs.first && index < fs.first + fs.shown
            readonly property int slot: plus ? fs.first + fs.shown : index
            readonly property string calls: plus ? "" : fs.call(f)
            width: fs.large; height: Math.round(fs.large * 9 / 16)
            transformOrigin: Item.BottomLeft
            x: (slot - fs.first) * (fs.small + fs.gap) + (index > fs.at ? fs.large - fs.small : 0); y: fs.ground - height
            scale: (on ? 1 : hovered && hub.motion ? 1.04 : 1) * (on ? fs.large : fs.small) / fs.large
            opacity: fits ? 1 : 0
            visible: opacity > 0.01
            enabled: fits
            Behavior on x { enabled: hub.motion; NumberAnimation { duration: 320; easing.type: Easing.OutCubic } }
            Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 320; easing.type: Easing.OutCubic } }
            Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 220 } }
            hoverEnabled: true
            Accessible.name: plus ? hub.tr("Играть по коду") : f.name
            onClicked: fs.pick(index)
            onDoubleClicked: if (on && !plus) { if (fs.visits || fs.st === "host") hub.friendJoin(f.id); else hub.friendShow(f.id) }
            Keys.onLeftPressed: { fs.step(-1); nextItemInFocusChain(false).forceActiveFocus(Qt.BacktabFocusReason) }
            Keys.onRightPressed: { fs.step(1); nextItemInFocusChain(true).forceActiveFocus(Qt.TabFocusReason) }
            background: Rectangle {
                // the chosen one has a frame around it, as on a console
                anchors.fill: parent; anchors.margins: -8; radius: 18; color: "transparent"
                border.width: place.on ? 4 : 5; border.color: hub.ink
                opacity: place.on || place.visualFocus ? 1 : 0; visible: opacity > 0
                Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 200 } }
            }
            contentItem: Item {
                Loader { anchors.fill: parent; active: !place.plus; sourceComponent: FriendTile { f: place.f; round: 12; calling: place.calls !== "" && !place.on } }
                Rectangle {
                    visible: place.plus; anchors.fill: parent; radius: 12; color: place.hovered ? hub.lift : hub.raised
                    NavIcon { anchors.centerIn: parent; width: 36; height: 36; name: "plus" }
                }
            }
            HoverHandler { enabled: !place.on; cursorShape: Qt.PointingHandCursor }
        }
    }
    // the words under the pictures stand still while those grow
    Repeater {
        model: fs.alone ? 0 : fs.list.length + 1
        Column {
            readonly property bool plus: index >= fs.list.length
            readonly property var f: fs.list[index] || ({ id: "", name: "" })
            readonly property string calls: plus ? "" : fs.call(f)
            readonly property int slot: plus ? fs.first + fs.shown : index
            readonly property int rest: fs.list.length - fs.shown
            visible: plus || index >= fs.first && index < fs.first + fs.shown
            width: index === fs.at ? fs.large : fs.small
            x: (slot - fs.first) * (fs.small + fs.gap) + (index > fs.at ? fs.large - fs.small : 0); y: fs.ground + (index === fs.at ? 14 : 10)
            spacing: 0
            Behavior on x { enabled: hub.motion; NumberAnimation { duration: 320; easing.type: Easing.OutCubic } }
            Behavior on y { enabled: hub.motion; NumberAnimation { duration: 320; easing.type: Easing.OutCubic } }
            LabelText { width: parent.width; text: parent.plus ? hub.tr("По коду") : parent.f.name; font.pixelSize: 17; font.letterSpacing: -0.2; font.weight: Font.DemiBold }
            LabelText {
                width: parent.width; font.pixelSize: 14; font.weight: parent.calls ? Font.Bold : Font.Medium
                color: parent.calls || !parent.plus && hub.friendHere(parent.f) === "here" ? hub.mintInk : hub.sub
                text: parent.plus ? (parent.rest > 0 ? hub.tr("ещё друзей: ") + parent.rest : hub.tr("или новый друг")) : parent.calls === "host" ? hub.tr("зовёт играть") : parent.calls === "want" ? hub.tr("хочет играть") : hub.friendWhen(parent.f)
            }
        }
    }
    // nobody yet: your code and the field for theirs, in the same place
    AddFriend { id: add; objectName: visible ? "addFriend" : ""; visible: fs.alone && hub.nativeGuest; bare: true; width: fs.wide ? Math.min(parent.width - (hub.slim ? 0 : fs.pillRoom), 860) : parent.width; y: fs.height - height }
    CheckPill {
        id: pill
        anchors { right: parent.right; rightMargin: -18 } // its words end where the page ends
        y: fs.roomy && !(fs.alone && hub.slim) ? fs.height - height + 6 : -6
    }
}
