// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: line icons of the side menu, drawn so they need nothing from Veyra
Canvas {
    id: icon
    property string name
    property color color: hub.ink
    implicitWidth: 20; implicitHeight: 20
    onNameChanged: requestPaint()
    onColorChanged: requestPaint()
    onPaint: {
        const c = getContext("2d")
        c.reset()
        c.scale(width / 20, height / 20)
        c.strokeStyle = color; c.fillStyle = color
        c.lineWidth = 1.6; c.lineCap = "round"; c.lineJoin = "round"
        function line(p) { c.beginPath(); c.moveTo(p[0], p[1]); for (let i = 2; i < p.length; i += 2) c.lineTo(p[i], p[i+1]); c.stroke() }
        function ring(x, y, r) { c.beginPath(); c.arc(x, y, r, 0, Math.PI * 2); c.stroke() }
        function box(x, y, w, h) { c.beginPath(); c.rect(x, y, w, h); c.stroke() }
        switch (name) {
        case "home":
            line([3, 9.5, 10, 3.5, 17, 9.5]); line([5, 8, 5, 17, 15, 17, 15, 8]); line([8.5, 17, 8.5, 12, 11.5, 12, 11.5, 17]); break
        case "play":
            box(2.5, 4, 15, 10); line([8.5, 6.8, 12.8, 9, 8.5, 11.2, 8.5, 6.8]); line([6, 17, 14, 17]); break
        case "friends":
            ring(7.5, 7, 2.8); c.beginPath(); c.arc(7.5, 17, 5, Math.PI, 0); c.stroke()
            ring(14, 6.5, 2.2); c.beginPath(); c.arc(14.5, 15, 3.8, Math.PI * 1.15, 0); c.stroke(); break
        case "devices":
            box(2.5, 3.5, 15, 9); line([7, 16.5, 13, 16.5]); line([10, 12.5, 10, 16.5]); break
        case "pad":
            c.beginPath(); c.moveTo(6, 6); c.lineTo(14, 6); c.bezierCurveTo(18, 6, 19, 15, 16.5, 15.5); c.bezierCurveTo(14.8, 15.8, 14, 12.5, 12.5, 12.5)
            c.lineTo(7.5, 12.5); c.bezierCurveTo(6, 12.5, 5.2, 15.8, 3.5, 15.5); c.bezierCurveTo(1, 15, 2, 6, 6, 6); c.stroke()
            line([5.5, 9.2, 8.5, 9.2]); line([7, 7.7, 7, 10.7]); ring(13.5, 9.2, 0.6); break
        case "video":
            box(2.5, 5, 11, 10); line([13.5, 8.5, 17.5, 6, 17.5, 14, 13.5, 11.5]); break
        case "net":
            ring(10, 4.5, 2); ring(4.5, 15, 2); ring(15.5, 15, 2); line([9, 6.3, 5.5, 13.2]); line([11, 6.3, 14.5, 13.2]); line([6.5, 15, 13.5, 15]); break
        case "diag":
            line([2, 10.5, 6, 10.5, 8, 5, 11.5, 16, 13.5, 10.5, 18, 10.5]); break
        case "settings":
            ring(10, 10, 2.6)
            for (let i = 0; i < 8; i++) {
                const a = i * Math.PI / 4
                line([10 + Math.cos(a) * 5.2, 10 + Math.sin(a) * 5.2, 10 + Math.cos(a) * 7.4, 10 + Math.sin(a) * 7.4])
            }
            ring(10, 10, 5.2); break
        case "reset": // 11.5: the 3D pad viewer
            c.beginPath(); c.arc(10, 10, 6, Math.PI * 0.75, Math.PI * 2.45); c.stroke()
            line([3.2, 4.8, 4.9, 8.4, 8.6, 7.2]); break
        case "spin":
            c.beginPath(); c.ellipse(2.5, 6.5, 15, 7); c.stroke()
            line([13.5, 13.4, 15.5, 13.6, 14.2, 15.6]); ring(10, 10, 1.2); break
        case "expand":
            line([3, 7.5, 3, 3, 7.5, 3]); line([12.5, 3, 17, 3, 17, 7.5]); line([17, 12.5, 17, 17, 12.5, 17]); line([7.5, 17, 3, 17, 3, 12.5]); break
        case "shrink":
            line([7.5, 3, 7.5, 7.5, 3, 7.5]); line([12.5, 3, 12.5, 7.5, 17, 7.5]); line([17, 12.5, 12.5, 12.5, 12.5, 17]); line([3, 12.5, 7.5, 12.5, 7.5, 17]); break
        case "cube":
            line([10, 2.5, 17, 6.3, 17, 13.7, 10, 17.5, 3, 13.7, 3, 6.3, 10, 2.5]); line([3, 6.3, 10, 10.1, 17, 6.3]); line([10, 10.1, 10, 17.5]); break
        case "down":
            line([6, 8, 10, 12, 14, 8]); break
        case "check":
            line([5, 10.5, 8.5, 14, 15, 6.5]); break
        case "mouse":
            c.beginPath(); c.moveTo(6, 7); c.arc(10, 7, 4, Math.PI, 0); c.lineTo(14, 13); c.arc(10, 13, 4, 0, Math.PI); c.closePath(); c.stroke(); line([10, 4.5, 10, 7.5]); break
        case "updates":
            c.beginPath(); c.arc(10, 10, 6.5, -Math.PI * 0.3, Math.PI * 1.45); c.stroke()
            line([12.5, 2.8, 15.5, 4.8, 13, 7.3]); line([10, 7, 10, 13]); line([7.8, 11, 10, 13.2, 12.2, 11]); break
        }
    }
}
