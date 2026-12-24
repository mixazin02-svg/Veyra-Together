// SPDX-License-Identifier: GPL-3.0-only
// 15.0: the start page is one friend: the one who calls, or the one you played
// with last. The face is large in the middle, the window takes its colour, the
// others stand smaller on both sides; a press brings one of them here.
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
    // the side you were on the last time is the likely one now
    readonly property bool visits: { const h = one.history || []; return h.length > 0 && h[h.length - 1].role === "guest" }
    onCallerChanged: if (caller) picked = "" // a call comes to the middle by itself
    onWhoChanged: { if (who !== picked) moved.restart(); if (hub.motion) change.restart() }
    Timer { id: moved; interval: 500 } // a call has just taken the middle: this click was meant for the friend before
    function step(n) { if (list.length > 1) picked = list[(at + n + list.length) % list.length].id }
    Binding { target: hub; property: "lookingAt"; value: fs.one.name }
    Binding { target: hub; property: "visiting"; value: fs.visits }
    Layout.fillWidth: true
    Layout.preferredHeight: Math.max(362, Math.min(660, tall))
    readonly property bool low: height < 440 // a small window: everything a little closer
    readonly property real big: Math.min(230, height * 0.37, width * 0.42)
    readonly property bool wide: width >= 640
    readonly property int gap: low ? 14 : 26
    Keys.onLeftPressed: step(-1)
    Keys.onRightPressed: step(1)
    Item {
        id: shelf
        width: parent.width; height: fs.big
        y: Math.max(8, (fs.height - height - middle.height - fs.gap) * 0.46)
        Repeater {
            model: fs.list.length
            AbstractButton {
                id: other
                objectName: "stagePick"
                readonly property var f: fs.list[index] || ({ id: "", name: "" })
                readonly property bool on: index === fs.at
                readonly property int d0: { const n = fs.list.length, half = Math.floor((n - 1) / 2); return ((index - fs.at + half + n) % n) - half }
                property int d: 0 // how far from the middle, and on which side
                property bool leap: false // from one end of the row to the other: not across the stage
                onD0Changed: { leap = Math.abs(d0 - d) > 1; d = d0 }
                Component.onCompleted: d = d0
                readonly property int far: Math.abs(d)
                readonly property real size: far === 0 ? fs.big : far === 1 ? fs.big * 0.46 : fs.big * 0.33
                readonly property bool fits: far <= 2 && x > -10 && x + width < shelf.width + 10
                width: fs.big; height: fs.big
                x: shelf.width / 2 - width / 2 + (d < 0 ? -1 : 1) * (far === 0 ? 0 : far === 1 ? fs.big * 0.5 + (fs.wide ? 128 : 58) : fs.big * 0.5 + 250)
                scale: size / fs.big
                opacity: !fits ? 0 : far === 0 ? 1 : far === 1 ? (hovered ? 1 : 0.86) : (hovered ? 1 : 0.55)
                visible: opacity > 0.01
                enabled: fits
                z: -far
                Behavior on x { enabled: hub.motion && !other.leap; NumberAnimation { duration: 520; easing.type: Easing.OutCubic } }
                Behavior on scale { enabled: hub.motion && !other.leap; NumberAnimation { duration: 520; easing.type: Easing.OutBack; easing.overshoot: 1.1 } }
                Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 260 } }
                hoverEnabled: true
                Accessible.name: f.name
                onClicked: fs.picked = f.id
                Keys.onLeftPressed: fs.step(-1)
                Keys.onRightPressed: fs.step(1)
                background: Rectangle { visible: other.visualFocus; anchors.fill: parent; anchors.margins: -10; radius: width / 2; color: "transparent"; border.width: other.on ? 2 : 5; border.color: hub.mintInk }
                contentItem: Item {
                    Avatar {
                        anchors.centerIn: parent; size: fs.big; name: other.f.name
                        ring: fs.call(other.f) !== ""; happy: ring; asleep: !ring && !hub.friendHere(other.f)
                        dot: hub.friendDot(other.f)
                        look: !other.on ? (other.d > 0 ? -0.9 : 0.9) : !fs.wide ? 0 : join.hovered ? 0.9 : show.hovered ? -0.9 : 0
                    }
                }
                LabelText {
                    visible: !other.on; width: parent.width * 1.5; anchors.horizontalCenter: parent.horizontalCenter; y: parent.height + 22
                    horizontalAlignment: Text.AlignHCenter; text: other.f.name; font.pixelSize: fs.big > 0 ? Math.round(15 / Math.max(0.3, other.size / fs.big)) : 15; font.weight: Font.DemiBold; color: hub.sub
                }
                HoverHandler { enabled: !other.on; cursorShape: Qt.PointingHandCursor }
            }
        }
    }
    Column {
        id: middle
        width: parent.width; y: shelf.y + shelf.height + fs.gap
        spacing: 0
        transform: Translate { id: lift }
        ParallelAnimation {
            id: change
            NumberAnimation { target: middle; property: "opacity"; from: 0; to: 1; duration: 300; easing.type: Easing.OutCubic }
            NumberAnimation { target: lift; property: "y"; from: 20; to: 0; duration: 420; easing.type: Easing.OutCubic }
        }
        Row {
            anchors.horizontalCenter: parent.horizontalCenter; spacing: 12
            LabelText {
                id: called
                width: Math.min(implicitWidth, middle.width - 60)
                text: fs.one.name; font.pixelSize: fs.one.name.length > 14 || !fs.wide ? 36 : fs.low ? 44 : 54; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -1.6
            }
            NavIcon { visible: !!fs.one.fav; name: "starred"; width: 22; height: 22; color: hub.warnInk; anchors.verticalCenter: parent.verticalCenter }
        }
        Item { width: 1; height: 6 }
        LabelText {
            width: parent.width; horizontalAlignment: Text.AlignHCenter; font.pixelSize: 18; font.weight: fs.st ? Font.DemiBold : Font.Medium
            color: fs.st ? hub.ink : fs.one.old ? hub.warnInk : hub.sub
            text: fs.st === "host" ? hub.tr("зовёт играть") : fs.st === "want" ? hub.tr("хочет поиграть") : fs.one.old ? hub.tr("старая версия") + (fs.one.ver ? " · " + fs.one.ver : "") : hub.friendSeen(fs.one)
        }
        Item { width: 1; height: fs.low ? 18 : 28 }
        GridLayout {
            anchors.horizontalCenter: parent.horizontalCenter
            width: Math.min(parent.width, 520)
            columns: parent.width < 440 ? 1 : 2; columnSpacing: 12; rowSpacing: 10
            Btn {
                id: show
                objectName: "stageShow"; Layout.fillWidth: true; Layout.preferredWidth: 1
                visible: fs.st !== "host"
                glyph: "cast"; text: hub.tr("Позвать"); caption: hub.tr("на мою консоль")
                live: fs.st === "want"; highlight: !fs.visits
                onClicked: if (!moved.running) hub.friendShow(fs.who)
            }
            Btn {
                id: join
                objectName: "stageJoin"; Layout.fillWidth: true; Layout.preferredWidth: 1
                visible: fs.st !== "want"
                glyph: "pad"; text: hub.tr("Подключиться"); caption: hub.tr("к консоли друга")
                live: fs.st === "host"; highlight: fs.visits
                onClicked: if (!moved.running) hub.friendJoin(fs.who)
            }
            Btn { visible: fs.st !== ""; Layout.fillWidth: true; Layout.preferredWidth: 1; caption: hub.tr("скрыть приглашение"); glyph: "clock"; text: hub.tr("Позже"); onClicked: hub.frCall({ op: "friend-hide", id: fs.who }) }
        }
    }
    // for those who do not guess that the faces are buttons
    IconBtn { visible: fs.list.length > 1 && fs.wide; x: 0; y: shelf.y + shelf.height / 2 - height / 2; implicitWidth: 48; implicitHeight: 48; glyph: "back"; solid: true; tip: hub.tr("Предыдущий друг"); onClicked: fs.step(-1) }
    IconBtn { visible: fs.list.length > 1 && fs.wide; anchors.right: parent.right; y: shelf.y + shelf.height / 2 - height / 2; implicitWidth: 48; implicitHeight: 48; glyph: "chevron"; solid: true; tip: hub.tr("Следующий друг"); onClicked: fs.step(1) }
}
