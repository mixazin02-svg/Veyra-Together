// SPDX-License-Identifier: GPL-3.0-only
// 16.0: a person is a socket the wire goes to: a colour and a kind of connector
// of their own, both from the name, so a friend looks the same on every screen.
// Coloured while the friend is here, an empty outline while away.
import QtQuick
import ".."
Item {
    id: so
    property string name
    property real size: 40
    property bool quiet: false // blocked
    property bool asleep: false // not here now
    property bool unknown: false // somebody, not known yet
    property color dot: "transparent" // the lamp at the edge: here, calling
    property bool ring: false // pulses while something waits for this person
    property color edge: hub.edge
    property color back: hub.bg // what is behind: an empty socket shows it
    readonly property var kin: hub.kinOf(unknown ? "" : name)
    property int kind: kin.kind
    property color tone: kin.b
    readonly property bool grey: quiet || asleep
    implicitWidth: size; implicitHeight: size
    width: size; height: size
    Repeater {
        model: so.ring ? 2 : 0
        Rectangle {
            id: wave
            property real grow: hub.motion ? 1 : 1.16
            anchors.centerIn: parent; width: so.size * grow; height: width; radius: so.kind === 0 || so.kind === 2 || so.kind === 3 ? width / 2 : width * 0.3
            color: "transparent"; border.width: Math.max(2, so.size * 0.05); border.color: so.tone; opacity: hub.motion ? 0 : 0.6
            SequentialAnimation {
                running: so.ring && hub.ambient && so.visible; loops: Animation.Infinite
                PauseAnimation { duration: index * 900 }
                ParallelAnimation {
                    NumberAnimation { target: wave; property: "grow"; from: 1; to: 1.55; duration: 1800; easing.type: Easing.OutCubic }
                    NumberAnimation { target: wave; property: "opacity"; from: 1; to: 0; duration: 1800; easing.type: Easing.OutQuad }
                }
                PauseAnimation { duration: (1 - index) * 900 }
            }
        }
    }
    Canvas {
        anchors.fill: parent
        readonly property var watch: [so.kind, so.tone, so.grey, so.quiet, so.edge, so.back, so.unknown, so.kin, width]
        onWatchChanged: requestPaint()
        onPaint: {
            const g = getContext("2d"), s = width
            g.reset()
            if (s < 8) return
            const w = Math.max(1.8, s * 0.045), R = s / 2 - w / 2, k = so.kind, round = k === 0 || k === 2 || k === 3
            const e = so.edge, soft = Qt.rgba(e.r, e.g, e.b, so.quiet ? 0.3 : 0.5)
            g.translate(s / 2, s / 2)
            const box = (x, y, bw, bh, r) => { g.beginPath(); g.roundedRect(x * R, y * R, bw * R, bh * R, r * R, r * R) }
            const disc = (x, y, r) => { g.beginPath(); g.arc(x * R, y * R, r * R, 0, Math.PI * 2) }
            const plate = () => { if (round) disc(0, 0, 1); else box(-1, -1, 2, 2, 0.56) }
            plate(); g.fillStyle = so.grey ? so.back : so.tone; g.fill()
            if (!so.grey) { // the same light as on the wire
                g.save(); g.clip(); g.lineCap = "round"; g.lineWidth = Math.max(1.5, s * 0.05); g.strokeStyle = "rgba(255,255,255,0.5)"
                g.beginPath()
                if (round) g.arc(0, 0, R * 0.8, Math.PI * 1.08, Math.PI * 1.42)
                else { g.moveTo(-0.78 * R, -0.3 * R); g.lineTo(-0.78 * R, -0.44 * R); g.quadraticCurveTo(-0.78 * R, -0.78 * R, -0.44 * R, -0.78 * R); g.lineTo(-0.1 * R, -0.78 * R) }
                g.stroke(); g.restore()
            }
            const dark = so.grey ? soft : "#14131a", bright = so.grey ? so.back : so.kin.a
            g.fillStyle = dark
            if (k === 0) { // two round pins
                disc(0, 0, 0.6); g.fill(); g.fillStyle = bright; for (const y of [-0.27, 0.27]) { disc(0, y, 0.13); g.fill() }
            } else if (k === 1) { // a flat one with a tongue
                box(-0.68, -0.27, 1.36, 0.54, 0.27); g.fill(); g.fillStyle = bright; box(-0.44, -0.065, 0.88, 0.13, 0.065); g.fill()
            } else if (k === 2) { // a jack
                disc(0, 0, 0.58); g.fill(); g.lineWidth = 0.14 * R; g.strokeStyle = bright; disc(0, 0, 0.33); g.stroke()
            } else if (k === 3) { // five pins on an arc
                disc(0, 0, 0.64); g.fill(); g.fillStyle = bright
                for (let i = 0; i < 5; i++) { const an = Math.PI * (1 + i / 4); disc(0.4 * Math.cos(an), 0.4 * Math.sin(an) + 0.06, 0.085); g.fill() }
                box(-0.11, 0.42, 0.22, 0.24, 0.05); g.fill()
            } else if (k === 4) { // a trapezium
                g.beginPath(); g.moveTo(-0.66 * R, -0.28 * R); g.lineTo(0.66 * R, -0.28 * R); g.lineTo(0.66 * R, 0.02 * R); g.lineTo(0.44 * R, 0.28 * R); g.lineTo(-0.44 * R, 0.28 * R); g.lineTo(-0.66 * R, 0.02 * R); g.closePath()
                g.lineJoin = "round"; g.lineWidth = 0.1 * R; g.strokeStyle = dark; if (!so.grey) g.stroke(); g.fill()
                g.fillStyle = bright; box(-0.4, -0.12, 0.8, 0.13, 0.04); g.fill()
            } else if (k === 5) { // the network one, with contacts
                box(-0.54, -0.52, 1.08, 0.82, 0.08); g.fill(); box(-0.26, 0.24, 0.52, 0.26, 0.06); g.fill()
                g.fillStyle = bright; for (let i = 0; i < 5; i++) { box(-0.4 + i * 0.18, -0.4, 0.08, 0.3, 0.03); g.fill() }
            } else { // the old gamepad port: nine pins
                box(-0.72, -0.34, 1.44, 0.68, 0.24); g.fill(); g.fillStyle = bright
                for (let i = 0; i < 5; i++) { disc(-0.44 + i * 0.22, -0.12, 0.075); g.fill() }
                for (let i = 0; i < 4; i++) { disc(-0.33 + i * 0.22, 0.13, 0.075); g.fill() }
            }
            plate(); g.lineWidth = w; g.strokeStyle = so.grey ? soft : e; g.stroke()
        }
    }
    Rectangle {
        visible: so.dot.a > 0
        width: Math.max(11, Math.min(24, so.size * 0.26)); height: width; radius: width / 2
        x: so.size - width * 0.86; y: -width * 0.1
        color: so.dot; border.color: so.edge; border.width: Math.max(1.8, width * 0.13)
    }
}
