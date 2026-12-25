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
        // 13.4: every icon of the shell is drawn here; the names of Veyra's own
        // icons, which the buttons used before, lead to the same drawings
        switch (({ gamepad: "pad", music: "sound", monitor: "devices" })[name] || name) {
        case "home":
            line([3, 9.5, 10, 3.5, 17, 9.5]); line([5, 8, 5, 17, 15, 17, 15, 8]); line([8.5, 17, 8.5, 12, 11.5, 12, 11.5, 17]); break
        case "play":
            box(2.5, 4, 15, 10); line([8.5, 6.8, 12.8, 9, 8.5, 11.2, 8.5, 6.8]); line([6, 17, 14, 17]); break
        case "friends":
            ring(7.5, 7, 2.8); c.beginPath(); c.arc(7.5, 17, 5, Math.PI, 0); c.stroke()
            ring(14, 6.5, 2.2); c.beginPath(); c.arc(14.5, 15, 3.8, Math.PI * 1.15, 0); c.stroke(); break
        case "person":
            ring(10, 6.8, 3.2); c.beginPath(); c.arc(10, 18, 6.2, Math.PI * 1.02, -Math.PI * 0.02); c.stroke(); break
        case "bell": // 14.2
            c.beginPath(); c.moveTo(4, 14.2); c.bezierCurveTo(6.2, 12.4, 5, 3.6, 10, 3.6); c.bezierCurveTo(15, 3.6, 13.8, 12.4, 16, 14.2); c.closePath(); c.stroke()
            c.beginPath(); c.arc(10, 14.6, 2, Math.PI * 0.12, Math.PI * 0.88); c.stroke(); break
        case "devices":
            box(2.5, 3.5, 15, 9); line([7, 16.5, 13, 16.5]); line([10, 12.5, 10, 16.5]); break
        case "pad":
            c.beginPath(); c.moveTo(6.2, 5); c.lineTo(13.8, 5); c.bezierCurveTo(16.6, 5, 17.4, 7, 18, 10.4); c.bezierCurveTo(18.6, 13.8, 18.2, 15.6, 16.6, 15.8); c.bezierCurveTo(14.8, 16, 14.2, 12.8, 12.6, 12.8)
            c.lineTo(7.4, 12.8); c.bezierCurveTo(5.8, 12.8, 5.2, 16, 3.4, 15.8); c.bezierCurveTo(1.8, 15.6, 1.4, 13.8, 2, 10.4); c.bezierCurveTo(2.6, 7, 3.4, 5, 6.2, 5); c.closePath(); c.stroke()
            line([5.4, 8.9, 8.6, 8.9]); line([7, 7.3, 7, 10.5])
            for (const p of [[12.2, 9.8], [14.2, 8]]) { c.beginPath(); c.arc(p[0], p[1], 0.95, 0, Math.PI * 2); c.fill() } break
        case "phone": // 17.0: "Позвать": a handset
            c.beginPath(); c.moveTo(6.6, 3); c.lineTo(8.1, 6.5); c.lineTo(6.3, 8.1); c.bezierCurveTo(7.4, 10.4, 9.6, 12.6, 11.9, 13.7); c.lineTo(13.5, 11.9); c.lineTo(17, 13.4)
            c.bezierCurveTo(17.3, 15.6, 16.1, 17, 14.2, 17); c.bezierCurveTo(8.2, 16.6, 3.4, 11.8, 3, 5.8); c.bezierCurveTo(3, 3.9, 4.4, 2.7, 6.6, 3); c.closePath(); c.stroke(); break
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
        case "start":
            c.beginPath(); c.moveTo(6.5, 4.6); c.lineTo(15.2, 10); c.lineTo(6.5, 15.4); c.closePath(); c.fill(); c.stroke(); break
        case "cast":
            line([3, 7, 3, 4.5, 17, 4.5, 17, 15.5, 12, 15.5])
            for (let i = 0; i < 2; i++) { c.beginPath(); c.arc(3, 15.5, 3.4 + i * 3.4, -Math.PI / 2, 0); c.stroke() }
            c.beginPath(); c.arc(3.4, 15.1, 1.1, 0, Math.PI * 2); c.fill(); break
        case "x":
            line([5.2, 5.2, 14.8, 14.8]); line([14.8, 5.2, 5.2, 14.8]); break
        case "right":
            line([4, 10, 16, 10]); line([11, 5, 16, 10, 11, 15]); break
        case "left":
            line([16, 10, 4, 10]); line([9, 5, 4, 10, 9, 15]); break
        case "chevron":
            line([8, 5.5, 12.5, 10, 8, 14.5]); break
        case "back": // 15.0
            line([12, 5.5, 7.5, 10, 12, 14.5]); break
        case "plus":
            line([10, 4.5, 10, 15.5]); line([4.5, 10, 15.5, 10]); break
        case "copy":
            c.beginPath(); c.roundedRect(7, 7, 9.5, 9.5, 2.4, 2.4); c.stroke(); line([12.8, 4, 5.8, 4, 4, 5.8, 4, 12.8]); break
        case "sound": case "mute":
            line([3.4, 8, 6, 8, 9.6, 4.8, 9.6, 15.2, 6, 12, 3.4, 12, 3.4, 8])
            if (name === "mute") { line([12.8, 8, 16.8, 12]); line([16.8, 8, 12.8, 12]); break }
            c.beginPath(); c.arc(9.6, 10, 3.6, -0.8, 0.8); c.stroke(); c.beginPath(); c.arc(9.6, 10, 6.8, -0.8, 0.8); c.stroke(); break
        case "sliders":
            line([3, 6, 9, 6]); line([14, 6, 17, 6]); ring(11.5, 6, 2.2); line([3, 14, 6, 14]); line([11, 14, 17, 14]); ring(8.5, 14, 2.2); break
        case "layers":
            line([10, 3, 17, 7, 10, 11, 3, 7, 10, 3]); line([3.4, 10.6, 10, 14.4, 16.6, 10.6]); line([3.4, 13.8, 10, 17.6, 16.6, 13.8]); break
        case "info":
            ring(10, 10, 7); line([10, 9.4, 10, 13.6]); c.beginPath(); c.arc(10, 6.6, 1, 0, Math.PI * 2); c.fill(); break
        case "folder":
            line([2.8, 15.5, 2.8, 4.8, 8, 4.8, 9.8, 7, 17.2, 7, 17.2, 15.5, 2.8, 15.5]); break
        case "warn":
            line([10, 3.4, 17.4, 16, 2.6, 16, 10, 3.4]); line([10, 8.2, 10, 11.8]); c.beginPath(); c.arc(10, 13.8, 0.9, 0, Math.PI * 2); c.fill(); break
        case "star": case "starred": {
            c.beginPath()
            for (let i = 0; i < 10; i++) {
                const r = i % 2 ? 3.2 : 7.4, a = -Math.PI / 2 + i * Math.PI / 5
                i ? c.lineTo(10 + r * Math.cos(a), 10.6 + r * Math.sin(a)) : c.moveTo(10 + r * Math.cos(a), 10.6 + r * Math.sin(a))
            }
            c.closePath(); if (name === "starred") c.fill(); c.stroke(); break
        }
        case "more":
            for (const x of [4.5, 10, 15.5]) { c.beginPath(); c.arc(x, 10, 1.5, 0, Math.PI * 2); c.fill() } break
        case "report":
            line([5, 2.8, 12, 2.8, 15.5, 6.3, 15.5, 17.2, 5, 17.2, 5, 2.8]); line([8, 9, 12.5, 9]); line([8, 12.6, 12.5, 12.6]); break
        case "clock":
            ring(10, 10, 7); line([10, 5.8, 10, 10, 13, 12]); break
        case "shield":
            c.beginPath(); c.moveTo(10, 2.6); c.lineTo(16.4, 5); c.lineTo(16.4, 9.6); c.bezierCurveTo(16.4, 13.6, 13.6, 16.2, 10, 17.6); c.bezierCurveTo(6.4, 16.2, 3.6, 13.6, 3.6, 9.6); c.lineTo(3.6, 5); c.closePath(); c.stroke()
            line([7, 10, 9.2, 12.2, 13, 7.8]); break
        case "block":
            ring(10, 10, 7); line([5.2, 5.2, 14.8, 14.8]); break
        case "trash":
            line([3.6, 5.6, 16.4, 5.6]); line([7.6, 5.2, 7.6, 3.2, 12.4, 3.2, 12.4, 5.2]); line([5.2, 6, 6, 16.8, 14, 16.8, 14.8, 6]); break
        case "keys":
            c.beginPath(); c.roundedRect(2.2, 5, 15.6, 10, 2.4, 2.4); c.stroke()
            for (const x of [5.4, 8.5, 11.5, 14.6]) { c.beginPath(); c.arc(x, 8.4, 0.8, 0, Math.PI * 2); c.fill() } line([7, 12, 13, 12]); break
        case "link":
            c.beginPath(); c.arc(6.6, 10, 3.6, Math.PI * 0.35, Math.PI * 1.65); c.stroke(); c.beginPath(); c.arc(13.4, 10, 3.6, Math.PI * 1.35, Math.PI * 0.65); c.stroke(); line([7.4, 10, 12.6, 10]); break
        case "swap":
            line([4, 7, 15.5, 7]); line([12.5, 4, 15.5, 7, 12.5, 10]); line([16, 13, 4.5, 13]); line([7.5, 10, 4.5, 13, 7.5, 16]); break
        }
    }
}
