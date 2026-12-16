// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls.Basic // 11.0: the Windows style ignores a custom background
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: "Видео и звук": what the owner sends, what the guest hears, the Veyra picture
ColumnLayout {
    spacing: 14
    SectionCard {
        objectName: "videoOwner"
        title: hub.tr("Показ")
        hint: hub.tr("Для новой комнаты владельца. Во время показа выбор сразу уходит в кодировщик.")
        ProfilePicker { width: parent.width }
        Choice { label: hub.tr("Источник"); options: [{ v: "frame", t: hub.tr("Кадр Veyra") }, { v: "window", t: hub.tr("Окно Veyra") }]; current: hub.ownSource; onPicked: v => { hub.ownSource = v; hub.ownSet() } }
        Choice { label: hub.tr("Картинка"); options: hub.pictures; current: hub.ownHeight + "/" + hub.ownFps; onPicked: v => { hub.pickPicture(v); hub.ownCustom() } }
        Choice { label: hub.tr("Мбит/с"); options: hub.rates; current: hub.ownRate; onPicked: v => { hub.ownRate = v; hub.ownCustom() } }
        Choice { label: hub.tr("Качество"); options: [{ v: true, t: hub.tr("Авто при плохой связи") }, { v: false, t: hub.tr("Как выбрано") }]; current: hub.ownAuto; onPicked: v => { hub.ownAuto = v; hub.ownCustom() } }
        LabelText {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
            text: hub.tr("«Кадр Veyra» берёт картинку прямо из Veyra (виртуальная камера) и не зависит от окна. «Окно Veyra» — запасной вариант: в фоне Windows может отдавать его реже.")
        }
    }
    SectionCard {
        objectName: "videoGuest"
        title: hub.tr("Звук у гостя")
        RowLayout {
            width: parent.width; spacing: 12
            LabelText { text: hub.tr("Громкость"); color: hub.dim; font.pixelSize: 13 }
            Slider {
                id: vol
                Layout.fillWidth: true
                from: 0; to: 100; stepSize: 5
                value: hub.gs.volume === undefined ? 100 : hub.gs.volume
                onMoved: hub.guestCall({ op: "audio", volume: Math.round(value) })
                Accessible.name: hub.tr("Громкость")
                background: Rectangle {
                    x: vol.leftPadding; y: vol.topPadding + vol.availableHeight / 2 - 2
                    width: vol.availableWidth; height: 4; radius: 2; color: hub.line
                    Rectangle { width: vol.visualPosition * parent.width; height: 4; radius: 2; color: hub.mint }
                }
                handle: Rectangle {
                    x: vol.leftPadding + vol.visualPosition * (vol.availableWidth - width)
                    y: vol.topPadding + vol.availableHeight / 2 - 8
                    width: 16; height: 16; radius: 8; color: hub.mint
                    border.color: vol.activeFocus ? hub.ink : "transparent"
                }
            }
            LabelText { text: Math.round(vol.value) + "%"; font.pixelSize: 13; Layout.preferredWidth: 44 }
            Btn { flat: true; implicitHeight: 32; glyph: "music"; text: hub.gs.muted ? hub.tr("Включить звук") : hub.tr("Выключить звук"); onClicked: hub.guestCall({ op: "audio", mute: !hub.gs.muted }) }
        }
    }
    SectionCard {
        title: hub.tr("Изображение Veyra")
        hint: hub.tr("Масштаб, цвет и эффекты Veyra действуют и на то, что видит друг.")
        Flow {
            width: parent.width; spacing: 8
            Btn { glyph: "sliders"; text: hub.tr("Изображение"); onClicked: hub.page("pro") }
            Btn { flat: true; glyph: "layers"; text: hub.tr("Все источники"); onClicked: hub.classic() }
        }
    }
}
