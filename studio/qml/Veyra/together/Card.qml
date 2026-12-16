// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
Rectangle {
    radius: 16
    color: hub.light ? "#ffffff" : "#181b1f"
    border.color: hub.line
}
