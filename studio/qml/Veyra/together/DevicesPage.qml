// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: "Устройства": gamepads of this PC and how often the guest sends them
ColumnLayout {
    spacing: 14
    SectionCard {
        objectName: "devPads"
        title: hub.tr("Геймпады")
        hint: hub.tr("Геймпады, которые видит этот ПК. Гость отправляет владельцу выбранный.")
        LabelText {
            visible: !(hub.gs.pads || []).length
            width: parent.width; wrapMode: Text.Wrap; color: hub.sub
            text: hub.tr("Геймпад не найден. Подключите его по USB или Bluetooth.")
        }
        Repeater {
            model: hub.gs.pads || []
            Rectangle {
                readonly property bool chosen: hub.gs.slot === modelData.slot || (hub.gs.slot < 0 && index === 0)
                width: parent.width; height: 48; radius: 12
                color: hub.light ? "#f4f6f8" : "#111417"
                border.color: chosen ? Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.5) : "transparent"
                RowLayout {
                    anchors.fill: parent; anchors.leftMargin: 14; anchors.rightMargin: 8; spacing: 10
                    NavIcon { name: "pad"; color: parent.parent.chosen ? hub.mintInk : hub.sub }
                    LabelText { Layout.fillWidth: true; elide: Text.ElideRight; text: modelData.name || hub.tr("Геймпад") }
                    LabelText { visible: parent.parent.chosen; text: hub.tr("выбран"); color: hub.mintInk; font.pixelSize: 12 }
                    Btn { visible: !parent.parent.chosen; flat: true; implicitHeight: 32; text: hub.tr("Выбрать"); onClicked: hub.guestCall({ op: "slot", slot: modelData.slot }) }
                }
            }
        }
        Row {
            spacing: 8
            Btn { glyph: "gamepad"; text: hub.tr("Проверить геймпад"); onClicked: hub.go("pad") }
            Btn { flat: true; glyph: "gamepad"; text: hub.tr("Тест вибрации"); enabled: !!(hub.gs.pads || []).length; onClicked: hub.guestCall({ op: "rumble" }) }
        }
    }
    SectionCard {
        objectName: "devRate"
        title: hub.tr("Частота ввода")
        hint: hub.tr("Как часто гость отправляет состояние геймпада. Авто: 500 Гц при пинге до 10 мс, иначе 250 Гц. Чем выше частота, тем свежее ввод, но больше пакетов.")
        Choice {
            label: hub.tr("Гц")
            options: [{ v: 0, t: hub.tr("Авто") }, { v: 125, t: "125" }, { v: 250, t: "250" }, { v: 500, t: "500" }, { v: 1000, t: "1000" }]
            current: hub.gs.inRate || 0
            onPicked: v => hub.guestCall({ op: "input-rate", rate: v })
        }
        LabelText {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
            text: hub.tr("Если ввод перестанет приходить, владелец сам отпустит все кнопки и стики через 0,3 секунды.")
        }
    }
    SectionCard {
        title: hub.tr("Консоль и захват")
        hint: hub.tr("Источник видео для владельца и подключение Xbox.")
        Flow {
            width: parent.width; spacing: 8
            Btn { glyph: "video"; highlight: !veyra.hasSource; text: veyra.hasSource ? hub.tr("Сменить карту") : hub.tr("Карта захвата"); onClicked: veyra.openCaptureDialog() }
            Btn { glyph: "gamepad"; text: "Xbox V2"; onClicked: veyra.openXboxDialog() }
            Btn { flat: true; glyph: "folder"; text: hub.tr("Файл"); onClicked: veyra.openFileDialog() }
            Btn { flat: true; glyph: "monitor"; text: hub.tr("Захват экрана"); onClicked: veyra.openScreenCaptureDialog() }
            Btn { flat: true; glyph: "layers"; text: hub.tr("Все источники"); onClicked: hub.classic() }
        }
    }
}
