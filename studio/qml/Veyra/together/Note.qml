// SPDX-License-Identifier: GPL-3.0-only
// 13.4: a remark with a colour: something works against the game, or is fine.
import QtQuick
import ".."
Rectangle {
    id: nt
    property string title
    property string text
    property string kind: "warn" // warn, bad, good, info
    property string action
    property string actionGlyph: "right"
    property string other // 14.1: a second, quieter answer
    signal acted()
    signal declined()
    readonly property color tone: kind === "good" ? hub.mintInk : kind === "bad" ? hub.badInk : kind === "info" ? hub.ink : hub.warnInk
    width: parent ? parent.width : 0
    height: visible ? body.implicitHeight + 34 : 0
    implicitHeight: body.implicitHeight + 34
    radius: 14
    color: kind === "info" ? hub.raised : Qt.rgba(tone.r, tone.g, tone.b, hub.light ? 0.11 : 0.15)
    NavIcon { x: 18; y: 17; width: 22; height: 22; name: nt.kind === "good" ? "check" : nt.kind === "info" ? "info" : "warn"; color: nt.tone }
    Column {
        id: body
        anchors { left: parent.left; right: parent.right; verticalCenter: parent.verticalCenter; leftMargin: 54; rightMargin: 20 }
        spacing: 5
        LabelText { visible: !!nt.title; width: parent.width; wrapMode: Text.Wrap; font.weight: Font.Bold; font.pixelSize: 16; lineHeight: 1.12; text: nt.title }
        LabelText { visible: !!nt.text; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 15; color: hub.sub; text: nt.text; lineHeight: 1.18 }
        Item { visible: act.visible; width: 1; height: 5 }
        Flow {
            id: act
            visible: nt.action !== ""
            width: parent.width; spacing: 8
            Btn { implicitHeight: 42; highlight: true; glyph: nt.actionGlyph; text: nt.action; onClicked: nt.acted() }
            Btn { visible: nt.other !== ""; implicitHeight: 42; flat: true; text: nt.other; onClicked: nt.declined() }
        }
    }
}
