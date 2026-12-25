// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls.Basic // 11.0: the Windows style ignores a custom background
import ".."
// 10.3: a long VC3 / VR3 text, wrapped
ScrollView {
    id: cb
    property alias text: area.text
    property alias readOnly: area.readOnly
    property alias placeholderText: area.placeholderText
    width: parent.width; height: 96
    clip: true
    TextArea {
        id: area
        wrapMode: TextEdit.WrapAnywhere
        selectByMouse: true
        font.family: "Consolas"; font.pixelSize: 13; leftPadding: 18; rightPadding: 18; topPadding: 14
        color: hub.ink
        placeholderTextColor: hub.dim
        background: Rectangle { radius: 16; color: hub.paper; border.width: area.activeFocus ? 2 : 0; border.color: hub.hue }
    }
}
