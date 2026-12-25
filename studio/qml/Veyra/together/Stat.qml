// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
Column {
    id: st
    property string label
    property string value
    property color tint: hub.ink
    // 11.2: grade colours a number: "good", "warn" or "bad" (hub.grade)
    property string grade: ""
    // 11.2: reveal shows a code one character at a time (the check number)
    property bool reveal: false
    spacing: 4
    // in a group (StatGroup.qml) every number has the same width and long texts are cut
    property real cell: 0
    onCellChanged: if (cell > 0) width = cell
    // A value "12.5 мс" counts from the old number to the new one; anything
    // that is not a single number ("—", "123 456", "720p60") is shown as is.
    readonly property var parts: {
        const m = /^(-?\d+(?:[.,](\d+))?)(\D*)$/.exec(value)
        return m ? { n: parseFloat(m[1].replace(",", ".")), d: m[2] ? m[2].length : 0, rest: m[3] } : null
    }
    property real shown: 0
    property int chars: 0
    property bool primed: false
    Behavior on shown { enabled: hub.rolling && st.visible && st.primed; NumberAnimation { duration: 420; easing.type: Easing.OutCubic } }
    NumberAnimation { id: typing; target: st; property: "chars"; from: 0; to: st.value.length; duration: 75 * st.value.length }
    onPartsChanged: if (parts) shown = parts.n
    onValueChanged: if (reveal && primed && hub.motion) typing.restart(); else chars = value.length
    Component.onCompleted: { if (parts) shown = parts.n; chars = value.length; primed = true }
    LabelText { width: st.cell > 0 ? st.cell : implicitWidth; text: st.label; color: hub.dim; font.pixelSize: 13 }
    LabelText {
        width: st.cell > 0 ? st.cell : implicitWidth
        text: st.reveal ? st.value.slice(0, st.chars) : st.parts ? hub.dec(st.shown, st.parts.d) + st.parts.rest : st.value
        color: st.grade === "good" ? hub.fine : st.grade === "warn" ? hub.warnInk : st.grade === "bad" ? hub.badInk : st.tint
        font.pixelSize: 18; font.weight: Font.DemiBold
        font.family: st.reveal ? "Consolas" : hub.face
        Behavior on color { enabled: hub.motion; ColorAnimation { duration: 300 } }
    }
}
