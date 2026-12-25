// SPDX-License-Identifier: GPL-3.0-only
// 14.2: the menu over the game for the gamepad (padmenu.go decides everything,
// this only draws it): lines one under another, the chosen one is light. It
// stands at the left, the game stays in sight beside it. The mouse works too.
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
        case "response": return hub.tr("Измерить отклик")
        case "end": return hub.tr("Завершить игру")
        }
        return ""
    }
    function note(it) {
        switch (it.k) {
        case "ask": return it.st === "give" ? hub.tr("Играть будет друг") : it.st === "wait" ? hub.tr("Нажмите, чтобы отменить") : it.st === "no" ? hub.tr("Друг пока не отдаёт") : it.st === "late" ? hub.tr("Друг не ответил") : hub.tr("Попросить управление у друга")
        case "volume": return it.on ? it.v + " %" : hub.tr("выключен")
        case "quality": return told ? hub.tr("Попросили у друга") : hub.nowRate ? Math.round(hub.nowFps || 0) + hub.tr(" к/с · ") + hub.dec(hub.nowRate, 1) + hub.tr(" Мбит/с") : ""
        case "hud": return hub.gameHud ? hub.tr("включены") : hub.tr("выключены")
        case "response": return hub.tr("Сначала откройте меню в самой игре")
        case "end": return hub.tr("Удерживайте ") + (byPad ? keys[0] : "Enter")
        }
        return ""
    }
    readonly property var glyphs: ({ ask: "pad", volume: "sound", quality: "sliders", hud: "diag", response: "clock", end: "x" })
    // dark where the words are, and the game stays in sight on the right
    Rectangle {
        anchors.fill: parent; opacity: menu.show
        gradient: Gradient {
            orientation: Gradient.Horizontal
            GradientStop { position: 0; color: "#f70b0d1a" }
            GradientStop { position: Math.min(0.9, (col.x + col.width * 0.9) / menu.width); color: "#f20b0d1a" }
            GradientStop { position: 1; color: menu.width > 1100 ? "#590b0d1a" : "#d90b0d1a" }
        }
        MouseArea { anchors.fill: parent; onClicked: if (menu.up) menu.read({ op: "menu-toggle" }) }
    }
    Column {
        id: col
        readonly property bool low: menu.height < 660
        x: hub.side - 12 - 24 * (1 - menu.show); y: Math.max(12, (menu.height - height) / 2)
        width: Math.min(520, menu.width - 2 * (hub.side - 12))
        opacity: menu.show
        spacing: 6
        Column {
            x: 12; width: parent.width - 24; bottomPadding: col.low ? 10 : 22; spacing: 4
            Text { width: parent.width; elide: Text.ElideRight; text: hub.armedNow ? hub.tr("Играете вы") : hub.plays(hub.partner); font.family: hub.face; font.pixelSize: col.low ? 32 : 44; font.weight: Font.ExtraBold; font.letterSpacing: col.low ? -0.9 : -1.3; color: "#ffffff" }
            Text {
                readonly property bool fine: hub.verdictSide(hub.gs.verdict) === "fine"
                width: parent.width; elide: Text.ElideRight; visible: text !== ""; font.family: hub.face; font.pixelSize: 16; font.weight: Font.Medium; color: fine ? "#c9cddb" : "#ffc24d"
                text: [hub.liveSince > 0 ? hub.liveTime : "", hub.trGo(hub.gs.verdict || "")].filter(t => t).join(" · ")
            }
        }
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
                width: col.width; height: col.low ? 60 : 68
                Rectangle {
                    id: plate
                    anchors.fill: parent; radius: 14
                    color: row.on ? "#ffffff" : "#00ffffff"
                    Behavior on color { enabled: hub.motion; ColorAnimation { duration: 110 } }
                    // how far «Завершить игру» is held
                    Item {
                        visible: row.end && row.on && menu.m.hold > 0
                        width: parent.width * menu.m.hold; height: parent.height; clip: true
                        Rectangle { width: plate.width; height: plate.height; radius: 14; color: "#ff9184" }
                    }
                    readonly property color ink: row.on ? "#0b0d1a" : row.end ? "#ff9184" : "#ffffff"
                    readonly property color quiet: row.on ? "#434857" : "#b4b9ca"
                    NavIcon { x: 20; anchors.verticalCenter: parent.verticalCenter; width: 26; height: 26; name: row.it.k === "volume" && !row.it.on ? "mute" : menu.glyphs[row.it.k] || ""; color: plate.ink }
                    Column {
                        x: 64; width: parent.width - 64 - (row.two ? 172 : 20); anchors.verticalCenter: parent.verticalCenter; spacing: 0
                        Text { width: parent.width; elide: Text.ElideRight; text: menu.label(row.it); font.family: hub.face; font.pixelSize: 19; font.letterSpacing: -0.3; font.weight: Font.Bold; color: plate.ink }
                        Text { width: parent.width; elide: Text.ElideRight; visible: text !== ""; text: menu.note(row.it); font.family: hub.face; font.pixelSize: 14; font.weight: Font.Medium; color: plate.quiet }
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
                        anchors { right: parent.right; rightMargin: 12; verticalCenter: parent.verticalCenter }
                        spacing: 6
                        Repeater {
                            model: 2
                            Rectangle {
                                readonly property bool plus: index === 1
                                width: 74; height: 44; radius: 10
                                color: row.on ? (step.containsMouse ? "#2e0b0d1a" : "#170b0d1a") : (step.containsMouse ? "#38ffffff" : "#1cffffff")
                                Text { anchors.centerIn: parent; text: row.it.k === "volume" ? (parent.plus ? "+" : "−") : parent.plus ? hub.tr("лучше") : hub.tr("легче"); font.family: hub.face; font.pixelSize: row.it.k === "volume" ? 22 : 15; font.weight: Font.Bold; color: plate.ink }
                                MouseArea { id: step; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor; onClicked: menu.read({ op: "menu-step", index: row.nr, on: parent.plus }) }
                            }
                        }
                    }
                }
            }
        }
        Text {
            x: 12; topPadding: col.low ? 4 : 14
            text: menu.byPad ? menu.keys[0] + hub.tr(" — выбрать   ") + menu.keys[1] + hub.tr(" — назад в игру") : hub.tr("Enter — выбрать   F4 — назад в игру")
            font.family: hub.face; font.pixelSize: 15; font.weight: Font.Medium; color: "#c9cddb"
        }
    }
}
