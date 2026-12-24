// SPDX-License-Identifier: GPL-3.0-only
// 14.0: ends a game. The first press only opens the question, so a stray click
// does not throw a friend out; it closes itself after a few seconds.
import QtQuick
import QtQuick.Controls
import ".."
Row {
    id: e
    property bool ask: true // nothing to lose yet: one press is enough
    property bool open: false
    property string words: hub.tr("Завершить")
    property string yesName
    property real tall: 44
    signal ended()
    spacing: 8
    function press() { if (!ask) ended(); else { open = true; fresh.restart(); close.restart(); yes.forceActiveFocus() } }
    onVisibleChanged: open = false
    onAskChanged: open = false
    Timer { id: fresh; interval: 450 } // the second half of a double click is not an answer
    Timer { id: close; interval: 5000; onTriggered: if (!yes.hovered) e.open = false; else restart() }
    Btn { objectName: e.objectName ? e.objectName + "First" : ""; visible: !e.open; implicitHeight: e.tall; danger: true; glyph: "x"; text: e.words; onClicked: e.press() }
    Btn {
        id: yes
        objectName: e.yesName; visible: e.open; implicitHeight: e.tall; danger: true; glyph: "check"; text: hub.tr("Да, завершить игру")
        onClicked: { if (fresh.running) return; e.open = false; e.ended() }
    }
    Btn { visible: e.open; implicitHeight: e.tall; flat: true; text: hub.tr("Нет"); onClicked: e.open = false }
}
