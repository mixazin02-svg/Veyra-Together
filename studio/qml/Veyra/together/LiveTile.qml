// SPDX-License-Identifier: GPL-3.0-only
// 13.4: one live number of the session, large, with its last minute below.
import QtQuick
import QtQuick.Layouts
import ".."
Card {
    id: lt
    property string label
    property string glyph
    property var value // a number, or undefined while it is not known
    property string unit
    property int digits: 0
    property string grade: "" // hub.grade
    property var points: []
    property real least: 1
    readonly property bool known: typeof value === "number" && isFinite(value)
    readonly property color tone: grade === "warn" ? hub.warnInk : grade === "bad" ? hub.badInk : hub.mintInk
    property real shown: 0
    property bool seen: false // the first value is shown at once, the next ones count up to it
    onShownChanged: seen = true
    Behavior on shown { enabled: hub.motion && lt.seen; NumberAnimation { duration: 420; easing.type: Easing.OutCubic } }
    onValueChanged: if (typeof value === "number") shown = value
    Component.onCompleted: if (known) shown = value
    Layout.fillWidth: true
    Layout.preferredWidth: 1
    Layout.preferredHeight: 118
    radius: 20
    Spark { anchors { left: parent.left; right: parent.right; bottom: parent.bottom; leftMargin: 14; rightMargin: 14; bottomMargin: 12 } height: 34; points: lt.points; color: lt.tone; least: lt.least }
    Row {
        x: 16; y: 14; spacing: 7
        NavIcon { width: 15; height: 15; name: lt.glyph; color: hub.dim; anchors.verticalCenter: parent.verticalCenter }
        LabelText { text: lt.label; color: hub.dim; font.pixelSize: 12; font.weight: Font.Medium }
    }
    Row {
        x: 16; y: 33; spacing: 5
        LabelText { id: big; text: lt.known ? lt.shown.toFixed(lt.digits) : "—"; font.pixelSize: 27; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.5; color: lt.grade === "warn" || lt.grade === "bad" ? lt.tone : hub.ink }
        LabelText { visible: lt.known; text: lt.unit; color: hub.dim; font.pixelSize: 13; anchors.baseline: big.baseline }
    }
}
