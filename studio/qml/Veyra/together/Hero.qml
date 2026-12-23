// SPDX-License-Identifier: GPL-3.0-only
// 14.0: a running game looks like a call: you and the friend, the line between
// you with the ping in a ring, one sentence about how it goes and the two
// buttons that matter. The light behind is the state: violet while we wait,
// the accent while all is well, amber when something is in the way.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Card {
    id: hero
    objectName: "hero"
    readonly property bool own: hub.owning
    readonly property var st: own ? hub.ow : hub.gs
    readonly property bool live: hub.liveNow
    readonly property bool checking: st.phase === "check" && !!st.check
    readonly property bool wide: width >= 620
    readonly property bool inviting: own && (hub.ow.phase === "invite" || !hub.ow.friend && ["opening", "waiting"].indexOf(hub.ow.phase) >= 0)
    // 14.1: six digits are all a new friend needs; the long invitation is for the case that no server answers
    readonly property string code: inviting ? hub.ow.code || "" : ""
    readonly property color tone: st.error ? hub.badInk : hub.stateTone
    readonly property color toneInk: st.error ? hub.badInk : hub.trouble ? hub.warnInk : live ? hub.mintInk : hub.violetInk
    function flash() { burst.restart() }
    Layout.fillWidth: true
    Layout.preferredHeight: col.implicitHeight + (wide ? 112 : 104)
    Behavior on Layout.preferredHeight { enabled: hub.motion && hero.visible; NumberAnimation { duration: 260; easing.type: Easing.OutCubic } }
    radius: 30
    StageGlow { id: glow; anchors.fill: parent; radius: hero.radius; tone: hero.tone; cy: 0.36 }
    // the game starts, control changes hands: a wave from the middle
    Item {
        anchors.fill: parent; clip: true
        Rectangle {
            id: wave
            x: parent.width / 2 - width / 2; y: scene.mapToItem(hero, 0, 0).y + scene.height / 2 - height / 2
            width: 130; height: 130; radius: 65; color: "transparent"; border.width: 3; border.color: hero.tone; opacity: 0
            ParallelAnimation {
                id: burst
                NumberAnimation { target: wave; property: "scale"; from: 1; to: 6; duration: 1100; easing.type: Easing.OutCubic }
                NumberAnimation { target: wave; property: "opacity"; from: 0.7; to: 0; duration: 1100; easing.type: Easing.OutCubic }
            }
        }
    }
    Row {
        x: 24; y: 22; spacing: 9
        Spinner { on: hub.busy; color: hero.toneInk; anchors.verticalCenter: parent.verticalCenter }
        Rectangle { visible: !hub.busy; width: 9; height: 9; radius: 4.5; color: hero.toneInk; anchors.verticalCenter: parent.verticalCenter }
        LabelText { text: hero.own ? hub.tr("Вы показываете") : hub.tr("Вы в гостях"); font.weight: Font.DemiBold; font.pixelSize: 13; color: hub.sub }
    }
    LabelText { objectName: "liveTime"; anchors { right: parent.right; rightMargin: 24 } y: 20; visible: hub.liveSince > 0; text: hub.liveTime; font.pixelSize: 15; font.weight: Font.DemiBold; font.family: hub.display; color: hub.sub }
    Column {
        id: col
        anchors { left: parent.left; right: parent.right; leftMargin: hero.wide ? 40 : 20; rightMargin: hero.wide ? 40 : 20 }
        y: hero.wide ? 60 : 58
        spacing: 0
        Item {
            id: scene
            width: parent.width
            height: hero.checking ? tiles.height + 6 : hero.code ? tiles.height + 6 : call.height
            LinkView {
                id: call
                visible: !tiles.visible
                anchors.horizontalCenter: parent.horizontalCenter
                width: Math.min(parent.width, 640); small: !hero.wide
                near: hub.fr.me || hub.tr("Вы"); far: hub.partner; unknown: !hub.partner
                up: hero.live; back: hub.armedNow; ping: hub.nowPing; tone: hero.tone; ink: hero.toneInk
                note: hub.routeName === "—" ? "" : hub.routeName
            }
            // the number to compare, or the code of the room
            NumTiles {
                id: tiles
                objectName: hero.checking ? "checkTiles" : "ownCode"
                visible: hero.checking || hero.code !== ""
                anchors.horizontalCenter: parent.horizontalCenter
                code: hero.checking ? hero.st.check : hero.code
                tile: hero.wide ? 62 : 42
                tint: hub.violetInk
            }
        }
        Item { width: 1; height: 24 }
        HeroTitle {
            width: parent.width; horizontalAlignment: Text.AlignHCenter
            font.pixelSize: hero.wide ? 32 : 25; font.family: hub.display
            text: hero.own
                ? (hub.ow.phase === "live" ? (hub.ow.ask ? hub.tr("Друг просит геймпад") : hub.ow.armed ? hub.tr("Управление у друга") : hub.tr("Идёт показ")) : hub.ow.phase === "check" ? hub.tr("Сверьте число") : hub.ow.phase === "starting" ? hub.tr("Запуск видео…") : hub.ow.phase === "resuming" ? hub.tr("Переподключение") : hero.code ? hub.tr("Код для друга") : hub.ow.phase === "invite" ? hub.tr("Приглашение готово") : hub.ow.phase === "opening" && hub.ow.mode === "invite" ? hub.tr("Готовим код…") : hub.ow.phase === "connecting" ? hub.tr("Подключение…") : hub.ow.friend ? hub.tr("Ждём друга") : hub.tr("Комната открыта"))
                : (hub.gs.phase === "playing" ? (hub.gs.armed ? hub.tr("Вы управляете") : hub.tr("Идёт показ")) : hub.gs.phase === "check" ? hub.tr("Сверьте число") : hub.gs.phase === "resuming" ? hub.tr("Переподключение") : hub.gs.phase === "reply" ? hub.tr("Ответ готов") : hub.tr("Подключение…"))
        }
        Item { width: 1; height: 8 }
        LabelText {
            objectName: "liveVerdict"
            readonly property bool spoken: hero.live && !hero.st.error && !!hero.st.verdict
            anchors.horizontalCenter: parent.horizontalCenter
            width: Math.min(parent.width, 560); horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; maximumLineCount: 5; font.pixelSize: 15; lineHeight: 1.2
            color: hero.st.error ? hub.badInk : hub.trouble ? hub.warnInk : hub.sub
            text: hero.checking ? (hero.own ? hub.tr("Число должно совпасть с числом «Сверка» у друга. Если нет — завершите сеанс: подключился кто-то другой.") : hub.tr("Назовите это число владельцу: у него должно быть такое же."))
                : hero.code && !hero.st.error ? hub.tr("Скажите эти шесть цифр другу или отправьте в чат. Он введёт их у себя в Veyra Together, и вы встретитесь.") : hero.own && hub.ow.ask ? (hub.ow.askError ? hub.trGo(hub.ow.askError) : hub.tr("Отдайте управление или ответьте «Не сейчас»: друг увидит это поверх игры."))
                : !hero.own && hub.gs.ask ? (hub.gs.ask === "wait" ? hub.tr("Друг видит вашу просьбу поверх игры. Ждём ответа.") : hub.gs.ask === "no" ? hub.tr("Друг пока не отдаёт геймпад.") : hub.tr("Друг не ответил. Можно попросить ещё раз."))
                : spoken ? hub.trGo(hero.st.verdict) : hub.trGo(hero.st.error || hero.st.text || "")
        }
        Item { width: 1; height: 24 }
        Flow {
            id: acts
            anchors.horizontalCenter: parent.horizontalCenter
            // as wide as its buttons, so they stand in the middle; on a narrow window they wrap
            readonly property real natural: { let n = -10; for (let i = 0; i < children.length; i++) if (children[i].visible) n += children[i].width + 10; return n }
            width: Math.min(parent.width, Math.ceil(natural) + 1)
            spacing: 10
            Btn { objectName: "ownApprove"; visible: hero.own && hub.ow.phase === "check"; implicitHeight: 48; live: true; glyph: "check"; text: hub.tr("Числа совпали — начать показ"); onClicked: hub.ownCall({ op: "owner-approve" }) }
            // 10.3: without a server the invitation (VC3) goes to a chat, the answer (VR3) back
            CopyBtn { objectName: "ownCopy"; visible: hero.own && hub.ow.phase === "invite"; implicitHeight: 48; words: hero.code ? hub.tr("Скопировать код") : hub.tr("Скопировать приглашение"); what: hero.code || hub.ow.invite || "" }
            CopyBtn { objectName: "guestCopyReply"; visible: !hero.own && hub.gs.phase === "reply"; implicitHeight: 48; words: hub.tr("Скопировать ответ"); what: hub.gs.reply || ""; onClicked: hub.guestCall({ op: "copied" }) }
            HoldBtn {
                objectName: "ownArm"
                visible: hero.own && !hub.ow.ask && (hub.ow.phase === "starting" || hub.ow.phase === "live" && !hub.ow.armed)
                enabled: hub.ow.phase === "live"
                implicitHeight: 48; highlight: true; glyph: "pad"; rest: hub.tr("Передать управление")
                onHeld: hub.ownCall({ op: "owner-arm", on: true })
            }
            // 14.2: the friend asks (ask.go): one press, the question itself is the check
            Btn { objectName: "ownGive"; visible: hero.own && !!hub.ow.ask; implicitHeight: 48; live: true; glyph: "pad"; text: hub.tr("Отдать геймпад"); onClicked: hub.ownCall({ op: "owner-ask", on: true }) }
            Btn { objectName: "ownLater"; visible: hero.own && !!hub.ow.ask; implicitHeight: 48; text: hub.tr("Не сейчас"); onClicked: hub.ownCall({ op: "owner-ask", on: false }) }
            // taking control back is one press: it may be urgent
            Btn { objectName: "ownBack"; visible: hero.own && hub.ow.phase === "live" && !!hub.ow.armed; implicitHeight: 48; highlight: true; glyph: "swap"; text: hub.tr("Вернуть управление"); onClicked: hub.ownCall({ op: "owner-arm", on: false }) }
            Btn { objectName: "guestBack"; visible: !hero.own && hub.watchable && hub.details; implicitHeight: 48; highlight: true; glyph: "play"; text: hub.tr("Вернуться к видео"); onClicked: hub.details = false }
            Btn {
                objectName: "guestAsk"
                readonly property bool waits: hub.gs.ask === "wait"
                visible: !hero.own && hub.gs.phase === "playing" && !!hub.gs.canAsk
                implicitHeight: 48; live: !hub.gs.armed && !waits; glyph: hub.gs.armed ? "swap" : "pad"
                text: hub.gs.armed ? hub.tr("Вернуть геймпад") : waits ? hub.tr("Отменить просьбу") : hub.tr("Дай поиграть")
                onClicked: hub.askPad(hub.gs.armed ? "back" : waits ? "cancel" : "control")
            }
            EndBtn {
                objectName: "endBtn"; yesName: hero.own ? "ownEnd" : "guestEnd"
                tall: 48; ask: hub.liveSince > 0; words: hub.liveSince > 0 ? hub.tr("Завершить") : hub.tr("Отменить")
                onEnded: hero.own ? hub.ownCall({ op: "owner-stop" }) : hub.guestCall({ op: "stop" })
            }
        }
    }
}
