// SPDX-License-Identifier: GPL-3.0-only
// 18.0: an amount one can pull with the mouse: a column of dots, the number under it.
import QtQuick
import ".."
Tile {
    id: bt
    property alias bar: bar
    property string number
    property string what
    pad: hub.slim ? 12 : 18
    says: what + " " + number
    DotBar {
        id: bar
        columns: 6; rows: 10; says: bt.what
        pitch: Math.max(6, Math.floor(Math.min((bt.width - 2 * bt.pad) / columns, (bt.height - bt.pad - 62) / rows)))
        anchors.horizontalCenter: parent.horizontalCenter
        y: bt.pad + (bt.height - bt.pad - 60 - height) / 2
    }
    LabelText { anchors.horizontalCenter: parent.horizontalCenter; y: bt.height - 54; width: Math.min(implicitWidth, bt.width - 12); text: bt.number; font.pixelSize: 15; font.weight: Font.DemiBold }
    LabelText { anchors.horizontalCenter: parent.horizontalCenter; y: bt.height - 32; width: Math.min(implicitWidth, bt.width - 12); text: bt.what; font.pixelSize: 13; color: hub.sub }
}
