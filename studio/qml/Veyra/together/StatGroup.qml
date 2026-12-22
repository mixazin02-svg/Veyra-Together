// SPDX-License-Identifier: GPL-3.0-only
// 13.4: numbers of one kind under a small heading (DiagPage.qml)
import QtQuick
import ".."
Column {
    property string title
    property string glyph
    default property alias content: g.data
    width: parent ? parent.width : 0
    spacing: 11
    Row {
        spacing: 8
        NavIcon { width: 15; height: 15; name: glyph; color: hub.mintInk; anchors.verticalCenter: parent.verticalCenter }
        LabelText { text: title; font.pixelSize: 13; font.weight: Font.DemiBold; color: hub.sub }
    }
    Rectangle {
        width: parent.width; height: g.implicitHeight + 30; radius: 16; color: hub.well
        // equal columns, so the numbers of all groups stand under each other
        Flow {
            id: g; x: 18; y: 15; width: parent.width - 36; spacing: 15
            readonly property int n: Math.max(2, Math.floor((width + 15) / 170))
            readonly property real cell: (width - (n - 1) * 15) / n - 0.01
            onCellChanged: fit()
            onChildrenChanged: fit()
            Component.onCompleted: fit()
            function fit() { for (let i = 0; i < children.length; i++) if (children[i].cell !== undefined) children[i].cell = cell }
        }
    }
}
