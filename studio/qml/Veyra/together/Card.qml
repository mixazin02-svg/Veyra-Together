// SPDX-License-Identifier: GPL-3.0-only
// 13.4: a sheet. 15.0: glass over the light of the window; the light theme has
// a soft shadow (shadow.png).
import QtQuick
import ".."
Rectangle {
    id: card
    // the colour a card may carry: a friend who calls, a warning
    property color wash: "transparent"
    property real washed: 0
    radius: 30
    color: hub.paper
    BorderImage {
        z: -1
        visible: hub.light && card.visible && card.color.a > 0.6
        opacity: 0.35
        anchors.fill: parent; anchors.margins: -48
        border { left: 48; top: 48; right: 48; bottom: 48 }
        source: "shadow.png"
    }
    Rectangle { visible: card.washed > 0; anchors.fill: parent; radius: card.radius; color: Qt.rgba(card.wash.r, card.wash.g, card.wash.b, card.washed) }
}
