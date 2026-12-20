// SPDX-License-Identifier: GPL-3.0-only
import QtQuick
Column {
    id: check
    objectName: "readiness"
    spacing: 9
    readonly property var o: hub.ow
    readonly property bool sourceOn: typeof veyra !== "undefined" && !!veyra && !!veyra.hasSource && !!veyra.running
    readonly property string sound: hub.ownLive ? o.audioState || "" : o.testAudio || ""
    readonly property bool linked: o.xbox === "ready" || !!(o.oberon && o.oberon.ready)
    readonly property bool received: !!o.armed && o.inputAgeMs >= 0 && o.inputAgeMs < 1500
    function txt(ru,en) { return hub.en ? en : ru }
    LabelText { text: hub.ownLive ? check.txt("Состояние сеанса","Session status") : check.txt("Перед подключением","Before connecting"); font.pixelSize: 17; font.weight: Font.DemiBold }
    Repeater {
        model: [
            {ok:check.sourceOn, line:check.sourceOn ? check.txt("Veyra воспроизводит видео","Video playing in Veyra") : check.txt("Запустите видео с карты захвата","Start capture playback")},
            {ok:check.linked, line:check.linked ? check.txt("Xbox готов к вводу","Xbox ready for input") : check.txt("Для управления подключите Xbox V2 или Oberon","Connect Xbox V2 or Oberon for control")},
            {ok:check.sound === "signal", line:check.sound === "testing" ? check.txt("Проверяю звук, включите игру…","Checking audio, play game sound…") : check.sound === "signal" ? check.txt("Есть звук Veyra","Veyra sound detected") : check.sound === "silent" ? check.txt("Тишина, проверьте громкость игры","Silent, check game volume") : check.sound === "waiting" ? check.txt("Нет аудиоданных, проверьте выход Veyra","No samples, check Veyra output") : check.txt("Звук ещё не проверен","Sound not tested")},
            {ok:!!check.o.guestFocus && check.o.guestPad !== "none", line:!check.o.guestPad ? "" : (check.o.guestPad === "none" ? check.txt("У гостя нет геймпада","No guest controller") : check.o.guestPad) + (check.o.guestFocus ? "" : check.txt(" · окно гостя неактивно"," · guest window inactive")) + (check.o.guestRumble > 0 ? check.txt(" · вибрация принята"," · rumble accepted") : check.o.guestRumble < 0 ? check.txt(" · сбой вибрации"," · rumble failed") : "")},
            {ok:!!check.o.guestAudio && !check.o.guestSilent, line:!check.o.guestPad || !check.o.audio ? "" : !check.o.guestAudio ? check.txt("Ждём подтверждения звука от гостя","Waiting for guest audio packets") : check.o.guestMuted ? check.txt("Звук доходит, гость выключил его у себя","Audio arrives, the guest muted it") : check.o.guestSilent ? check.txt("Звук доходит, но у гостя не играет: проверьте его колонки","Audio arrives but does not play: check the guest's speakers") : check.txt("Гость получает и слышит звук","Guest receiving and playing audio")},
            {ok:check.received, line:!check.o.armed ? "" : check.received ? check.txt("Ввод гостя доходит до ПК","Guest input reaching PC") : check.txt("Нет свежего ввода гостя","No recent guest input")}
        ]
        Row {
            required property var modelData
            width: check.width; spacing: 9; visible: !!modelData.line
            Rectangle { width: 7; height: 7; radius: 4; y: 6; color: modelData.ok ? hub.mint : hub.dim }
            LabelText { width: parent.width - 17; wrapMode: Text.Wrap; text: modelData.line; font.pixelSize: 13; color: modelData.ok ? hub.mintInk : hub.sub }
        }
    }
    Rectangle {
        width: parent.width; height: 5; radius: 3; color: hub.raised; visible: hub.ownLive && !!check.o.audio
        Rectangle { width: parent.width * (check.o.level || 0) / 100; height: 5; radius: 3; color: hub.mint }
    }
    Flow {
        width: parent.width; spacing: 6; visible: !hub.ownLive
        Btn { flat: true; text: check.txt("Проверить звук · 4 с","Test audio · 4 s"); enabled: check.sound !== "testing"; onClicked: hub.ownCall({op:"owner-sound-test"}) }
        Btn { flat: true; visible: !check.sourceOn; text: check.txt("Источники","Sources"); onClicked: hub.go("devices") }
    }
}
