// SPDX-License-Identifier: GPL-3.0-only
// 18.0: an amount as dots, one dot one unit: rows of ten, filled from below. With
// "picked" bound the mouse and the arrow keys set it.
import QtQuick
import Together 1.0
import ".."
Item {
    id: db
    property int columns: 10
    property int rows: 8
    property real pitch: 18
    property real one: 1       // what a dot is worth
    property real value: 0
    property real lent: 0      // so many more could be had: paler
    property real least: 0
    property real step: one
    property bool able: false  // may be changed here
    property bool lines: false // filled line by line from the top, for reading
    property color color: hub.hue
    property string says
    signal picked(real v)
    readonly property int total: columns * rows
    implicitWidth: grid.implicitWidth; implicitHeight: grid.implicitHeight
    activeFocusOnTab: able
    Accessible.role: Accessible.Slider
    Accessible.name: says
    function put(v) { v = Math.max(least, Math.min(total * one, Math.round(v / step) * step)); if (v !== value) picked(v) }
    Keys.onPressed: event => {
        if (!able) return
        const d = event.key === Qt.Key_Up || event.key === Qt.Key_Right ? 1 : event.key === Qt.Key_Down || event.key === Qt.Key_Left ? -1 : 0
        if (d) { put(value + d * step); event.accepted = true }
    }
    DotGrid {
        id: grid
        columns: db.columns; rows: db.rows; pitch: db.pitch; rest: hub.unlit
        palette: [String(db.color), String(hub.light ? "#b5b5c2" : "#565662")]
        cells: {
            const n = Math.min(db.total, Math.round(db.value / db.one)), m = Math.max(n, Math.min(db.total, Math.round(db.lent / db.one)))
            const at = i => i < n ? "0" : i < m ? "1" : "-"
            let s = ""
            for (let r = 0; r < db.rows; r++) for (let c = 0; c < db.columns; c++) s += at((db.lines ? r : db.rows - 1 - r) * db.columns + c)
            return s
        }
    }
    Rectangle { visible: db.activeFocus; anchors.fill: grid; anchors.margins: -7; radius: 12; color: "transparent"; border.width: 2; border.color: hub.ink }
    MouseArea {
        enabled: db.able; anchors.fill: grid; anchors.margins: -4
        cursorShape: db.able ? Qt.PointingHandCursor : Qt.ArrowCursor
        preventStealing: true
        function at(mx, my) {
            const r = Math.max(0, Math.min(db.rows - 1, Math.floor((my - 4) / grid.height * db.rows))), c = Math.max(0, Math.min(db.columns - 1, Math.floor((mx - 4) / grid.width * db.columns)))
            db.put(((db.rows - 1 - r) * db.columns + c + 1) * db.one)
        }
        onPressed: mouse => { db.forceActiveFocus(); at(mouse.x, mouse.y) }
        onPositionChanged: mouse => at(mouse.x, mouse.y)
        onWheel: wheel => { if (db.activeFocus) db.put(db.value + (wheel.angleDelta.y > 0 ? 1 : -1) * db.step); else wheel.accepted = false }
    }
}
