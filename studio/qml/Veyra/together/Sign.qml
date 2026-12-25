// SPDX-License-Identifier: GPL-3.0-only
// 18.0: the sign of a friend: a pattern of dots of their own, in their colour.
import QtQuick
import Together 1.0
import ".."
Item {
    id: sn
    property var f: null
    property bool quiet: false // not there, or blocked: no colour
    property bool over: false  // over the game: dark, whatever the theme
    property real size: 66
    implicitWidth: size; implicitHeight: size
    readonly property string who: f && f.id || ""
    DotSign { anchors.fill: parent; seed: sn.f && (sn.f.id || sn.f.name) || "?"; color: sn.quiet ? hub.away : sn.over ? (hub.hueOf(sn.who) || { c: String(hub.accent) }).c : hub.toneOf(sn.who); rest: sn.over ? "#26262d" : hub.unlit }
}
