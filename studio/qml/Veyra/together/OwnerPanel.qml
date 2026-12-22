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
    columnSpacing: 16; rowSpacing: 16
    readonly property bool running: ["starting", "live", "resuming"].indexOf(hub.ow.phase) >= 0
    ColumnLayout {
        Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.alignment: Qt.AlignTop
        spacing: 16
        SectionCard {
            visible: !hub.ownLive
            glyph: "friends"; title: hub.tr("Кого зовём?")
            FriendPick { host: true }
            Or { visible: (hub.fr.list || []).length > 0; text: hub.tr("или нового друга") }
            Btn {
                objectName: "ownStart"
                width: parent.width; implicitHeight: 48; highlight: true; glyph: "cast"; text: hub.tr("Создать приглашение")
                enabled: hub.ownRoute !== "turn" || !!hub.ow.turn
                onClicked: hub.ownCall({ op: "owner-start", route: hub.ownRoute, height: hub.ownHeight, fps: hub.ownFps, rate: hub.ownRate, source: hub.ownSource, auto: hub.ownAuto, invite: true })
            }
            LabelText {
                width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 13; color: hub.dim
                text: hub.tr("Отправьте приглашение другу в чат: он вставит его в Veyra Together и подключится.")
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
            glyph: "link"; tint: hub.violetInk; title: hub.tr("Приглашение для друга")
            hint: hub.tr("Скопируйте и отправьте в любой чат. Сеанс начнётся сам, как только друг его вставит.")
            CodeBox { id: inviteOut; onTextChanged: if (replyIn) replyIn.text = ""; objectName: "ownInvite"; text: hub.ow.invite || ""; readOnly: true }
            Btn { objectName: "ownCopy"; width: parent.width; implicitHeight: 48; highlight: !inviteOut.copied; glyph: inviteOut.copied ? "check" : "copy"; text: inviteOut.copied ? hub.tr("Скопировано") : hub.tr("Скопировать приглашение"); onClicked: inviteOut.copyAll() }
            Fold {
                width: parent.width; title: hub.tr("Друг прислал ответ VR3"); open: !hub.ow.code
                CodeBox { id: replyIn; objectName: "ownReply"; placeholderText: "VR3.…"; height: 64 }
                Btn {
                    objectName: "ownApply"
                    highlight: enabled; glyph: "check"; text: hub.tr("Применить ответ")
                    enabled: /^\s*VR3/i.test(replyIn.text)
                    onClicked: hub.ownCall({ op: "owner-reply", code: replyIn.text })
                }
            }
        }
        SectionCard {
            objectName: "ownRoom"
            visible: hub.ownLive && !op.running && hub.ow.phase !== "invite" && (!!hub.ow.code || !!hub.ow.friend)
            glyph: hub.ow.friend ? "friends" : "link"; tint: hub.violetInk
            title: hub.ow.friend ? hub.tr("Ждём: ") + hub.ow.friend : hub.tr("Код комнаты")
            hint: hub.ow.friend ? hub.tr("У друга в Veyra Together уже есть кнопка «Подключиться».") : hub.tr("Друг вводит этот код у себя.")
            LabelText {
                visible: !hub.ow.friend && hub.ow.mode !== "invite"
                objectName: "ownCode"
                text: hub.ow.code ? hub.ow.code.slice(0, 3) + " " + hub.ow.code.slice(3) : "··· ···"
                font.pixelSize: 38; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: 4; color: hub.violetInk
            }
        }
        SectionCard {
            visible: op.running
            glyph: "check"; title: hub.tr("Что сейчас работает")
            // 13.0: «Кадр Veyra» was chosen but the window is shown: say it plainly
            Note {
                objectName: "ownFellBack"
                visible: !!hub.ow.fellBack
                title: hub.tr("Друг видит окно Veyra, а не «Кадр Veyra»")
                text: hub.tr("Виртуальная камера Veyra не отдала кадры за 8 секунд, поэтому включён запасной захват окна. Так другу может приходить меньше кадров, когда окно в фоне. Кнопка ниже включит виртуальную камеру Veyra и попробует снова.")
                action: hub.tr("Снова «Кадр Veyra»"); actionGlyph: "reset"
                onActed: { hub.frameCam(); hub.ownSource = "frame"; hub.ownSet() }
            }
            PeerVersion { }
            Readiness { width: parent.width }
        }
        SectionCard {
            visible: hub.ownLive && !!hub.fr.live && (!!hub.fr.incoming || !!hub.fr.note || !hub.partner && !hub.fr.sent)
            glyph: "friends"; title: hub.tr("Играть вместе снова")
            FriendOffer { width: parent.width }
        }
        SectionCard {
            visible: op.running
            glyph: "pad"; title: hub.tr("Геймпад друга")
            hint: hub.tr("Передавайте управление только тому, кому доверяете. Ctrl+Alt+F12 сразу отключает ввод.")
            PadCheck { visible: hub.ownPadShow; remote: true; chips: false; width: parent.width }
            Flow {
                width: parent.width; spacing: 9
                Btn { objectName: "ownPadToggle"; implicitHeight: 38; glyph: hub.ownPadShow ? "x" : "pad"; text: hub.ownPadShow ? hub.tr("Скрыть кнопки друга") : hub.tr("Кнопки друга"); onClicked: hub.ownPadShow = !hub.ownPadShow }
                Btn { visible: hub.ow.xbox !== "ready" && !(hub.ow.oberon && hub.ow.oberon.on) && typeof veyra !== "undefined" && !!veyra; implicitHeight: 38; glyph: "link"; text: "Xbox V2"; onClicked: veyra.openXboxDialog() }
                Btn { objectName: "ownOberonToggle"; implicitHeight: 38; glyph: "link"; text: hub.ow.oberon && hub.ow.oberon.on ? hub.tr("Выключить Oberon") : "Oberon"; onClicked: hub.ownCall({ op: "owner-oberon", on: !(hub.ow.oberon && hub.ow.oberon.on) }) }
                Btn { visible: !!hub.ow.armed; implicitHeight: 38; glyph: "layers"; text: hub.ow.background ? hub.tr("Управление в фоне: вкл") : hub.tr("Управление в фоне: выкл"); onClicked: hub.ownCall({ op: "owner-background", on: !hub.ow.background }) }
            }
            // 13.4.1: the friend's number on the console, for Xbox V2 as well as Oberon
            Choice { objectName: "ownSlot"; label: hub.tr("Игрок"); options: [{ v: 0, t: "1" }, { v: 1, t: "2" }, { v: 2, t: "3" }, { v: 3, t: "4" }]; current: hub.ow.oberon ? hub.ow.oberon.slot : 0; onPicked: v => hub.ownCall({ op: "owner-oberon", slot: v }) }
            LabelText {
                visible: !!hub.ow.oberon && hub.ow.oberon.slot > 0
                width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 13; color: hub.sub
                text: hub.tr("Друг — отдельный игрок на Xbox, ваш геймпад может работать одновременно. Это проба: поддержка зависит от консоли и игры.")
            }
            // 10.5: Oberon Remote Input without the panel (oberon.go)
            Column {
                objectName: "ownOberon"
                visible: !!hub.ow.oberon && hub.ow.oberon.on
                width: parent.width; spacing: 10
                LabelText {
                    width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 13; color: hub.sub
                    text: hub.ow.oberon && hub.ow.oberon.ready ? hub.tr("Oberon на Xbox подключён и принимает ввод.")
                        : hub.tr("В приложении Oberon Remote Input на Xbox введите адрес этого ПК: ") + ((hub.ow.oberon && hub.ow.oberon.addresses || []).join(hub.tr(" или ")) || "—") + hub.tr(", порт ") + (hub.ow.oberon ? hub.ow.oberon.port : 26401) + "."
                }
            }
        }
        CheckCard { role: "owner"; visible: hub.ownLive && !op.running }
    }
    ColumnLayout {
        Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.alignment: Qt.AlignTop
        spacing: 16
        CheckCard { role: "owner"; visible: !hub.ownLive }
        // 10.5: quality, also during the stream
        SectionCard {
            objectName: "ownQuality"
            glyph: "video"; title: hub.tr("Качество показа")
            hint: op.running ? hub.tr("Битрейт меняется сразу, картинка и источник — с паузой около секунды.") : hub.tr("Если сеть не потянет, качество снизится само и потом вернётся.")
            OwnerControls { width: parent.width }
            HearChoice { }
            LabelText { visible: op.running && !!hub.ow.note; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.mintInk; text: hub.trGo(hub.ow.note || "") }
            LabelText { visible: op.running && !!hub.ow.video; width: parent.width; text: hub.ow.video || ""; color: hub.dim; font.pixelSize: 11; wrapMode: Text.Wrap; maximumLineCount: 3 }
        }
    }
}
