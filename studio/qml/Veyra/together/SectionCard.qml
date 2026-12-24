// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: one card of a section page: a title, a hint and the controls under
// them. 14.0: the title stands by itself, without a picture beside it.
Card {
    id: sc
    property string title
    property string hint
    default property alias content: inner.data
    Layout.fillWidth: true
    Layout.preferredHeight: col.implicitHeight + 56
    implicitHeight: col.implicitHeight + 56
    Column {
        id: col
        anchors { left: parent.left; right: parent.right; top: parent.top; margins: 28 }
        spacing: 18
        Column {
            visible: !!sc.title
            width: parent.width; spacing: 6
            LabelText { width: parent.width; text: sc.title; font.pixelSize: 22; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.5; wrapMode: Text.Wrap; maximumLineCount: 2 }
            LabelText { visible: !!sc.hint; width: parent.width; wrapMode: Text.Wrap; text: sc.hint; color: hub.sub; font.pixelSize: 15; lineHeight: 1.18 }
        }
        Column { id: inner; width: parent.width; spacing: 12 }
    }
}
