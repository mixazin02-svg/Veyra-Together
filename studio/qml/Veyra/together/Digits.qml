// SPDX-License-Identifier: GPL-3.0-only
// 18.0: a number made of dots, with its unit beside it. size is the height of a digit.
import QtQuick
import Together 1.0
import ".."
Row {
    id: dg
    property string text
    property string unit
    property real size: 42
    property color color: hub.ink
    property real room: 0 // no wider than that
    spacing: led.pitch * 1.4
    DotLed {
        id: led
        readonly property real wish: Math.max(2, Math.round(dg.size / 7))
        pitch: dg.room > 0 && dg.text.length ? Math.max(2, Math.min(wish, (dg.room - tail.width) / (dg.text.length * 6))) : wish
        text: dg.text; color: dg.color; rest: "transparent"
    }
    LabelText { id: tail; visible: dg.unit !== ""; text: dg.unit; font.pixelSize: Math.max(14, Math.min(20, dg.size * 0.3)); font.weight: Font.DemiBold; color: hub.sub; anchors.bottom: led.bottom; anchors.bottomMargin: 1; elide: Text.ElideNone }
}
