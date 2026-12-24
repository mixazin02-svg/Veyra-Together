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
    spacing: 12
    LabelText { visible: sg.title !== ""; Layout.fillWidth: true; Layout.leftMargin: 8; text: sg.title; font.pixelSize: 20; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.4 }
    Card {
        Layout.fillWidth: true
        Layout.preferredHeight: inner.implicitHeight + 36
        radius: 30
        Repeater {
            model: inner.children.length
            Rectangle {
                readonly property Item it: inner.children[index] || null
                visible: !!it && it.visible && it.height > 0 && it.y > 0
                x: 24; width: parent.width - 48; height: 1; color: hub.hair
                y: it ? inner.y + it.y - inner.spacing / 2 : 0
            }
        }
        Column { id: inner; x: 24; y: 18; width: parent.width - 48; spacing: 29 }
    }
    LabelText { visible: sg.note !== ""; Layout.fillWidth: true; Layout.leftMargin: 8; Layout.rightMargin: 8; wrapMode: Text.Wrap; text: sg.note; color: hub.dim; font.pixelSize: 14; lineHeight: 1.2 }
}
