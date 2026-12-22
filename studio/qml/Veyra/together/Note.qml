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
    height: visible ? body.implicitHeight + 26 : 0
    implicitHeight: body.implicitHeight + 26
    radius: 18
    color: Qt.rgba(tone.r, tone.g, tone.b, hub.light ? 0.1 : 0.11)
    NavIcon { x: 15; y: 14; width: 19; height: 19; name: nt.kind === "good" ? "check" : nt.kind === "info" ? "info" : "warn"; color: nt.tone }
    Column {
        id: body
        anchors { left: parent.left; right: parent.right; verticalCenter: parent.verticalCenter; leftMargin: 46; rightMargin: 16 }
        spacing: 5
        LabelText { visible: !!nt.title; width: parent.width; wrapMode: Text.Wrap; font.weight: Font.DemiBold; text: nt.title; color: nt.text ? hub.ink : nt.kind === "good" ? nt.tone : hub.ink }
        LabelText { visible: !!nt.text; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 13; color: hub.sub; text: nt.text; lineHeight: 1.1 }
        Item { visible: act.visible; width: 1; height: 2 }
        Flow {
            id: act
            visible: nt.action !== ""
            width: parent.width; spacing: 8
            Btn { implicitHeight: 34; glyph: nt.actionGlyph; text: nt.action; onClicked: nt.acted() }
            Btn { visible: nt.other !== ""; implicitHeight: 34; flat: true; text: nt.other; onClicked: nt.declined() }
        }
    }
}
