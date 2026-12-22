// SPDX-License-Identifier: GPL-3.0-only
// 13.4: the head of the game screens. Before a session it says what to do; in
// a session it is a control desk: who is with whom, how the line does, and
// the one button that matters now.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Card {
    id: hero
    objectName: "hero"
    readonly property bool own: hub.owning
    readonly property var st: own ? hub.ow : hub.gs
    readonly property bool up: own ? hub.ownLive : hub.guestLive
    readonly property bool live: hub.liveNow
    readonly property bool checking: st.phase === "check" && !!st.check
    readonly property bool wide: width >= 700
    readonly property bool trouble: live && !!st.verdict && hub.verdictSide(st.verdict) !== "fine"
    readonly property color tone: st.error ? hub.badInk : trouble ? hub.warnInk : live ? hub.mint : hub.violet
    function flash() { glow.restart() }
    Layout.fillWidth: true
    Layout.preferredHeight: Math.max(wide ? 218 : 0, words.implicitHeight + (wide ? 56 : 44) + (wide || !up ? 0 : side.height + 18))
    radius: 26
    wash: tone; washed: hub.light ? 0.16 : up ? 0.12 : 0.07
    Behavior on wash { enabled: hub.motion; ColorAnimation { duration: 400 } }
    Rectangle {
        id: light
        anchors.fill: parent; radius: parent.radius; opacity: 0
        color: Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.2); border.width: 2; border.color: hub.mint
        SequentialAnimation {
            id: glow
            NumberAnimation { target: light; property: "opacity"; to: 1; duration: 110; easing.type: Easing.OutQuad }
            NumberAnimation { target: light; property: "opacity"; to: 0; duration: 900; easing.type: Easing.OutCubic }
        }
    }
    Column {
        id: words
        x: hero.wide ? 32 : 22
        y: hero.wide ? (parent.height - height) / 2 : 22
        width: (hero.wide ? parent.width * 0.56 : parent.width) - x * (hero.wide ? 1 : 2)
        spacing: 11
        Row {
            spacing: 9
            Spinner { on: hub.busy; color: hero.tone; anchors.verticalCenter: parent.verticalCenter }
            Rectangle { visible: !hub.busy; width: 8; height: 8; radius: 4; color: hero.up ? hero.tone : hub.dim; anchors.verticalCenter: parent.verticalCenter }
            LabelText { text: hero.own ? hub.tr("ВЫ ПОКАЗЫВАЕТЕ") : hub.tr("ВЫ В ГОСТЯХ"); color: hero.up ? (hero.live ? hub.mintInk : hub.violetInk) : hub.dim; font.pixelSize: 11; font.letterSpacing: 1.6; font.weight: Font.Bold }
        }
        HeroTitle {
            width: parent.width
            font.pixelSize: hero.wide ? 33 : 26; font.family: hub.display
            text: hero.own
                ? (hub.ow.phase === "live" ? (hub.ow.armed ? hub.tr("Управление у друга") : hub.tr("Идёт показ")) : hub.ow.phase === "check" ? hub.tr("Сверьте число") : hub.ow.phase === "starting" ? hub.tr("Запуск видео…") : hub.ow.phase === "resuming" ? hub.tr("Переподключение") : hub.ow.phase === "invite" ? hub.tr("Приглашение готово") : hub.ow.phase === "connecting" ? hub.tr("Подключение…") : hub.ow.phase === "waiting" || hub.ow.phase === "opening" ? (hub.ow.friend ? hub.tr("Ждём друга") : hub.tr("Комната открыта")) : hub.tr("Пригласить друга"))
                : (hub.gs.phase === "playing" ? (hub.gs.armed ? hub.tr("Вы управляете") : hub.tr("Идёт показ")) : hub.gs.phase === "check" ? hub.tr("Сверьте число") : hub.gs.phase === "resuming" ? hub.tr("Переподключение") : hub.gs.phase === "reply" ? hub.tr("Ответ готов") : hub.guestLive ? hub.tr("Подключение…") : hub.tr("Подключиться к другу"))
        }
        LabelText {
            width: parent.width; color: hero.st.error ? hub.badInk : hub.sub; wrapMode: Text.Wrap; maximumLineCount: 5; font.pixelSize: 14; lineHeight: 1.2
            text: hub.trGo(hero.st.error || hero.st.text) || (hero.own ? hub.tr("Друг увидит вашу игру и сможет взять геймпад, когда вы разрешите.") : hub.tr("Вставьте приглашение или выберите друга. Видео и звук игры откроются прямо в этом окне."))
        }
        LabelText { visible: hero.checking; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 13; color: hub.dim; text: hero.own ? hub.tr("Число должно совпасть с числом «Сверка» у друга. Если нет — завершите сеанс: подключился кто-то другой.") : hub.tr("Назовите это число владельцу: у него должно быть такое же.") }
        Flow {
            visible: hero.up
            width: parent.width; spacing: 9; topPadding: 6
            Btn { objectName: "ownApprove"; visible: hero.own && hub.ow.phase === "check"; highlight: true; glyph: "check"; text: hub.tr("Числа совпали — начать показ"); onClicked: hub.ownCall({ op: "owner-approve" }) }
            Btn {
                objectName: "ownArm"
                visible: hero.own && ["starting", "live"].indexOf(hub.ow.phase) >= 0
                enabled: hub.ow.phase === "live"
                highlight: !hub.ow.armed; glyph: "pad"
                text: hub.ow.armed ? hub.tr("Вернуть управление") : hub.tr("Передать управление")
                onClicked: hub.ownCall({ op: "owner-arm", on: !hub.ow.armed })
            }
            Btn { objectName: "guestBack"; visible: !hero.own && hub.watchable && hub.details; highlight: true; glyph: "play"; text: hub.tr("Вернуться к видео"); onClicked: hub.details = false }
            Btn { objectName: hero.own ? "ownEnd" : "guestEnd"; danger: true; glyph: "x"; text: hub.tr("Завершить"); onClicked: hero.own ? hub.ownCall({ op: "owner-stop" }) : hub.guestCall({ op: "stop" }) }
        }
    }
    Item {
        id: side
        visible: hero.wide || hero.up
        anchors { right: parent.right; rightMargin: hero.wide ? 34 : 22; bottom: hero.wide ? undefined : parent.bottom; bottomMargin: 20; verticalCenter: hero.wide ? parent.verticalCenter : undefined }
        width: hero.wide ? Math.min(parent.width * 0.38, 380) : parent.width - 44
        height: hero.wide ? parent.height : 112
        // the number to compare, so large that it can be read out at once
        Column {
            visible: hero.checking
            anchors.centerIn: parent; spacing: 8
            LabelText { anchors.horizontalCenter: parent.horizontalCenter; text: hub.tr("Сверка"); color: hub.dim; font.pixelSize: 13 }
            Row {
                spacing: 7
                Repeater {
                    model: hero.checking ? 6 : 0
                    Rectangle {
                        width: hero.wide ? 44 : 40; height: hero.wide ? 60 : 52; radius: 13; color: hub.well; border.color: hub.hair
                        x: index > 2 ? 10 : 0
                        LabelText { anchors.centerIn: parent; text: (hero.st.check || "").charAt(index); font.pixelSize: 30; font.weight: Font.DemiBold; font.family: hub.display; color: hub.violetInk }
                    }
                }
            }
        }
        LinkView {
            visible: hero.up && !hero.checking && !waiting.visible
            anchors { left: parent.left; right: parent.right; verticalCenter: parent.verticalCenter }
            near: hub.fr.me || hub.tr("Вы"); far: hub.partner || hub.tr("Друг")
            up: hero.live; back: hub.armedNow; ping: hero.st.rtt || 0
            tone: hero.trouble ? hub.warnInk : hub.light ? hub.mintInk : hub.mint
            caption: hub.routeName === "—" ? "" : hub.routeName
        }
        HeroArt { id: waiting; visible: hero.wide && hero.own && (!hero.up || ["opening", "waiting", "invite"].indexOf(hub.ow.phase) >= 0 && !hub.ow.friend); anchors.fill: parent; calling: hub.calling }
        GuestArt { visible: hero.wide && !hero.own && !hero.up; anchors.fill: parent }
    }
}
