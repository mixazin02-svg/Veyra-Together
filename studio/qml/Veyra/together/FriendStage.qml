// SPDX-License-Identifier: GPL-3.0-only
// 15.0: the start page is one friend: the one who calls, or the one you played
// with last. 18.0: a board of tiles: the friend with the wave in their colours,
// beside it the line to them, the picture, the gamepad and the week together;
// the friends stand along the bottom, the last place is for a game by code.
// Without friends the board holds your code and the field for theirs.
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
    readonly property string here: hub.friendHere(one)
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
    Layout.preferredHeight: wide ? Math.max(alone ? 440 : 430, tall) : board.y + board.height
    readonly property bool wide: width >= 760
    readonly property int gap: hub.gap
    readonly property int rowH: alone ? 0 : height > 620 || !wide ? 112 : 92
    readonly property real mainW: wide ? Math.round((width - gap) * (width > 1040 ? 0.58 : 0.565)) : width
    readonly property real mainH: wide ? height - (rowH ? rowH + gap : 0) : Math.max(300, Math.min(400, tall - 2 * gap - rowH - 100))
    // the row of friends: all of one width, the last place takes what is left
    readonly property int fit: Math.max(2, Math.floor((width + gap) / ((wide ? 196 : 168) + gap)))
    readonly property int shown: Math.min(list.length, fit - 1)
    readonly property int first: Math.max(0, Math.min(at - Math.floor(shown / 2), list.length - shown))
    readonly property real placeW: Math.min(320, (width - gap * shown) / (shown + 1))
    Card {
        id: main
        width: fs.mainW; height: fs.mainH
        color: hub.tile
        readonly property int pad: hub.slim ? 22 : 32
        readonly property bool beside: width > 780 // the buttons stand on the right of the words
        Wave {
            anchors.fill: parent; who: fs.who
            pitch: Math.max(8, Math.min(14, Math.round(main.width / 78)))
            flat: !fs.byCode && !fs.here && !fs.st
            lively: fs.st !== ""
            readonly property real top0: (middle.y + title.height * 0.1) / main.height
            below: Qt.point(Math.max(0.2, top0 - 0.12), Math.min(0.98, top0 + title.height * 0.95 / main.height))
        }
        Column {
            id: middle
            x: main.pad; width: main.width - 2 * main.pad
            y: main.height - height - (hub.slim ? 20 : 28)
            spacing: hub.slim ? 10 : 16
            transform: Translate { id: lift }
            ParallelAnimation {
                id: change
                NumberAnimation { target: middle; property: "opacity"; from: 0; to: 1; duration: 260; easing.type: Easing.OutCubic }
                NumberAnimation { target: lift; property: "y"; from: 12; to: 0; duration: 340; easing.type: Easing.OutCubic }
            }
            DotTitle {
                id: title
                objectName: "stageTitle"
                room: middle.width; most: Math.min(main.width * 0.155, main.height * 0.27); least: 46
                text: fs.byCode ? (fs.alone ? hub.tr("С кем играем?") : hub.tr("По коду")) : fs.one.name
            }
            Item {
                width: parent.width; height: main.beside ? Math.max(words.height, acts.height) : words.height + 16 + acts.height
                LabelText {
                    id: words
                    objectName: "stageWords"
                    width: main.beside ? parent.width - acts.width - 24 : parent.width; wrapMode: Text.Wrap; maximumLineCount: 3; lineHeight: 1.2
                    y: main.beside ? (parent.height - height) / 2 : 0
                    font.pixelSize: hub.slim ? 15 : 17; color: fs.st ? hub.ink : fs.one.old ? hub.warnInk : hub.sub
                    text: fs.byCode ? (fs.alone ? hub.tr("Позовите друга на свою консоль или зайдите к нему. Код из шести цифр нужен только в первый раз.") : hub.tr("Для тех, кого нет в друзьях: один говорит шесть цифр, другой их вводит."))
                        : fs.st === "host" ? hub.tr("Зовёт играть: игра уже идёт, вас ждут.") : fs.st === "want" ? hub.tr("Хочет играть и ждёт, когда вы покажете свою игру.")
                        : fs.one.old ? hub.tr("У друга старая версия Together") + (fs.one.ver ? " · " + fs.one.ver : "")
                        : (fs.here === "bell" ? hub.tr("Veyra закрыта, но звонок услышит. ") : fs.here === "play" ? hub.tr("Уже играет. ") : fs.here ? hub.tr("В сети. ") : hub.tr("Сейчас не в сети. ")) + hub.friendLast(fs.one)
                }
                Flow {
                    id: acts
                    readonly property int tall: fs.mainH < 420 ? 48 : 54
                    x: main.beside ? parent.width - width : 0; y: main.beside ? (parent.height - height) / 2 : words.height + 16
                    width: main.beside ? implicitWidth : parent.width; spacing: 8
                    Btn {
                        objectName: "stageShow"; implicitHeight: acts.tall
                        visible: !fs.byCode && fs.st !== "host"
                        text: hub.tr("Позвать к себе")
                        live: fs.st === "want"; highlight: !fs.visits
                        onClicked: if (!moved.running) hub.friendShow(fs.who)
                    }
                    Btn {
                        objectName: "stageJoin"; implicitHeight: acts.tall
                        visible: !fs.byCode && fs.st !== "want"
                        text: fs.st === "host" ? hub.tr("Подключиться") : hub.tr("Пойти в гости")
                        live: fs.st === "host"; highlight: fs.visits
                        onClicked: if (!moved.running) hub.friendJoin(fs.who)
                    }
                    Btn { visible: fs.st !== ""; implicitHeight: acts.tall; text: hub.tr("Позже"); onClicked: hub.frCall({ op: "friend-hide", id: fs.who }) }
                    Btn { objectName: visible ? "chooseHost" : ""; visible: fs.byCode; enabled: hub.nativeGuest; implicitHeight: acts.tall; highlight: true; text: hub.tr("Позвать к себе"); onClicked: hub.startOwner() }
                    Btn { objectName: visible ? "chooseGuest" : ""; visible: fs.byCode; enabled: hub.nativeGuest; implicitHeight: acts.tall; text: hub.tr("У меня есть код"); onClicked: hub.startGuest() }
                    Btn { objectName: visible ? "stageFriends" : ""; visible: fs.byCode && !fs.alone; implicitHeight: acts.tall; text: hub.tr("Добавить друга"); onClicked: hub.go("friends") }
                }
            }
        }
        CheckPill { anchors { right: parent.right; top: parent.top; margins: hub.slim ? 14 : 20 } }
    }
    Board {
        id: board
        main: main; wide: fs.wide; under: fs.rowH ? fs.rowH + fs.gap : 0; tall: fs.alone ? 440 : 500
        readonly property var friend: fs.byCode ? null : fs.one
        readonly property var game: hub.lastPing(friend)
        PingTile {
            visible: !fs.alone
            width: board.half; height: board.h1; leads: "net"
            ms: board.game ? board.game.ping : undefined
            note: board.game ? hub.tr("мс в прошлой игре") : hub.tr("узнаем в первой игре")
        }
        RateTile { visible: !fs.alone; x: board.x2; width: board.quarter; height: board.h1 }
        SoundTile { visible: !fs.alone; x: board.x2 + board.g + board.quarter; width: board.quarter; height: board.h1 }
        AddFriend { id: add; objectName: visible ? "addFriend" : ""; visible: fs.alone; stacked: true; width: parent.width; height: board.height - board.g - board.h2 }
        PictureTile { y: fs.alone ? board.height - height : board.y2; width: board.half; height: board.h2 }
        PadTile { x: board.x2; y: fs.alone ? board.height - height : board.y2; width: board.half; height: board.h2 }
        WeekTile { visible: !fs.alone; y: board.y3; width: board.width; height: board.h3; f: board.friend }
    }
    // the friends; the plus is one more place
    Repeater {
        model: fs.alone ? 0 : fs.list.length + 1
        AbstractButton {
            id: place
            readonly property bool plus: index >= fs.list.length
            objectName: plus ? "stageAdd" : "stagePick"
            readonly property var f: fs.list[index] || ({ id: "", name: "" })
            readonly property bool on: index === fs.at
            readonly property int slot: (plus ? fs.shown : index - fs.first)
            readonly property int rest: fs.list.length - fs.shown
            readonly property string calls: plus ? "" : fs.call(f)
            readonly property string here: plus ? "" : hub.friendHere(f)
            visible: plus || index >= fs.first && index < fs.first + fs.shown
            x: slot * (fs.placeW + fs.gap); y: main.height + fs.gap
            width: plus ? fs.width - x : fs.placeW; height: fs.rowH
            hoverEnabled: true
            Accessible.name: plus ? hub.tr("Играть по коду") : f.name
            onClicked: fs.pick(index)
            onDoubleClicked: if (on && !plus) { if (fs.visits || fs.st === "host") hub.friendJoin(f.id); else hub.friendShow(f.id) }
            Keys.onLeftPressed: { fs.step(-1); nextItemInFocusChain(false).forceActiveFocus(Qt.BacktabFocusReason) }
            Keys.onRightPressed: { fs.step(1); nextItemInFocusChain(true).forceActiveFocus(Qt.TabFocusReason) }
            background: Rectangle {
                radius: hub.curve; color: place.hovered && !place.on ? hub.tileOver : hub.tile
                border.width: place.visualFocus ? 3 : place.on ? 2 : 0; border.color: place.visualFocus ? hub.ink : place.plus ? hub.dim : hub.toneOf(place.f.id)
                // who calls and is not the chosen one
                Loader { anchors.fill: parent; active: place.calls !== "" && !place.on && place.visible; sourceComponent: Wave { who: place.f.id; lively: true; pitch: 8; glow: 0.6 } }
            }
            contentItem: Item {
                Row {
                    visible: !place.plus
                    x: hub.slim ? 14 : 20; anchors.verticalCenter: parent.verticalCenter; spacing: hub.slim ? 12 : 16
                    Sign { id: face; anchors.verticalCenter: parent.verticalCenter; size: fs.rowH > 100 ? 66 : 54; f: place.plus ? null : place.f; quiet: !place.here && !place.calls }
                    Column {
                        anchors.verticalCenter: parent.verticalCenter; spacing: 2; width: Math.max(20, place.width - face.width - (hub.slim ? 34 : 52))
                        LabelText { width: parent.width; text: place.f.name; font.pixelSize: 16; font.weight: Font.DemiBold; color: place.here || place.calls || place.on ? hub.ink : hub.sub }
                        LabelText { width: parent.width; font.pixelSize: 13; color: place.calls ? hub.ink : hub.sub; text: place.calls === "host" ? hub.tr("зовёт играть") : place.calls === "want" ? hub.tr("хочет играть") : hub.friendWhen(place.f) }
                    }
                }
                Column {
                    visible: place.plus
                    anchors.centerIn: parent; spacing: 2
                    LabelText { anchors.horizontalCenter: parent.horizontalCenter; width: Math.min(implicitWidth, place.width - 20); text: hub.tr("По коду"); font.pixelSize: 16; font.weight: Font.DemiBold }
                    LabelText { anchors.horizontalCenter: parent.horizontalCenter; width: Math.min(implicitWidth, place.width - 20); text: place.rest > 0 ? hub.tr("ещё друзей: ") + place.rest : hub.tr("или новый друг"); font.pixelSize: 13; color: hub.sub }
                }
            }
            HoverHandler { enabled: !place.on; cursorShape: Qt.PointingHandCursor }
        }
    }
}
