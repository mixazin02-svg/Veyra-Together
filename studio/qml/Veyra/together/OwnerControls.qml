// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
// 13.4: the presets stay in sight, everything finer is behind one line.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Column {
    id: oc
    objectName: "ownerControls"
    property alias open: more.open
    spacing: 12
    // the bitrate goes out once the slider rests, not on every step
    Timer { id: rateSend; interval: 350; onTriggered: hub.ownSet() }
    Presets { onChosen: rateSend.stop() }
    // 13.0: 120 needs Veyra giving 120 frames (frame generation) and a fast line; the friend sees "Показано" in F3
    LabelText { visible: hub.ownFps === 120; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim; text: hub.tr("120 к/с — опыт: имеет смысл, если Veyra сама выдаёт 120 кадров (генерация кадров) и у друга монитор 120 Гц. Если Veyra даёт 60, уйдёт 60. Сколько кадров друг реально видит — в его F3 и в «Диагностике».") }
    Fold {
        id: more
        objectName: "ownMore"
        width: parent.width
        title: hub.tr("Точные настройки")
        note: hub.ownHeight + "p" + hub.ownFps + " · " + hub.ownRate + hub.tr(" Мбит/с") + " · " + (hub.ownCodec === "auto" ? hub.tr("кодек сам") : hub.ownCodec === "av1" ? "AV1" : hub.ownCodec === "hevc" ? "H.265" : "H.264")
        Choice { objectName: "ownHeight"; label: hub.tr("Разрешение"); options: [{ v: 720, t: "720p" }, { v: 1080, t: "1080p" }, { v: 1440, t: "1440p" }]; current: hub.ownHeight; onPicked: v => { hub.ownHeight = v; hub.ownSet() } }
        Choice { objectName: "ownFps"; label: hub.tr("Кадров/с"); options: [{ v: 30, t: "30" }, { v: 60, t: "60" }, { v: 120, t: hub.tr("120 · опыт") }]; current: hub.ownFps; onPicked: v => { hub.ownFps = v; hub.ownSet() } }
        Item {
            width: parent.width; height: 38
            LabelText { text: hub.tr("Мбит/с"); color: hub.dim; font.pixelSize: 13; width: 118; anchors.verticalCenter: parent.verticalCenter }
            StudioSlider {
                id: rate
                objectName: "ownRate"
                anchors { left: parent.left; leftMargin: 130; right: rateNow.left; rightMargin: 12; verticalCenter: parent.verticalCenter }
                from: 3; to: 60; stepSize: 1
                value: hub.ownRate
                onMoved: { hub.ownRate = Math.round(value); rateSend.restart() }
                Accessible.name: hub.tr("Мбит/с")
            }
            LabelText { id: rateNow; anchors { right: parent.right; verticalCenter: parent.verticalCenter } horizontalAlignment: Text.AlignRight; text: hub.ownRate; font.pixelSize: 15; font.weight: Font.DemiBold; width: 26 }
        }
        Choice { objectName: "ownAuto"; label: hub.tr("Плохая сеть"); options: [{ v: true, t: hub.tr("Снижать качество") }, { v: false, t: hub.tr("Не снижать") }]; current: hub.ownAuto; onPicked: v => { hub.ownAuto = v; hub.ownSet() } }
        // the guest's wait for a lost packet before it asks for a new keyframe (rtpguest.go lossWait)
        Choice { objectName: "ownLoss"; label: hub.tr("Потери"); options: [{ v: "latency", t: hub.tr("Быстрее") }, { v: "balanced", t: hub.tr("Авто") }, { v: "weak", t: hub.tr("Плавнее") }]; current: hub.lossMode(); onPicked: v => { hub.ownProfile = v; hub.ownSet() } }
        // 11.9: H.265 from VTEncode when the friend decodes it (owner.go sendCodec)
        Choice { objectName: "ownCodec"; enabled: !hub.ownLive; label: hub.tr("Кодек"); options: [{ v: "auto", t: hub.tr("Авто") }, { v: "av1", t: "AV1" }, { v: "hevc", t: "H.265" }, { v: "h264", t: "H.264" }]; current: hub.ownCodec; onPicked: v => { hub.ownCodec = v; hub.ownSet() } }
        Choice { objectName: "ownSource"; label: hub.tr("Источник"); options: [{ v: "frame", t: hub.tr("Кадр Veyra") }, { v: "window", t: hub.tr("Окно Veyra") }]; current: hub.ownSource; onPicked: v => { hub.ownSource = v; hub.ownSet() } }
        LabelText { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim; lineHeight: 1.15; text: hub.tr("«Быстрее» меньше ждёт потерянные пакеты, «Плавнее» даёт им больше времени. Кодек выбирается при запуске видео; для AV1 нужны подходящие видеокарты на обоих ПК. «Кадр Veyra» не зависит от окна, «Окно Veyra» — запасной вариант.") }
    }
}
