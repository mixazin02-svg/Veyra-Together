// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls.Basic // 11.0: the Windows style ignores a custom background
import QtQuick.Layouts
import QtQuick.Window
import ".."
TextField {
    id: f
    width: parent.width; height: 40
    font.family: hub.face; font.pixelSize: 13
    color: hub.ink
    placeholderTextColor: hub.light ? "#9aa3ad" : "#5d656e"
    selectionColor: hub.accent; selectedTextColor: hub.onAccent
    background: Rectangle {
        radius: 12; color: hub.well
        border.width: f.activeFocus ? 1.5 : 1; border.color: f.activeFocus ? hub.mint : hub.light ? "transparent" : hub.hair
        Behavior on border.color { enabled: hub.motion; ColorAnimation { duration: 140 } }
    }
    leftPadding: 14; rightPadding: 14
}
