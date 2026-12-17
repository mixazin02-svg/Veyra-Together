// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: "Настройки": language, theme and the Veyra settings
ColumnLayout {
    spacing: 14
    SectionCard {
        objectName: "setLook"
        title: hub.tr("Язык и тема")
        hint: hub.tr("Действуют на экраны Together и на окно видео гостя.")
        Choice { objectName: "setLang"; label: hub.tr("Язык"); options: [{ v: "ru", t: "Русский" }, { v: "en", t: "English" }]; current: hub.en ? "en" : "ru"; onPicked: v => hub.guestCall({ op: "lang", code: v }) }
        Choice { objectName: "setTheme"; label: hub.tr("Тема"); options: [{ v: "dark", t: hub.tr("Тёмная") }, { v: "light", t: hub.tr("Светлая") }]; current: hub.light ? "light" : "dark"; onPicked: v => hub.guestCall({ op: "theme", code: v }) }
        // 11.2: "Меньше" keeps every screen still: no transitions, pulses or radar
        Choice { objectName: "setMotion"; label: hub.tr("Анимации"); options: [{ v: "full", t: hub.tr("Обычные") }, { v: "less", t: hub.tr("Меньше") }]; current: hub.lessMotion ? "less" : "full"; onPicked: v => hub.loadMotion(v) }
    }
    SectionCard {
        title: hub.tr("Друзья")
        hint: hub.tr("Имя для друзей и список — в разделе «Друзья». Управление другу никогда не передаётся само: только вашей кнопкой.")
        Btn { glyph: "right"; text: hub.tr("Друзья"); onClicked: hub.go("friends") }
    }
    SectionCard {
        title: "Veyra"
        hint: hub.tr("Настройки самой Veyra: устройства, звук, горячие клавиши.")
        Flow {
            width: parent.width; spacing: 8
            Btn { glyph: "settings"; text: hub.tr("Настройки Veyra"); onClicked: hub.page("set") }
            Btn { flat: true; glyph: "layers"; text: hub.tr("Классический экран"); onClicked: hub.classic() }
        }
    }
}
