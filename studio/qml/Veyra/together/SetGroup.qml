// SPDX-License-Identifier: GPL-3.0-only
// 14.0: settings as rows: a heading, one line per setting with hairlines
// between them, and the explanation under them. 18.0: on a tile.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Card {
    id: sg
    property string title
    property string note
    default property alias content: inner.data
    Layout.fillWidth: true
    Layout.preferredHeight: implicitHeight
    implicitHeight: heads.height + inner.implicitHeight + 2 * inset + (heads.height > 0 ? 18 : 0)
    Column {
        id: heads
        x: sg.inset; y: sg.inset; width: parent.width - 2 * sg.inset; spacing: 5
        HeadText { visible: sg.title !== ""; width: parent.width; text: sg.title; size: 19 }
        LabelText { visible: sg.note !== ""; width: parent.width; wrapMode: Text.Wrap; text: sg.note; color: hub.sub; font.pixelSize: 15; lineHeight: 1.2 }
    }
    Repeater {
        model: inner.children.length
        Rectangle {
            readonly property Item it: inner.children[index] || null
            visible: !!it && it.visible && it.height > 0 && it.y > 0
            x: sg.inset; width: inner.width; height: 1; color: hub.hair
            y: it ? Math.round(inner.y + it.y - inner.spacing / 2) : 0
        }
    }
    Column { id: inner; x: sg.inset; y: heads.y + heads.height + (heads.height > 0 ? 18 : 0); width: parent.width - 2 * sg.inset; spacing: 29 }
}
