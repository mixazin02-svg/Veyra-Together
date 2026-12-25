// SPDX-License-Identifier: GPL-3.0-only
// 18.0: a small tile of a board: a title in the corner, the rest is up to the
// content. With "leads" a press opens that page.
import QtQuick
import ".."
Card {
    id: tl
    property string title
    property string aside // on the right of the title
    property string leads
    property string says: title // for a screen reader
    property int pad: height < 170 && width < 420 || hub.slim ? 16 : 22
    readonly property int top0: title === "" ? pad : pad + 28 // under the title
    default property alias content: inside.data
    readonly property bool hot: leads !== "" && (area.containsMouse || activeFocus)
    color: hot ? hub.tileOver : hub.tile
    activeFocusOnTab: leads !== ""
    Accessible.role: leads !== "" ? Accessible.Button : Accessible.Grouping
    Accessible.name: says
    Keys.onReturnPressed: if (leads) hub.go(leads)
    Keys.onSpacePressed: if (leads) hub.go(leads)
    border.width: activeFocus ? 3 : 0; border.color: hub.ink
    Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } }
    MouseArea { id: area; anchors.fill: parent; enabled: tl.leads !== ""; hoverEnabled: enabled; cursorShape: Qt.PointingHandCursor; onEntered: hub.nearing = tl.leads; onClicked: hub.go(tl.leads) }
    LabelText { id: name; visible: text !== ""; x: tl.pad; y: tl.pad - 3; width: Math.min(implicitWidth, tl.width - 2 * tl.pad); text: tl.title; font.pixelSize: 15; font.weight: Font.DemiBold }
    LabelText { visible: text !== "" && width > 40; x: tl.width - tl.pad - width; anchors.baseline: name.baseline; width: Math.min(implicitWidth, tl.width - 2 * tl.pad - name.width - 14); text: tl.aside; font.pixelSize: 13; color: hub.sub }
    Item { id: inside; anchors.fill: parent }
}
