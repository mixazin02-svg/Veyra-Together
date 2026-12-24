// SPDX-License-Identifier: GPL-3.0-only
// 14.0: settings as rows: a heading, one line per setting with hairlines
// between them, and the explanation under them. 16.0: straight on the paper.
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
    LabelText { visible: sg.title !== ""; Layout.fillWidth: true; text: sg.title; font.pixelSize: 22; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.7 }
    Card {
        Layout.fillWidth: true
        Layout.preferredHeight: inner.implicitHeight + 40
        Repeater {
            model: inner.children.length
            Rectangle {
                readonly property Item it: inner.children[index] || null
                visible: !!it && it.visible && it.height > 0 && it.y > 0
                width: parent.width; height: 1.5; color: hub.hair
                y: it ? inner.y + it.y - inner.spacing / 2 : 0
            }
        }
        Column { id: inner; y: 24; width: parent.width; spacing: 29 }
    }
    LabelText { visible: sg.note !== ""; Layout.fillWidth: true; wrapMode: Text.Wrap; text: sg.note; color: hub.dim; font.pixelSize: 14; lineHeight: 1.2 }
}
