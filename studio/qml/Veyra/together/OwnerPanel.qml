// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
// 13.4: what must be done now is in Hero.qml; here is what may be looked at
// or changed: before a session the ways to call a friend and the check,
// during it the state on the left and the quality on the right.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
GridLayout {
    id: op
    columns: hub.slim ? 1 : 2
    columnSpacing: 44; rowSpacing: 18
    readonly property bool running: ["starting", "live", "resuming"].indexOf(hub.ow.phase) >= 0
    ColumnLayout {
        Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.alignment: Qt.AlignTop
        spacing: 18
        SectionCard {
            visible: !hub.ownLive
            title: hub.tr("Кого зовём?")
            FriendPick { host: true }
            Or { visible: (hub.fr.list || []).length > 0; text: hub.tr("или нового друга") }
            Btn {
                objectName: "ownStart"
                width: parent.width; implicitHeight: 56; highlight: true; glyph: "cast"; text: hub.tr("Получить код для друга")
                enabled: hub.ownRoute !== "turn" || !!hub.ow.turn
                onClicked: hub.ownCall({ op: "owner-start", route: hub.ownRoute, height: hub.ownHeight, fps: hub.ownFps, rate: hub.ownRate, source: hub.ownSource, auto: hub.ownAuto, invite: true })
            }
            LabelText {
                width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 15; color: hub.sub
                text: hub.tr("Шесть цифр: друг введёт их у себя и подключится. После первой игры добавьте друг друга, и код больше не понадобится.")
            }
            Fold {
                width: parent.width; title: hub.tr("Как соединяемся")
                open: hub.ownRoute === "turn"
                note: ({ auto: hub.tr("Интернет"), lan: hub.tr("Локальная сеть"), turn: "TURN", tailscale: "Tailscale" })[hub.ownRoute] || ""
                Choice { options: [{ v: "auto", t: hub.tr("Интернет") }, { v: "lan", t: hub.tr("Локальная сеть") }, { v: "turn", t: "TURN" }, { v: "tailscale", t: "Tailscale" }]; current: hub.ownRoute; onPicked: v => hub.ownRoute = v }
                TurnSetup { visible: hub.ownRoute === "turn"; width: parent.width; label: hub.ow.turn || "" }
            }
        }
        // 10.3: VC3 invitation and the friend's VR3 answer (invite.go)
        SectionCard {
            visible: hub.ownLive && !op.running && hub.ow.phase === "invite"
            title: hub.ow.code ? hub.tr("Если код не сработал") : hub.tr("Большое приглашение")
            hint: hub.ow.code ? hub.tr("Обновите Veyra Together у друга: код работает с версии 14.1.") : hub.tr("Отправьте этот текст другу в чат. Он пришлёт ответ, вставьте его ниже.")
            // 14.1: only when no server answers, or the friend cannot update
            Fold {
                id: bigWay
                width: parent.width; title: hub.tr("Встретиться без кода"); open: !hub.ow.code
                visible: !!hub.ow.invite
                CopyBtn { objectName: "ownCopyBig"; visible: !!hub.ow.code; implicitHeight: 44; words: hub.tr("Скопировать большое приглашение"); what: hub.ow.invite || "" }
                CodeBox { id: inviteOut; onTextChanged: if (replyIn) replyIn.text = ""; objectName: "ownInvite"; text: hub.ow.invite || ""; readOnly: true }
                LabelText { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 15; color: hub.sub; text: hub.tr("Друг вставит его у себя и пришлёт ответ, он начинается с VR3:") }
                CodeBox { id: replyIn; objectName: "ownReply"; placeholderText: "VR3.…"; height: 76 }
                Btn {
                    objectName: "ownApply"
                    highlight: enabled; glyph: "check"; text: hub.tr("Применить ответ")
                    enabled: /^\s*VR3/i.test(replyIn.text)
                    onClicked: hub.ownCall({ op: "owner-reply", code: replyIn.text })
                }
            }
        }
        SectionCard {
            visible: op.running
            title: hub.tr("Что сейчас работает")
            // 13.0: «Кадр Veyra» was chosen but the window is shown: say it plainly
            Note {
                objectName: "ownFellBack"
                visible: !!hub.ow.fellBack
                title: hub.tr("Друг видит окно Veyra, а не «Кадр Veyra»")
                text: hub.tr("Виртуальная камера Veyra не отдала кадры за 8 секунд, поэтому включён запасной захват окна. Так другу может приходить меньше кадров, когда окно в фоне. Кнопка ниже включит виртуальную камеру Veyra и попробует снова.")
                action: hub.tr("Снова «Кадр Veyra»"); actionGlyph: "reset"
                onActed: { hub.frameCam(); hub.ownSource = "frame"; hub.ownSet() }
            }
            // 14.1: a real report: 30 of 60 frames all evening, and nobody knew why
            Note {
                objectName: "ownHalfRate"
                visible: hub.halfRate && !hub.halfRateKeep && hub.ownFps >= 60 && hub.ow.phase === "live" && !hub.ow.paused && hub.ow.sentFps > 0 && hub.ow.sentFps < 40
                kind: "info"
                title: hub.tr("Другу уходит 30 кадров в секунду")
                text: hub.tr("В Veyra включено «60→30»: она убирает каждый второй кадр. Для консольных игр с 30 к/с так и нужно. Если игра идёт в 60 к/с, выключите это, и картинка у друга станет вдвое плавнее.")
                action: hub.tr("Выключить 60→30"); actionGlyph: "check"
                other: hub.tr("Игра и так 30 к/с")
                onActed: hub.fullRate()
                onDeclined: hub.halfRateKeep = true
            }
            PeerVersion { }
            Readiness { width: parent.width }
        }
        SectionCard {
            visible: hub.ownLive && !!hub.fr.live && (!!hub.fr.incoming || !!hub.fr.note || !hub.partner && !hub.fr.sent)
            title: hub.tr("Играть вместе снова")
            FriendOffer { width: parent.width }
        }
        SectionCard {
            visible: op.running
            title: hub.tr("Геймпад друга")
            hint: hub.tr("Передавайте управление только тому, кому доверяете.") + " " + hub.tr("Ctrl+Alt+F11 отдаёт геймпад и забирает его, не выходя из игры. Ctrl+Alt+F12 сразу отключает ввод.")
            PadCheck { visible: hub.ownPadShow; remote: true; chips: false; width: parent.width }
            Flow {
                width: parent.width; spacing: 9
                Btn { objectName: "ownPadToggle"; implicitHeight: 44; glyph: hub.ownPadShow ? "x" : "pad"; text: hub.ownPadShow ? hub.tr("Скрыть кнопки друга") : hub.tr("Кнопки друга"); onClicked: hub.ownPadShow = !hub.ownPadShow }
                Btn { visible: hub.ow.xbox !== "ready" && !(hub.ow.oberon && hub.ow.oberon.on) && typeof veyra !== "undefined" && !!veyra; implicitHeight: 44; glyph: "link"; text: "Xbox V2"; onClicked: veyra.openXboxDialog() }
                Btn { objectName: "ownOberonToggle"; implicitHeight: 44; glyph: "link"; text: hub.ow.oberon && hub.ow.oberon.on ? hub.tr("Выключить Oberon") : "Oberon"; onClicked: hub.ownCall({ op: "owner-oberon", on: !(hub.ow.oberon && hub.ow.oberon.on) }) }
                Btn { visible: !!hub.ow.armed; implicitHeight: 44; glyph: "layers"; text: hub.ow.background ? hub.tr("Управление в фоне: вкл") : hub.tr("Управление в фоне: выкл"); onClicked: hub.ownCall({ op: "owner-background", on: !hub.ow.background }) }
            }
            // 13.4.1: the friend's number on the console, for Xbox V2 as well as Oberon
            Choice { objectName: "ownSlot"; label: hub.tr("Игрок"); options: [{ v: 0, t: "1" }, { v: 1, t: "2" }, { v: 2, t: "3" }, { v: 3, t: "4" }]; current: hub.ow.oberon ? hub.ow.oberon.slot : 0; onPicked: v => hub.ownCall({ op: "owner-oberon", slot: v }) }
            LabelText {
                visible: !!hub.ow.oberon && hub.ow.oberon.slot > 0
                width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 15; color: hub.sub
                text: hub.tr("Друг — отдельный игрок на Xbox, ваш геймпад может работать одновременно. Это проба: поддержка зависит от консоли и игры.")
            }
            // 10.5: Oberon Remote Input without the panel (oberon.go)
            Column {
                objectName: "ownOberon"
                visible: !!hub.ow.oberon && hub.ow.oberon.on
                width: parent.width; spacing: 10
                LabelText {
                    width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 15; color: hub.sub
                    text: hub.ow.oberon && hub.ow.oberon.ready ? hub.tr("Oberon на Xbox подключён и принимает ввод.")
                        : hub.tr("В приложении Oberon Remote Input на Xbox введите адрес этого ПК: ") + ((hub.ow.oberon && hub.ow.oberon.addresses || []).join(hub.tr(" или ")) || "—") + hub.tr(", порт ") + (hub.ow.oberon ? hub.ow.oberon.port : 26401) + "."
                }
            }
        }
        CheckCard { role: "owner"; visible: hub.ownLive && !op.running }
    }
    ColumnLayout {
        Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.alignment: Qt.AlignTop
        spacing: 18
        CheckCard { role: "owner"; visible: !hub.ownLive }
        SectionCard {
            objectName: "ownResponse"
            visible: hub.ow.phase === "live" && !!hub.ow.resp // 16.1: the friend measured it (response.go)
            title: hub.tr("Отклик у друга")
            hint: hub.tr("Сколько проходит у друга от нажатия до ответа на экране. Последнюю часть чувствуете и вы: её уменьшают режим 60 или 120 к/с в игре и выключенная генерация кадров в Veyra.")
            ResponseWire { width: parent.width; own: true; r: hub.ow.resp || null }
        }
        // 10.5: quality, also during the stream
        SectionCard {
            objectName: "ownQuality"
            title: hub.tr("Качество показа")
            hint: op.running ? hub.tr("Битрейт меняется сразу, картинка и источник — с паузой около секунды.") : hub.tr("Если сеть не потянет, качество снизится само и потом вернётся.")
            OwnerControls { width: parent.width }
            HearChoice { }
            LabelText { visible: op.running && !!hub.ow.note; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 15; color: hub.mintInk; text: hub.trGo(hub.ow.note || "") }
            LabelText { visible: op.running && !!hub.ow.video; width: parent.width; text: hub.ow.video || ""; color: hub.dim; font.pixelSize: 13; wrapMode: Text.Wrap; maximumLineCount: 3 }
        }
    }
}
