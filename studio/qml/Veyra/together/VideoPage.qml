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
        hint: hub.tr("Всё можно менять и во время показа: битрейт сразу, картинка и источник — с паузой около секунды.")
        OwnerControls { width: parent.width }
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
            StudioSlider {
                id: vol
                Layout.fillWidth: true
                from: 0; to: 100; stepSize: 5
                value: hub.gs.volume === undefined ? 100 : hub.gs.volume
                onMoved: hub.guestCall({ op: "audio", volume: Math.round(value) })
                Accessible.name: hub.tr("Громкость")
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
