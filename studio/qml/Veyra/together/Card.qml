// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
// 11.5: white paper with a soft studio shadow (shadow.png, pads3d/make_shadow.py)
import QtQuick
import ".."
Rectangle {
    id: card
    radius: 22
    color: hub.paper
    border.color: hub.light ? "#00ffffff" : hub.hair
    BorderImage {
        z: -1
        visible: hub.light && card.visible
        anchors.fill: parent; anchors.margins: -48
        border { left: 48; top: 48; right: 48; bottom: 48 }
        source: "shadow.png"
    }
}
