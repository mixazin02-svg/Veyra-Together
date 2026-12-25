// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls.Basic // 11.0: the Windows style ignores a custom background
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: "Видео и звук": what the owner sends, what the guest hears, the Veyra picture
ColumnLayout {
    spacing: hub.gap
    SetGroup {
        title: hub.tr("Когда вы в гостях")
        note: hub.tr("Как этот ПК показывает игру друга.") + " "
            + (smoothShow.on ? (hub.en ? "Smooth: up to two frames wait and leave one per screen refresh, so a network burst no longer skips frames. About one frame more delay. GPU decoder only." : "Плавнее: до двух кадров ждут и выходят по одному на обновление экрана, рывки сети не съедают кадры. Задержка — примерно на кадр больше. Только с декодером GPU.") + " " : "")
            + (hub.guestLive ? (hub.en ? "Takes effect from the next connection." : "Действует со следующего подключения.") : "")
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
        Choice { label: hub.tr("Панель"); options: [{v:false,t:hub.tr("Под видео")},{v:true,t:hub.tr("Прятать")}]; current: hub.compact; onPicked: v => { hub.compact = v; hub.barHidden = v } }
        Choice { label: hub.tr("Цифры (F3)"); options: [{v:true,t:hub.tr("Показывать")},{v:false,t:hub.tr("Скрыть")}]; current: hub.gameHud; onPicked: v => hub.gameHud = v }
        SetRow {
            objectName: "videoGuest"
            label: hub.tr("Громкость игры друга")
            IconBtn { glyph: hub.gs.muted ? "mute" : "sound"; tip: hub.gs.muted ? hub.tr("Включить звук") : hub.tr("Выключить звук"); onClicked: hub.guestCall({ op: "audio", mute: !hub.gs.muted }) }
            StudioSlider {
                id: vol
                width: 190; anchors.verticalCenter: parent.verticalCenter
                from: 0; to: 100; stepSize: 5
                opacity: hub.gs.muted ? 0.4 : 1
                value: hub.gs.volume === undefined ? 100 : hub.gs.volume
                onMoved: hub.guestCall({ op: "audio", volume: Math.round(value) })
                Accessible.name: hub.tr("Громкость")
            }
            LabelText { anchors.verticalCenter: parent.verticalCenter; text: Math.round(vol.value) + "%"; width: 48; horizontalAlignment: Text.AlignRight; color: hub.sub }
        }
    }
    SetGroup {
        objectName: "videoOwner"
        title: hub.tr("Когда вы показываете")
        note: hub.en ? "Choose a profile before starting or adjust bitrate during play." : "Выберите профиль до начала игры. Битрейт можно менять во время сеанса."
        OwnerControls { width: parent.width; open: true }
        HearChoice { }
    }
    SetGroup {
        title: hub.tr("Изображение Veyra")
        note: hub.tr("Масштаб, цвет и эффекты Veyra действуют и на то, что видит друг.")
        SetRow {
            label: hub.tr("Масштаб, цвет, эффекты")
            Btn { implicitHeight: 46; text: hub.tr("Открыть"); onClicked: hub.page("pro") }
        }
    }
}
