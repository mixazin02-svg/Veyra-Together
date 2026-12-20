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
        property string nextMode: hub.vyView && typeof hub.vyView.uiBackend === "function" ? hub.vyView.uiBackend() : "d3d11"
        readonly property string currentMode: !hub.can3d ? "software" : GraphicsInfo.api === GraphicsInfo.Direct3D11 ? "d3d11" : GraphicsInfo.api === GraphicsInfo.Direct3D12 ? "d3d12" : "other"
        function displayMode(m) {
            if (m === "software") return hub.en ? "Software (2D)" : "Программно (2D)"
            return m === "d3d11" ? "DirectX 11" : m === "d3d12" ? "DirectX 12" : "GPU"
        }
        title: hub.en ? "3D gamepads" : "3D-геймпады"
        hint: failed ? (hub.en ? "Could not save setting" : "Не удалось сохранить настройку")
            : (hub.en ? "Active UI · " : "Интерфейс сейчас · ") + displayMode(currentMode)
            + (currentMode === nextMode ? "" : (hub.en ? ". Restart Veyra.exe to apply the choice." : ". Полностью закройте Veyra и заново запустите Veyra.exe."))
        Choice {
            objectName: "setRenderer"
            label: hub.en ? "On launch" : "При запуске"
            options: ["d3d11","d3d12","software"].map(m => ({ v:m, t:drawing.displayMode(m) }))
            current: drawing.nextMode
            onPicked: v => {
                if (v === current) return
                drawing.failed = !hub.vyView || typeof hub.vyView.saveUiBackend !== "function" || !hub.vyView.saveUiBackend(v)
                if (!drawing.failed) drawing.nextMode = v
            }
        }
        LabelText {
            width: parent.width; wrapMode: Text.Wrap; color: hub.dim; font.pixelSize: 13
            text: hub.en ? "DirectX 11 is the default. Video, NR and FG are independent. If overlays cause issues, choose 2D."
                         : "По умолчанию используется DirectX 11. Выбор не влияет на видео, NR и FG. При проблемах с оверлеями выберите 2D."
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
