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
        id: drawing
        objectName: "setDrawing"
        property bool failed: false
        readonly property bool gpu: veyra.preferences.uiRenderer === "gpu"
        title: hub.en ? "3D gamepads" : "3D-геймпады"
        hint: {
            if (failed) return hub.en ? "Could not save the setting." : "Не удалось сохранить настройку."
            if (hub.can3d && gpu) return hub.en ? "GPU rendering is active. Drag the model to rotate it." : "Интерфейс работает на GPU. Потяните модель мышью, чтобы повернуть её."
            if (!gpu && !hub.can3d) return hub.en ? "Choose GPU and restart Veyra to display 3D models. Software mode shows flat images." : "Для объёмных моделей выберите GPU и перезапустите Veyra. В программном режиме видны плоские изображения."
            if (gpu && veyra.obsGameCaptureActive) return hub.en ? "OBS compatibility is forcing software rendering. Check Compatibility in Veyra settings and restart." : "Совместимость с OBS включает программную отрисовку. Проверьте раздел совместимости в настройках Veyra и перезапустите приложение."
            if (gpu && veyra.overlayCompatActive) return hub.en ? "An overlay is forcing software rendering. Close the overlay and restart Veyra." : "Из-за оверлея включилась программная отрисовка. Закройте оверлей и перезапустите Veyra."
            return hub.en ? "Close Veyra completely and start it again to apply the change." : "Чтобы применить настройку, полностью закройте Veyra и запустите её снова."
        }
        Choice {
            objectName: "setRenderer"
            label: hub.en ? "Rendering" : "Отрисовка"
            options: [{ v: "software", t: hub.en ? "Software" : "Программно" }, { v: "gpu", t: "GPU" }]
            current: drawing.gpu ? "gpu" : "software"
            onPicked: v => {
                if (v !== current) drawing.failed = !veyra.setPreference("uiRenderer", v)
            }
        }
        Btn { glyph: "gamepad"; text: hub.tr("Проверить геймпад"); onClicked: hub.go("pad") }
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
            Btn { objectName: "setVeyra"; glyph: "settings"; text: hub.tr("Настройки Veyra"); onClicked: hub.page("set") }
            Btn { flat: true; glyph: "layers"; text: hub.tr("Классический экран"); onClicked: hub.classic() }
        }
    }
}
