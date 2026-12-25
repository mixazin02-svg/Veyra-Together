// SPDX-License-Identifier: GPL-3.0-only
// 11.0: one part of a page: a title, a hint and the controls under them.
import QtQuick
import QtQuick.Layouts
import ".."
Card {
    id: sc
    property string title
    property string hint
    default property alias content: inner.data
    Layout.fillWidth: true
    Layout.preferredHeight: col.implicitHeight + 26
    implicitHeight: col.implicitHeight + 26
    Column {
        id: col
        width: parent.width
        spacing: 16
        Column {
            visible: !!sc.title
            width: parent.width; spacing: 6
            HeadText { width: parent.width; text: sc.title; size: 24; wrapMode: Text.Wrap; maximumLineCount: 2 }
            LabelText { visible: !!sc.hint; width: parent.width; wrapMode: Text.Wrap; text: sc.hint; color: hub.sub; font.pixelSize: 15; lineHeight: 1.2 }
        }
        Column { id: inner; width: parent.width; spacing: 14 }
    }
}
