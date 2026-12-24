// SPDX-License-Identifier: GPL-3.0-only
// 14.2: the menu over the game for the gamepad (padmenu.go decides everything,
// this only draws it): lines one under another, the chosen one is light; on
// top the wire to the friend. The mouse works too.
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
        case "quality": return told ? hub.tr("Попросили у друга") : hub.nowRate ? Math.round(hub.nowFps || 0) + hub.tr(" к/с · ") + hub.nowRate.toFixed(1) + hub.tr(" Мбит/с") : ""
        case "hud": return hub.gameHud ? hub.tr("включены") : hub.tr("выключены")
        case "response": return hub.tr("Сначала откройте меню в самой игре")
        case "end": return hub.tr("Удерживайте ") + (byPad ? keys[0] : "Enter")
        }
        return ""
    }
    readonly property var glyphs: ({ ask: "pad", volume: "sound", quality: "sliders", hud: "diag", response: "clock", end: "x" })
    Rectangle { anchors.fill: parent; color: "#ee111016"; opacity: menu.show; MouseArea { anchors.fill: parent; onClicked: if (menu.up) menu.read({ op: "menu-toggle" }) } }
    Column {
        id: col
        anchors.centerIn: parent
        width: Math.min(500, menu.width - 40)
        opacity: menu.show; scale: 0.96 + 0.04 * menu.show
        spacing: 10
        Column {
            visible: menu.height >= 690
            width: parent.width; bottomPadding: 14; spacing: 10
            Item {
                width: parent.width; height: 92
                // the wire to the friend, from the edge of the screen
                Cable {
                    readonly property real off: (menu.width - col.width) / 2
                    x: -off; y: -40; width: menu.width / 2; height: 190; visible: menu.show > 0
                    thick: 20; edge: "#08070b"; pin: "#d9d6cd"; shaded: false; a: hub.wireA; b: hub.wireB; kind: hub.kinOf(hub.partner).kind
                    way: [-40, 120, 0.4 * width, 180, 0.55 * width, 86, width - 38, 86]
                    out: hub.wrong ? 1 : 0; flow: hub.armedNow ? 2 : -1
                }
                Socket { anchors.horizontalCenter: parent.horizontalCenter; size: 92; name: hub.partner; unknown: !hub.partner; edge: "#f6f3ea"; back: "#111016" }
            }
            Text { anchors.horizontalCenter: parent.horizontalCenter; width: Math.min(implicitWidth, parent.width); elide: Text.ElideRight; text: hub.partner || hub.tr("Друг"); font.family: hub.display; font.pixelSize: 30; font.weight: Font.DemiBold; font.letterSpacing: -0.9; color: "#ffffff" }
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
                width: col.width; height: 74
                Rectangle {
                    id: plate
                    anchors.fill: parent; radius: 24
                    color: row.on ? "#f6f3ea" : "#1c1b23"; border.width: 2.5; border.color: row.on ? "#f6f3ea" : "#55f6f3ea"
                    scale: row.on ? 1.04 : 1
                    Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 200; easing.type: Easing.OutBack } }
                    Behavior on color { enabled: hub.motion; ColorAnimation { duration: 110 } }
                    // how far «Завершить игру» is held
                    Item {
                        visible: row.end && row.on && menu.m.hold > 0
                        width: parent.width * menu.m.hold; height: parent.height; clip: true
                        Rectangle { width: plate.width; height: plate.height; radius: 24; color: "#ff8f8a" }
                    }
                    readonly property color ink: row.on ? "#12111a" : row.end ? "#ffa19c" : "#ffffff"
                    readonly property color quiet: row.on ? "#5b586b" : "#c9c7d6"
                    NavIcon { x: 28; anchors.verticalCenter: parent.verticalCenter; width: 26; height: 26; name: row.it.k === "volume" && !row.it.on ? "mute" : menu.glyphs[row.it.k] || ""; color: plate.ink }
                    Column {
                        x: 72; width: parent.width - 72 - (row.two ? 170 : 26); anchors.verticalCenter: parent.verticalCenter; spacing: 1
                        Text { width: parent.width; elide: Text.ElideRight; text: menu.label(row.it); font.family: hub.face; font.pixelSize: 18; font.weight: Font.DemiBold; color: plate.ink }
                        Text { width: parent.width; elide: Text.ElideRight; visible: text !== ""; text: menu.note(row.it); font.family: hub.face; font.pixelSize: 14; color: plate.quiet }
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
                                width: 72; height: 48; radius: 24
                                color: row.on ? (step.containsMouse ? "#24101318" : "#14101318") : (step.containsMouse ? "#24ffffff" : "#12ffffff")
                                Text { anchors.centerIn: parent; text: row.it.k === "volume" ? (parent.plus ? "+" : "−") : parent.plus ? hub.tr("лучше") : hub.tr("легче"); font.family: hub.face; font.pixelSize: row.it.k === "volume" ? 22 : 14; font.weight: Font.DemiBold; color: plate.ink }
                                MouseArea { id: step; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor; onClicked: menu.read({ op: "menu-step", index: row.nr, on: parent.plus }) }
                            }
                        }
                    }
                }
            }
        }
        Text {
            anchors.horizontalCenter: parent.horizontalCenter; topPadding: 12
            text: menu.byPad ? menu.keys[0] + hub.tr(" — выбрать   ") + menu.keys[1] + hub.tr(" — назад в игру") : hub.tr("Enter — выбрать   F4 — назад в игру")
            font.family: hub.face; font.pixelSize: 15; color: "#d9d8e2"
        }
    }
}
