// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
Column {
    property string label
    property string value
    property color tint: hub.ink
    spacing: 3
    LabelText { text: parent.label; color: hub.dim; font.pixelSize: 12 }
    LabelText { text: parent.value; color: parent.tint; font.pixelSize: 15; font.weight: Font.DemiBold }
}
