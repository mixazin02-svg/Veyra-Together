// SPDX-License-Identifier: GPL-3.0-only
// 18.0: the bitrate you send with: a dot is a megabit
import QtQuick
import ".."
BarTile {
    id: rt
    objectName: "rateTile"
    number: hub.ownRate + (width < 100 ? "" : hub.tr(" Мбит/с")); what: width < 100 ? hub.tr("Мбит/с") : hub.tr("битрейт")
    bar { able: true; least: 3; value: hub.ownRate; onPicked: v => { hub.ownRate = v; send.restart() } }
    // it goes out once the mouse rests, not on every dot
    Timer { id: send; interval: 350; onTriggered: hub.ownSet() }
}
