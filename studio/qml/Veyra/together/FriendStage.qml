// SPDX-License-Identifier: GPL-3.0-only
// 14.0: the start page is about one friend: the one who calls, or the one you
// played with last, large in the middle with the two things you can do. The
// others stand in a row below; a press brings one of them to the middle.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Card {
    id: fs
    property string picked: ""
    readonly property var list: (hub.fr.list || []).filter(f => !f.blocked)
    function call(f) { return f ? (hub.fr.status || {})[f.id] || "" : "" }
    readonly property string caller: { for (const f of list) if (call(f)) return f.id; return "" }
    readonly property var one: list.find(f => f.id === picked) || list.find(f => f.id === caller) || list[0] || ({ id: "", name: "" })
    readonly property string st: call(one)
    readonly property string who: one.id
    // the side you were on the last time is the likely one now
    readonly property bool visits: { const h = one.history || []; return h.length > 0 && h[h.length - 1].role === "guest" }
    onCallerChanged: if (caller) picked = "" // a call comes to the middle by itself
    onWhoChanged: { if (who !== picked) moved.restart(); if (hub.motion) change.restart() }
    Timer { id: moved; interval: 500 } // a call has just taken the middle: this click was meant for the friend before
    Layout.fillWidth: true
    Layout.preferredWidth: 1.45
    Layout.preferredHeight: 478
    radius: 30
    StageGlow { anchors.fill: parent; radius: fs.radius; cy: 0.3; tone: fs.st ? hub.mint : hub.light ? "#aeb6c4" : "#5d6675"; strength: fs.st ? 1 : 0.75 }
    Column {
        id: middle
        anchors { left: parent.left; right: parent.right; leftMargin: 26; rightMargin: 26 }
        y: Math.max(30, (row.y - height) / 2 + 6)
        spacing: 0
        transform: Translate { id: lift }
        ParallelAnimation {
            id: change
            NumberAnimation { target: middle; property: "opacity"; from: 0; to: 1; duration: 240; easing.type: Easing.OutCubic }
            NumberAnimation { target: face; property: "scale"; from: 0.82; to: 1; duration: 420; easing.type: Easing.OutBack }
            NumberAnimation { target: lift; property: "y"; from: 12; to: 0; duration: 320; easing.type: Easing.OutCubic }
        }
        Avatar { id: face; anchors.horizontalCenter: parent.horizontalCenter; size: 116; name: fs.one.name; ring: fs.st !== ""; dot: hub.friendDot(fs.one) }
        Item { width: 1; height: 18 }
        Row {
            anchors.horizontalCenter: parent.horizontalCenter; spacing: 9
            LabelText { width: Math.min(implicitWidth, middle.width - 40); text: fs.one.name; font.pixelSize: 32; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.8 }
            NavIcon { visible: !!fs.one.fav; name: "starred"; width: 17; height: 17; color: hub.warnInk; anchors.verticalCenter: parent.verticalCenter }
        }
        Item { width: 1; height: 3 }
        LabelText {
            width: parent.width; horizontalAlignment: Text.AlignHCenter; font.pixelSize: 15
            color: fs.st || hub.friendHere(fs.one) === "here" && !fs.one.old ? hub.mintInk : fs.one.old ? hub.warnInk : hub.dim; font.weight: fs.st ? Font.DemiBold : Font.Normal
            text: fs.st === "host" ? hub.tr("зовёт играть") : fs.st === "want" ? hub.tr("хочет поиграть") : fs.one.old ? hub.tr("старая версия") + (fs.one.ver ? " · " + fs.one.ver : "") : hub.friendSeen(fs.one)
        }
        Item { width: 1; height: 24 }
        GridLayout {
            anchors.horizontalCenter: parent.horizontalCenter
            width: Math.min(parent.width, 460)
            columns: parent.width < 400 ? 1 : 2; columnSpacing: 10; rowSpacing: 10
            Btn {
                objectName: "stageShow"; Layout.fillWidth: true; Layout.preferredWidth: 1
                visible: fs.st !== "host"
                glyph: "cast"; text: hub.tr("Позвать"); caption: hub.tr("на мою консоль")
                live: fs.st === "want"; highlight: !fs.visits
                onClicked: if (!moved.running) hub.friendShow(fs.who)
            }
            Btn {
                objectName: "stageJoin"; Layout.fillWidth: true; Layout.preferredWidth: 1
                visible: fs.st !== "want"
                glyph: "pad"; text: hub.tr("Подключиться"); caption: hub.tr("к консоли друга")
                live: fs.st === "host"; highlight: fs.visits
                onClicked: if (!moved.running) hub.friendJoin(fs.who)
            }
            Btn { visible: fs.st !== ""; Layout.fillWidth: true; Layout.preferredWidth: 1; caption: hub.tr("скрыть приглашение"); glyph: "clock"; text: hub.tr("Позже"); onClicked: hub.frCall({ op: "friend-hide", id: fs.who }) }
        }
    }
    Row {
        id: row
        anchors { horizontalCenter: parent.horizontalCenter; bottom: parent.bottom; bottomMargin: 20 }
        spacing: 4
        readonly property int fit: Math.max(1, Math.floor((fs.width - 40) / 78) - 1)
        Repeater {
            model: fs.list.length > 1 ? Math.min(fs.list.length, row.fit) : 0
            AbstractButton {
                id: other
                objectName: "stagePick"
                readonly property var f: fs.list[index] || ({ id: "", name: "" })
                readonly property bool on: f.id === fs.who
                width: 74; height: 80
                hoverEnabled: true
                Accessible.name: f.name
                onClicked: fs.picked = f.id
                background: Rectangle { radius: 20; color: other.on ? Qt.rgba(hub.ink.r, hub.ink.g, hub.ink.b, 0.09) : other.hovered ? Qt.rgba(hub.ink.r, hub.ink.g, hub.ink.b, 0.05) : "transparent"; border.width: other.visualFocus ? 2 : 0; border.color: hub.mintInk; Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } } }
                contentItem: Item {
                    Avatar { anchors.horizontalCenter: parent.horizontalCenter; y: 10; size: 38; name: other.f.name; ring: fs.call(other.f) !== "" && !other.on; dot: hub.friendDot(other.f) }
                    LabelText { x: 5; width: parent.width - 10; y: 55; horizontalAlignment: Text.AlignHCenter; text: other.f.name; font.pixelSize: 12; color: other.on ? hub.ink : hub.dim; font.weight: other.on ? Font.DemiBold : Font.Normal }
                }
                HoverHandler { cursorShape: Qt.PointingHandCursor }
            }
        }
        AbstractButton {
            id: plus
            objectName: "stageAdd"
            width: 74; height: 80
            hoverEnabled: true
            Accessible.name: hub.tr("Добавить друга")
            onClicked: hub.go("friends")
            background: Rectangle { radius: 20; color: plus.hovered ? Qt.rgba(hub.ink.r, hub.ink.g, hub.ink.b, 0.05) : "transparent"; border.width: plus.visualFocus ? 2 : 0; border.color: hub.mintInk }
            contentItem: Item {
                Rectangle { anchors.horizontalCenter: parent.horizontalCenter; y: 10; width: 38; height: 38; radius: 19; color: Qt.rgba(hub.ink.r, hub.ink.g, hub.ink.b, 0.09); NavIcon { anchors.centerIn: parent; width: 18; height: 18; name: fs.list.length > row.fit ? "more" : "plus"; color: hub.sub } }
                LabelText { x: 5; width: parent.width - 10; y: 55; horizontalAlignment: Text.AlignHCenter; text: fs.list.length > row.fit ? hub.tr("Все") : hub.tr("Добавить"); font.pixelSize: 12; color: hub.dim }
            }
            HoverHandler { cursorShape: Qt.PointingHandCursor }
        }
    }
}
