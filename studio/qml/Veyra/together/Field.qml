// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls.Basic // 11.0: the Windows style ignores a custom background
import QtQuick.Layouts
import QtQuick.Window
import ".."
TextField {
    id: f
    implicitWidth: 160; implicitHeight: 44; height: implicitHeight
    font.family: hub.face; font.pixelSize: 14
    color: hub.ink
    placeholderTextColor: hub.light ? "#9aa3ad" : "#5d656e"
    selectionColor: hub.accent; selectedTextColor: hub.onAccent
    background: Rectangle {
        radius: 16; color: hub.well
        border.width: f.activeFocus ? 2 : 0; border.color: hub.sub
    }
    leftPadding: 18; rightPadding: 18
}
