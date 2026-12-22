// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
// 13.4: a sheet with a little light from above: a gradient, a hairline and a
// brighter upper edge; on the light theme a soft shadow (shadow.png)
import QtQuick
import ".."
Rectangle {
    id: card
    // the colour a card may carry: a session's state, a warning
    property color wash: "transparent"
    property real washed: 0
    radius: 22
    gradient: Gradient {
        GradientStop { position: 0; color: hub.paperTop }
        GradientStop { position: 1; color: hub.paper }
    }
    border.color: hub.light ? "#00ffffff" : hub.hair
    BorderImage {
        z: -1
        visible: hub.light && card.visible
        anchors.fill: parent; anchors.margins: -48
        border { left: 48; top: 48; right: 48; bottom: 48 }
        source: "shadow.png"
    }
    Rectangle {
        visible: card.washed > 0
        anchors.fill: parent; radius: card.radius
        gradient: Gradient {
            orientation: Gradient.Horizontal
            GradientStop { position: 0; color: Qt.rgba(card.wash.r, card.wash.g, card.wash.b, card.washed) }
            GradientStop { position: 1; color: Qt.rgba(card.wash.r, card.wash.g, card.wash.b, card.washed * 0.15) }
        }
    }
    Rectangle {
        visible: !hub.light
        x: card.radius; y: 1; width: Math.max(0, parent.width - card.radius * 2); height: 1
        gradient: Gradient {
            orientation: Gradient.Horizontal
            GradientStop { position: 0; color: "#00ffffff" }
            GradientStop { position: 0.3; color: "#16ffffff" }
            GradientStop { position: 1; color: "#00ffffff" }
        }
    }
}
