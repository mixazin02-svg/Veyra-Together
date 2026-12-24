// SPDX-License-Identifier: GPL-3.0-only
// 14.0: a running game looks like a call: you and the friend, the line between
// you, one sentence about how it goes and the buttons that matter. 15.0: it is
// the whole window, not a card. 16.0: the line is the wire (LinkView.qml),
// amber when something is in the way, red and unplugged when it broke.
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
    readonly property bool wide: width >= 720
    readonly property bool inviting: own && (hub.ow.phase === "invite" || !hub.ow.friend && ["opening", "waiting"].indexOf(hub.ow.phase) >= 0)
    // 14.1: six digits are all a new friend needs; the long invitation is for the case that no server answers
    readonly property string code: inviting ? hub.ow.code || "" : ""
    readonly property color toneInk: st.error ? hub.badInk : hub.trouble ? hub.warnInk : hub.ink
    function flash() { burst.restart() }
    Layout.fillWidth: true
    // a game leaves room for the numbers under it (LiveChart.qml)
    Layout.preferredHeight: Math.max(col.implicitHeight + 76, Math.min(700, tall) - (live ? 112 : inviting && !code && hub.ow.phase === "invite" ? 210 : 0))
    // the game starts, control changes hands: a wave from the middle
    Rectangle {
        id: wave
        x: parent.width / 2 - width / 2; y: col.y + scene.height / 2 - height / 2
        width: 150; height: 150; radius: 75; color: "transparent"; border.width: 3; border.color: hub.ink; opacity: 0
        ParallelAnimation {
            id: burst
            NumberAnimation { target: wave; property: "scale"; from: 1; to: 7; duration: 1200; easing.type: Easing.OutCubic }
            NumberAnimation { target: wave; property: "opacity"; from: 0.6; to: 0; duration: 1200; easing.type: Easing.OutCubic }
        }
    }
    Rectangle {
        x: (parent.width - width) / 2; y: 0
        width: head.width + 34; height: 38; radius: 19; color: hub.paper; border.width: 2; border.color: hub.edge
        Row {
            id: head
            anchors.centerIn: parent; spacing: 9
            Spinner { on: hub.busy; color: hero.toneInk; anchors.verticalCenter: parent.verticalCenter }
            Rectangle { visible: !hub.busy; width: 9; height: 9; radius: 4.5; color: hero.st.error ? hub.badInk : hub.trouble ? hub.warnInk : hero.live ? hub.mintInk : hub.ink; anchors.verticalCenter: parent.verticalCenter }
            LabelText { anchors.verticalCenter: parent.verticalCenter; text: hero.own ? hub.tr("Вы показываете") : hub.tr("Вы в гостях"); font.weight: Font.DemiBold; font.pixelSize: 14 }
            LabelText { objectName: "liveTime"; anchors.verticalCenter: parent.verticalCenter; visible: hub.liveSince > 0; text: hub.liveTime; font.pixelSize: 14; font.weight: Font.DemiBold; color: hub.sub }
        }
    }
    Column {
        id: col
        width: parent.width
        y: 38 + Math.max(24, (parent.height - 38 - implicitHeight) * 0.46)
        spacing: 0
        Item {
            id: scene
            width: parent.width
            height: tiles.visible ? tiles.height + 10 : call.height
            LinkView {
                id: call
                visible: !tiles.visible
                anchors.horizontalCenter: parent.horizontalCenter
                width: Math.min(parent.width - (hero.wide ? 40 : 0), 1000); face: hero.wide ? Math.max(104, Math.min(190, hero.tall * 0.29)) : Math.min(100, parent.width * 0.24)
                near: hub.fr.me || hub.tr("Вы"); far: hub.partner; unknown: !hub.partner
                up: hero.live; back: hub.armedNow; mine: hero.own ? !hub.armedNow : hub.armedNow; shows: hero.own; broken: hub.wrong
                ping: hub.nowPing; ink: hero.toneInk
                note: hub.routeName === "—" ? "" : hub.routeName
            }
            // the number to compare, or the code of the room: threaded on the
            // wire, whose plug waits for the friend until they are here
            Cable {
                visible: tiles.visible
                readonly property real off: (hub.width - hero.width) / 2
                readonly property real m: 60 + tiles.height / 2
                x: -off; y: -60; width: hub.width; height: tiles.height + 130
                thick: hero.wide ? 24 : 15; a: hub.wireA; b: hub.kinOf(hub.partner).b; kind: hub.kinOf(hub.partner).kind
                readonly property bool room: width - t1 > 190 // for a plug beside the tiles
                plug: !hero.checking && room; flow: hero.checking ? 2 : 0; pace: 260
                readonly property real t0: tiles.x + off - 10
                readonly property real t1: tiles.x + tiles.width + off + 10
                way: plug ? [-50, m + 62, t0 * 0.45, m + 70, t0 * 0.6, m, t0, m, t0 + 200, m, t1 - 200, m, t1, m, t1 + (width - t1) * 0.36, m, t1 + (width - t1) * 0.30, m + 56, t1 + Math.min(210, (width - t1) * 0.78), m + 26 - 40 * bob]
                    : [-50, m + 62, t0 * 0.45, m + 70, t0 * 0.6, m, t0, m, t0 + 200, m, t1 - 200, m, t1, m, t1 + (width - t1) * 0.4, m, t1 + (width - t1) * 0.55, m - 66, width + 50, m - 52]
                property real bob: 0
                SequentialAnimation on bob {
                    running: tiles.visible && hero.inviting && hub.ambient && hero.visible; loops: Animation.Infinite
                    NumberAnimation { to: 1; duration: 520; easing.type: Easing.OutQuad }
                    NumberAnimation { to: 0; duration: 620; easing.type: Easing.InOutQuad }
                    PauseAnimation { duration: 1900 }
                }
            }
            NumTiles {
                id: tiles
                objectName: hero.checking ? "checkTiles" : "ownCode"
                visible: hero.checking || hero.code !== ""
                anchors.horizontalCenter: parent.horizontalCenter
                code: hero.checking ? hero.st.check : hero.code
                tile: hero.wide ? 92 : Math.min(60, (hero.width - 20) / 7)
            }
        }
        Item { width: 1; height: tiles.visible ? 30 : 14 }
        HeroTitle {
            width: parent.width; horizontalAlignment: Text.AlignHCenter
            font.pixelSize: hero.wide ? 44 : 28; font.family: hub.display
            text: hero.own
                ? (hub.ow.phase === "live" ? (hub.ow.ask ? hub.tr("Друг просит геймпад") : hub.ow.armed ? hub.tr("Управление у друга") : hub.tr("Идёт показ")) : hub.ow.phase === "check" ? hub.tr("Сверьте число") : hub.ow.phase === "starting" ? hub.tr("Запуск видео…") : hub.ow.phase === "resuming" ? hub.tr("Переподключение") : hero.code ? hub.tr("Код для друга") : hub.ow.phase === "invite" ? hub.tr("Приглашение готово") : hub.ow.phase === "opening" && hub.ow.mode === "invite" ? hub.tr("Готовим код…") : hub.ow.phase === "connecting" ? hub.tr("Подключение…") : hub.ow.friend ? hub.tr("Ждём друга") : hub.tr("Комната открыта"))
                : (hub.gs.phase === "playing" ? (hub.gs.armed ? hub.tr("Вы управляете") : hub.tr("Идёт показ")) : hub.gs.phase === "check" ? hub.tr("Сверьте число") : hub.gs.phase === "resuming" ? hub.tr("Переподключение") : hub.gs.phase === "reply" ? hub.tr("Ответ готов") : hub.tr("Подключение…"))
        }
        Item { width: 1; height: 10 }
        LabelText {
            objectName: "liveVerdict"
            readonly property bool spoken: hero.live && !hero.st.error && !!hero.st.verdict
            anchors.horizontalCenter: parent.horizontalCenter
            width: Math.min(parent.width, 620); horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; maximumLineCount: 5; font.pixelSize: 17; lineHeight: 1.2
            color: hero.st.error ? hub.badInk : hub.trouble ? hub.warnInk : hub.sub
            text: hero.checking ? (hero.own ? hub.tr("Число должно совпасть с числом «Сверка» у друга. Если нет — завершите сеанс: подключился кто-то другой.") : hub.tr("Назовите это число владельцу: у него должно быть такое же."))
                : hero.code && !hero.st.error ? hub.tr("Скажите эти шесть цифр другу или отправьте в чат. Он введёт их у себя в Veyra Together, и вы встретитесь.") : hero.own && hub.ow.ask ? (hub.ow.askError ? hub.trGo(hub.ow.askError) : hub.tr("Отдайте управление или ответьте «Не сейчас»: друг увидит это поверх игры."))
                : !hero.own && hub.gs.ask ? (hub.gs.ask === "wait" ? hub.tr("Друг видит вашу просьбу поверх игры. Ждём ответа.") : hub.gs.ask === "no" ? hub.tr("Друг пока не отдаёт геймпад.") : hub.tr("Друг не ответил. Можно попросить ещё раз."))
                : spoken ? hub.trGo(hero.st.verdict) : hub.trGo(hero.st.error || hero.st.text || "")
        }
        Item { width: 1; height: 28 }
        Flow {
            id: acts
            anchors.horizontalCenter: parent.horizontalCenter
            // as wide as its buttons, so they stand in the middle; on a narrow window they wrap
            readonly property real natural: { let n = -10; for (let i = 0; i < children.length; i++) if (children[i].visible) n += children[i].width + 10; return n }
            width: Math.min(parent.width, Math.ceil(natural) + 1)
            spacing: 10
            Btn { objectName: "ownApprove"; visible: hero.own && hub.ow.phase === "check"; implicitHeight: 56; live: true; glyph: "check"; text: hub.tr("Числа совпали — начать показ"); onClicked: hub.ownCall({ op: "owner-approve" }) }
            // 10.3: without a server the invitation (VC3) goes to a chat, the answer (VR3) back
            CopyBtn { objectName: "ownCopy"; visible: hero.own && hub.ow.phase === "invite"; implicitHeight: 56; words: hero.code ? hub.tr("Скопировать код") : hub.tr("Скопировать приглашение"); what: hero.code || hub.ow.invite || "" }
            CopyBtn { objectName: "guestCopyReply"; visible: !hero.own && hub.gs.phase === "reply"; implicitHeight: 56; words: hub.tr("Скопировать ответ"); what: hub.gs.reply || ""; onClicked: hub.guestCall({ op: "copied" }) }
            HoldBtn {
                objectName: "ownArm"
                visible: hero.own && !hub.ow.ask && (hub.ow.phase === "starting" || hub.ow.phase === "live" && !hub.ow.armed)
                enabled: hub.ow.phase === "live"
                implicitHeight: 56; highlight: true; glyph: "pad"; rest: hub.tr("Передать управление")
                onHeld: hub.ownCall({ op: "owner-arm", on: true })
            }
            // 14.2: the friend asks (ask.go): one press, the question itself is the check
            Btn { objectName: "ownGive"; visible: hero.own && !!hub.ow.ask; implicitHeight: 56; live: true; glyph: "pad"; text: hub.tr("Отдать геймпад"); onClicked: hub.ownCall({ op: "owner-ask", on: true }) }
            Btn { objectName: "ownLater"; visible: hero.own && !!hub.ow.ask; implicitHeight: 56; text: hub.tr("Не сейчас"); onClicked: hub.ownCall({ op: "owner-ask", on: false }) }
            // taking control back is one press: it may be urgent
            Btn { objectName: "ownBack"; visible: hero.own && hub.ow.phase === "live" && !!hub.ow.armed; implicitHeight: 56; highlight: true; glyph: "swap"; text: hub.tr("Вернуть управление"); onClicked: hub.ownCall({ op: "owner-arm", on: false }) }
            Btn { objectName: "guestBack"; visible: !hero.own && hub.watchable && hub.details; implicitHeight: 56; highlight: true; glyph: "play"; text: hub.tr("Вернуться к видео"); onClicked: hub.details = false }
            Btn {
                objectName: "guestAsk"
                readonly property bool waits: hub.gs.ask === "wait"
                visible: !hero.own && hub.gs.phase === "playing" && !!hub.gs.canAsk
                implicitHeight: 56; live: !hub.gs.armed && !waits; glyph: hub.gs.armed ? "swap" : "pad"
                text: hub.gs.armed ? hub.tr("Вернуть геймпад") : waits ? hub.tr("Отменить просьбу") : hub.tr("Дай поиграть")
                onClicked: hub.askPad(hub.gs.armed ? "back" : waits ? "cancel" : "control")
            }
            EndBtn {
                objectName: "endBtn"; yesName: hero.own ? "ownEnd" : "guestEnd"
                tall: 56; ask: hub.liveSince > 0; words: hub.liveSince > 0 ? hub.tr("Завершить") : hub.tr("Отменить")
                onEnded: hero.own ? hub.ownCall({ op: "owner-stop" }) : hub.guestCall({ op: "stop" })
            }
        }
    }
}
