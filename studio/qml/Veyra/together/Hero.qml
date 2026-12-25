// SPDX-License-Identifier: GPL-3.0-only
// 14.0: a running game: one title, one sentence about how it goes and the
// buttons that matter. 18.0: while friends meet, one tile with the wave in the
// colours of the friend; in the game a board: who plays, the line, the frames,
// and the last minute of them.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Item {
    id: hero
    objectName: "hero"
    property real tall: 560
    readonly property bool own: hub.owning
    readonly property var st: own ? hub.ow : hub.gs
    readonly property bool live: hub.liveNow
    readonly property bool checking: st.phase === "check" && !!st.check
    readonly property bool wide: width >= 760
    readonly property bool low: main.height < 520
    readonly property bool inviting: own && (hub.ow.phase === "invite" || !hub.ow.friend && ["opening", "waiting"].indexOf(hub.ow.phase) >= 0)
    // 14.1: six digits are all a new friend needs; the long invitation is for the case that no server answers
    readonly property string code: inviting ? hub.ow.code || "" : ""
    readonly property bool coded: checking || code !== ""
    readonly property var friend: hub.friendNamed(hub.partner)
    readonly property string title: own
        ? (hub.ow.phase === "live" ? (hub.ow.ask ? (hub.partner ? hub.partner + hub.tr(" просит геймпад") : hub.tr("Друг просит геймпад")) : hub.ow.armed ? hub.plays(hub.partner) : hub.tr("Играете вы")) : hub.ow.phase === "check" ? hub.tr("Сверьте число") : hub.ow.phase === "starting" ? hub.tr("Запуск видео…") : hub.ow.phase === "resuming" ? hub.tr("Переподключение") : code ? hub.tr("Код для друга") : hub.ow.phase === "invite" ? hub.tr("Приглашение готово") : hub.ow.phase === "opening" && hub.ow.mode === "invite" ? hub.tr("Готовим код…") : hub.ow.phase === "connecting" ? hub.tr("Подключение…") : hub.ow.friend ? hub.tr("Зовём к вам") : hub.tr("Комната открыта"))
        : (hub.gs.phase === "playing" ? (hub.gs.armed ? hub.tr("Играете вы") : hub.plays(hub.partner)) : hub.gs.phase === "check" ? hub.tr("Сверьте число") : hub.gs.phase === "resuming" ? hub.tr("Переподключение") : hub.gs.phase === "reply" ? hub.tr("Ответ готов") : hub.tr("Подключение…"))
    readonly property string words: checking ? (own ? hub.tr("Число должно совпасть с числом «Сверка» у друга. Если нет — завершите сеанс: подключился кто-то другой.") : hub.tr("Назовите это число владельцу: у него должно быть такое же."))
        : code && !st.error ? hub.tr("Скажите эти шесть цифр другу или отправьте в чат. Он введёт их у себя в Veyra Together, и вы встретитесь.") : own && hub.ow.ask ? (hub.ow.askError ? hub.trGo(hub.ow.askError) : hub.tr("Отдайте управление или ответьте «Не сейчас»: друг увидит это поверх игры."))
        : !own && hub.gs.ask ? (hub.gs.ask === "wait" ? hub.tr("Друг видит вашу просьбу поверх игры. Ждём ответа.") : hub.gs.ask === "no" ? hub.tr("Друг пока не отдаёт геймпад.") : hub.tr("Друг не ответил. Можно попросить ещё раз."))
        : live && !st.error && st.verdict ? hub.trGo(st.verdict) : hub.trGo(st.error || st.text || "")
    Layout.fillWidth: true
    Layout.preferredHeight: !live || wide ? Math.max(tall, live ? 460 : middle.height + 48) : board.y + board.height
    Card {
        id: main
        readonly property int pad: hub.slim ? 22 : 36
        width: hero.live && hero.wide ? Math.round((hero.width - hub.gap) * (hero.width > 1040 ? 0.58 : 0.565)) : hero.width
        height: hero.live && !hero.wide ? Math.max(330, col.height + 90) : hero.height
        Wave {
            anchors.fill: parent; who: hub.withId
            pitch: Math.max(8, Math.min(14, Math.round(main.width / (hero.live ? 78 : 116))))
            lively: !hero.live && (hub.calling || hub.busy)
            flat: !!hero.st.error && !hero.live
            // the words stand in the middle while friends meet, and below in the game
            hole: hero.live ? Qt.rect(-40, -40, head.x + Math.min(head.width, 260) + 60, head.y + head.height + 50) : Qt.rect(middle.x - 40, middle.y - 26, middle.width + 80, middle.height + 52); soft: hero.live ? 50 : 90
            below: hero.live ? Qt.point(Math.max(0.18, col.y / main.height - 0.1), Math.min(0.98, (col.y + name.height) / main.height)) : Qt.point(1, 2)
        }
        // meeting
        Column {
            id: middle
            visible: !hero.live
            anchors.centerIn: parent
            width: Math.min(main.width - 2 * main.pad, 760)
            spacing: hero.low ? 14 : 20
            Sign { visible: !!hero.friend && !hero.coded; anchors.horizontalCenter: parent.horizontalCenter; size: Math.max(90, Math.min(200, main.height * 0.27)); f: hero.friend }
            LabelText { visible: hero.coded; width: parent.width; horizontalAlignment: Text.AlignHCenter; text: (hero.own ? hub.tr("Вы показываете") : hub.tr("Вы в гостях")) + (hub.partner ? " · " + hub.partner : ""); font.pixelSize: 15; color: hub.sub }
            DotTitle { visible: !hero.coded; anchors.horizontalCenter: parent.horizontalCenter; room: middle.width; most: Math.min(120, main.height * 0.17); least: 40; text: hub.partner || hero.title }
            HeadText {
                objectName: visible ? "heroTitle" : ""
                visible: hero.coded || !!hub.partner
                width: parent.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; maximumLineCount: 2; size: hero.coded ? (hero.low ? 30 : 38) : 22; text: hero.title
            }
            // the number to compare, or the code of the room
            NumTiles {
                objectName: hero.checking ? "checkTiles" : "ownCode"
                visible: hero.coded; anchors.horizontalCenter: parent.horizontalCenter
                code: hero.checking ? hero.st.check : hero.code
                tile: Math.max(40, Math.min(92, middle.width / 7.4, hero.height * 0.14))
            }
            LabelText {
                visible: text !== "" && text !== hero.title; width: Math.min(parent.width, 580); anchors.horizontalCenter: parent.horizontalCenter; horizontalAlignment: Text.AlignHCenter
                wrapMode: Text.Wrap; maximumLineCount: 5; font.pixelSize: 16; lineHeight: 1.25; color: hero.st.error ? hub.badInk : hub.sub; text: hero.words
            }
            Loader { active: !hero.live; visible: active; width: parent.width; sourceComponent: actions }
        }
        // the game
        Column {
            id: head
            x: main.pad; y: hub.slim ? 20 : 28; visible: hero.live; spacing: 6; width: parent.width - 2 * x
            LabelText { width: parent.width; text: (hero.own ? hub.tr("Вы показываете") : hub.tr("Вы в гостях")) + (hub.partner ? " · " + hub.partner : ""); font.weight: Font.DemiBold; font.pixelSize: 15 }
            Digits { objectName: "liveTime"; text: hub.liveTime; size: hub.slim ? 28 : 35 }
        }
        Column {
            id: col
            visible: hero.live
            x: main.pad; width: main.width - 2 * main.pad; y: main.height - height - (hub.slim ? 20 : 30)
            spacing: hub.slim ? 12 : 16
            DotTitle { id: name; objectName: visible ? "heroTitle" : ""; room: col.width; most: Math.min(main.width * 0.14, main.height * 0.2); least: 36; text: hero.title }
            LabelText {
                objectName: "liveVerdict"
                width: Math.min(col.width, 700); wrapMode: Text.Wrap; maximumLineCount: 4; font.pixelSize: 16; lineHeight: 1.22
                color: hero.st.error ? hub.badInk : hub.trouble ? hub.warnInk : hub.sub; text: hero.words
            }
            Loader { active: hero.live; visible: active; width: parent.width; sourceComponent: actions }
        }
    }
    // the same buttons for both, in the middle or at the left
    Component {
        id: actions
        Item {
            id: box
            implicitHeight: acts.height
            Flow {
                id: acts
                readonly property int tall: hero.low ? 48 : 54
                readonly property real natural: { let n = 0; for (let i = 0; i < children.length; i++) if (children[i].visible) n += children[i].implicitWidth + spacing; return n - spacing }
                width: Math.min(natural + 1, box.width); spacing: 8
                x: hero.live ? 0 : (box.width - width) / 2
                Btn { objectName: "ownApprove"; visible: hero.own && hub.ow.phase === "check"; implicitHeight: acts.tall; live: true; text: hub.tr("Числа совпали — начать показ"); onClicked: hub.ownCall({ op: "owner-approve" }) }
                // 10.3: without a server the invitation (VC3) goes to a chat, the answer (VR3) back
                CopyBtn { objectName: "ownCopy"; visible: hero.own && hub.ow.phase === "invite"; implicitHeight: acts.tall; words: hero.code ? hub.tr("Скопировать код") : hub.tr("Скопировать приглашение"); what: hero.code || hub.ow.invite || "" }
                CopyBtn { objectName: "guestCopyReply"; visible: !hero.own && hub.gs.phase === "reply"; implicitHeight: acts.tall; words: hub.tr("Скопировать ответ"); what: hub.gs.reply || ""; onClicked: hub.guestCall({ op: "copied" }) }
                HoldBtn {
                    objectName: "ownArm"
                    visible: hero.own && !hub.ow.ask && (hub.ow.phase === "starting" || hub.ow.phase === "live" && !hub.ow.armed)
                    enabled: hub.ow.phase === "live"
                    implicitHeight: acts.tall; highlight: true; rest: hub.tr("Передать геймпад")
                    onHeld: hub.ownCall({ op: "owner-arm", on: true })
                }
                // 14.2: the friend asks (ask.go): one press, the question itself is the check
                Btn { objectName: "ownGive"; visible: hero.own && !!hub.ow.ask; implicitHeight: acts.tall; live: true; text: hub.tr("Отдать геймпад"); onClicked: hub.ownCall({ op: "owner-ask", on: true }) }
                Btn { objectName: "ownLater"; visible: hero.own && !!hub.ow.ask; implicitHeight: acts.tall; text: hub.tr("Не сейчас"); onClicked: hub.ownCall({ op: "owner-ask", on: false }) }
                // taking control back is one press: it may be urgent
                Btn { objectName: "ownBack"; visible: hero.own && hub.ow.phase === "live" && !!hub.ow.armed; implicitHeight: acts.tall; highlight: true; text: hub.tr("Забрать геймпад"); onClicked: hub.ownCall({ op: "owner-arm", on: false }) }
                Btn { objectName: "guestBack"; visible: !hero.own && hub.watchable && hub.details; implicitHeight: acts.tall; highlight: true; text: hub.tr("Вернуться к видео"); onClicked: hub.details = false }
                Btn {
                    objectName: "guestAsk"
                    readonly property bool waits: hub.gs.ask === "wait"
                    visible: !hero.own && hub.gs.phase === "playing" && !!hub.gs.canAsk
                    implicitHeight: acts.tall; live: !hub.gs.armed && !waits
                    text: hub.gs.armed ? hub.tr("Вернуть геймпад") : waits ? hub.tr("Отменить просьбу") : hub.tr("Дай поиграть")
                    onClicked: hub.askPad(hub.gs.armed ? "back" : waits ? "cancel" : "control")
                }
                Btn { objectName: "heroMore"; visible: hero.live; implicitHeight: acts.tall; text: hero.own ? hub.tr("Качество и звук") : hub.tr("Подробности"); onClicked: hub.showMore() }
                EndBtn {
                    objectName: visible ? "endBtn" : ""; yesName: visible ? (hero.own ? "ownEnd" : "guestEnd") : ""
                    tall: acts.tall; ask: hub.liveSince > 0; words: hub.liveSince > 0 ? hub.tr("Завершить") : hub.tr("Отменить")
                    onEnded: hero.own ? hub.ownCall({ op: "owner-stop" }) : hub.guestCall({ op: "stop" })
                }
            }
        }
    }
    Board {
        id: board
        visible: hero.live
        main: main; wide: hero.wide; tall: 500
        readonly property var m: hub.liveNumbers
        PingTile { width: board.half; height: board.h1; ms: hub.nowPing; note: hub.tr("мс до друга"); shows: "ping" }
        NumberTile { x: board.x2; width: board.half; height: board.h1; title: hub.tr("Кадры"); number: hub.liveSaid(board.m[1]); note: board.m[1].t; grade: board.m[1].g; shows: "fps" }
        NumberTile { y: board.y2; width: board.half; height: board.h2; title: hub.tr("Битрейт"); number: hub.liveSaid(board.m[2]); unit: board.m[2].u; shows: "rate" }
        NumberTile { x: board.x2; y: board.y2; width: board.half; height: board.h2; title: hub.tr("Потери"); number: hub.liveSaid(board.m[3]); unit: "%"; grade: board.m[3].g; shows: "loss" }
        LiveChart { objectName: "liveTiles"; y: board.y3; width: board.width; height: board.h3 }
    }
}
