// SPDX-License-Identifier: GPL-3.0-only
// 14.0: settings as rows: a heading, one line per setting with hairlines
// between them, and the explanation under them.
import QtQuick
import QtQuick.Layouts
import ".."
ColumnLayout {
    id: sg
    property string title
    property string note
    default property alias content: inner.data
    Layout.fillWidth: true
    spacing: 0
    HeadText { visible: sg.title !== ""; Layout.fillWidth: true; Layout.bottomMargin: 6; text: sg.title; size: 24 }
    LabelText { visible: sg.note !== ""; Layout.fillWidth: true; Layout.bottomMargin: 8; wrapMode: Text.Wrap; text: sg.note; color: hub.sub; font.pixelSize: 15; lineHeight: 1.2 }
    Item {
        Layout.fillWidth: true
        Layout.preferredHeight: inner.implicitHeight + 32
        Repeater {
            model: inner.children.length
            Rectangle {
                readonly property Item it: inner.children[index] || null
                visible: !!it && it.visible && it.height > 0 && it.y > 0
                width: parent.width; height: 1; color: hub.hair
                y: it ? Math.round(inner.y + it.y - inner.spacing / 2) : 0
            }
        }
        Column { id: inner; y: 14; width: parent.width; spacing: 29 }
    }
}
