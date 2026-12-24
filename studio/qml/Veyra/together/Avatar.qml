// SPDX-License-Identifier: GPL-3.0-only
// 15.0: a person is a face, not a letter: a shape, a colour and eyes of their
// own, all from the name, so a friend looks the same on every screen. The eyes
// tell what the dot used to: open while the friend is here, closed while away.
import QtQuick
import ".."
Item {
    id: av
    property string name
    property real size: 40
    property bool quiet: false // blocked: no colour
    property bool asleep: false // not here now
    property bool happy: false // a mouth: calls, plays, is glad
    property real look: 0 // where the eyes turn: -1 left, 1 right
    property color dot: "transparent" // a small mark at the edge: here, calling
    property bool ring: false // pulses while something waits for this person
    property color pulseTone: kin.b
    property bool unknown: false // somebody, not known yet
    property bool still: false // no blinking
    readonly property var kin: hub.kinOf(unknown ? "" : name)
    implicitWidth: size; implicitHeight: size
    width: size; height: size
    Repeater {
        model: av.ring ? 2 : 0
        Rectangle {
            id: pulse
            anchors.centerIn: parent; width: av.size * 1.02; height: width; radius: width / 2
            color: Qt.rgba(av.pulseTone.r, av.pulseTone.g, av.pulseTone.b, 0.34); opacity: hub.motion ? 0 : 0.5; scale: hub.motion ? 1 : 1.16
            SequentialAnimation {
                running: av.ring && hub.ambient && av.visible; loops: Animation.Infinite
                PauseAnimation { duration: index * 950 }
                ParallelAnimation {
                    NumberAnimation { target: pulse; property: "scale"; from: 1; to: 1.62; duration: 1900; easing.type: Easing.OutCubic }
                    NumberAnimation { target: pulse; property: "opacity"; from: 0.95; to: 0; duration: 1900; easing.type: Easing.OutQuad }
                }
                PauseAnimation { duration: (1 - index) * 950 }
            }
        }
    }
    Canvas {
        id: body
        anchors.fill: parent
        readonly property string who: av.name + av.unknown + av.quiet + hub.light
        onWhoChanged: requestPaint()
        onWidthChanged: requestPaint()
        onPaint: {
            const g = getContext("2d"), s = width, c = s / 2
            g.reset()
            if (s < 4) return
            // one closed line: a circle whose edge waves n times
            const k = av.kin, R = c / (1 + k.wave) - 0.5, box = k.lobes === 0 && k.wave > 0
            g.beginPath()
            for (let i = 0; i <= 120; i += 1) {
                const t = i / 120 * Math.PI * 2 + k.turn
                let r = R * (1 + k.wave * Math.cos(k.lobes * (t - k.turn)))
                // a soft square
                if (box) { const q = Math.pow(Math.pow(Math.abs(Math.cos(t - k.turn)), 4) + Math.pow(Math.abs(Math.sin(t - k.turn)), 4), -0.25); r = R * Math.min(q, 1.24) * 0.96 }
                const x = c + r * Math.cos(t), y = c + r * Math.sin(t)
                i ? g.lineTo(x, y) : g.moveTo(x, y)
            }
            g.closePath()
            const grey = av.quiet || av.unknown, a = grey ? (hub.light ? "#c9ccd6" : "#6d7280") : k.a, b = grey ? (hub.light ? "#a4a8b6" : "#454955") : k.b
            const f = g.createLinearGradient(s * 0.3, 0, s * 0.7, s); f.addColorStop(0, a); f.addColorStop(1, b)
            g.fillStyle = f; g.fill()
            g.save(); g.clip()
            const h = g.createRadialGradient(s * 0.32, s * 0.2, 0, s * 0.32, s * 0.2, s * 0.62); h.addColorStop(0, "rgba(255,255,255,0.55)"); h.addColorStop(1, "rgba(255,255,255,0)")
            g.fillStyle = h; g.fillRect(0, 0, s, s)
            const d = g.createRadialGradient(s * 0.5, s * 0.32, s * 0.36, s * 0.5, s * 0.32, s * 0.86); d.addColorStop(0, "rgba(10,8,30,0)"); d.addColorStop(1, "rgba(10,8,30,0.30)")
            g.fillStyle = d; g.fillRect(0, 0, s, s); g.restore()
        }
    }
    // the eyes: two bars; closed they lie down
    Item {
        id: eyes
        property real lid: 1 // 1 open, 0 shut
        readonly property real open: av.asleep || av.quiet ? 0 : lid
        readonly property real ew: av.size * (0.10 + 0.055 * (1 - open))
        readonly property real eh: av.size * (0.035 + 0.175 * open)
        x: av.size * (0.5 + 0.075 * av.look); y: av.size * (av.asleep ? 0.5 : 0.455)
        Behavior on x { enabled: hub.motion; NumberAnimation { duration: 420; easing.type: Easing.OutBack } }
        Repeater {
            model: 2
            Rectangle { width: eyes.ew; height: eyes.eh; radius: Math.min(width, height) / 2; color: "#15131f"; x: (index ? 1 : -1) * av.size * 0.13 - width / 2; y: -height / 2 }
        }
        SequentialAnimation {
            id: blink
            NumberAnimation { target: eyes; property: "lid"; to: 0; duration: 70 }
            NumberAnimation { target: eyes; property: "lid"; to: 1; duration: 130; easing.type: Easing.OutQuad }
        }
        Timer { interval: 2600 + Math.random() * 4200; repeat: true; running: av.visible && av.size >= 44 && !av.asleep && !av.still && hub.ambient; onTriggered: { interval = 2600 + Math.random() * 4200; blink.restart() } }
    }
    Canvas {
        id: mouth
        visible: av.happy && !av.asleep && !av.quiet && av.size >= 44
        width: av.size * 0.26; height: av.size * 0.16
        x: eyes.x - width / 2; y: av.size * 0.6
        onWidthChanged: requestPaint()
        onPaint: {
            const g = getContext("2d"); g.reset()
            g.beginPath(); g.moveTo(width * 0.08, height * 0.12); g.bezierCurveTo(width * 0.18, height * 1.12, width * 0.82, height * 1.12, width * 0.92, height * 0.12)
            g.closePath(); g.fillStyle = "#15131f"; g.fill()
        }
    }
    Rectangle {
        visible: av.dot.a > 0
        anchors { right: parent.right; bottom: parent.bottom; margins: av.size > 80 ? av.size * 0.03 : -1 }
        width: Math.max(11, Math.min(24, av.size * 0.25)); height: width; radius: width / 2
        color: av.dot; border.color: hub.bg; border.width: av.size > 80 ? 4 : 2.5
    }
}
