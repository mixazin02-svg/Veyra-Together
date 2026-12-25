// SPDX-License-Identifier: GPL-3.0-only
// 11.0: one part of a page: a title, a hint and the controls under them. 18.0: a tile.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Card {
    id: sc
    property string title
    property string hint
    property alias corner: aside.data // on the right of the title
    default property alias content: inner.data
    Layout.fillWidth: true
    Layout.preferredHeight: implicitHeight
    implicitHeight: col.implicitHeight + 2 * inset
    Column {
        id: col
        x: sc.inset; y: sc.inset
        width: parent.width - 2 * sc.inset
        spacing: 16
        Item {
            visible: !!sc.title || aside.width > 0
            width: parent.width; height: Math.max(names.implicitHeight, aside.height)
            Column {
                id: names
                width: parent.width - (aside.width > 0 ? aside.width + 16 : 0); spacing: 5
                HeadText { visible: !!sc.title; width: parent.width; text: sc.title; size: 19; wrapMode: Text.Wrap; maximumLineCount: 2 }
                LabelText { visible: !!sc.hint; width: parent.width; wrapMode: Text.Wrap; text: sc.hint; color: hub.sub; font.pixelSize: 15; lineHeight: 1.2 }
            }
            Row { id: aside; x: parent.width - width; spacing: 8 }
        }
        Column { id: inner; width: parent.width; spacing: 14 }
    }
}
