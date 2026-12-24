// SPDX-License-Identifier: GPL-3.0-only
// 14.0: the last minute of the game. The four numbers are the switch of the
// graph under them; pointing at the graph tells the value of that second.
// 16.0: the graph is the same wire, seen over a minute.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Card {
    id: lc
    property string shown: "fps"
    readonly property var all: [
        { k: "ping", t: hub.tr("Пинг"), v: hub.nowPing, u: hub.tr("мс"), d: 0, g: hub.grade(hub.nowPing, 45, 90), least: 20 },
        { k: "fps", t: hub.owning && !hub.ow.guestView ? hub.tr("Отправляем кадров") : hub.owning ? hub.tr("Друг видит кадров") : hub.tr("Кадры"), v: hub.nowFps, u: hub.tr("к/с"), d: 0, g: hub.grade(-(hub.nowFps || 0), -50, -28), least: 20 },
        { k: "rate", t: hub.tr("Скорость"), v: hub.nowRate, u: hub.tr("Мбит/с"), d: 1, g: "", least: 4 },
        { k: "loss", t: hub.tr("Потери сети"), v: hub.nowLoss, u: "%", d: 1, g: hub.grade(hub.nowLoss, 1.5, 5), least: 2 }
    ]
    function said(m) { return typeof m.v === "number" && isFinite(m.v) ? m.v.toFixed(m.d) : "—" }
    readonly property var one: all.find(m => m.k === shown)
    readonly property var points: hub.hist[shown] || []
    readonly property color tone: one.g === "bad" ? hub.badInk : one.g === "warn" ? "#ffb21a" : hub.wireB
    Layout.fillWidth: true
    Layout.preferredHeight: tabs.height + 210
    GridLayout {
        id: tabs
        x: 0; y: 16; width: parent.width
        columns: lc.width < 620 ? 2 : 4
        columnSpacing: 4; rowSpacing: 4
        Repeater {
            model: 4
            AbstractButton {
                id: tab
                readonly property var m: lc.all[index]
                readonly property bool on: m.k === lc.shown
                readonly property bool known: typeof m.v === "number" && isFinite(m.v)
                objectName: "live-" + m.k
                Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.preferredHeight: 84
                hoverEnabled: true
                Accessible.name: m.t + " " + lc.said(m) + " " + m.u
                onClicked: lc.shown = m.k
                background: Rectangle { radius: 20; color: tab.on ? hub.paper : tab.hovered ? hub.raised : "transparent"; border.width: tab.on ? 2.5 : tab.visualFocus ? 2 : 0; border.color: tab.visualFocus ? hub.mintInk : hub.edge; Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } } }
                contentItem: Item {
                    LabelText { x: 20; y: 13; width: parent.width - 28; text: tab.m.t; font.pixelSize: 14; color: hub.sub }
                    Row {
                        x: 20; y: 33; spacing: 7
                        RollText { id: big; size: 31; text: lc.said(tab.m); color: tab.m.g === "bad" ? hub.badInk : tab.m.g === "warn" ? hub.warnInk : hub.ink }
                        LabelText { visible: tab.known; anchors.bottom: big.bottom; anchors.bottomMargin: 6; text: tab.m.u; color: hub.dim; font.pixelSize: 14 }
                    }
                }
                HoverHandler { cursorShape: Qt.PointingHandCursor }
            }
        }
    }
    Item {
        id: field
        anchors { left: parent.left; right: parent.right; top: tabs.bottom; bottom: parent.bottom; leftMargin: 8; rightMargin: 14; topMargin: 20; bottomMargin: 26 }
        readonly property int n: lc.points.length
        // the second under the pointer, or -1
        readonly property int at: { if (!point.hovered || n < 2) return -1; const i = Math.round(n - 1 - (width - point.point.position.x) / step); return i < 0 || i >= n ? -1 : i }
        readonly property real step: width / 59
        readonly property var span: {
            const p = lc.points
            if (p.length < 2) return [0, 1]
            let lo = Math.min.apply(null, p), hi = Math.max.apply(null, p)
            if (hi - lo < lc.one.least) { const mid = (hi + lo) / 2; lo = Math.max(0, mid - lc.one.least / 2); hi = lo + lc.one.least }
            return [lo, hi]
        }
        function px(i) { return width - (n - 1 - i) * step }
        function py(v) { return height - 10 - (v - span[0]) / (span[1] - span[0]) * (height - 22) }
        HoverHandler { id: point }
        Canvas {
            id: line
            anchors.fill: parent
            readonly property var p: lc.points
            readonly property color c: lc.tone
            onPChanged: requestPaint()
            onCChanged: requestPaint()
            onWidthChanged: requestPaint()
            onHeightChanged: requestPaint()
            onPaint: {
                const g = getContext("2d"), n = p.length, f = field
                g.reset()
                g.strokeStyle = hub.hair; g.lineWidth = 1
                for (const k of [0.5, height / 2, height - 0.5]) { g.beginPath(); g.moveTo(0, k); g.lineTo(width, k); g.stroke() }
                if (n < 2 || width < 20) return
                const way = () => { g.beginPath(); g.moveTo(f.px(0), f.py(p[0])); for (let i = 1; i < n; i++) { const m = (f.px(i - 1) + f.px(i)) / 2; g.bezierCurveTo(m, f.py(p[i - 1]), m, f.py(p[i]), f.px(i), f.py(p[i])) } }
                g.lineCap = "round"; g.lineJoin = "round"
                way(); g.lineWidth = 13; g.strokeStyle = hub.wireEdge; g.stroke()
                way(); g.lineWidth = 8; g.strokeStyle = c; g.stroke()
                g.save(); g.translate(0, -1.6); way(); g.lineWidth = 1.6; g.strokeStyle = "rgba(255,255,255,0.5)"; g.stroke(); g.restore()
            }
        }
        Rectangle {
            readonly property int i: field.at >= 0 ? field.at : field.n - 1
            visible: field.n > 1
            width: 20; height: 20; radius: 10; color: hub.paper; border.width: 3; border.color: hub.edge
            x: (visible ? field.px(i) : 0) - 10; y: (visible ? field.py(lc.points[i]) : 0) - 10
        }
        Rectangle { visible: field.at >= 0; width: 1; height: parent.height; color: hub.dim; opacity: 0.5; x: field.at >= 0 ? field.px(field.at) : 0; z: -1 }
        Rectangle {
            visible: field.at >= 0
            width: tip.implicitWidth + 22; height: 34; radius: 17; color: hub.ink; y: -10
            x: field.at >= 0 ? Math.max(0, Math.min(field.width - width, field.px(field.at) - width / 2)) : 0
            LabelText { id: tip; anchors.centerIn: parent; color: hub.bg; font.pixelSize: 14; font.weight: Font.DemiBold; text: field.at < 0 ? "" : lc.points[field.at].toFixed(lc.one.d) + " " + lc.one.u + (field.at === field.n - 1 ? "" : " · " + (field.n - 1 - field.at) + hub.tr(" с назад")) }
        }
        LabelText { visible: field.n < 2; anchors.centerIn: parent; text: hub.tr("Собираю последнюю минуту…"); color: hub.dim; font.pixelSize: 15 }
    }
}
