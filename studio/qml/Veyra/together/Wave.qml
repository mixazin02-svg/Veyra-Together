// SPDX-License-Identifier: GPL-3.0-only
// 18.0: the wave behind the dots of a tile, in the colours of a friend. Nobody
// there: a line. A call: faster and higher. It moves only while hub.waving.
import QtQuick
import Together 1.0
import ".."
DotWave {
    property string who // a friend, an id
    colors: hub.waveOf(who)
    running: hub.waving && visible
    light: hub.light
    color: hub.away
    rest: hub.sheetDot
    radius: hub.curve
}
