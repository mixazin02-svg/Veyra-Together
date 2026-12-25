// SPDX-License-Identifier: GPL-3.0-only
// 14.0: one setting: its name (and a word about it) on the left, the control
// on the right; under each other when the window is narrow.
import QtQuick
import ".."
Item {
    id: sr
    property string label
    property string hint
    default property alias content: right.data
    readonly property bool stacked: right.implicitWidth + 190 > width
    width: parent ? parent.width : 0
    implicitHeight: stacked ? words.implicitHeight + 12 + right.height : Math.max(words.implicitHeight, right.height)
    height: implicitHeight
    Column {
        id: words
        y: sr.stacked ? 0 : (parent.height - height) / 2
        width: sr.stacked ? parent.width : parent.width - right.width - 20; spacing: 3
        LabelText { width: parent.width; text: sr.label; font.pixelSize: 16; font.weight: Font.DemiBold; wrapMode: Text.Wrap; maximumLineCount: 2 }
        LabelText { visible: sr.hint !== ""; width: parent.width; wrapMode: Text.Wrap; text: sr.hint; color: hub.dim; font.pixelSize: 14; lineHeight: 1.15 }
    }
    Row {
        id: right
        spacing: 8
        x: sr.stacked ? 0 : parent.width - width
        y: sr.stacked ? words.implicitHeight + 12 : (parent.height - height) / 2
    }
}
