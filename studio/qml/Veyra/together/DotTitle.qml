// SPDX-License-Identifier: GPL-3.0-only
// 18.0: a name or a few words made of dots, as large as the room allows.
import QtQuick
import Together 1.0
import ".."
Item {
    id: dt
    property string text
    property real room: 600
    property real most: 120
    property real least: 44
    property color color: hub.ink
    implicitWidth: word.implicitWidth; implicitHeight: word.implicitHeight
    Accessible.role: Accessible.StaticText
    Accessible.name: text
    TextMetrics { id: probe; font.family: hub.faceDots; font.weight: Font.Bold; font.pixelSize: 100; text: dt.text }
    DotWord { id: word; text: dt.text; family: hub.faceDots; color: dt.color; size: Math.floor(Math.max(dt.least, Math.min(dt.most, 97 * dt.room / Math.max(1, probe.advanceWidth)))); room: dt.room }
}
