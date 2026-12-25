// SPDX-License-Identifier: GPL-3.0-only
// 18.0: how loud a friend's game is on this PC: a dot is two per cent
import QtQuick
import ".."
BarTile {
    objectName: "soundTile"
    readonly property real loud: hub.gs.muted ? 0 : hub.gs.volume === undefined ? 100 : hub.gs.volume
    number: Math.round(loud) + " %"; what: hub.tr("звук")
    bar { columns: 5; able: true; one: 2; value: loud; color: hub.blue; onPicked: v => { if (hub.gs.muted) hub.guestCall({ op: "audio", mute: false }); hub.guestCall({ op: "audio", volume: Math.round(v) }) } }
}
