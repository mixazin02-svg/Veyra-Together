// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls.Basic // the Windows style ignores a custom background
import QtQuick.Layouts
import QtQuick.Window
import ".."
Column {
    id: oc
    objectName: "ownerControls"
    spacing: 10
    // the bitrate goes out once the slider rests, not on every step
    Timer { id: rateSend; interval: 350; onTriggered: hub.ownSet() }
    Flow {
        width: parent.width; spacing: 5
        Repeater {
            model: [{t:hub.en ? "Eco" : "Эконом", h:720, r:8},{t:hub.en ? "Balanced" : "Баланс", h:1080, r:16},{t:hub.en ? "Quality" : "Качество", h:1080, r:32},{t:hub.en ? "Max" : "Максимум", h:1440, r:45},{t:hub.en ? "Smooth 120" : "Плавность 120", h:1080, r:40, f:120}]
            Btn {
                text: modelData.t; implicitHeight: 34
                highlight: hub.ownHeight === modelData.h && hub.ownRate === modelData.r && hub.ownFps === (modelData.f || 60) && hub.ownAuto
                onClicked: { rateSend.stop(); hub.ownHeight = modelData.h; hub.ownRate = modelData.r; hub.ownFps = modelData.f || 60; hub.ownAuto = true; hub.ownSet() }
            }
        }
    }
    LabelText { text: hub.ownHeight + "p" + hub.ownFps + " · " + hub.ownRate + " Mbps · " + hub.ownCodec.toUpperCase(); font.pixelSize: 13; color: hub.mintInk }
    Choice { visible: !hub.compact; objectName: "ownHeight"; label: hub.tr("Разрешение"); options: [{ v: 1080, t: "1080p" }, { v: 720, t: "720p" }, { v: 1440, t: "1440p" }]; current: hub.ownHeight; onPicked: v => { hub.ownHeight = v; hub.ownSet() } }
    // 13.0: 120 needs Veyra giving 120 frames (frame generation) and a fast line; the friend sees "Показано" in F3
    LabelText { visible: hub.ownFps === 120; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim; text: hub.tr("120 к/с — опыт: имеет смысл, если Veyra сама выдаёт 120 кадров (генерация кадров) и у друга монитор 120 Гц. Если Veyra даёт 60, уйдёт 60. Сколько кадров друг реально видит — в его F3 и в «Диагностике».") }
    Choice { visible: !hub.compact; objectName: "ownFps"; label: hub.tr("Кадров/с"); options: [{ v: 60, t: "60" }, { v: 30, t: "30" }, { v: 120, t: hub.tr("120 · опыт") }]; current: hub.ownFps; onPicked: v => { hub.ownFps = v; hub.ownSet() } }
    Row {
        visible: !hub.compact
        spacing: 6
        width: parent.width
        LabelText { text: hub.tr("Мбит/с"); color: hub.dim; font.pixelSize: 13; width: 92; anchors.verticalCenter: parent.verticalCenter }
        StudioSlider {
            id: rate
            objectName: "ownRate"
            width: Math.min(320, parent.width - 160)
            anchors.verticalCenter: parent.verticalCenter
            from: 3; to: 60; stepSize: 1
            value: hub.ownRate
            onMoved: { hub.ownRate = Math.round(value); rateSend.restart() }
            Accessible.name: hub.tr("Мбит/с")
        }
        LabelText { anchors.verticalCenter: parent.verticalCenter; text: hub.ownRate; font.pixelSize: 14; font.weight: Font.DemiBold; width: 30 }
    }
    Choice { visible: !hub.compact; objectName: "ownAuto"; label: hub.tr("Авто"); options: [{ v: true, t: hub.tr("Снижать при потерях") }, { v: false, t: hub.tr("Не снижать") }]; current: hub.ownAuto; onPicked: v => { hub.ownAuto = v; hub.ownSet() } }
    // the guest's wait for a lost packet before it asks for a new keyframe (rtpguest.go lossWait)
    Choice { visible: !hub.compact; objectName: "ownLoss"; label: hub.tr("Потери"); options: [{ v: "latency", t: hub.tr("Быстрее") }, { v: "balanced", t: hub.tr("Авто") }, { v: "weak", t: hub.tr("Плавнее") }]; current: hub.lossMode(); onPicked: v => { hub.ownProfile = v; hub.ownSet() } }
    // 11.9: H.265 from VTEncode when the friend decodes it (owner.go sendCodec)
    Choice { visible: !hub.compact; objectName: "ownCodec"; enabled: !hub.ownLive; label: hub.tr("Кодек"); options: [{ v: "auto", t: hub.tr("Авто") }, { v: "av1", t: "AV1" }, { v: "hevc", t: "H.265" }, { v: "h264", t: "H.264" }]; current: hub.ownCodec; onPicked: v => { hub.ownCodec = v; hub.ownSet() } }
    LabelText { visible: !hub.compact; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim; text: hub.en ? "Codec negotiated at start. AV1 needs compatible GPUs on both PCs. Resolution is a ceiling." : "Кодек выбирается при запуске. Для AV1 нужны совместимые видеокарты на обоих ПК. Разрешение задаёт верхний предел." }
    Choice { objectName: "ownSource"; label: hub.tr("Источник"); options: [{ v: "frame", t: hub.tr("Кадр Veyra") }, { v: "window", t: hub.tr("Окно Veyra") }]; current: hub.ownSource; onPicked: v => { hub.ownSource = v; hub.ownSet() } }
    Choice { objectName: "ownHear"; label: hub.tr("Звук у вас"); options: [{ v: true, t: hub.tr("Слышать игру") }, { v: false, t: hub.tr("Не слышать") }]; current: hub.ow.hear !== false; onPicked: v => hub.ownCall({ op: "owner-hear", on: v }) }
    LabelText {
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12
        color: hub.ow.mute === "fail" ? "#e0a03c" : hub.dim
        text: hub.ow.mute === "ok" ? hub.tr("Звук игры слышит только друг.")
            : hub.ow.mute === "fail" ? hub.tr("Звук Veyra был открыт до запуска Together, поэтому выключить его только у вас не вышло — вы пока слышите игру. Переподключите Xbox в Veyra, и звук останется только у друга.")
            : hub.ow.hear === false ? hub.tr("Во время показа звук игры будет только у друга, у вас — тишина.")
            : hub.tr("«Быстрее» сокращает ожидание пакетов. «Плавнее» даёт больше времени на их повторную доставку.")
    }
}
