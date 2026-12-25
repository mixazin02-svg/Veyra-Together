// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: "Настройки": language, theme and the Veyra settings
ColumnLayout {
    spacing: hub.gap
    SetGroup {
        objectName: "setLook"
        title: hub.tr("Язык и вид")
        Choice { objectName: "setLang"; label: hub.tr("Язык"); options: [{ v: "ru", t: "Русский" }, { v: "en", t: "English" }]; current: hub.en ? "en" : "ru"; onPicked: v => hub.guestCall({ op: "lang", code: v }) }
        Row {
            objectName: "setTheme"
            width: parent.width; spacing: 14
            ThemeTile { width: (parent.width - 14) / 2; text: hub.tr("Тёмная") }
            ThemeTile { width: (parent.width - 14) / 2; day: true; text: hub.tr("Светлая") }
        }
        // 13.4: the accent, before only in the old panel. 14.0: it marks what is alive
        SetRow {
            label: hub.tr("Ваш цвет"); hint: hub.tr("Кнопка, которой ждёт друг, и подсветка геймпада. У каждого друга цвет свой.")
            Row {
                objectName: "setAccent"
                spacing: 6
                Repeater {
                    model: ["#9af4c0", "#8cc8ff", "#b9a5ff", "#ff9fc6", "#ffb27a", "#f5d76e"]
                    AbstractButton {
                        id: sw
                        readonly property bool on: Qt.colorEqual(hub.accent, modelData)
                        width: 44; height: 44; hoverEnabled: true
                        Accessible.name: hub.tr("Цвет") + " " + (index + 1)
                        onClicked: hub.guestCall({ op: "accent", code: modelData.slice(1) })
                        background: Rectangle { radius: 22; color: "transparent"; border.width: sw.on ? 3 : sw.hovered || sw.visualFocus ? 1.5 : 0; border.color: sw.on ? hub.ink : hub.dim }
                        contentItem: Item { Rectangle { anchors.centerIn: parent; width: sw.on ? 30 : 34; height: width; radius: width / 2; color: modelData; Behavior on width { enabled: hub.motion; NumberAnimation { duration: 140 } } } }
                        HoverHandler { cursorShape: Qt.PointingHandCursor }
                    }
                }
            }
        }
        // 17.0: cover.go; 18.0: the frame gives its colours to the dots around the game
        SetRow {
            visible: hub.frames !== undefined
            label: hub.tr("Точки вокруг игры"); hint: hub.frames ? hub.tr("В цветах самой игры. Последний кадр остаётся только на этом ПК.") : hub.tr("В цветах друга. Сохранённые кадры удалены.")
            Choice { objectName: "setFrames"; width: implicitWidth; options: [{ v: true, t: hub.tr("Как игра") }, { v: false, t: hub.tr("Как друг") }]; current: hub.frames; onPicked: v => hub.framesCall(v ? "on" : "off") }
        }
        // 11.2: "Меньше" keeps every screen still
        SetRow {
            label: hub.tr("Движение"); hint: hub.wholeWindow ? hub.tr("Экраны рисует процессор при дробном масштабе Windows, поэтому всё стоит на месте.") : hub.tr("Во время игры волна замирает сама.")
            Choice { objectName: "setMotion"; width: implicitWidth; enabled: !hub.wholeWindow; options: [{ v: "wave", t: hub.tr("Всё") }, { v: "calm", t: hub.tr("Без волны") }, { v: "less", t: hub.tr("Ничего") }]; current: hub.lessMotion ? "less" : hub.stillWave ? "calm" : "wave"; onPicked: v => hub.loadMotion(v) }
        }
    }
    // 14.2: the icon near the clock (bell.go)
    SetGroup {
        objectName: "setBell"
        visible: hub.bell.can === true
        title: hub.tr("Звонки, когда Veyra закрыта")
        note: hub.bell.error ? hub.trGo(hub.bell.error)
            : hub.bell.mode === "on" ? hub.tr("Значок у часов ждёт друзей. Перед заменой папки вручную закройте его: правая кнопка, «Закрыть».")
            : hub.bell.mode === "quiet" ? hub.tr("Значок остаётся у часов, но друзья видят, что вас нет.")
            : hub.tr("Друг позовёт, придёт уведомление Windows, а нажатие на него откроет Veyra и сразу подключит.")
        Choice {
            objectName: "setBellMode"
            label: hub.tr("Значок у часов")
            options: [{ v: "on", t: hub.tr("Принимать") }, { v: "quiet", t: hub.tr("Не беспокоить") }, { v: "off", t: hub.tr("Выключен") }]
            current: hub.bell.mode || "off"
            onPicked: v => hub.bellCall({ op: "bell-set", mode: v })
        }
        Choice {
            objectName: "setBellAuto"
            visible: hub.bell.mode === "on" || hub.bell.mode === "quiet"
            label: hub.tr("Запускать вместе с Windows"); labelWidth: 250
            options: [{ v: true, t: hub.tr("Да") }, { v: false, t: hub.tr("Нет") }]
            current: hub.bell.auto
            onPicked: v => hub.bellCall({ op: "bell-auto", on: v })
        }
    }
    SetGroup {
        id: drawing
        objectName: "setDrawing"
        property bool failed: false
        property string nextMode: hub.vyView && typeof hub.vyView.uiBackend === "function" ? hub.vyView.uiBackend() : "d3d11"
        readonly property string currentMode: GraphicsInfo.api === GraphicsInfo.Software ? "software" : GraphicsInfo.api === GraphicsInfo.Direct3D11 ? "d3d11" : GraphicsInfo.api === GraphicsInfo.Direct3D12 ? "d3d12" : "other"
        function displayMode(m) {
            if (m === "software") return hub.en ? "Software (2D)" : "Программно (2D)"
            return m === "d3d11" ? "DirectX 11" : m === "d3d12" ? "DirectX 12" : "GPU"
        }
        title: hub.en ? "Interface drawing" : "Отрисовка интерфейса"
        note: failed ? (hub.en ? "Could not save setting" : "Не удалось сохранить настройку")
            : (hub.en ? "Active UI · " : "Интерфейс сейчас · ") + displayMode(currentMode)
            + (currentMode === nextMode ? ". " : (hub.en ? ". Restart Veyra.exe to apply the choice. " : ". Полностью закройте Veyra и заново запустите Veyra.exe. "))
            + (hub.wholeWindow ? (hub.en ? "At this Windows scale the 2D mode paints the whole window for every change: DirectX is lighter for the processor. "
                                         : "При таком масштабе Windows режим 2D перерисовывает всё окно при каждом изменении: DirectX легче для процессора. ") : "")
            + (hub.en ? "DirectX 11 is the default. Video, NR and FG are independent. If overlays cause issues, choose 2D."
                      : "По умолчанию используется DirectX 11. Выбор не влияет на видео, NR и FG. При проблемах с оверлеями выберите 2D.")
        Choice {
            objectName: "setRenderer"
            label: hub.en ? "On launch" : "При запуске"
            options: ["d3d11","d3d12","software"].map(m => ({ v:m, t:drawing.displayMode(m) }))
            current: drawing.nextMode
            onPicked: v => {
                if (v === current) return
                drawing.failed = !hub.vyView || typeof hub.vyView.saveUiBackend !== "function" || !hub.vyView.saveUiBackend(v)
                if (!drawing.failed) { drawing.nextMode = v; hub.drawCall(v === "software" ? "keep" : "ask") } // 17.1: a choice made here is not asked about
            }
        }
    }
    SetGroup {
        title: "Veyra"
        SetRow {
            label: hub.tr("Настройки самой Veyra"); hint: hub.tr("Устройства, звук, горячие клавиши.")
            Btn { objectName: "setVeyra"; implicitHeight: 46; text: hub.tr("Открыть"); onClicked: hub.page("set") }
        }
        SetRow {
            label: hub.tr("Классический экран"); hint: hub.tr("Все источники и страницы Veyra.")
            Btn { implicitHeight: 46; text: hub.tr("Перейти"); onClicked: hub.classic() }
        }
    }
}
