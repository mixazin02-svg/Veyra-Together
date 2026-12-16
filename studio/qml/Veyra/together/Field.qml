// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls.Basic // 11.0: the Windows style ignores a custom background
import QtQuick.Layouts
import QtQuick.Window
import ".."
TextField {
    id: f
    width: parent.width; height: 36
    font.family: "Segoe UI"; font.pixelSize: 13
    color: hub.ink
    placeholderTextColor: hub.light ? "#9aa3ad" : "#5d656e"
    background: Rectangle { radius: 9; color: hub.light ? "#f1f3f6" : "#0f1113"; border.color: f.activeFocus ? hub.mint : hub.line }
    leftPadding: 10
}
