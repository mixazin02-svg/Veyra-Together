// SPDX-License-Identifier: GPL-3.0-only
// 18.0: the place for small tiles beside the main one: a high row, a low one and
// a wide tile under them; half and quarter are the widths. On a narrow window it
// stands under the main tile.
import QtQuick
import ".."
Item {
    property Item main
    property bool wide: true
    property real under: 0 // what lies between the main tile and this, on a narrow window
    property real tall: 500 // its height there
    readonly property int g: hub.gap
    x: wide ? main.width + g : 0; y: wide ? 0 : main.height + g + under
    width: parent.width - x; height: wide ? main.height : tall
    readonly property real half: (width - g) / 2
    readonly property real quarter: (half - g) / 2
    readonly property real x2: half + g
    readonly property real h2: Math.round(Math.max(108, Math.min(176, (height - 2 * g) * 0.27)))
    readonly property real h3: Math.round(Math.max(116, Math.min(200, (height - 2 * g) * 0.3)))
    readonly property real h1: height - 2 * g - h2 - h3
    readonly property real y2: h1 + g
    readonly property real y3: height - h3
}
