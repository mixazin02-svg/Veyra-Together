// SPDX-License-Identifier: GPL-3.0-only
// 18.0: one number of dots with a word about it. While a game runs a press shows
// its last minute (LiveChart.qml).
import QtQuick
import ".."
Tile {
    id: nt
    property string number
    property string unit
    property string note
    property string grade
    property string shows // of hub.liveNumbers
    readonly property color tone: grade === "bad" ? hub.badInk : grade === "warn" ? hub.warnInk : hub.ink
    says: title + " " + number + " " + unit
    Digits { x: nt.pad; y: nt.top0 + Math.max(0, (nt.height - nt.top0 - nt.pad - (word.visible ? 18 : 0) - height) / 2); text: nt.number === "—" ? "-" : nt.number; unit: nt.number === "—" ? "" : nt.unit; size: nt.height < 130 ? 28 : nt.height < 190 ? 35 : 56; room: nt.width - 2 * nt.pad; color: nt.tone }
    LabelText { id: word; visible: text !== ""; x: nt.pad; y: nt.height - nt.pad - height + 3; width: nt.width - 2 * nt.pad; font.pixelSize: 13; color: hub.sub; text: nt.note }
    Shown { of: nt.shows }
}
