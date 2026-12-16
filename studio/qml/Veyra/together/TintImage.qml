// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 10.6: the gamepad check. Pictures: Gamepad Asset Pack by AL2009man (MIT),
// model icons: ControllerCons by Kieran McClung (SIL OFL 1.1); see pads/README.txt.
// A white silhouette in one colour. Canvas source-in, not a shader effect:
// it works with the software renderer too.
Canvas {
    id: ti
    property url source
    property color tint: "white"
    onSourceChanged: loadImage(source)
    onImageLoaded: requestPaint()
    onTintChanged: requestPaint()
    onWidthChanged: requestPaint()
    onHeightChanged: requestPaint()
    Component.onCompleted: loadImage(source)
    onPaint: {
        const g = getContext("2d")
        g.reset()
        if (!isImageLoaded(source)) return
        g.drawImage(source, 0, 0, width, height)
        g.globalCompositeOperation = "source-in"
        g.fillStyle = tint
        g.fillRect(0, 0, width, height)
    }
}
