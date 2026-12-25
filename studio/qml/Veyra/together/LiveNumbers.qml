// SPDX-License-Identifier: GPL-3.0-only
// 17.0: the four numbers of a running game, large enough for a glance from the
// sofa. A press opens the last minute of that number (LiveChart.qml).
import QtQuick
import QtQuick.Controls
import ".."
Item {
    id: ln
    readonly property bool tight: width < 620
    height: line.height
    Grid {
        id: line
        columns: ln.width < 420 ? 2 : 4; columnSpacing: ln.tight ? 26 : hub.width < 1100 ? 38 : 54; rowSpacing: 14
        Repeater {
            model: 4
            AbstractButton {
                id: one
                readonly property var m: hub.liveNumbers[index]
                readonly property color tone: m.g === "bad" ? hub.badInk : m.g === "warn" ? hub.warnInk : hub.ink
                objectName: "live-" + m.k
                width: Math.max(value.width + (unit.visible ? unit.width + 6 : 0), what.implicitWidth); height: value.height + 24
                hoverEnabled: true
                Accessible.name: m.t + " " + hub.liveSaid(m) + " " + m.u
                onClicked: { hub.liveShown = m.k; hub.showMore() }
                background: Rectangle { visible: one.visualFocus; anchors.fill: parent; anchors.margins: -10; radius: 12; color: "transparent"; border.width: 3; border.color: hub.ink }
                contentItem: Item {
                    RollText { id: value; size: ln.tight ? 30 : 40; text: hub.liveSaid(one.m); color: one.tone }
                    LabelText { id: unit; visible: hub.liveSaid(one.m) !== "—" && one.m.u !== ""; x: value.width + 6; y: value.height * 0.79 - baselineOffset; text: one.m.u; font.pixelSize: ln.tight ? 14 : 17; font.weight: Font.Bold; color: one.tone }
                    LabelText { id: what; y: value.height + 1; text: one.m.t; color: one.hovered ? hub.ink : hub.sub; font.pixelSize: 15 }
                }
                HoverHandler { cursorShape: Qt.PointingHandCursor }
            }
        }
    }
}
