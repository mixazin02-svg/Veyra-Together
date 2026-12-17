// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls.Basic // the Windows style ignores a custom background
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.4: what the owner sends, without presets. The same controls before the
// room and during the stream; during it every change goes straight to the
// running encoder (owner-set, video9.go liveState) or to the guest.
Column {
    id: oc
    objectName: "ownerControls"
    spacing: 10
    // the bitrate goes out once the slider rests, not on every step
    Timer { id: rateSend; interval: 350; onTriggered: hub.ownSet() }
    Choice { objectName: "ownHeight"; label: hub.tr("Разрешение"); options: [{ v: 1080, t: "1080p" }, { v: 720, t: "720p" }]; current: hub.ownHeight; onPicked: v => { hub.ownHeight = v; hub.ownSet() } }
    Choice { objectName: "ownFps"; label: hub.tr("Кадров/с"); options: [{ v: 60, t: "60" }, { v: 30, t: "30" }]; current: hub.ownFps; onPicked: v => { hub.ownFps = v; hub.ownSet() } }
    Row {
        spacing: 6
        width: parent.width
        LabelText { text: hub.tr("Мбит/с"); color: hub.dim; font.pixelSize: 13; width: 92; anchors.verticalCenter: parent.verticalCenter }
        Slider {
            id: rate
            objectName: "ownRate"
            width: Math.min(320, parent.width - 160)
            anchors.verticalCenter: parent.verticalCenter
            from: 3; to: 50; stepSize: 1
            value: hub.ownRate
            onMoved: { hub.ownRate = Math.round(value); rateSend.restart() }
            Accessible.name: hub.tr("Мбит/с")
            background: Rectangle {
                x: rate.leftPadding; y: rate.topPadding + rate.availableHeight / 2 - 2
                width: rate.availableWidth; height: 4; radius: 2; color: hub.line
                Rectangle { width: rate.visualPosition * parent.width; height: 4; radius: 2; color: hub.mint }
            }
            handle: Rectangle {
                x: rate.leftPadding + rate.visualPosition * (rate.availableWidth - width)
                y: rate.topPadding + rate.availableHeight / 2 - 8
                width: 16; height: 16; radius: 8; color: hub.mint
                border.color: rate.activeFocus ? hub.ink : "transparent"
            }
        }
        LabelText { anchors.verticalCenter: parent.verticalCenter; text: hub.ownRate; font.pixelSize: 14; font.weight: Font.DemiBold; width: 30 }
    }
    Choice { objectName: "ownAuto"; label: hub.tr("Авто"); options: [{ v: true, t: hub.tr("Снижать при потерях") }, { v: false, t: hub.tr("Не снижать") }]; current: hub.ownAuto; onPicked: v => { hub.ownAuto = v; hub.ownSet() } }
    // the guest's wait for a lost packet before it asks for a new keyframe (rtpguest.go lossWait)
    Choice { objectName: "ownLoss"; label: hub.tr("Потери"); options: [{ v: "latency", t: hub.tr("Быстрее") }, { v: "balanced", t: hub.tr("Авто") }, { v: "weak", t: hub.tr("Плавнее") }]; current: hub.lossMode(); onPicked: v => { hub.ownProfile = v; hub.ownSet() } }
    Choice { objectName: "ownSource"; label: hub.tr("Источник"); options: [{ v: "frame", t: hub.tr("Кадр Veyra") }, { v: "window", t: hub.tr("Окно Veyra") }]; current: hub.ownSource; onPicked: v => { hub.ownSource = v; hub.ownSet() } }
    Choice { objectName: "ownHear"; label: hub.tr("Звук у вас"); options: [{ v: true, t: hub.tr("Слышать игру") }, { v: false, t: hub.tr("Не слышать") }]; current: hub.ow.hear !== false; onPicked: v => hub.ownCall({ op: "owner-hear", on: v }) }
    LabelText {
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12
        color: hub.ow.mute === "fail" ? "#e0a03c" : hub.dim
        text: hub.ow.mute === "ok" ? hub.tr("Звук игры слышит только друг.")
            : hub.ow.mute === "fail" ? hub.tr("Звук Veyra был открыт до запуска Together, поэтому выключить его только у вас не вышло — вы пока слышите игру. Переподключите Xbox в Veyra, и звук останется только у друга.")
            : hub.ow.hear === false ? hub.tr("Во время показа звук игры будет только у друга, у вас — тишина.")
            : hub.tr("«Потери»: «Быстрее» — меньше ждём потерянные пакеты, картинка может на миг рассыпаться; «Плавнее» — дольше ждём, меньше рывков на плохой сети. Все настройки можно менять во время показа.")
    }
}
