// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: one card of a section page: a title, a hint and the controls under them
Card {
    id: sc
    property string title
    property string hint
    property string glyph // 13.4
    property color tint: hub.mintInk
    default property alias content: inner.data
    Layout.fillWidth: true
    Layout.preferredHeight: col.implicitHeight + 44
    implicitHeight: col.implicitHeight + 44
    Column {
        id: col
        anchors { left: parent.left; right: parent.right; top: parent.top; margins: 22 }
        spacing: 14
        Row {
            visible: !!sc.title
            width: parent.width; spacing: 12
            Rectangle {
                id: mark
                visible: sc.glyph !== ""
                width: 34; height: 34; radius: 11; color: Qt.rgba(sc.tint.r, sc.tint.g, sc.tint.b, 0.14)
                NavIcon { anchors.centerIn: parent; width: 18; height: 18; name: sc.glyph; color: sc.tint }
            }
            Column {
                width: parent.width - (mark.visible ? 46 : 0); spacing: 3
                anchors.verticalCenter: parent.verticalCenter
                LabelText { width: parent.width; text: sc.title; font.pixelSize: 17; font.weight: Font.DemiBold; font.family: hub.display }
                LabelText { visible: !!sc.hint; width: parent.width; wrapMode: Text.Wrap; text: sc.hint; color: hub.dim; font.pixelSize: 13; lineHeight: 1.12 }
            }
        }
        Column { id: inner; width: parent.width; spacing: 12 }
    }
}
