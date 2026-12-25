// SPDX-License-Identifier: GPL-3.0-only
// 14.0: a running game: one title, one sentence about how it goes and the
// buttons that matter. 17.0: it fills the window over the last picture of this
// friend; along the bottom are the four numbers and the way out.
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
    readonly property bool low: height < 560
    readonly property bool inviting: own && (hub.ow.phase === "invite" || !hub.ow.friend && ["opening", "waiting"].indexOf(hub.ow.phase) >= 0)
    // 14.1: six digits are all a new friend needs; the long invitation is for the case that no server answers
    readonly property string code: inviting ? hub.ow.code || "" : ""
    readonly property bool coded: checking || code !== ""
    readonly property bool endLow: live && wide // «Завершить» stands apart, in the corner
    Layout.fillWidth: true
    Layout.preferredHeight: Math.max(tall, col.implicitHeight + (live ? numbers.height + 30 : 20))
    Column {
        id: col
        readonly property real room: hero.wide ? hero.width * (hero.coded ? 0.72 : 0.6) : hero.width
        width: room
        y: Math.max(0, ((hero.live ? numbers.y - 20 : hero.height - 30) - implicitHeight) * (hero.live ? 0.58 : 0.42))
        spacing: 0
        Row {
            spacing: 11; height: 26
            Spinner { on: hub.busy; size: 18; color: hub.ink; anchors.verticalCenter: parent.verticalCenter }
            Rectangle { visible: !hub.busy; width: 10; height: 10; radius: 5; color: hero.st.error ? hub.badInk : hub.trouble ? hub.warnInk : hero.live ? hub.mintInk : hub.sub; anchors.verticalCenter: parent.verticalCenter }
            LabelText { anchors.verticalCenter: parent.verticalCenter; text: (hero.own ? hub.tr("Вы показываете") : hub.tr("Вы в гостях")) + (hub.partner ? " · " + hub.partner : ""); font.weight: Font.DemiBold; font.pixelSize: 17; color: hub.sub }
            LabelText { objectName: "liveTime"; anchors.verticalCenter: parent.verticalCenter; visible: hub.liveSince > 0; text: hub.liveTime; font.pixelSize: 17; font.weight: Font.Bold }
        }
        Item { width: 1; height: hero.low ? 4 : 10 }
        HeroTitle {
            objectName: "heroTitle"
            room: col.room; most: hero.coded ? Math.min(64, hub.titleSize) : hub.titleSize; least: Math.min(36, hub.titleSize)
            readonly property string plays: hub.plays(hub.partner)
            text: hero.own
                ? (hub.ow.phase === "live" ? (hub.ow.ask ? (hub.partner ? hub.partner + hub.tr(" просит геймпад") : hub.tr("Друг просит геймпад")) : hub.ow.armed ? plays : hub.tr("Играете вы")) : hub.ow.phase === "check" ? hub.tr("Сверьте число") : hub.ow.phase === "starting" ? hub.tr("Запуск видео…") : hub.ow.phase === "resuming" ? hub.tr("Переподключение") : hero.code ? hub.tr("Код для друга") : hub.ow.phase === "invite" ? hub.tr("Приглашение готово") : hub.ow.phase === "opening" && hub.ow.mode === "invite" ? hub.tr("Готовим код…") : hub.ow.phase === "connecting" ? hub.tr("Подключение…") : hub.ow.friend ? hub.tr("Ждём друга") : hub.tr("Комната открыта"))
                : (hub.gs.phase === "playing" ? (hub.gs.armed ? hub.tr("Играете вы") : plays) : hub.gs.phase === "check" ? hub.tr("Сверьте число") : hub.gs.phase === "resuming" ? hub.tr("Переподключение") : hub.gs.phase === "reply" ? hub.tr("Ответ готов") : hub.tr("Подключение…"))
        }
        // the number to compare, or the code of the room
        Item { visible: tiles.visible; width: 1; height: hero.low ? 14 : 24 }
        NumTiles {
            id: tiles
            objectName: hero.checking ? "checkTiles" : "ownCode"
            visible: hero.coded
            code: hero.checking ? hero.st.check : hero.code
            tile: hero.wide ? Math.min(92, Math.max(64, hero.height * 0.13)) : Math.min(64, (hero.width - 10) / 7)
        }
        Item { width: 1; height: tiles.visible ? (hero.low ? 16 : 26) : hero.low ? 6 : 12 }
        LabelText {
            objectName: "liveVerdict"
            readonly property bool spoken: hero.live && !hero.st.error && !!hero.st.verdict
            width: Math.min(col.room, 660); wrapMode: Text.Wrap; maximumLineCount: 5; font.pixelSize: hero.low || !hero.wide ? 17 : 21; lineHeight: 1.25
            color: hero.st.error ? hub.badInk : hub.trouble ? hub.warnInk : hub.sub
            text: hero.checking ? (hero.own ? hub.tr("Число должно совпасть с числом «Сверка» у друга. Если нет — завершите сеанс: подключился кто-то другой.") : hub.tr("Назовите это число владельцу: у него должно быть такое же."))
                : hero.code && !hero.st.error ? hub.tr("Скажите эти шесть цифр другу или отправьте в чат. Он введёт их у себя в Veyra Together, и вы встретитесь.") : hero.own && hub.ow.ask ? (hub.ow.askError ? hub.trGo(hub.ow.askError) : hub.tr("Отдайте управление или ответьте «Не сейчас»: друг увидит это поверх игры."))
                : !hero.own && hub.gs.ask ? (hub.gs.ask === "wait" ? hub.tr("Друг видит вашу просьбу поверх игры. Ждём ответа.") : hub.gs.ask === "no" ? hub.tr("Друг пока не отдаёт геймпад.") : hub.tr("Друг не ответил. Можно попросить ещё раз."))
                : spoken ? hub.trGo(hero.st.verdict) : hub.trGo(hero.st.error || hero.st.text || "")
        }
        Item { width: 1; height: hero.low ? 18 : 30 }
        Flow {
            id: acts
            width: hero.width; spacing: 12
            readonly property int tall: hero.low ? 54 : 62
            Btn { objectName: "ownApprove"; visible: hero.own && hub.ow.phase === "check"; implicitHeight: acts.tall; live: true; glyph: "check"; text: hub.tr("Числа совпали — начать показ"); onClicked: hub.ownCall({ op: "owner-approve" }) }
            // 10.3: without a server the invitation (VC3) goes to a chat, the answer (VR3) back
            CopyBtn { objectName: "ownCopy"; visible: hero.own && hub.ow.phase === "invite"; implicitHeight: acts.tall; words: hero.code ? hub.tr("Скопировать код") : hub.tr("Скопировать приглашение"); what: hero.code || hub.ow.invite || "" }
            CopyBtn { objectName: "guestCopyReply"; visible: !hero.own && hub.gs.phase === "reply"; implicitHeight: acts.tall; words: hub.tr("Скопировать ответ"); what: hub.gs.reply || ""; onClicked: hub.guestCall({ op: "copied" }) }
            HoldBtn {
                objectName: "ownArm"
                visible: hero.own && !hub.ow.ask && (hub.ow.phase === "starting" || hub.ow.phase === "live" && !hub.ow.armed)
                enabled: hub.ow.phase === "live"
                implicitHeight: acts.tall; highlight: true; glyph: "pad"; rest: hub.tr("Передать геймпад")
                onHeld: hub.ownCall({ op: "owner-arm", on: true })
            }
            // 14.2: the friend asks (ask.go): one press, the question itself is the check
            Btn { objectName: "ownGive"; visible: hero.own && !!hub.ow.ask; implicitHeight: acts.tall; live: true; glyph: "pad"; text: hub.tr("Отдать геймпад"); onClicked: hub.ownCall({ op: "owner-ask", on: true }) }
            Btn { objectName: "ownLater"; visible: hero.own && !!hub.ow.ask; implicitHeight: acts.tall; text: hub.tr("Не сейчас"); onClicked: hub.ownCall({ op: "owner-ask", on: false }) }
            // taking control back is one press: it may be urgent
            Btn { objectName: "ownBack"; visible: hero.own && hub.ow.phase === "live" && !!hub.ow.armed; implicitHeight: acts.tall; highlight: true; glyph: "swap"; text: hub.tr("Забрать геймпад"); onClicked: hub.ownCall({ op: "owner-arm", on: false }) }
            Btn { objectName: "guestBack"; visible: !hero.own && hub.watchable && hub.details; implicitHeight: acts.tall; highlight: true; glyph: "play"; text: hub.tr("Вернуться к видео"); onClicked: hub.details = false }
            Btn {
                objectName: "guestAsk"
                readonly property bool waits: hub.gs.ask === "wait"
                visible: !hero.own && hub.gs.phase === "playing" && !!hub.gs.canAsk
                implicitHeight: acts.tall; live: !hub.gs.armed && !waits; glyph: hub.gs.armed ? "swap" : "pad"
                text: hub.gs.armed ? hub.tr("Вернуть геймпад") : waits ? hub.tr("Отменить просьбу") : hub.tr("Дай поиграть")
                onClicked: hub.askPad(hub.gs.armed ? "back" : waits ? "cancel" : "control")
            }
            Btn { objectName: "heroMore"; visible: hero.live; implicitHeight: acts.tall; glyph: "sliders"; text: hero.own ? hub.tr("Качество и звук") : hub.tr("Подробности"); onClicked: hub.showMore() }
            EndBtn {
                objectName: visible ? "endBtn" : ""; yesName: visible ? (hero.own ? "ownEnd" : "guestEnd") : ""
                visible: !hero.endLow
                tall: acts.tall; ask: hub.liveSince > 0; words: hub.liveSince > 0 ? hub.tr("Завершить") : hub.tr("Отменить")
                onEnded: hero.own ? hub.ownCall({ op: "owner-stop" }) : hub.guestCall({ op: "stop" })
            }
        }
    }
    LiveNumbers { id: numbers; visible: hero.live; anchors { left: parent.left; bottom: parent.bottom; bottomMargin: 18 } width: hero.wide ? hero.width - 200 : hero.width }
    EndBtn {
        objectName: visible ? "endBtn" : ""; yesName: visible ? (hero.own ? "ownEnd" : "guestEnd") : ""
        visible: hero.endLow
        anchors { right: parent.right; bottom: parent.bottom; bottomMargin: 22 }
        tall: 54; words: hub.tr("Завершить")
        onEnded: hero.own ? hub.ownCall({ op: "owner-stop" }) : hub.guestCall({ op: "stop" })
    }
}
