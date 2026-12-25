// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: "Устройства": gamepads of this PC and how often the guest sends them
ColumnLayout {
    spacing: hub.gap
    SetGroup {
        objectName: "devPads"
        title: hub.tr("Геймпады")
        note: hub.tr("Геймпады, которые видит этот ПК. Гость отправляет владельцу выбранный.")
        SetRow {
            visible: !(hub.gs.pads || []).length
            label: hub.tr("Геймпад не найден"); hint: hub.tr("Подключите его по USB или Bluetooth.")
            NavIcon { name: "pad"; width: 26; height: 26; color: hub.dim }
        }
        Repeater {
            model: hub.gs.pads || []
            SetRow {
                id: padRow
                readonly property bool chosen: hub.gs.slot === modelData.slot || (hub.gs.slot < 0 && index === 0)
                label: modelData.name || hub.tr("Геймпад"); hint: chosen ? hub.tr("С ним вы играете у друга") : ""
                Btn { implicitHeight: 46; glyph: padRow.chosen ? "check" : ""; flat: padRow.chosen; enabled: !padRow.chosen; tint: padRow.chosen ? hub.fine : hub.ink; text: padRow.chosen ? hub.tr("выбран") : hub.tr("Выбрать"); onClicked: hub.guestCall({ op: "slot", slot: modelData.slot }) }
            }
        }
        SetRow {
            label: hub.tr("Вибрация")
            Btn { implicitHeight: 46; text: hub.tr("Тест вибрации"); enabled: !!(hub.gs.pads || []).length; onClicked: hub.guestCall({ op: "rumble" }) }
        }
    }
    SetGroup {
        objectName: "devRate"
        title: hub.tr("Частота ввода")
        note: hub.tr("Как часто гость отправляет состояние геймпада. Авто: 500 Гц при пинге до 10 мс, иначе 250 Гц. Чем выше частота, тем свежее ввод, но больше пакетов.") + " " + hub.tr("Если ввод перестанет приходить, владелец сам отпустит все кнопки и стики через 0,3 секунды.")
        Choice {
            label: hub.tr("Гц")
            options: [{ v: 0, t: hub.tr("Авто") }, { v: 125, t: "125" }, { v: 250, t: "250" }, { v: 500, t: "500" }, { v: 1000, t: "1000" }]
            current: hub.gs.inRate || 0
            onPicked: v => hub.guestCall({ op: "input-rate", rate: v })
        }
    }
    // 14.2: GameMenu.qml, padmenu.go
    SetGroup {
        id: padMenu
        objectName: "devMenu"
        readonly property var keys: hub.padNames(hub.autoModel(hub.guestPad))
        property bool off: false
        function read() { const v = hub.padRead("menu"); if (v) off = v.off === true }
        onVisibleChanged: if (visible) read()
        Component.onCompleted: read()
        title: hub.tr("Меню поверх игры")
        note: hub.tr("В гостях: попросить или вернуть геймпад, качество, звук, цифры и выход. На клавиатуре меню открывает F4.")
        Choice {
            objectName: "devMenuKeys"
            label: hub.tr("Открывать с геймпада")
            labelWidth: 210
            options: [{ v: false, t: hub.tr("Держать ") + padMenu.keys[8] + " + " + padMenu.keys[9] }, { v: true, t: hub.tr("Не открывать") }]
            current: padMenu.off
            onPicked: v => { hub.studioAction({ op: "menu-off", on: v }); padMenu.read() }
        }
    }
    SetGroup {
        title: hub.tr("Консоль и захват")
        note: hub.tr("Источник видео для владельца и подключение Xbox.")
        SetRow {
            id: card
            readonly property bool has: !!veyra && !!veyra.hasSource // null for a moment while Veyra closes
            label: hub.tr("Карта захвата"); hint: has ? hub.tr("Картинка с консоли уже выбрана.") : hub.tr("Выберите, откуда Veyra берёт картинку консоли.")
            Btn { implicitHeight: 46; highlight: !card.has; text: card.has ? hub.tr("Сменить") : hub.tr("Выбрать"); onClicked: veyra.openCaptureDialog() }
        }
        SetRow {
            label: "Xbox V2"; hint: hub.tr("Через него друг управляет консолью.")
            Btn { implicitHeight: 46; text: hub.tr("Открыть"); onClicked: veyra.openXboxDialog() }
        }
        SetRow {
            label: hub.tr("Другой источник")
            Btn { implicitHeight: 46; text: hub.tr("Файл"); onClicked: veyra.openFileDialog() }
            Btn { implicitHeight: 46; text: hub.tr("Захват экрана"); onClicked: veyra.openScreenCaptureDialog() }
            Btn { implicitHeight: 46; text: hub.tr("Все источники"); onClicked: hub.classic() }
        }
    }
}
