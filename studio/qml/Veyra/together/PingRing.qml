// SPDX-License-Identifier: GPL-3.0-only
// 14.0: the main number of a game, in a ring that is fuller the better the
// line is. Its colour is the same as the light of the stage.
import QtQuick
import ".."
Item {
    id: pr
    property real size: 136
    property var value // ms, undefined while it is not known
    property color tone: hub.mint
    property color ink: hub.ink
    property string note // under the number: the route
    readonly property bool known: typeof value === "number"
    // 0 ms is a full ring, 150 ms an empty one
    property real part: known ? Math.max(0.06, 1 - Math.min(150, value) / 150) : 0
    Behavior on part { enabled: hub.motion; NumberAnimation { duration: 700; easing.type: Easing.OutCubic } }
    width: size; height: size
    Canvas {
        id: arc
        anchors.fill: parent
        readonly property real p: pr.part
        readonly property color c: pr.tone
        onPChanged: requestPaint()
        onCChanged: requestPaint()
        onWidthChanged: requestPaint()
        onPaint: {
            const g = getContext("2d"), w = Math.max(5, width * 0.05), r = width / 2 - w
            g.reset()
            g.lineWidth = w; g.lineCap = "round"
            g.strokeStyle = Qt.rgba(c.r, c.g, c.b, 0.18)
            g.beginPath(); g.arc(width / 2, height / 2, r, 0, Math.PI * 2); g.stroke()
            if (p <= 0) return
            g.strokeStyle = c
            g.beginPath(); g.arc(width / 2, height / 2, r, -Math.PI / 2, -Math.PI / 2 + Math.PI * 2 * p); g.stroke()
        }
    }
    Column {
        anchors.centerIn: parent; spacing: -1
        Row {
            anchors.horizontalCenter: parent.horizontalCenter; spacing: 4
            RollText { id: n; text: pr.known ? String(Math.round(pr.value)) : "—"; size: pr.size * 0.27; color: pr.ink }
            LabelText { visible: pr.known; anchors.bottom: n.bottom; anchors.bottomMargin: pr.size * 0.055; text: hub.tr("мс"); font.pixelSize: 13; color: hub.dim }
        }
        LabelText { anchors.horizontalCenter: parent.horizontalCenter; text: pr.note; visible: text !== ""; font.pixelSize: 12; color: hub.dim }
    }
}
