// SPDX-License-Identifier: GPL-3.0-only
// 15.0: the start page is one friend: the one who calls, or the one you played
// with last. 16.0: friends are sockets on the right edge, the wire goes to the
// chosen one; a press on another socket moves the plug there. In the net: the
// plug sits in; away: it stands off. The light on the wire shows whose game it is.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Item {
    id: fs
    property real tall: 480
    property string picked: ""
    readonly property var list: (hub.fr.list || []).filter(f => !f.blocked)
    function call(f) { return f ? (hub.fr.status || {})[f.id] || "" : "" }
    readonly property string caller: { for (const f of list) if (call(f)) return f.id; return "" }
    readonly property var one: list.find(f => f.id === picked) || list.find(f => f.id === caller) || list[0] || ({ id: "", name: "" })
    readonly property int at: Math.max(0, list.findIndex(f => f.id === one.id))
    readonly property string st: call(one)
    readonly property string who: one.id
    readonly property bool here: !!hub.friendHere(one)
    // the side you were on the last time is the likely one now
    readonly property bool visits: { const h = one.history || []; return h.length > 0 && h[h.length - 1].role === "guest" }
    onCallerChanged: if (caller) picked = "" // a call comes first by itself
    onWhoChanged: { if (who !== picked) moved.restart(); if (hub.motion) { change.restart(); replug.restart() } }
    Timer { id: moved; interval: 500 } // a call has just taken the place: this click was meant for the friend before
    function step(n) { if (list.length > 1) picked = list[(at + n + list.length) % list.length].id }
    Binding { target: hub; property: "lookingAt"; value: fs.one.name }
    Binding { target: hub; property: "visiting"; value: fs.visits }
    Layout.fillWidth: true
    Layout.preferredHeight: Math.max(362, Math.min(760, tall))
    readonly property bool wide: width >= 640
    readonly property bool low: height < 440 // a small window: everything a little closer
    readonly property real edge: Math.max(0, (hub.width - width) / 2) // up to the sides of the window
    // the column of sockets: the chosen one is large, the last one is empty: for a new friend
    readonly property real big: Math.max(84, Math.min(128, height * 0.2))
    readonly property real small: Math.round(big * 0.56)
    readonly property real pitch: small + 40
    readonly property int room: Math.max(1, Math.floor((height - 24 - big - 24) / pitch))
    readonly property int shown: Math.min(list.length, room)
    readonly property int first: Math.max(0, Math.min(at - Math.floor((shown - 1) / 2), list.length - shown))
    readonly property real top0: Math.max(4, (height - (big + 24 + shown * pitch)) * 0.42)
    readonly property real axis: width - Math.max(big / 2 + (wide ? 34 : 4), 54)
    function spot(i) { return top0 + (i - first) * pitch + (i > at ? big + 24 - pitch : 0) }
    activeFocusOnTab: false
    Cable {
        id: wire
        x: -fs.edge; width: hub.width; height: fs.height + 24
        thick: Math.max(15, Math.min(25, fs.height * 0.043))
        readonly property real w: ex / 0.855 // the shape is drawn from the socket, the window may be wider
        readonly property real h: fs.height
        readonly property real ex: fs.edge + fs.axis - fs.big / 2 + 7
        property real ey: fs.spot(fs.at) + fs.big / 2
        Behavior on ey { enabled: hub.motion; NumberAnimation { duration: 460; easing.type: Easing.InOutCubic } }
        readonly property real up: Math.max(0.22, Math.min(1, (0.62 * h - ey) / (0.34 * h))) * 0.7
        // the loop takes the room under the buttons
        readonly property real loop: Math.min(0.72 * h, Math.max(0.56 * h, middle.y + middle.height + thick))
        function down(k) { return loop + (k - 0.56) / 0.44 * (h - loop) }
        way: [-50, down(0.80), 0.14 * w, down(1.02), 0.29 * w, down(1.0), 0.35 * w, down(0.78), 0.395 * w, down(0.565), 0.255 * w, down(0.545), 0.275 * w, down(0.75),
            0.30 * w, down(1.0), 0.56 * w, down(0.98), 0.62 * w, 0.62 * h, (0.62 + 0.06 * up) * w, (0.62 - 0.36 * up) * h, ex - 0.13 * w, ey, ex, ey]
        kind: hub.kinOf(fs.one.name).kind
        a: hub.wireA; b: hub.wireB
        Behavior on b { enabled: hub.motion; ColorAnimation { duration: 380 } }
        property real away: fs.here || fs.st || show.hovered || join.hovered ? 0 : 1
        Behavior on away { enabled: hub.motion; NumberAnimation { duration: 220; easing.type: Easing.InOutCubic } }
        property real pulled: 0
        out: Math.max(away, pulled)
        SequentialAnimation {
            id: replug
            NumberAnimation { target: wire; property: "pulled"; to: 1; duration: 130; easing.type: Easing.OutCubic }
            PauseAnimation { duration: 300 }
            NumberAnimation { target: wire; property: "pulled"; to: 0; duration: 200; easing.type: Easing.InCubic }
        }
        flow: join.hovered || !show.hovered && fs.st === "host" ? -1 : show.hovered || fs.st === "want" ? 1 : 0
    }
    Repeater {
        model: fs.list.length
        AbstractButton {
            id: other
            objectName: "stagePick"
            readonly property var f: fs.list[index] || ({ id: "", name: "" })
            readonly property bool on: index === fs.at
            readonly property bool fits: index >= fs.first && index < fs.first + fs.shown
            width: fs.big; height: fs.big
            transformOrigin: Item.Top
            x: fs.axis - width / 2; y: fs.spot(index)
            scale: (on ? 1 : hovered && hub.motion ? 1.08 : 1) * (on ? fs.big : fs.small) / fs.big
            opacity: fits ? 1 : 0
            visible: opacity > 0.01
            enabled: fits
            Behavior on y { enabled: hub.motion; NumberAnimation { duration: 460; easing.type: Easing.InOutCubic } }
            Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 380; easing.type: Easing.OutBack; easing.overshoot: 1.1 } }
            Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 260 } }
            hoverEnabled: true
            Accessible.name: f.name
            onClicked: fs.picked = f.id
            Keys.onUpPressed: fs.step(-1)
            Keys.onDownPressed: fs.step(1)
            background: Rectangle { visible: other.visualFocus; anchors.fill: parent; anchors.margins: -9; radius: 34; color: "transparent"; border.width: other.on ? 2 : 4; border.color: hub.mintInk }
            contentItem: Item {
                Socket {
                    anchors.centerIn: parent; size: fs.big; name: other.f.name
                    ring: fs.call(other.f) !== ""; asleep: !ring && !hub.friendHere(other.f)
                    dot: hub.friendDot(other.f)
                }
            }
            HoverHandler { enabled: !other.on; cursorShape: Qt.PointingHandCursor }
        }
    }
    // the names stand still while the sockets grow
    Repeater {
        model: fs.list.length
        LabelText {
            readonly property var f: fs.list[index] || ({ name: "" })
            visible: index !== fs.at && index >= fs.first && index < fs.first + fs.shown
            width: Math.min(134, 2 * (fs.width + fs.edge - fs.axis) - 12); x: fs.axis - width / 2; y: fs.spot(index) + fs.small + 7
            horizontalAlignment: Text.AlignHCenter; text: f.name; font.pixelSize: 14; font.weight: Font.DemiBold; color: fs.call(f) ? hub.ink : hub.sub
        }
    }
    AbstractButton {
        id: plus
        objectName: "stageAdd"
        width: fs.small; height: fs.small
        x: fs.axis - width / 2; y: fs.spot(fs.first + fs.shown)
        hoverEnabled: true
        Accessible.name: hub.tr("Добавить друга")
        onClicked: hub.go("friends")
        background: Canvas {
            // a place with nothing in it yet
            readonly property var watch: [hub.edge, plus.hovered, plus.visualFocus, width]
            onWatchChanged: requestPaint()
            onPaint: {
                const g = getContext("2d"), s = width; g.reset(); g.lineWidth = 3; g.lineCap = "round"; g.strokeStyle = plus.visualFocus ? hub.mintInk : hub.edge
                g.beginPath(); g.arc(s / 2, s / 2, s / 2 - 2, 0, Math.PI * 2); g.fillStyle = plus.hovered ? hub.ink : hub.bg; g.fill()
                if (plus.hovered) g.stroke(); else for (let i = 0; i < 10; i++) { g.beginPath(); g.arc(s / 2, s / 2, s / 2 - 2, i * Math.PI / 5, i * Math.PI / 5 + 0.36); g.stroke() }
            }
        }
        contentItem: Item { NavIcon { anchors.centerIn: parent; width: fs.small * 0.42; height: width; name: "plus"; color: plus.hovered ? hub.bg : hub.ink } }
        HoverHandler { cursorShape: Qt.PointingHandCursor }
    }
    LabelText {
        width: Math.min(134, 2 * (fs.width + fs.edge - fs.axis) - 12); x: fs.axis - width / 2; y: plus.y + fs.small + 7; horizontalAlignment: Text.AlignHCenter
        text: fs.list.length > fs.shown ? hub.tr("ещё ") + (fs.list.length - fs.shown) : hub.tr("добавить"); font.pixelSize: 14; font.weight: Font.Medium; color: hub.dim
    }
    Column {
        id: middle
        readonly property real room: fs.axis - fs.big / 2 - (fs.wide ? 96 : 70) // the name may be longer than the buttons
        width: fs.wide ? fs.width * 0.60 : fs.axis - fs.big / 2 - 124
        y: Math.max(0, (fs.height * 0.55 - height) * 0.6)
        spacing: 0
        transform: Translate { id: lift }
        ParallelAnimation {
            id: change
            NumberAnimation { target: middle; property: "opacity"; from: 0; to: 1; duration: 300; easing.type: Easing.OutCubic }
            NumberAnimation { target: lift; property: "x"; from: -26; to: 0; duration: 420; easing.type: Easing.OutCubic }
        }
        Row {
            spacing: 16
            LabelText {
                id: called
                width: Math.min(probe.advanceWidth * scaleTo + 4, middle.room - (fs.one.fav ? 44 : 0)); height: Math.ceil(font.pixelSize * 1.22)
                verticalAlignment: Text.AlignVCenter
                readonly property real most: Math.max(40, Math.min(92, fs.height * 0.155))
                readonly property real scaleTo: Math.max(30 / 40, Math.min(most / 40, (middle.room - 44) / Math.max(1, probe.advanceWidth)))
                TextMetrics { id: probe; font.family: hub.display; font.weight: Font.DemiBold; font.pixelSize: 40; font.letterSpacing: -1; text: fs.one.name }
                text: fs.one.name; font.pixelSize: Math.floor(40 * scaleTo); font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -1 * scaleTo
            }
            NavIcon { visible: !!fs.one.fav; name: "starred"; width: 26; height: 26; color: hub.warnInk; anchors.verticalCenter: parent.verticalCenter }
        }
        LabelText {
            width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2; lineHeight: 1.05
            font.pixelSize: fs.low || !fs.wide ? 21 : 32; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.8
            color: fs.st ? hub.ink : fs.one.old ? hub.warnInk : hub.dim
            text: fs.st === "host" ? hub.tr("зовёт играть") : fs.st === "want" ? hub.tr("хочет поиграть") : fs.one.old ? hub.tr("старая версия") + (fs.one.ver ? " · " + fs.one.ver : "") : hub.friendSeen(fs.one)
        }
        Item { width: 1; height: fs.low ? 18 : 30 }
        GridLayout {
            width: Math.min(parent.width, 520)
            columns: middle.width < 420 ? 1 : 2; columnSpacing: 12; rowSpacing: 10
            Btn {
                id: show
                objectName: "stageShow"; Layout.fillWidth: true; Layout.preferredWidth: 1
                visible: fs.st !== "host"
                glyph: "cast"; text: hub.tr("Позвать"); caption: hub.tr("играем у меня")
                live: fs.st === "want"; highlight: !fs.visits
                onClicked: if (!moved.running) hub.friendShow(fs.who)
            }
            Btn {
                id: join
                objectName: "stageJoin"; Layout.fillWidth: true; Layout.preferredWidth: 1
                visible: fs.st !== "want"
                glyph: "pad"; text: hub.tr("Подключиться"); caption: hub.tr("играем у друга")
                live: fs.st === "host"; highlight: fs.visits
                onClicked: if (!moved.running) hub.friendJoin(fs.who)
            }
            Btn { visible: fs.st !== ""; Layout.fillWidth: true; Layout.preferredWidth: 1; caption: hub.tr("скрыть приглашение"); glyph: "clock"; text: hub.tr("Позже"); onClicked: hub.frCall({ op: "friend-hide", id: fs.who }) }
        }
    }
}
