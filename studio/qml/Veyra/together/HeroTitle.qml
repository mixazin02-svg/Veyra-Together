// SPDX-License-Identifier: GPL-3.0-only
// 11.2: the big title of a scene: a new state ("Подключение…" → "Идёт показ")
// rises into place instead of replacing the old one at once. 17.0: it takes the
// size that fits the room.
import QtQuick
import ".."
HeadText {
    id: ht
    property real most: 80
    property real least: 32
    property real room: 600
    TextMetrics { id: probe; font.family: hub.face; font.weight: Font.ExtraBold; font.pixelSize: 50; font.letterSpacing: -1.4; text: ht.text }
    size: Math.floor(Math.max(least, Math.min(most, 49 * room / Math.max(1, probe.advanceWidth))))
    width: room
    wrapMode: Text.Wrap; maximumLineCount: 2
    transform: Translate { id: shift }
    property bool still: false // the whole block moves instead
    property bool ready: false
    Component.onCompleted: ready = true
    onTextChanged: if (ready && !still && hub.motion) rise.restart()
    ParallelAnimation {
        id: rise
        NumberAnimation { target: ht; property: "opacity"; from: 0; to: 1; duration: 260; easing.type: Easing.OutCubic }
        NumberAnimation { target: shift; property: "y"; from: 14; to: 0; duration: 360; easing.type: Easing.OutCubic }
    }
}
