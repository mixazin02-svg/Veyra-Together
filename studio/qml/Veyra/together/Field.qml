// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls.Basic // 11.0: the Windows style ignores a custom background
import ".."
TextField {
    id: f
    implicitWidth: 160; implicitHeight: 54; height: implicitHeight
    font.family: hub.face; font.pixelSize: 16; font.weight: Font.DemiBold
    color: hub.ink
    placeholderTextColor: hub.dim
    selectionColor: hub.accent; selectedTextColor: hub.onAccent
    background: Rectangle {
        radius: 16; color: hub.paper
        border.width: f.activeFocus ? 2 : 0; border.color: hub.hue
    }
    leftPadding: 20; rightPadding: 20
}
