// SPDX-License-Identifier: GPL-3.0-only
// 13.4: a line with a word in it between two ways to do one thing
import QtQuick
import ".."
Item {
    property string text
    width: parent ? parent.width : 0; height: 18
    LabelText { id: t; anchors.centerIn: parent; text: parent.text; color: hub.dim; font.pixelSize: 12 }
    Rectangle { height: 1; color: hub.hair; anchors { left: parent.left; right: t.left; rightMargin: 12; verticalCenter: parent.verticalCenter } }
    Rectangle { height: 1; color: hub.hair; anchors { right: parent.right; left: t.right; leftMargin: 12; verticalCenter: parent.verticalCenter } }
}
