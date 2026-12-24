// SPDX-License-Identifier: GPL-3.0-only
// 13.4: five ready qualities as tiles; the chosen one is lit.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Grid {
    id: ps
    objectName: "qualityPresets"
    signal chosen()
    readonly property var list: [
        { t: hub.tr("Эконом"), n: "720p · 8", h: 720, r: 8 },
        { t: hub.tr("Баланс"), n: "1080p · 20", h: 1080, r: 20 },
        { t: hub.tr("Качество"), n: "1080p · 32", h: 1080, r: 32 },
        { t: hub.tr("Максимум"), n: "1440p · 45", h: 1440, r: 45 },
        { t: hub.tr("120 к/с"), n: "1080p · 40", h: 1080, r: 40, f: 120 }
    ]
    width: parent ? parent.width : 0
    columns: width >= 620 ? 5 : width >= 300 ? 3 : 2
    spacing: 10
    Repeater {
        model: ps.list
        AbstractButton {
            id: one
            readonly property bool on: hub.ownHeight === modelData.h && hub.ownRate === modelData.r && hub.ownFps === (modelData.f || 60) && hub.ownAuto
            width: (ps.width - (ps.columns - 1) * ps.spacing) / ps.columns; height: 78
            hoverEnabled: true
            Accessible.name: modelData.t + " " + modelData.n
            onClicked: { ps.chosen(); hub.ownHeight = modelData.h; hub.ownRate = modelData.r; hub.ownFps = modelData.f || 60; hub.ownAuto = true; hub.ownSet() }
            background: Rectangle {
                radius: 20
                color: one.on ? hub.ink : one.hovered ? Qt.tint(hub.paper, hub.raised) : hub.paper
                border.width: one.visualFocus ? 4 : 2.5
                border.color: one.visualFocus ? hub.mintInk : hub.edge
                Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } }
            }
            contentItem: Item {
                Column {
                    anchors.centerIn: parent; spacing: 3
                    LabelText { anchors.horizontalCenter: parent.horizontalCenter; width: Math.min(implicitWidth, one.width - 6); text: modelData.t; font.weight: Font.DemiBold; font.pixelSize: 16; color: one.on ? hub.bg : hub.ink }
                    LabelText { anchors.horizontalCenter: parent.horizontalCenter; width: Math.min(implicitWidth, one.width - 8); text: modelData.n; font.pixelSize: 13; color: one.on ? hub.bg : hub.dim; opacity: one.on ? 0.7 : 1 }
                }
            }
            HoverHandler { cursorShape: Qt.PointingHandCursor }
        }
    }
}
