// SPDX-License-Identifier: GPL-3.0-only
// 14.2: "Дай поиграть" over the game (ask.go). A circle with the friend's
// face comes in from the top edge and opens into a line: who asks, and the
// two answers. The same line tells both sides when the gamepad changes hands.
// A window of its own: the video of a guest is one, and the owner may be in
// Veyra's own full screen, where the Together page is hidden.
import QtQuick
import QtQuick.Window
import ".."
Window {
    id: toast
    objectName: "handToast"
    readonly property bool ownAsk: hub.owning && !!hub.ow.ask
    readonly property bool ownLive: hub.owning && hub.ow.phase === "live"
    readonly property bool ownHas: ownLive && !!hub.ow.armed
    readonly property string ownError: ownLive && !hub.ow.ask ? hub.ow.error || "" : ""
    readonly property string guestAsk: hub.guesting && hub.gs.phase === "playing" ? hub.gs.ask || "" : ""
    readonly property bool guestHas: hub.guesting && hub.gs.phase === "playing" && !!hub.gs.armed
    // the page of the game says the same in its middle (Hero.qml)
    readonly property bool onPage: hub.owning ? hub.visible && hub.section === "play" : !hub.watching
    property string mode // ask, given, back, error; wait, no, late, mine, theirs
    readonly property string who: hub.partner
    readonly property bool asks: mode === "ask"
    readonly property bool bad: mode === "error" || asks && !!hub.ow.askError
    function say(m) {
        mode = m; off.stop()
        if (m === "") return // the words stay while the line goes away
        shownWords = words; shownMore = more
        if (m !== "ask" && m !== "wait") off.restart()
    }
    onOwnAskChanged: if (ownAsk) say("ask"); else if (mode === "ask") say("")
    onOwnHasChanged: if (hub.owning) say(ownHas ? "given" : ownLive ? "back" : "")
    onOwnErrorChanged: if (ownError) say("error"); else if (mode === "error") say("")
    onGuestAskChanged: if (guestAsk) say(guestAsk); else if (["wait", "no", "late"].indexOf(mode) >= 0) say("")
    onGuestHasChanged: if (hub.guesting) say(guestHas ? "mine" : hub.gs.phase === "playing" ? "theirs" : "")
    Timer { id: off; interval: toast.mode === "error" ? 7000 : 3600; onTriggered: toast.mode = "" }
    readonly property string words: {
        const n = who ? "«" + who + "»" : ""
        switch (mode) {
        case "ask": return n ? n + hub.tr(" просит геймпад") : hub.tr("Друг просит геймпад")
        case "given": return n ? hub.tr("Геймпад у ") + n : hub.tr("Геймпад у друга")
        case "back": return hub.tr("Геймпад снова у вас")
        case "error": return hub.tr("Не получилось передать геймпад")
        case "wait": return hub.tr("Просим геймпад…")
        case "no": return n ? n + hub.tr(" пока не отдаёт") : hub.tr("Друг пока не отдаёт")
        case "late": return n ? n + hub.tr(" не ответил") : hub.tr("Друг не ответил")
        case "mine": return hub.tr("Геймпад у вас")
        case "theirs": return n ? hub.tr("Геймпад у ") + n : hub.tr("Геймпад у владельца")
        }
        return ""
    }
    readonly property string more: mode === "ask" ? (hub.ow.askError ? hub.trGo(hub.ow.askError) : hub.tr("F4 — отдать"))
        : mode === "error" ? hub.trGo(ownError)
        : mode === "given" ? hub.tr("Забрать: Ctrl+Alt+F11")
        : mode === "mine" ? hub.tr("Вы управляете") : ""
    property string shownWords
    property string shownMore
    onWordsChanged: if (mode) shownWords = words
    onMoreChanged: if (mode) shownMore = more
    readonly property bool wanted: mode !== "" && !onPage
    property real open: 0 // 0 a circle, 1 the whole line
    property real drop: 0 // 0 above the edge, 1 in place
    onWantedChanged: {
        come.stop(); go.stop()
        if (!hub.motion) { open = drop = wanted ? 1 : 0; return }
        if (wanted) come.start(); else go.start()
    }
    SequentialAnimation {
        id: come
        NumberAnimation { target: toast; property: "drop"; to: 1; duration: 260; easing.type: Easing.OutCubic }
        NumberAnimation { target: toast; property: "open"; to: 1; duration: 320; easing.type: Easing.OutCubic }
    }
    SequentialAnimation {
        id: go
        NumberAnimation { target: toast; property: "open"; to: 0; duration: 220; easing.type: Easing.InOutCubic }
        NumberAnimation { target: toast; property: "drop"; to: 0; duration: 180; easing.type: Easing.InCubic }
    }
    transientParent: hub.Window.window
    flags: Qt.Tool | Qt.FramelessWindowHint | Qt.WindowDoesNotAcceptFocus
    color: "transparent"
    visible: drop > 0 && !!transientParent && transientParent.visible
    readonly property int tall: Math.max(80, texts.implicitHeight + 32)
    readonly property int full: 82 + texts.width + (acts.visible ? acts.implicitWidth + 38 : 34)
    width: Math.max(80, full); height: tall + 14
    x: transientParent ? transientParent.x + Math.round((transientParent.width - width) / 2) : 0
    y: transientParent ? transientParent.y + 26 : 0
    readonly property color ink: "#ffffff"
    readonly property color dim: "#c9c7d6"
    Rectangle {
        id: pill
        anchors.horizontalCenter: parent.horizontalCenter
        y: -(height + 4) * (1 - toast.drop)
        width: 80 + (toast.width - 80) * toast.open
        height: 80 + (toast.tall - 80) * toast.open
        radius: Math.min(height / 2, 40)
        color: "#f70a0a0f"; border.width: toast.bad ? 2 : 0; border.color: "#ff8f8a"
        clip: true
        Avatar {
            id: face
            x: 11; y: 11; size: 58; name: toast.who; unknown: !toast.who; happy: toast.asks || ["given", "mine"].indexOf(toast.mode) >= 0; look: toast.open > 0.5 ? 0.8 : 0
            ring: toast.asks || toast.mode === "wait"
        }
        Column {
            id: texts
            x: 84; anchors.verticalCenter: parent.verticalCenter
            opacity: Math.max(0, toast.open * 2 - 1); spacing: 2
            readonly property real most: Math.max(150, (toast.transientParent ? toast.transientParent.width : 900) - 430)
            width: Math.min(most, Math.max(head.implicitWidth, foot.visible ? Math.min(360, foot.implicitWidth) : 0))
            Text { id: head; objectName: "handWords"; width: Math.min(implicitWidth, texts.most); elide: Text.ElideRight; text: toast.shownWords; font.family: hub.face; font.pixelSize: 19; font.weight: Font.DemiBold; color: toast.ink }
            Text { id: foot; visible: text !== ""; width: Math.min(implicitWidth, texts.width); wrapMode: Text.Wrap; text: toast.shownMore; font.family: hub.face; font.pixelSize: 15; color: toast.bad ? "#ffa19c" : toast.dim }
        }
        Row {
            id: acts
            visible: toast.asks || toast.mode === "wait"
            anchors { right: parent.right; rightMargin: 17; verticalCenter: parent.verticalCenter }
            opacity: texts.opacity; spacing: 8
            HandBtn { objectName: "handYes"; visible: toast.asks; strong: true; text: hub.tr("Отдать"); onClicked: hub.ownCall({ op: "owner-ask", on: true }) }
            HandBtn { objectName: "handNo"; text: toast.asks ? hub.tr("Не сейчас") : hub.tr("Отменить"); onClicked: toast.asks ? hub.ownCall({ op: "owner-ask", on: false }) : hub.guestCall({ op: "ask", dir: "cancel" }) }
        }
    }
}
