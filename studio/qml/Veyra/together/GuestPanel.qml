// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls.Basic // 11.0: the Windows style ignores a custom background
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 10.0: the native guest screen (stage 1 of the plan without WebView2)
GridLayout {
    id: gp
    columns: hub.slim ? 1 : 2
    columnSpacing: 14
    rowSpacing: 12
    readonly property var pad: hub.guestPad
    readonly property bool pressed: !!pad && (pad.buttons !== 0 || pad.axes.some((a, i) => i < 4 ? Math.abs(a) > 9000 : a > 3000))
    Card {
        Layout.fillWidth: true
        Layout.preferredWidth: 1
        Layout.preferredHeight: Math.max(sessionCard.Layout.preferredHeight, padCol.implicitHeight + 40)
        Column {
            id: padCol
            anchors.fill: parent; anchors.margins: 20; spacing: 12
            PadCheck { width: parent.width } // 10.6: the picture of the real gamepad
            LabelText {
                // 10.2: the panel's keys (keypad.go)
                visible: !!hub.gs.keyboard
                width: parent.width; wrapMode: Text.Wrap; horizontalAlignment: Text.AlignHCenter; font.pixelSize: 11; color: hub.dim
                text: hub.tr("Пробел — A, C/X/V — B/X/Y, WASD и IJKL — стики, стрелки — крестовина, Q/E — бамперы, Shift/R — курки, Enter — Menu, Backspace — View.") + " " + hub.tr("Работает, когда активно окно Veyra или плеера.")
            }
            LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: gp.pad ? gp.pad.name : hub.tr("USB или Bluetooth: Xbox, DualSense, Switch Pro и другие"); color: gp.pad ? hub.ink : hub.dim; font.weight: gp.pad ? Font.DemiBold : Font.Normal; font.pixelSize: 13 }
            Flow {
                width: parent.width
                spacing: 6
                Btn { flat: true; glyph: "gamepad"; text: hub.tr("Тест вибрации"); enabled: !!gp.pad; onClicked: hub.guestCall({ op: "rumble" }) }
                Btn { objectName: "guestKeys"; flat: !hub.gs.keyboard; glyph: "settings"; text: hub.gs.keyboard ? hub.tr("Клавиатура как геймпад") : hub.tr("Клавиатура выключена"); onClicked: hub.guestCall({ op: "keyboard", on: !hub.gs.keyboard }) }
                Btn {
                    visible: (hub.gs.pads || []).length > 1; flat: true; glyph: "right"; text: hub.tr("Другой геймпад")
                    onClicked: {
                        const pads = hub.gs.pads, cur = gp.pad ? pads.findIndex(x => x.slot === gp.pad.slot) : -1
                        hub.guestCall({ op: "slot", slot: pads[(cur + 1) % pads.length].slot })
                    }
                }
            }
        }
    }
    Card {
        id: sessionCard
        Layout.fillWidth: true
        Layout.preferredWidth: 1
        Layout.fillHeight: !hub.slim // 11.5.2: as tall as the gamepad card next to it
        Layout.alignment: Qt.AlignTop
        Layout.preferredHeight: Math.max(268, (hub.guestLive ? liveCol.implicitHeight : prepCol.implicitHeight) + 40)
        // before the session: code and connect
        Column {
            id: prepCol
            visible: !hub.guestLive
            anchors.fill: parent; anchors.margins: 20; spacing: 12
            LabelText { text: hub.tr("Приглашение от друга"); color: hub.dim; font.pixelSize: 13 }
            TextField {
                id: codeField
                objectName: "guestCode"
                // 10.3: six digits, or a whole VC3 invitation pasted from the chat
                readonly property bool invite: /^\s*(VT4|VC3)/i.test(text)
                width: parent.width
                height: 56
                placeholderText: hub.tr("Вставьте приглашение")
                font.family: "Segoe UI"; font.pixelSize: invite || !text ? 15 : 26; font.weight: Font.DemiBold; font.letterSpacing: invite || !text ? 0 : 6
                color: hub.ink
                placeholderTextColor: hub.light ? "#b4bcc4" : "#4b525b"
                background: Rectangle { radius: height / 2 > 30 ? 18 : height / 2; color: hub.raised; border.color: hub.ink; border.width: codeField.activeFocus ? 1.5 : 0 }
                leftPadding: 16
                onAccepted: connectBtn.clicked()
            }
            Flow {
                width: parent.width
                spacing: 6
                LabelText { text: hub.tr("Сеть"); color: hub.dim; font.pixelSize: 13; height: 32; verticalAlignment: Text.AlignVCenter; rightPadding: 6 }
                Repeater {
                    model: [{ v: "auto", t: hub.tr("Интернет") }, { v: "lan", t: hub.tr("Локальная сеть") }, { v: "turn", t: "TURN" }, { v: "tailscale", t: "Tailscale" }]
                    Btn { flat: hub.guestRoute !== modelData.v; text: modelData.t; implicitHeight: 32; onClicked: hub.guestRoute = modelData.v }
                }
            }
            TurnSetup { visible: hub.guestRoute === "turn"; width: parent.width; label: hub.gs.turn || "" }
            Btn {
                id: connectBtn
                objectName: "guestConnect"
                width: parent.width
                highlight: true; glyph: "right"; text: hub.tr("Подключиться")
                enabled: (codeField.invite ? codeField.text.length > 40 : codeField.text.replace(/\D/g, "").length === 6) && (hub.guestRoute !== "turn" || !!hub.gs.turn)
                onClicked: hub.guestCall({ op: "start", code: codeField.text, route: hub.guestRoute })
            }
            LabelText {
                width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
                text: hub.tr("Видео откроется прямо в этом окне.")
            }
            Row {
                spacing: 14
                LabelText {
                    text: hub.gs.embed === false ? hub.tr("Видео: отдельное окно") : hub.tr("Видео: в окне Veyra"); color: hub.mintInk; font.pixelSize: 12; font.underline: true
                    TapHandler { onTapped: hub.guestCall({ op: "embed", on: hub.gs.embed === false }) }
                    HoverHandler { cursorShape: Qt.PointingHandCursor }
                }
            }
        }
        // during the session
        Column {
            id: liveCol
            visible: hub.guestLive
            anchors.fill: parent; anchors.margins: 20; spacing: 14
            Btn {
                visible: hub.watchable && hub.details
                width: parent.width; highlight: true; glyph: "play"; text: hub.tr("Вернуться к видео")
                onClicked: hub.details = false
            }
            // 10.3: the answer to a VC3 invitation, for the owner
            Column {
                visible: hub.gs.phase === "reply"
                width: parent.width; spacing: 8
                LabelText { text: hub.tr("Ответ для владельца"); color: hub.dim; font.pixelSize: 13 }
                CodeBox { id: replyOut; objectName: "guestReply"; text: hub.gs.reply || ""; readOnly: true }
                Btn {
                    objectName: "guestCopyReply"
                    highlight: true; glyph: "right"; text: replyOut.copied ? hub.tr("Скопировано") : hub.tr("Скопировать ответ")
                    onClicked: { replyOut.copyAll(); hub.guestCall({ op: "copied" }) }
                }
            }
            Row {
                spacing: 18
                Stat { label: hub.gs.friend ? hub.tr("Друг") : hub.tr("Комната"); value: hub.gs.friend || hub.gs.room || "—" }
                Stat { label: hub.gs.resumed ? hub.tr("Сверка · ключ ✓") : hub.tr("Сверка"); reveal: true; value: hub.gs.check ? hub.gs.check.slice(0, 3) + " " + hub.gs.check.slice(3) : "······"; tint: hub.mintInk }
                Stat { label: "RTT"; value: (hub.gs.rtt ? hub.gs.rtt + hub.tr(" мс") : "—") + (hub.gs.relay ? " · " + hub.tr("через TURN") : "") }
            }
            Row {
                spacing: 18
                Stat { label: hub.tr("Видео"); value: hub.gs.frames ? Math.round(hub.gs.fps) + hub.tr(" к/с · ") + hub.gs.rate.toFixed(1) + hub.tr(" Мбит/с") : hub.tr("ждём кадры") }
                Stat { label: hub.tr("Ввод"); value: hub.gs.armed ? (hub.gs.input === "native" ? hub.tr("напрямую") : hub.tr("через канал сеанса")) + (hub.gs.inputRtt ? " · " + hub.gs.inputRtt + hub.tr(" мс") : "") + (hub.gs.pollHz ? " · " + hub.gs.pollHz + hub.tr(" Гц") : "") : hub.tr("у владельца"); tint: hub.gs.armed ? hub.mintInk : hub.ink }
            }
            // 10.1: where the time goes (MEASURE-RU.md)
            Stat {
                visible: !!hub.gs.frames
                label: hub.tr("Задержка по участкам")
                value: (hub.gs.ownerMs ? hub.tr("владелец ") + hub.gs.ownerMs.toFixed(1) + " · " : "") + hub.tr("сеть ≈ ") + Math.round((hub.gs.rtt || 0) / 2) + (hub.gs.spreadMs ? hub.tr(" · кадр ") + hub.gs.spreadMs.toFixed(1) : "") + hub.tr(" мс")
            }
            Row {
                spacing: 10
                visible: hub.gs.video === "rtp" && hub.gs.phase === "playing"
                Btn { flat: true; implicitHeight: 34; glyph: "sliders"; text: hub.tr("Попросить качество ниже"); onClicked: hub.guestCall({ op: "quality", dir: "down" }) }
                Btn { flat: true; implicitHeight: 34; text: hub.tr("Выше"); onClicked: hub.guestCall({ op: "quality", dir: "up" }) }
                LabelText { visible: !!hub.gs.note; text: hub.trGo(hub.gs.note || ""); color: hub.dim; font.pixelSize: 12; anchors.verticalCenter: parent.verticalCenter }
            }
            Row {
                spacing: 10
                visible: !!hub.gs.audio
                Btn { flat: true; implicitHeight: 34; glyph: "music"; text: hub.gs.muted ? hub.tr("Включить звук") : hub.tr("Выключить звук"); onClicked: hub.guestCall({ op: "audio", mute: !hub.gs.muted }) }
                StudioSlider {
                    width: 130; from: 0; to: 100; stepSize: 5
                    value: hub.gs.volume
                    anchors.verticalCenter: parent.verticalCenter
                    onPressedChanged: if (!pressed) hub.guestCall({ op: "audio", volume: Math.round(value) })
                }
            }
            LabelText { visible: !!hub.gs.player; width: parent.width; text: hub.gs.player || ""; color: hub.dim; font.pixelSize: 11; elide: Text.ElideRight }
            PeerVersion { width: parent.width } // 13.3
            FriendOffer { width: parent.width }
            Row {
                spacing: 9
                Btn { objectName: "guestEnd"; glyph: "x"; text: hub.tr("Завершить"); onClicked: hub.guestCall({ op: "stop" }) }
                Btn {
                    flat: true; glyph: "info"; text: copied ? hub.tr("Скопировано") : hub.tr("Данные для замера")
                    property bool copied: false
                    // MEASURE-RU.md: versions, RTT, input and video counters as JSON in the clipboard
                    onClicked: {
                        clip.text = hub.vyView.guest(JSON.stringify({ op: "measure" }))
                        clip.selectAll(); clip.copy(); clip.text = ""
                        copied = true; copiedTimer.restart()
                    }
                    Timer { id: copiedTimer; interval: 1800; onTriggered: parent.copied = false }
                    TextEdit { id: clip; visible: false }
                }
            }
        }
    }
}
