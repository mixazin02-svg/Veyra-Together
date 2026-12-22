// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: "Настройки": language, theme and the Veyra settings
ColumnLayout {
    spacing: 16
    SectionCard {
        objectName: "setLook"
        glyph: "video"; title: hub.tr("Язык и вид")
        hint: hub.tr("Действует сразу, на все экраны Together.")
        Choice { objectName: "setLang"; label: hub.tr("Язык"); options: [{ v: "ru", t: "Русский" }, { v: "en", t: "English" }]; current: hub.en ? "en" : "ru"; onPicked: v => hub.guestCall({ op: "lang", code: v }) }
        Choice { objectName: "setTheme"; label: hub.tr("Тема"); options: [{ v: "dark", t: hub.tr("Тёмная") }, { v: "light", t: hub.tr("Светлая") }]; current: hub.light ? "light" : "dark"; onPicked: v => hub.guestCall({ op: "theme", code: v }) }
        // 13.4: the accent, before only in the old panel
        Item {
            width: parent.width; height: 38
            LabelText { text: hub.tr("Цвет"); color: hub.dim; font.pixelSize: 13; width: 118; anchors.verticalCenter: parent.verticalCenter }
            Row {
                objectName: "setAccent"
                x: 130; spacing: 10; anchors.verticalCenter: parent.verticalCenter
                Repeater {
                    model: ["#9af4c0", "#8cc8ff", "#b9a5ff", "#ff9fc6", "#ffb27a", "#f5d76e"]
                    AbstractButton {
                        id: sw
                        readonly property bool on: Qt.colorEqual(hub.accent, modelData)
                        width: 30; height: 30; hoverEnabled: true
                        Accessible.name: hub.tr("Цвет") + " " + (index + 1)
                        onClicked: hub.guestCall({ op: "accent", code: modelData.slice(1) })
                        background: Rectangle { radius: 15; color: "transparent"; border.width: sw.on ? 2 : sw.hovered || sw.visualFocus ? 1.5 : 0; border.color: sw.on ? hub.ink : hub.dim }
                        contentItem: Item { Rectangle { anchors.centerIn: parent; width: sw.on ? 20 : 24; height: width; radius: width / 2; color: modelData; Behavior on width { enabled: hub.motion; NumberAnimation { duration: 140 } } } }
                        HoverHandler { cursorShape: Qt.PointingHandCursor }
                    }
                }
            }
        }
        // 11.2: "Меньше" keeps every screen still: no transitions, pulses or radar
        Choice { objectName: "setMotion"; label: hub.tr("Анимации"); options: [{ v: "full", t: hub.tr("Обычные") }, { v: "less", t: hub.tr("Меньше") }]; current: hub.lessMotion ? "less" : "full"; onPicked: v => hub.loadMotion(v) }
    }
    SectionCard {
        id: drawing
        objectName: "setDrawing"
        property bool failed: false
        property string nextMode: hub.vyView && typeof hub.vyView.uiBackend === "function" ? hub.vyView.uiBackend() : "d3d11"
        readonly property string currentMode: GraphicsInfo.api === GraphicsInfo.Software ? "software" : GraphicsInfo.api === GraphicsInfo.Direct3D11 ? "d3d11" : GraphicsInfo.api === GraphicsInfo.Direct3D12 ? "d3d12" : "other"
        function displayMode(m) {
            if (m === "software") return hub.en ? "Software (2D)" : "Программно (2D)"
            return m === "d3d11" ? "DirectX 11" : m === "d3d12" ? "DirectX 12" : "GPU"
        }
        glyph: "layers"; title: hub.en ? "Interface drawing" : "Отрисовка интерфейса"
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
    }
    SectionCard {
        glyph: "settings"; title: "Veyra"
        hint: hub.tr("Настройки самой Veyra: устройства, звук, горячие клавиши.")
        Flow {
            width: parent.width; spacing: 8
            Btn { objectName: "setVeyra"; glyph: "settings"; text: hub.tr("Настройки Veyra"); onClicked: hub.page("set") }
            Btn { flat: true; glyph: "layers"; text: hub.tr("Классический экран"); onClicked: hub.classic() }
        }
    }
}
