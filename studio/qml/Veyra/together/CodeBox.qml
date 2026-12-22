// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls.Basic // 11.0: the Windows style ignores a custom background
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 10.3: a long VC3 / VR3 text, wrapped, with copy
ScrollView {
    id: cb
    property alias text: area.text
    property alias readOnly: area.readOnly
    property alias placeholderText: area.placeholderText
    property bool copied: false
    function copyAll() { area.selectAll(); area.copy(); area.deselect(); copied = true }
    width: parent.width; height: 82
    clip: true
    TextArea {
        id: area
        wrapMode: TextEdit.WrapAnywhere
        selectByMouse: true
        font.family: "Consolas"; font.pixelSize: 12; leftPadding: 14; rightPadding: 14; topPadding: 11
        color: hub.ink
        placeholderTextColor: hub.light ? "#9aa3ad" : "#5d656e"
        background: Rectangle { radius: 14; color: hub.well; border.width: area.activeFocus ? 1.5 : 1; border.color: area.activeFocus ? hub.mintInk : hub.light ? "transparent" : hub.hair }
        onTextChanged: cb.copied = false
    }
}
