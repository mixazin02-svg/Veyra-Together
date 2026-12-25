// SPDX-License-Identifier: GPL-3.0-only
// 16.0: the wire: one thick cable that runs through the whole program, from you
// to the friend. Its two ends carry the two colours, light runs along it when
// something goes over the line, the plug stands off while nobody is there.
import QtQuick
import ".."
Item {
    id: cb
    // the way in this item's pixels: x, y of the start, then a curve after a
    // curve (two handles and the end); or "dots", a list of ready points
    property var way: []
    property var dots: null
    property real thick: 24
    property color a: hub.violet
    property color b: "#ff4d2e"
    property color edge: hub.wireEdge
    property color pin: hub.light ? edge : "#d9d6cd" // the bare metal of the plug
    property real p: 1 // how much of it is drawn
    property real over: 0.5 // from here on it lies over what was drawn before: a loop
    property bool plug: true
    property int kind: 0 // which plug (Socket.qml)
    property bool twin: false // a plug at the start too, always in its socket
    property real out: 0 // 0 the plug sits in the socket at the end of the way, 1 it stands off
    property int flow: 0 // the light: 1 along, -1 back, 2 both ways
    property real pace: 420 // pixels a second
    property bool shaded: true
    readonly property real u: thick / 24
    readonly property real body: plug ? 62 * u : 0
    readonly property real tip: plug ? 28 * u : 0
    // colours that meet halfway through a clean one, not through grey
    readonly property bool plain: hub.trouble === true || hub.wrong === true // amber and red stay what they are
    readonly property color a1: { if (plain) return a; const d = Math.abs(a.hslHue - b.hslHue); return Math.min(d, 1 - d) < 0.05 && a.hslSaturation > 0.1 ? Qt.hsla((a.hslHue + 0.9) % 1, a.hslSaturation, a.hslLightness, 1) : a }
    readonly property color mid: {
        let h = b.hslHue - a1.hslHue
        if (h > 0.5) h -= 1; else if (h < -0.5) h += 1
        const m = (a1.hslHue + h / 2 + 1) % 1, acid = m > 0.19 && m < 0.42 // green in full strength shouts
        return Qt.hsla(m, acid ? 0.68 : Math.max(a1.hslSaturation, b.hslSaturation), acid ? 0.47 : (a1.hslLightness + b.hslLightness) / 2, 1)
    }
    // the way as points with the length up to each
    readonly property var line: {
        const l = []
        let n = 0
        const add = (x, y) => { if (l.length) n += Math.hypot(x - l[l.length - 1][0], y - l[l.length - 1][1]); l.push([x, y, n]) }
        if (dots) { for (const d of dots) add(d[0], d[1]); return l }
        const w = way.slice(), e = w.length
        if (e < 8) return l
        // the plug takes its place at the end of the way
        const back = body + out * (tip + 12 * u), an = Math.atan2(w[e - 1] - w[e - 3], w[e - 2] - w[e - 4])
        for (const i of [e - 4, e - 2]) { w[i] -= Math.cos(an) * back; w[i + 1] -= Math.sin(an) * back }
        if (twin) { const b0 = Math.atan2(w[3] - w[1], w[2] - w[0]); for (const i of [0, 2]) { w[i] += Math.cos(b0) * 62 * u; w[i + 1] += Math.sin(b0) * 62 * u } }
        add(w[0], w[1])
        for (let i = 2; i + 5 < e; i += 6) {
            const x0 = w[i - 2], y0 = w[i - 1]
            for (let k = 1; k <= 30; k++) {
                const t = k / 30, s = 1 - t, q0 = s * s * s, q1 = 3 * s * s * t, q2 = 3 * s * t * t, q3 = t * t * t
                add(q0 * x0 + q1 * w[i] + q2 * w[i + 2] + q3 * w[i + 4], q0 * y0 + q1 * w[i + 1] + q2 * w[i + 3] + q3 * w[i + 5])
            }
        }
        return l
    }
    readonly property real total: line.length ? line[line.length - 1][2] : 0
    // the point at a part of the way
    function at(t) {
        const l = line, n = l.length
        if (n < 2) return Qt.point(0, 0)
        const d = Math.max(0, Math.min(1, t)) * total
        let lo = 0, hi = n - 1
        while (hi - lo > 1) { const m = (lo + hi) >> 1; if (l[m][2] <= d) lo = m; else hi = m }
        const k = l[hi][2] > l[lo][2] ? (d - l[lo][2]) / (l[hi][2] - l[lo][2]) : 0
        return Qt.point(l[lo][0] + (l[hi][0] - l[lo][0]) * k, l[lo][1] + (l[hi][1] - l[lo][1]) * k)
    }
    Canvas {
        id: ink
        // the cable may start outside: the canvas only covers this item
        anchors.fill: parent
        readonly property var watch: [cb.line, cb.p, cb.a1, cb.b, cb.edge, cb.pin, cb.thick, cb.kind, cb.plug, cb.twin, cb.shaded, width, height]
        onWatchChanged: requestPaint()
        onPaint: {
            const g = getContext("2d"), l = cb.line, u = cb.u, end = cb.total * cb.p
            g.reset()
            if (l.length < 2 || cb.p <= 0) return
            let last = 1
            while (last < l.length - 1 && l[last][2] < end) last++
            const tail = cb.at(cb.p)
            const half = Math.min(last - 1, Math.round(l.length * cb.over))
            const run = (from, to, w, c) => { g.beginPath(); g.moveTo(l[from][0], l[from][1]); for (let i = from + 1; i < to; i++) g.lineTo(l[i][0], l[i][1]); if (to === last) g.lineTo(tail.x, tail.y); g.lineWidth = w; g.strokeStyle = c; g.stroke() }
            const stroke = (w, c) => run(0, last, w, c)
            g.lineCap = "round"; g.lineJoin = "round"
            if (cb.shaded) { g.save(); g.translate(0, 13 * u); stroke(cb.thick + 5 * u, hub.light ? "rgba(20,19,26,0.11)" : "rgba(0,0,0,0.34)"); g.restore() }
            const z = l[l.length - 1], f = g.createLinearGradient(l[0][0], l[0][1], z[0], z[1])
            f.addColorStop(0, cb.a1); f.addColorStop(0.5, cb.mid); f.addColorStop(1, cb.b)
            const an = Math.atan2(tail.y - l[Math.max(0, last - 2)][1], tail.x - l[Math.max(0, last - 2)][0])
            const rr = (x, y, w, h, r) => { g.beginPath(); g.roundedRect(x * u, y * u, w * u, h * u, r * u, r * u); g.fill() }
            run(0, half + 1, cb.thick + 7 * u, cb.edge); run(0, half + 1, cb.thick, f)
            g.lineCap = "butt"; run(half, last, cb.thick + 7 * u, cb.edge); g.lineCap = "round"
            const an0 = Math.atan2(l[0][1] - l[1][1], l[0][0] - l[1][0])
            const under = (x, y, turn, pins) => {
                g.save(); g.translate(x, y); g.rotate(turn)
                g.fillStyle = cb.pin
                const k = cb.kind
                if (!pins) { /* they are in the socket */ }
                else if (k === 0) { rr(58, -20, 32, 10, 4); rr(58, 10, 32, 10, 4) }
                else if (k === 1) rr(58, -9, 28, 18, 7)
                else if (k === 2) { rr(58, -8, 24, 16, 3); rr(80, -5, 12, 10, 5) }
                else if (k === 3) rr(58, -18, 26, 36, 5)
                else if (k === 4) rr(58, -14, 26, 28, 3)
                else if (k === 5) { rr(58, -14, 30, 28, 3); rr(64, 11, 14, 8, 2) }
                else rr(58, -21, 24, 42, 5)
                g.fillStyle = cb.edge; rr(-15, -28, 78, 56, 17)
                g.restore()
            }
            const cover = (x, y, turn, c) => {
                g.save(); g.translate(x, y); g.rotate(turn)
                g.fillStyle = c; rr(-11, -24, 70, 48, 13)
                g.fillStyle = "rgba(255,255,255,0.42)"
                for (let i = 0; i < 3; i++) rr(8 + i * 14, -12, 5.5, 24, 2.7)
                g.restore()
            }
            if (cb.plug && cb.p > 0.02) under(tail.x, tail.y, an, true)
            if (cb.twin) { under(l[0][0], l[0][1], an0, false); run(0, Math.min(4, last), cb.thick, f) }
            run(half, last, cb.thick, f)
            g.save(); g.translate(-2.5 * u, -5 * u); stroke(4 * u, "rgba(255,255,255,0.5)"); g.restore()
            if (cb.plug && cb.p > 0.02) cover(tail.x, tail.y, an, cb.b)
            if (cb.twin) cover(l[0][0], l[0][1], an0, cb.a1)
        }
    }
    // the light: a few drops, moved along the way; the cable itself is not painted again
    readonly property real cycle: Math.max(600, total / pace * 1000)
    readonly property int many: Math.max(2, Math.min(7, Math.round(total / 190)))
    Repeater {
        model: cb.flow && cb.p >= 1 && hub.ambient ? cb.many : 0 // 16.3: none during a game, they would stand still
        Rectangle {
            id: drop
            readonly property bool turn: cb.flow < 0 || cb.flow === 2 && index % 2 === 1
            property real t: index / cb.many
            readonly property point at: cb.at(turn ? 1 - t : t)
            width: cb.thick * 0.42; height: width; radius: width / 2; color: "#ffffff"
            x: at.x - width / 2; y: at.y - height / 2
            opacity: Math.min(1, 14 * t, 14 * (1 - t))
            SequentialAnimation on t {
                running: cb.visible && cb.flow !== 0 && hub.ambient; loops: Animation.Infinite
                NumberAnimation { from: index / cb.many; to: 1; duration: cb.cycle * (1 - index / cb.many) }
                NumberAnimation { from: 0; to: index / cb.many; duration: cb.cycle * index / cb.many }
            }
        }
    }
}
