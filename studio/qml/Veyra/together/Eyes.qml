// SPDX-License-Identifier: GPL-3.0-only
// 15.0.1: the eyes and the mouth of a face: of a person (Avatar.qml) and of the
// two drawings on the start page (DoorArt.qml). "size" is the size of the face;
// the point between the eyes is this item's own origin.
import QtQuick
import ".."
Item {
    id: eyes
    property real size: 40
    property color ink: "#15131f"
    property bool shut: false
    property bool happy: false
    property bool still: false // no blinking
    property real lid: 1 // 1 open, 0 shut
    readonly property real open: shut ? 0 : lid
    readonly property real ew: size * (0.10 + 0.055 * (1 - open))
    readonly property real eh: size * (0.035 + 0.175 * open)
    Repeater {
        model: 2
        Rectangle { width: eyes.ew; height: eyes.eh; radius: Math.min(width, height) / 2; color: eyes.ink; x: (index ? 1 : -1) * eyes.size * 0.13 - width / 2; y: -height / 2 }
    }
    Canvas {
        visible: eyes.happy && !eyes.shut && eyes.size >= 44
        width: eyes.size * 0.26; height: eyes.size * 0.16
        x: -width / 2; y: eyes.size * 0.145
        readonly property color ink: eyes.ink
        onInkChanged: requestPaint()
        onWidthChanged: requestPaint()
        onPaint: {
            const g = getContext("2d"); g.reset()
            g.beginPath(); g.moveTo(width * 0.08, height * 0.12); g.bezierCurveTo(width * 0.18, height * 1.12, width * 0.82, height * 1.12, width * 0.92, height * 0.12)
            g.closePath(); g.fillStyle = ink; g.fill()
        }
    }
    SequentialAnimation {
        id: blink
        NumberAnimation { target: eyes; property: "lid"; to: 0; duration: 70 }
        NumberAnimation { target: eyes; property: "lid"; to: 1; duration: 130; easing.type: Easing.OutQuad }
    }
    Timer { interval: 2600 + Math.random() * 4200; repeat: true; running: eyes.visible && eyes.size >= 44 && !eyes.shut && !eyes.still && hub.ambient; onTriggered: { interval = 2600 + Math.random() * 4200; blink.restart() } }
}
