// SPDX-License-Identifier: GPL-3.0-only
// 16.0: nobody to plug into yet: the wire comes into the window, makes a loop
// and its plug hangs free. It sways a little when something can be done with it.
import QtQuick
import ".."
Item {
    id: lw
    property bool lively: false
    readonly property real edge: Math.max(0, (hub.width - width) / 2)
    Cable {
        readonly property real sky: 34 // room above: the top of the loop was cut off
        x: -lw.edge; y: -sky; width: hub.width; height: lw.height + 16 + sky
        thick: Math.max(15, Math.min(25, lw.width * 0.024))
        a: hub.wireA; b: hub.kinOf("").b
        property real sway: lw.lively ? 1 : 0
        Behavior on sway { enabled: hub.motion; NumberAnimation { duration: 520; easing.type: Easing.OutBack } }
        readonly property real w: width
        readonly property real h: lw.height
        way: [-50, sky + 0.80 * h, 0.16 * w, sky + 0.72 * h, 0.52 * w, sky - 0.40 * h, 0.60 * w, sky + 0.44 * h, 0.64 * w, sky + 0.98 * h, 0.485 * w, sky + 1.06 * h, 0.485 * w, sky + 0.62 * h,
            0.485 * w, sky + 0.14 * h, 0.68 * w, sky + (0.06 - 0.02 * sway) * h, (0.79 + 0.02 * sway) * w, sky + (0.50 - 0.14 * sway) * h]
        over: 0.52
    }
}
