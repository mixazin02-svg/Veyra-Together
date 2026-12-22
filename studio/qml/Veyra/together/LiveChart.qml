// SPDX-License-Identifier: GPL-3.0-only
// 14.0: the last minute of the game. The four numbers are the switch of the
// graph under them; pointing at the graph tells the value of that second.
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
    readonly property color tone: one.g === "bad" ? hub.badInk : one.g === "warn" ? hub.warnInk : hub.mintInk
    Layout.fillWidth: true
    Layout.preferredHeight: tabs.height + 150
    GridLayout {
        id: tabs
        x: 12; y: 12; width: parent.width - 24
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
                Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.preferredHeight: 74
                hoverEnabled: true
                Accessible.name: m.t + " " + lc.said(m) + " " + m.u
                onClicked: lc.shown = m.k
                background: Rectangle { radius: 16; color: tab.on ? hub.raised : tab.hovered ? Qt.rgba(hub.raised.r, hub.raised.g, hub.raised.b, 0.5) : "transparent"; border.width: tab.visualFocus ? 2 : 0; border.color: hub.mintInk; Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } } }
                contentItem: Item {
                    LabelText { x: 14; y: 11; width: parent.width - 22; text: tab.m.t; font.pixelSize: 12; color: hub.dim }
                    Row {
                        x: 14; y: 29; spacing: 5
                        RollText { id: big; size: 26; text: lc.said(tab.m); color: tab.m.g === "bad" ? hub.badInk : tab.m.g === "warn" ? hub.warnInk : hub.ink }
                        LabelText { visible: tab.known; anchors.bottom: big.bottom; anchors.bottomMargin: 5; text: tab.m.u; color: hub.dim; font.pixelSize: 13 }
                    }
                }
                HoverHandler { cursorShape: Qt.PointingHandCursor }
            }
        }
    }
    Item {
        id: field
        anchors { left: parent.left; right: parent.right; top: tabs.bottom; bottom: parent.bottom; leftMargin: 22; rightMargin: 22; topMargin: 16; bottomMargin: 18 }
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
        function py(v) { return height - 4 - (v - span[0]) / (span[1] - span[0]) * (height - 12) }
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
                way(); g.lineTo(f.px(n - 1), height); g.lineTo(f.px(0), height); g.closePath()
                const a = g.createLinearGradient(0, 0, 0, height)
                a.addColorStop(0, Qt.rgba(c.r, c.g, c.b, 0.22)); a.addColorStop(1, Qt.rgba(c.r, c.g, c.b, 0))
                g.fillStyle = a; g.fill()
                // a wide faint stroke under the line makes it glow
                g.lineCap = "round"; g.lineJoin = "round"
                way(); g.lineWidth = 7; g.strokeStyle = Qt.rgba(c.r, c.g, c.b, 0.16); g.stroke()
                way(); g.lineWidth = 2.2; g.strokeStyle = c; g.stroke()
            }
        }
        Rectangle {
            readonly property int i: field.at >= 0 ? field.at : field.n - 1
            visible: field.n > 1
            width: 11; height: 11; radius: 5.5; color: lc.tone; border.width: 2.5; border.color: hub.paper
            x: (visible ? field.px(i) : 0) - 5.5; y: (visible ? field.py(lc.points[i]) : 0) - 5.5
        }
        Rectangle { visible: field.at >= 0; width: 1; height: parent.height; color: hub.dim; opacity: 0.5; x: field.at >= 0 ? field.px(field.at) : 0; z: -1 }
        Rectangle {
            visible: field.at >= 0
            width: tip.implicitWidth + 22; height: 28; radius: 14; color: hub.ink; y: -8
            x: field.at >= 0 ? Math.max(0, Math.min(field.width - width, field.px(field.at) - width / 2)) : 0
            LabelText { id: tip; anchors.centerIn: parent; color: hub.bg; font.pixelSize: 12; font.weight: Font.DemiBold; text: field.at < 0 ? "" : lc.points[field.at].toFixed(lc.one.d) + " " + lc.one.u + (field.at === field.n - 1 ? "" : " · " + (field.n - 1 - field.at) + hub.tr(" с назад")) }
        }
        LabelText { visible: field.n < 2; anchors.centerIn: parent; text: hub.tr("Собираю последнюю минуту…"); color: hub.dim; font.pixelSize: 13 }
    }
}
