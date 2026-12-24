// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls.Basic // 11.0: the Windows style ignores a custom background
import QtQuick.Layouts
import QtQuick.Window
import ".."
TextField {
    id: f
    implicitWidth: 160; implicitHeight: 54; height: implicitHeight
    font.family: hub.face; font.pixelSize: 16
    color: hub.ink
    placeholderTextColor: hub.light ? "#8b889b" : "#8a8899"
    selectionColor: hub.accent; selectedTextColor: hub.onAccent
    background: Rectangle {
        radius: height / 2; color: hub.light ? hub.raised : hub.well
        border.width: f.activeFocus ? 2 : 0; border.color: hub.ink
    }
    leftPadding: 24; rightPadding: 24
}
