// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls.Basic // 11.0: the Windows style ignores a custom background
import QtQuick.Layouts
import ".."
// 10.0: the native guest screen. 13.4: friends first, the invitation below them.
GridLayout {
    id: gp
    columns: hub.slim ? 1 : 2
    columnSpacing: 16; rowSpacing: 16
    readonly property var pad: hub.guestPad
    ColumnLayout {
        // while the line is being made there is nothing to choose here
        visible: !hub.guestLive || hub.gs.phase === "reply" || hub.gs.phase === "playing" || !!hub.gs.audio
        Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.alignment: Qt.AlignTop
        spacing: 16
        // before the session: a friend, or a code
        SectionCard {
            visible: !hub.guestLive
            title: hub.tr("К кому идём?")
            FriendPick { host: false }
            Or { visible: (hub.fr.list || []).length > 0; text: hub.tr("или по коду") }
            TextField {
                id: codeField
                objectName: "guestCode"
                // 10.3: six digits, or a whole VC3 invitation pasted from the chat
                readonly property bool invite: /^\s*(VT4|VC3)/i.test(text)
                // 14.1: the friend's own code (K7QM-4XHT) typed here is a friend request
                readonly property bool person: /^[A-HJ-NP-Z2-9]{8}$/i.test(text.replace(/[\s-]/g, ""))
                readonly property bool digits: !invite && /^[\d\s-]+$/.test(text)
                width: parent.width; height: 54
                placeholderText: hub.tr("Код от друга")
                font.family: hub.face; font.pixelSize: digits ? 24 : 14; font.weight: Font.DemiBold; font.letterSpacing: digits ? 5 : 0
                color: hub.ink
                placeholderTextColor: hub.light ? "#8a93a0" : "#69727e"
                selectionColor: hub.accent; selectedTextColor: hub.onAccent
                background: Rectangle { radius: 18; color: hub.well; border.color: hub.sub; border.width: codeField.activeFocus ? 2 : 0 }
                leftPadding: 18; rightPadding: 18
                onAccepted: if (connectBtn.enabled) connectBtn.clicked()
            }
            Btn {
                id: connectBtn
                objectName: "guestConnect"
                width: parent.width; implicitHeight: 48
                highlight: true; glyph: codeField.person ? "plus" : "right"; text: codeField.person ? hub.tr("Добавить в друзья") : hub.tr("Подключиться")
                enabled: codeField.person || (codeField.invite ? codeField.text.length > 40 : /^[\d\s-]+$/.test(codeField.text) && codeField.text.replace(/\D/g, "").length === 6) && (hub.guestRoute !== "turn" || !!hub.gs.turn)
                onClicked: {
                    if (!codeField.person) return hub.guestCall({ op: "start", code: codeField.text, route: hub.guestRoute })
                    hub.frCall({ op: "friend-add", code: codeField.text }); codeField.text = ""; hub.go("friends")
                }
            }
            LabelText {
                visible: codeField.person
                width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 13; color: hub.dim
                text: hub.tr("Это личный код друга. Отправим ему запрос: когда он нажмёт «Принять», вы будете звать друг друга одной кнопкой.")
            }
            Fold {
                width: parent.width; title: hub.tr("Как соединяемся")
                open: hub.guestRoute === "turn"
                note: ({ auto: hub.tr("Интернет"), lan: hub.tr("Локальная сеть"), turn: "TURN", tailscale: "Tailscale" })[hub.guestRoute] || ""
                Choice { options: [{ v: "auto", t: hub.tr("Интернет") }, { v: "lan", t: hub.tr("Локальная сеть") }, { v: "turn", t: "TURN" }, { v: "tailscale", t: "Tailscale" }]; current: hub.guestRoute; onPicked: v => hub.guestRoute = v }
                TurnSetup { visible: hub.guestRoute === "turn"; width: parent.width; label: hub.gs.turn || "" }
                Choice { objectName: "guestEmbed"; label: hub.tr("Видео"); options: [{ v: true, t: hub.tr("В этом окне") }, { v: false, t: hub.tr("Отдельным окном") }]; current: hub.gs.embed !== false; onPicked: v => hub.guestCall({ op: "embed", on: v }) }
            }
        }
        // 10.3: the answer to a VC3 invitation, for the owner
        SectionCard {
            visible: hub.gs.phase === "reply"
            title: hub.tr("Ответ для владельца")
            hint: hub.tr("Скопируйте и отправьте тому, кто прислал приглашение.")
            CodeBox { id: replyOut; objectName: "guestReply"; text: hub.gs.reply || ""; readOnly: true }
        }
        // during the session
        SectionCard {
            visible: hub.guestLive && (hub.gs.phase === "playing" || !!hub.gs.audio)
            title: hub.tr("Картинка и звук")
            PeerVersion { }
            Flow {
                visible: hub.gs.video === "rtp" && hub.gs.phase === "playing"
                width: parent.width; spacing: 9
                Btn { implicitHeight: 38; glyph: "down"; text: hub.tr("Картинку легче"); onClicked: hub.guestCall({ op: "quality", dir: "down" }) }
                Btn { implicitHeight: 38; glyph: "plus"; text: hub.tr("Картинку лучше"); onClicked: hub.guestCall({ op: "quality", dir: "up" }) }
            }
            LabelText { visible: !!hub.gs.note; width: parent.width; wrapMode: Text.Wrap; text: hub.trGo(hub.gs.note || ""); color: hub.mintInk; font.pixelSize: 13 }
            RowLayout {
                visible: !!hub.gs.audio
                width: parent.width; spacing: 10
                IconBtn { glyph: hub.gs.muted ? "mute" : "sound"; tip: hub.gs.muted ? hub.tr("Включить звук") : hub.tr("Выключить звук"); onClicked: hub.guestCall({ op: "audio", mute: !hub.gs.muted }) }
                StudioSlider {
                    id: vol
                    Layout.fillWidth: true; from: 0; to: 100; stepSize: 5
                    value: hub.gs.volume === undefined ? 100 : hub.gs.volume
                    opacity: hub.gs.muted ? 0.4 : 1
                    Accessible.name: hub.tr("Громкость")
                    onMoved: hub.guestCall({ op: "audio", volume: Math.round(value) })
                }
                LabelText { text: Math.round(vol.value) + "%"; font.pixelSize: 13; Layout.preferredWidth: 40; horizontalAlignment: Text.AlignRight }
            }
            Grid {
                visible: hub.gs.phase === "playing"
                width: parent.width; columns: width > 380 ? 2 : 1; columnSpacing: 18; rowSpacing: 12
                Stat { label: hub.tr("Ваши нажатия"); value: hub.gs.armed ? (hub.gs.inputRtt ? hub.gs.inputRtt + hub.tr(" мс") : "—") + " · " + (hub.gs.input === "native" ? hub.tr("напрямую") : hub.tr("через канал сеанса")) : hub.tr("играет владелец"); tint: hub.gs.armed ? hub.mintInk : hub.ink }
                Stat { label: hub.tr("Опрос геймпада"); value: hub.gs.armed ? hub.num(hub.gs.pollHz || undefined, " Гц") : "—" }
                // 10.1: where the time goes (MEASURE-RU.md)
                Stat { visible: !!hub.gs.frames; label: hub.tr("Из чего задержка"); value: (hub.gs.ownerMs ? hub.tr("владелец ") + hub.gs.ownerMs.toFixed(1) + " · " : "") + hub.tr("сеть ≈ ") + Math.round((hub.gs.rtt || 0) / 2) + (hub.gs.spreadMs ? hub.tr(" · кадр ") + hub.gs.spreadMs.toFixed(1) : "") + hub.tr(" мс") }
                Stat { visible: !!hub.gs.sound; label: hub.tr("Запас звука"); value: hub.gs.sound ? Math.round(hub.gs.sound.wait) + hub.tr(" мс") : "—" }
            }
            LabelText { visible: !!hub.gs.player; width: parent.width; text: hub.gs.player || ""; color: hub.dim; font.pixelSize: 11; elide: Text.ElideRight }
        }
        SectionCard {
            visible: hub.guestLive && !!hub.fr.live && (!!hub.fr.incoming || !!hub.fr.note || !hub.partner && !hub.fr.sent)
            title: hub.tr("Играть вместе снова")
            FriendOffer { width: parent.width }
        }
        CheckCard { role: "guest"; visible: !hub.guestLive }
    }
    SectionCard {
        Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.alignment: Qt.AlignTop
        title: gp.pad ? gp.pad.name : hub.tr("Подключите геймпад")
        hint: gp.pad ? hub.tr("Нажмите любую кнопку: она загорится на рисунке.") : hub.tr("USB или Bluetooth: Xbox, DualSense, Switch Pro и другие")
        PadCheck { width: parent.width; chips: false } // 10.6: the picture of the real gamepad
        Flow {
            width: parent.width; spacing: 9
            Btn { implicitHeight: 38; glyph: "pad"; text: hub.tr("Тест вибрации"); enabled: !!gp.pad; onClicked: hub.guestCall({ op: "rumble" }) }
            Btn {
                visible: (hub.gs.pads || []).length > 1; implicitHeight: 38; glyph: "swap"; text: hub.tr("Другой геймпад")
                onClicked: {
                    const pads = hub.gs.pads, cur = gp.pad ? pads.findIndex(x => x.slot === gp.pad.slot) : -1
                    hub.guestCall({ op: "slot", slot: pads[(cur + 1) % pads.length].slot })
                }
            }
        }
        Choice { objectName: "guestKeys"; label: hub.tr("Клавиатура"); options: [{ v: true, t: hub.tr("Как геймпад") }, { v: false, t: hub.tr("Выключена") }]; current: !!hub.gs.keyboard; onPicked: v => hub.guestCall({ op: "keyboard", on: v }) }
        LabelText {
            // 10.2: the panel's keys (keypad.go)
            visible: !!hub.gs.keyboard
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim; lineHeight: 1.15
            text: hub.tr("Пробел — A, C/X/V — B/X/Y, WASD и IJKL — стики, стрелки — крестовина, Q/E — бамперы, Shift/R — курки, Enter — Menu, Backspace — View.") + " " + hub.tr("Работает, когда активно окно Veyra или плеера.")
        }
    }
}
