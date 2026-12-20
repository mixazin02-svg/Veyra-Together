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
        title: hub.en ? "Viewing" : "Просмотр"
        Choice { label: hub.en ? "Decoder" : "Декодер"; enabled: !hub.guestLive; options: [{v:true,t:"GPU · AV1 / HEVC / AVC"},{v:false,t:"CPU · AVC"}]; current: hub.gpuPlayback; onPicked: v => hub.gpuPlayback = v }
        // 13.0: VTPlay shows one frame per screen refresh instead of the newest at once.
        Choice {
            id: smoothShow
            objectName: "smoothShow"
            property bool on: hub.nativeGuest && !!hub.studioAction({op:"studio-read"}).smooth
            label: hub.en ? "Frames" : "Кадры"
            enabled: hub.gpuPlayback && hub.nativeGuest
            options: [{v:false,t:hub.en ? "Fastest" : "Быстрее"},{v:true,t:hub.en ? "Smooth" : "Плавнее"}]
            current: on
            onPicked: v => { if (hub.studioAction({op:"smooth-save",smooth:v}).ok) on = v }
        }
        LabelText {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
            visible: smoothShow.on || hub.guestLive
            text: (smoothShow.on ? (hub.en ? "Smooth: up to two frames wait and leave one per screen refresh, so a network burst no longer skips frames. About one frame more delay. GPU decoder only." : "Плавнее: до двух кадров ждут и выходят по одному на обновление экрана, рывки сети не съедают кадры. Задержка — примерно на кадр больше. Только с декодером GPU.") + " " : "")
                + (hub.guestLive ? (hub.en ? "Takes effect from the next connection." : "Действует со следующего подключения.") : "")
        }
        Choice { label: hub.en ? "Controls" : "Панели"; options: [{v:false,t:hub.en ? "Full" : "Полные"},{v:true,t:hub.en ? "Compact" : "Компактные"}]; current: hub.compact; onPicked: v => { hub.compact = v; hub.barHidden = v } }
        Choice { label: "F3"; options: [{v:true,t:hub.en ? "Show stats" : "Статистика"},{v:false,t:hub.en ? "Hide" : "Скрыть"}]; current: hub.gameHud; onPicked: v => hub.gameHud = v }
    }
    SectionCard {
        objectName: "videoOwner"
        title: hub.tr("Показ")
        hint: hub.en ? "Choose a profile before starting or adjust bitrate during play." : "Выберите профиль до начала игры. Битрейт можно менять во время сеанса."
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
