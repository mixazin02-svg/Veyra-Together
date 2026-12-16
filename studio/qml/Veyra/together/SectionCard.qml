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
    default property alias content: inner.data
    Layout.fillWidth: true
    Layout.preferredHeight: col.implicitHeight + 40
    Column {
        id: col
        anchors.fill: parent; anchors.margins: 20; spacing: 10
        LabelText { visible: !!sc.title; text: sc.title; font.pixelSize: 16; font.weight: Font.DemiBold }
        LabelText { visible: !!sc.hint; width: parent.width; wrapMode: Text.Wrap; text: sc.hint; color: hub.dim; font.pixelSize: 12; lineHeight: 1.15 }
        Column { id: inner; width: parent.width; spacing: 10 }
    }
}
