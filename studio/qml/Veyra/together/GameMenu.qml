// SPDX-License-Identifier: GPL-3.0-only
// 14.2: the menu over the game for the gamepad (padmenu.go decides everything,
// this only draws it): plates one under another, the chosen one is bright,
// the others step back. The mouse works too.
import QtQuick
import QtQuick.Window
import ".."
Window {
    id: menu
    objectName: "gameMenu"
    readonly property bool able: hub.watching && hub.visible && hub.nativeGuest
    property var m: ({ open: false, index: 0, items: [], hold: 0, seq: 0, act: "" })
    property int seen: -1
    property bool told: false // the request for another quality has just gone out
    Timer { id: toldOff; interval: 1600; onTriggered: menu.told = false }
    readonly property bool up: able && !!m.open
    function read(cmd) {
        if (!hub.nativeGuest) return
        let v = null
        try { v = JSON.parse(hub.vyView.guest(JSON.stringify(cmd))) } catch (e) { return }
        if (seen >= 0 && v.seq !== seen && v.act === "hud") hub.gameHud = !hub.gameHud
        if (seen >= 0 && v.seq !== seen && v.act === "quality") { told = true; toldOff.restart() }
        seen = v.seq
        m = v
    }
    Timer {
        interval: menu.up ? 33 : 90; repeat: true; triggeredOnStart: true
        running: menu.able
        onTriggered: menu.read({ op: "menu" })
    }
    onAbleChanged: if (!able) m = { open: false, index: 0, items: [], hold: 0, seq: 0, act: "" }
    property real show: up ? 1 : 0
    Behavior on show { enabled: hub.motion; NumberAnimation { duration: 170; easing.type: Easing.OutCubic } }
    transientParent: hub.Window.window
    flags: Qt.Tool | Qt.FramelessWindowHint | Qt.WindowDoesNotAcceptFocus
    color: "transparent"
    visible: show > 0 && !!transientParent
    readonly property point at: { hub.width; hub.height; menu.up; return hub.mapToItem(null, 0, 0) }
    x: (transientParent ? transientParent.x : 0) + Math.round(at.x); y: (transientParent ? transientParent.y : 0) + Math.round(at.y)
    width: hub.width; height: hub.height
    readonly property var keys: hub.padNames(hub.autoModel(hub.guestPad))
    readonly property bool byPad: !!hub.guestPad
    function label(it) {
        switch (it.k) {
        case "ask": return it.st === "give" ? hub.tr("Вернуть геймпад") : it.st === "wait" ? hub.tr("Просим геймпад…") : hub.tr("Дай поиграть")
        case "volume": return hub.tr("Звук игры")
        case "quality": return hub.tr("Качество")
        case "hud": return hub.tr("Цифры поверх игры")
        case "end": return hub.tr("Завершить игру")
        }
        return ""
    }
    function note(it) {
        switch (it.k) {
        case "ask": return it.st === "give" ? hub.tr("Играть будет друг") : it.st === "wait" ? hub.tr("Нажмите, чтобы отменить") : it.st === "no" ? hub.tr("Друг пока не отдаёт") : it.st === "late" ? hub.tr("Друг не ответил") : hub.tr("Попросить управление у друга")
        case "volume": return it.on ? it.v + " %" : hub.tr("выключен")
        case "quality": return told ? hub.tr("Попросили у друга") : hub.nowRate ? Math.round(hub.nowFps || 0) + hub.tr(" к/с · ") + hub.nowRate.toFixed(1) + hub.tr(" Мбит/с") : ""
        case "hud": return hub.gameHud ? hub.tr("включены") : hub.tr("выключены")
        case "end": return hub.tr("Удерживайте ") + (byPad ? keys[0] : "Enter")
        }
        return ""
    }
    readonly property var glyphs: ({ ask: "pad", volume: "sound", quality: "sliders", hud: "diag", end: "x" })
    Rectangle { anchors.fill: parent; color: "#a606080b"; opacity: menu.show; MouseArea { anchors.fill: parent; onClicked: if (menu.up) menu.read({ op: "menu-toggle" }) } }
    Column {
        id: col
        anchors.centerIn: parent
        width: Math.min(440, menu.width - 40)
        opacity: menu.show; scale: 0.96 + 0.04 * menu.show
        spacing: 9
        Repeater {
            model: menu.m.items.length
            Item {
                id: row
                objectName: "menuRow" + index
                readonly property int nr: index
                readonly property var it: menu.m.items[index] || ({ k: "", v: 0, on: false })
                readonly property bool on: menu.m.index === index
                readonly property bool two: it.k === "volume" || it.k === "quality"
                readonly property bool end: it.k === "end"
                width: col.width; height: 68
                Rectangle {
                    id: plate
                    anchors.fill: parent; radius: 24
                    color: row.on ? "#f4f6f9" : "#d91a1e24"
                    border.color: row.on ? "transparent" : "#14ffffff"
                    scale: row.on ? 1.03 : 1
                    Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 130; easing.type: Easing.OutCubic } }
                    Behavior on color { enabled: hub.motion; ColorAnimation { duration: 110 } }
                    // how far «Завершить игру» is held
                    Item {
                        visible: row.end && row.on && menu.m.hold > 0
                        width: parent.width * menu.m.hold; height: parent.height; clip: true
                        Rectangle { width: plate.width; height: plate.height; radius: 24; color: "#ff9489" }
                    }
                    readonly property color ink: row.on ? "#101318" : row.end ? "#ff9489" : "#e9ecf1"
                    readonly property color quiet: row.on ? "#565e6a" : "#98a1ae"
                    NavIcon { x: 22; anchors.verticalCenter: parent.verticalCenter; width: 22; height: 22; name: row.it.k === "volume" && !row.it.on ? "mute" : menu.glyphs[row.it.k] || ""; color: plate.ink }
                    Column {
                        x: 60; width: parent.width - 60 - (row.two ? 150 : 22); anchors.verticalCenter: parent.verticalCenter; spacing: 1
                        Text { width: parent.width; elide: Text.ElideRight; text: menu.label(row.it); font.family: hub.face; font.pixelSize: 16; font.weight: Font.DemiBold; color: plate.ink }
                        Text { width: parent.width; elide: Text.ElideRight; visible: text !== ""; text: menu.note(row.it); font.family: hub.face; font.pixelSize: 13; color: plate.quiet }
                    }
                    MouseArea {
                        anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor
                        property bool holds: false
                        onPositionChanged: if (!row.on) menu.read({ op: "menu-point", index: index, on: false })
                        onPressed: { holds = true; menu.read({ op: "menu-point", index: index, on: true }) }
                        onReleased: { holds = false; menu.read({ op: "menu-point", index: index, on: false }) }
                        onCanceled: { holds = false; menu.read({ op: "menu-point", index: index, on: false }) }
                        Timer { interval: 40; repeat: true; running: parent.holds && row.end && menu.up; onTriggered: menu.read({ op: "menu-point", index: index, on: true }) }
                    }
                    // quality and sound go left and right
                    Row {
                        visible: row.two
                        anchors { right: parent.right; rightMargin: 14; verticalCenter: parent.verticalCenter }
                        spacing: 4
                        Repeater {
                            model: 2
                            Rectangle {
                                readonly property bool plus: index === 1
                                width: 62; height: 38; radius: 19
                                color: row.on ? (step.containsMouse ? "#24101318" : "#14101318") : (step.containsMouse ? "#24ffffff" : "#12ffffff")
                                Text { anchors.centerIn: parent; text: row.it.k === "volume" ? (parent.plus ? "+" : "−") : parent.plus ? hub.tr("лучше") : hub.tr("легче"); font.family: hub.face; font.pixelSize: row.it.k === "volume" ? 18 : 13; font.weight: Font.DemiBold; color: plate.ink }
                                MouseArea { id: step; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor; onClicked: menu.read({ op: "menu-step", index: row.nr, on: parent.plus }) }
                            }
                        }
                    }
                }
            }
        }
        Text {
            anchors.horizontalCenter: parent.horizontalCenter; topPadding: 8
            text: menu.byPad ? menu.keys[0] + hub.tr(" — выбрать   ") + menu.keys[1] + hub.tr(" — назад в игру") : hub.tr("Enter — выбрать   F4 — назад в игру")
            font.family: hub.face; font.pixelSize: 13; color: "#c4cad3"
        }
    }
}
