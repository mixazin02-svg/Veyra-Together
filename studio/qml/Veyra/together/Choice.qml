// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
Row {
    id: ch
    property string label
    property var options: []
    property var current
    signal picked(var v)
    spacing: 6
    LabelText { text: ch.label; color: hub.dim; font.pixelSize: 13; width: 92; anchors.verticalCenter: parent.verticalCenter }
    Repeater {
        model: ch.options
        Btn { flat: modelData.v !== ch.current; text: modelData.t; implicitHeight: 32; onClicked: ch.picked(modelData.v) }
    }
}
