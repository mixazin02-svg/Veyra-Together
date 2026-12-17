// SPDX-License-Identifier: GPL-3.0-only
// 11.2: part of the Together shell (together/Shell.qml); "hub" is the shell.
// An arc that turns while something is on its way (connecting, starting the
// video). The arc is painted once; the turning is a RotationAnimator, so the
// render thread moves it without repainting.
import QtQuick
import ".."
Item {
    id: sp
    property color color: hub.mintInk
    property bool on: false
    property real size: 14
    width: on ? size : 0; height: size
    visible: on
    Canvas {
        id: arc
        anchors.fill: parent
        property color c: sp.color
        onCChanged: requestPaint()
        onWidthChanged: requestPaint()
        onPaint: {
            const g = getContext("2d")
            g.reset()
            if (width <= 0) return
            g.lineWidth = Math.max(1.6, width / 8)
            g.lineCap = "round"
            g.strokeStyle = Qt.rgba(c.r, c.g, c.b, 0.22)
            g.beginPath(); g.arc(width / 2, height / 2, width / 2 - g.lineWidth, 0, Math.PI * 2); g.stroke()
            g.strokeStyle = c
            g.beginPath(); g.arc(width / 2, height / 2, width / 2 - g.lineWidth, -Math.PI / 2, Math.PI * 0.35); g.stroke()
        }
        RotationAnimator on rotation {
            from: 0; to: 360; duration: 850
            loops: Animation.Infinite
            running: sp.visible && hub.ambient
        }
    }
}
