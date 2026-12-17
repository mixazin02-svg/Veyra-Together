// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
GridLayout {
    columns: hub.slim ? 1 : 2
    columnSpacing: 14
    rowSpacing: 12
    Card {
        Layout.fillWidth: true
        Layout.preferredWidth: 1
        Layout.preferredHeight: Math.max(300, (hub.ownLive ? roomCol.implicitHeight : setupCol.implicitHeight) + 40, liveCard.implicitH)
        Column {
            id: setupCol
            visible: !hub.ownLive
            anchors.fill: parent; anchors.margins: 20; spacing: 10
            LabelText { text: hub.tr("Перед комнатой"); color: hub.dim; font.pixelSize: 13 }
            Choice { label: hub.tr("Сеть"); options: [{ v: "auto", t: hub.tr("Интернет") }, { v: "lan", t: hub.tr("Локальная сеть") }, { v: "turn", t: "TURN" }]; current: hub.ownRoute; onPicked: v => hub.ownRoute = v }
            TurnSetup { visible: hub.ownRoute === "turn"; width: parent.width; label: hub.ow.turn || "" }
            ProfilePicker { width: parent.width }
            Choice { label: hub.tr("Источник"); options: [{ v: "frame", t: hub.tr("Кадр Veyra") }, { v: "window", t: hub.tr("Окно Veyra") }]; current: hub.ownSource; onPicked: v => { hub.ownSource = v; hub.ownSet() } }
            Choice { label: hub.tr("Картинка"); options: hub.pictures; current: hub.ownHeight + "/" + hub.ownFps; onPicked: v => { hub.pickPicture(v); hub.ownCustom() } }
            Choice { label: hub.tr("Мбит/с"); options: hub.rates; current: hub.ownRate; onPicked: v => { hub.ownRate = v; hub.ownCustom() } }
            Choice { label: hub.tr("Качество"); options: [{ v: true, t: hub.tr("Авто при плохой связи") }, { v: false, t: hub.tr("Как выбрано") }]; current: hub.ownAuto; onPicked: v => { hub.ownAuto = v; hub.ownCustom() } }
            Btn {
                objectName: "ownStart"
                width: parent.width; highlight: true; glyph: "cast"; text: hub.tr("Пригласить друга")
                enabled: hub.ownRoute !== "turn" || !!hub.ow.turn
                onClicked: hub.ownCall({ op: "owner-start", route: hub.ownRoute, height: hub.ownHeight, fps: hub.ownFps, rate: hub.ownRate, source: hub.ownSource, auto: hub.ownAuto, invite: true })
            }
            LabelText {
                width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
                text: hub.tr("Вы получите одно приглашение: отправьте его другу в чат. Он вставит его в Veyra Together как гость.")
            }
        }
        Column {
            id: roomCol
            visible: hub.ownLive
            anchors.fill: parent; anchors.margins: 20; spacing: 12
            LabelText { visible: hub.ow.mode !== "invite"; text: hub.ow.friend ? hub.tr("Друг") : hub.tr("Код комнаты"); color: hub.dim; font.pixelSize: 13 }
            LabelText {
                visible: hub.ow.mode !== "invite"
                objectName: "ownCode"
                text: hub.ow.friend ? hub.ow.friend : hub.ow.code ? hub.ow.code.slice(0, 3) + " " + hub.ow.code.slice(3) : "··· ···"
                width: parent.width; elide: Text.ElideRight
                font.pixelSize: hub.ow.friend ? 30 : 40; font.weight: Font.DemiBold; font.letterSpacing: hub.ow.friend ? 0 : 5; color: hub.mintInk
            }
            // 10.3: VC3 invitation and the friend's VR3 answer (invite.go)
            Column {
                visible: hub.ow.phase === "invite"
                width: parent.width; spacing: 8
                LabelText { text: hub.tr("Приглашение"); color: hub.dim; font.pixelSize: 13 }
                CodeBox { id: inviteOut; objectName: "ownInvite"; text: hub.ow.invite || ""; readOnly: true }
                Btn { objectName: "ownCopy"; glyph: "right"; text: inviteOut.copied ? hub.tr("Скопировано") : hub.tr("Скопировать приглашение"); onClicked: inviteOut.copyAll() }
                LabelText { width: parent.width; wrapMode: Text.Wrap; text: hub.ow.code ? hub.tr("Если друг прислал ответ — вставьте его сюда") : hub.tr("Ответ от друга"); color: hub.dim; font.pixelSize: 13 }
                CodeBox { id: replyIn; objectName: "ownReply"; placeholderText: "VR3.…"; height: hub.ow.code ? 48 : 76 }
                Btn {
                    objectName: "ownApply"
                    width: parent.width; highlight: !hub.ow.code; glyph: "play"; text: hub.tr("Применить ответ")
                    enabled: /^\s*VR3/i.test(replyIn.text)
                    onClicked: hub.ownCall({ op: "owner-reply", code: replyIn.text })
                }
            }
            Row {
                visible: !!hub.ow.check
                spacing: 18
                Stat { label: hub.ow.resumed ? hub.tr("Сверка · ключ ✓") : hub.tr("Сверка"); reveal: true; value: hub.ow.check ? hub.ow.check.slice(0, 3) + " " + hub.ow.check.slice(3) : ""; tint: hub.mintInk }
                Stat { label: "RTT"; value: hub.ow.rtt ? hub.ow.rtt + hub.tr(" мс") : "—" }
            }
            Btn {
                objectName: "ownApprove"
                visible: hub.ow.phase === "check"
                width: parent.width; highlight: true; glyph: "play"; text: hub.tr("Числа совпали — начать показ")
                onClicked: hub.ownCall({ op: "owner-approve" })
            }
            LabelText {
                visible: hub.ow.phase === "check"
                width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
                text: hub.tr("Число должно совпасть с числом «Сверка» у друга. Если нет — завершите сеанс: подключился кто-то другой.")
            }
            FriendOffer { width: parent.width }
            Btn { objectName: "ownEnd"; glyph: "x"; text: hub.tr("Завершить"); onClicked: hub.ownCall({ op: "owner-stop" }) }
        }
    }
    Card {
        id: liveCard
        readonly property real implicitH: liveOwn.implicitHeight + 40
        Layout.fillWidth: true
        Layout.preferredWidth: 1
        Layout.preferredHeight: Math.max(300, (hub.ownLive ? roomCol.implicitHeight : setupCol.implicitHeight) + 40, implicitH)
        Column {
            id: liveOwn
            anchors.fill: parent; anchors.margins: 20; spacing: 14
            Row {
                spacing: 8
                Rectangle { width: 8; height: 8; radius: 4; anchors.verticalCenter: parent.verticalCenter; color: hub.ow.xbox === "ready" ? hub.mint : "#a8b8b4" }
                LabelText { text: hub.ow.xbox === "ready" ? hub.tr("Xbox готов к вводу") : hub.tr("Xbox не подключён: включите Oberon или нажмите «Xbox V2»"); color: hub.ow.xbox === "ready" ? hub.mintInk : hub.dim; font.pixelSize: 13; font.weight: Font.DemiBold; width: liveOwn.width - 20; elide: Text.ElideRight }
            }
            Row {
                spacing: 18
                Stat { label: hub.tr("Видео"); value: hub.ow.rate ? hub.ow.rate.toFixed(1) + hub.tr(" Мбит/с") + " · " + (hub.ow.vheight || hub.ow.height || 1080) + "p" + (hub.ow.vfps || "") : hub.tr("ещё не идёт") }
                Stat { label: hub.tr("Звук"); value: hub.ow.audio ? hub.tr("звук Veyra") : hub.tr("без звука") }
                Stat { label: hub.tr("Ввод"); value: !hub.ow.armed ? hub.tr("у вас") : (hub.ow.input === "native" ? hub.tr("напрямую") : hub.tr("через канал сеанса")) + (hub.ow.inputAgeMs >= 0 && hub.ow.inputAgeMs < 1500 ? " · " + hub.tr("идёт") : ""); tint: hub.ow.armed ? hub.mintInk : hub.ink }
            }
            LabelText { visible: !!hub.ow.video; width: parent.width; text: hub.ow.video || ""; color: hub.dim; font.pixelSize: 11; wrapMode: Text.Wrap; maximumLineCount: 3 }
            // 10.5: quality during the stream
            Column {
                objectName: "ownQuality"
                visible: ["starting", "live"].indexOf(hub.ow.phase) >= 0
                width: parent.width; spacing: 8
                LabelText { text: hub.tr("Качество показа"); color: hub.dim; font.pixelSize: 13 }
                ProfilePicker { width: parent.width }
                Choice { label: hub.tr("Картинка"); options: hub.pictures; current: hub.ownHeight + "/" + hub.ownFps; onPicked: v => { hub.pickPicture(v); hub.ownCustom() } }
                Choice { label: hub.tr("Мбит/с"); options: hub.rates; current: hub.ownRate; onPicked: v => { hub.ownRate = v; hub.ownCustom() } }
                Choice { label: hub.tr("Источник"); options: [{ v: "frame", t: hub.tr("Кадр Veyra") }, { v: "window", t: hub.tr("Окно Veyra") }]; current: hub.ownSource; onPicked: v => { hub.ownSource = v; hub.ownSet() } }
                Choice { label: hub.tr("Качество"); options: [{ v: true, t: hub.tr("Авто при плохой связи") }, { v: false, t: hub.tr("Как выбрано") }]; current: hub.ownAuto; onPicked: v => { hub.ownAuto = v; hub.ownCustom() } }
                LabelText {
                    width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
                    text: (hub.ow.target ? hub.tr("Сейчас: ") + hub.ow.vheight + "p" + hub.ow.vfps + " · " + hub.ow.target + hub.tr(" Мбит/с") + (hub.ow.encoder ? " · " + hub.ow.encoder : "") + ". " : "") + hub.tr("Битрейт меняется сразу, картинка и источник — с паузой около секунды.")
                }
                LabelText { visible: !!hub.ow.note; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.mintInk; text: hub.trGo(hub.ow.note || "") }
            }
            // 10.5: Oberon Remote Input without the panel (oberon.go)
            Column {
                objectName: "ownOberon"
                visible: !!hub.ow.oberon && hub.ow.oberon.on
                width: parent.width; spacing: 6
                LabelText {
                    width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.sub
                    text: hub.ow.oberon && hub.ow.oberon.ready ? hub.tr("Oberon на Xbox подключён и принимает ввод.")
                        : hub.tr("В приложении Oberon Remote Input на Xbox введите адрес этого ПК: ") + ((hub.ow.oberon && hub.ow.oberon.addresses || []).join(hub.tr(" или ")) || "—") + hub.tr(", порт ") + (hub.ow.oberon ? hub.ow.oberon.port : 26401) + "."
                }
                Choice { label: hub.tr("Игрок"); options: [{ v: 0, t: "1" }, { v: 1, t: "2" }, { v: 2, t: "3" }, { v: 3, t: "4" }]; current: hub.ow.oberon ? hub.ow.oberon.slot : 0; onPicked: v => hub.ownCall({ op: "owner-oberon", slot: v }) }
            }
            // 10.6: what reached this PC from the friend's gamepad
            PadCheck { visible: hub.ownPadShow; remote: true; width: parent.width }
            Flow {
                width: parent.width; spacing: 9
                Btn {
                    objectName: "ownPadToggle"
                    glyph: "gamepad"; flat: !hub.ownPadShow
                    text: hub.ownPadShow ? hub.tr("Скрыть кнопки друга") : hub.tr("Кнопки друга")
                    onClicked: hub.ownPadShow = !hub.ownPadShow
                }
                Btn {
                    objectName: "ownOberonToggle"
                    glyph: "gamepad"; flat: !(hub.ow.oberon && hub.ow.oberon.on)
                    text: hub.ow.oberon && hub.ow.oberon.on ? hub.tr("Выключить Oberon") : hub.tr("Oberon")
                    onClicked: hub.ownCall({ op: "owner-oberon", on: !(hub.ow.oberon && hub.ow.oberon.on) })
                }
                Btn { visible: hub.ow.xbox !== "ready" && !(hub.ow.oberon && hub.ow.oberon.on) && typeof veyra !== "undefined" && !!veyra; glyph: "gamepad"; text: "Xbox V2"; onClicked: veyra.openXboxDialog() }
                Btn {
                    objectName: "ownArm"
                    enabled: hub.ow.phase === "live"
                    highlight: !hub.ow.armed; glyph: "gamepad"
                    text: hub.ow.armed ? hub.tr("Вернуть управление") : hub.tr("Передать управление")
                    onClicked: hub.ownCall({ op: "owner-arm", on: !hub.ow.armed })
                }
                Btn {
                    visible: !!hub.ow.armed
                    flat: !hub.ow.background; glyph: "layers"
                    text: hub.ow.background ? hub.tr("Управление в фоне: вкл") : hub.tr("Управление в фоне: выкл")
                    onClicked: hub.ownCall({ op: "owner-background", on: !hub.ow.background })
                }
            }
            LabelText {
                width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
                text: hub.tr("Передавайте управление только тому, кому доверяете. Ctrl+Alt+F12 сразу отключает ввод.")
            }
        }
    }
}
