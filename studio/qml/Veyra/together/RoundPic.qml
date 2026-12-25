// SPDX-License-Identifier: GPL-3.0-only
// 17.0: a picture with round corners, drawn into the shape: no shaders, the
// software renderer shows the same.
import QtQuick
import ".."
Canvas {
    id: pic
    property string src
    property string spare // when the file has just been removed
    property int wide: 480 // the width of the file; all are 16 to 9
    property real round: 10
    property real veil: 0 // how much of the page lies over it
    property bool gone: false
    readonly property string now: gone ? spare : src
    readonly property var watch: [veil, hub.bg, width, height, round]
    onSrcChanged: gone = false
    onNowChanged: { if (now) loadImage(now); requestPaint() }
    onWatchChanged: requestPaint()
    onImageLoaded: { if (!gone && spare && isImageError(now)) gone = true; requestPaint() }
    Component.onCompleted: if (now) loadImage(now)
    onPaint: {
        const g = getContext("2d"), w = width, h = height, tall = wide * 9 / 16
        g.reset()
        if (w < 4) return
        g.fillStyle = Qt.rgba(hub.ink.r, hub.ink.g, hub.ink.b, 0.14)
        g.beginPath(); g.roundedRect(0, 0, w, h, round, round); g.fill()
        if (!now || !isImageLoaded(now)) return
        g.fillStyle = "#000000"; g.fill()
        g.globalCompositeOperation = "source-in"
        const k = Math.max(w / wide, h / tall), a = w / k, b = h / k
        g.drawImage(now, (wide - a) / 2, (tall - b) / 2, a, b, 0, 0, w, h)
        if (!veil) return
        g.globalCompositeOperation = "source-atop"
        g.fillStyle = Qt.rgba(hub.bg.r, hub.bg.g, hub.bg.b, veil); g.fillRect(0, 0, w, h)
    }
}
