// SPDX-License-Identifier: GPL-3.0-only
// 14.0: settings as rows: a small heading, a sheet with one line per setting
// and hairlines between them, and the explanation under the sheet.
import QtQuick
import QtQuick.Layouts
import ".."
ColumnLayout {
    id: sg
    property string title
    property string note
    default property alias content: inner.data
    Layout.fillWidth: true
    spacing: 9
    LabelText { visible: sg.title !== ""; Layout.fillWidth: true; Layout.leftMargin: 4; text: sg.title; font.pixelSize: 15; font.weight: Font.DemiBold; font.family: hub.display }
    Card {
        Layout.fillWidth: true
        Layout.preferredHeight: inner.implicitHeight + 24
        radius: 20
        Repeater {
            model: inner.children.length
            Rectangle {
                readonly property Item it: inner.children[index] || null
                visible: !!it && it.visible && it.height > 0 && it.y > 0
                x: 20; width: parent.width - 40; height: 1; color: hub.hair
                y: it ? inner.y + it.y - inner.spacing / 2 : 0
            }
        }
        Column { id: inner; x: 20; y: 12; width: parent.width - 40; spacing: 21 }
    }
    LabelText { visible: sg.note !== ""; Layout.fillWidth: true; Layout.leftMargin: 4; Layout.rightMargin: 4; wrapMode: Text.Wrap; text: sg.note; color: hub.dim; font.pixelSize: 12; lineHeight: 1.15 }
}
