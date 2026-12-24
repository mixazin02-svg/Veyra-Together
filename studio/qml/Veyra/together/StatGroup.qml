// SPDX-License-Identifier: GPL-3.0-only
// 13.4: numbers of one kind under a small heading (DiagPage.qml)
import QtQuick
import ".."
Column {
    property string title
    property string glyph
    default property alias content: g.data
    width: parent ? parent.width : 0
    spacing: 12
    Row {
        spacing: 8
        NavIcon { width: 18; height: 18; name: glyph; color: hub.dim; anchors.verticalCenter: parent.verticalCenter }
        LabelText { text: title; font.pixelSize: 16; font.weight: Font.DemiBold }
    }
    Rectangle {
        width: parent.width; height: g.implicitHeight + 32; color: "transparent"
        Rectangle { width: parent.width; height: 1.5; color: hub.hair }
        // equal columns, so the numbers of all groups stand under each other
        Flow {
            id: g; y: 18; width: parent.width; spacing: 20
            readonly property int n: Math.max(2, Math.floor((width + 20) / 180))
            readonly property real cell: (width - (n - 1) * 20) / n - 0.01
            onCellChanged: fit()
            onChildrenChanged: fit()
            Component.onCompleted: fit()
            function fit() { for (let i = 0; i < children.length; i++) if (children[i].cell !== undefined) children[i].cell = cell }
        }
    }
}
