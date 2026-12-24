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
    readonly property color tone: kind === "good" ? hub.mintInk : kind === "bad" ? hub.badInk : kind === "info" ? hub.violetInk : hub.warnInk
    width: parent ? parent.width : 0
    height: visible ? body.implicitHeight + 36 : 0
    implicitHeight: body.implicitHeight + 36
    radius: 22
    color: Qt.tint(hub.bg, Qt.rgba(tone.r, tone.g, tone.b, hub.light ? 0.12 : 0.14))
    border.width: 2.5; border.color: tone
    NavIcon { x: 20; y: 18; width: 22; height: 22; name: nt.kind === "good" ? "check" : nt.kind === "info" ? "info" : "warn"; color: nt.tone }
    Column {
        id: body
        anchors { left: parent.left; right: parent.right; verticalCenter: parent.verticalCenter; leftMargin: 56; rightMargin: 22 }
        spacing: 5
        LabelText { visible: !!nt.title; width: parent.width; wrapMode: Text.Wrap; font.weight: Font.DemiBold; font.pixelSize: 16; lineHeight: 1.1; text: nt.title; color: nt.text ? hub.ink : nt.kind === "good" ? nt.tone : hub.ink }
        LabelText { visible: !!nt.text; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 15; color: hub.sub; text: nt.text; lineHeight: 1.15 }
        Item { visible: act.visible; width: 1; height: 5 }
        Flow {
            id: act
            visible: nt.action !== ""
            width: parent.width; spacing: 8
            Btn { implicitHeight: 40; glyph: nt.actionGlyph; text: nt.action; onClicked: nt.acted() }
            Btn { visible: nt.other !== ""; implicitHeight: 40; flat: true; text: nt.other; onClicked: nt.declined() }
        }
    }
}
