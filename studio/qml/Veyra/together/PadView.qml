// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
Item {
    id: pv
    property string model: "series"
    property var st: null // padview.go: { b, ax, lt, rt }
    property color tint: hub.mint
    readonly property string flat: model === "ps3" ? "ps4" : model // 11.10: the DualShock 3 is drawn as a 4
    readonly property var art: hub.padArt[flat] || hub.padArt.series
    readonly property real k: width / art.w
    readonly property var roles: ["a", "b", "x", "y", "lb", "rb", "lt", "rt", "view", "menu", "ls", "rs", "up", "down", "left", "right"]
    function file(f) { return Qt.resolvedUrl("../../Together/art/pads/" + pv.flat + "/" + f + ".png") }
    function shift(i) { return pv.st && pv.st.ax ? pv.st.ax[i] : 0 }
    implicitHeight: art.h * k
    Image { anchors.fill: parent; source: pv.file("base"); smooth: true; mipmap: true }
    Repeater {
        model: ["ls", "rs"]
        Image {
            readonly property var r: pv.art.caps[modelData]
            x: (r[0] + pv.shift(index * 2) * r[2] * 0.3) * pv.k
            y: (r[1] + pv.shift(index * 2 + 1) * r[3] * 0.3) * pv.k
            width: r[2] * pv.k; height: r[3] * pv.k
            source: pv.file(modelData + "-cap"); smooth: true; mipmap: true
        }
    }
    Repeater {
        model: pv.roles
        Item {
            id: part
            readonly property bool stick: index === 10 || index === 11
            readonly property bool trigger: index === 6 || index === 7
            readonly property var r: stick ? pv.art.caps[modelData] : pv.art.parts[modelData]
            readonly property real level: !pv.st ? 0 : index === 6 ? pv.st.lt : index === 7 ? pv.st.rt : ((pv.st.b >> index) & 1)
            x: (r[0] + (stick ? pv.shift((index - 10) * 2) * r[2] * 0.3 : 0)) * pv.k
            y: (r[1] + (stick ? pv.shift((index - 10) * 2 + 1) * r[3] * 0.3 : 0)) * pv.k
            width: r[2] * pv.k; height: r[3] * pv.k
            opacity: level > 0.03 ? (trigger ? 0.3 + 0.55 * level : 0.82) : 0
            visible: opacity > 0
            // 11.2: a press lights at once (the check must not lag); a release
            // fades, and a button pops a little as it goes down
            readonly property bool on: level > 0.03
            Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: part.on ? 0 : 240; easing.type: Easing.OutQuad } }
            onOnChanged: if (on && !trigger && hub.motion) pop.restart()
            SequentialAnimation {
                id: pop
                NumberAnimation { target: part; property: "scale"; to: 1.14; duration: 70; easing.type: Easing.OutQuad }
                NumberAnimation { target: part; property: "scale"; to: 1; duration: 200; easing.type: Easing.OutBack }
            }
            TintImage { anchors.fill: parent; source: pv.file(modelData); tint: pv.tint }
        }
    }
}
