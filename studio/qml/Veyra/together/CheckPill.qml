// SPDX-License-Identifier: GPL-3.0-only
// 15.0: the check before a game as one quiet line of the start page: a press
// checks and opens what it found (CheckCard.qml over the page, Shell.qml).
import QtQuick
import ".."
Btn {
    id: cp
    objectName: "checkPill"
    readonly property var items: hub.chk.items || []
    readonly property bool running: hub.chk.running && items.length > 0
    readonly property int off: items.filter(x => x.state === "bad" || x.state === "warn").length
    readonly property bool done: items.length > 0 && !running
    implicitHeight: 44 // it lies on the wave: a surface of its own
    glyph: running ? "clock" : done && off ? "warn" : "check"
    text: running ? hub.tr("Проверяю…") : !done ? hub.tr("Готовы к игре?") : off ? hub.tr("Стоит посмотреть: ") + off : hub.tr("Всё готово к игре")
    tint: running || !done || !off ? hub.ink : hub.warnInk
    onClicked: { hub.checkAsked = !hub.checkAsked; if (!done && !running) hub.check(hub.visiting ? "guest" : "owner") }
}
