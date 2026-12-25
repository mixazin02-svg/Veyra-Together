// SPDX-License-Identifier: GPL-3.0-only
// 17.0: a word about a button under the pointer, in the look of the page. It is
// made when it is needed: a page has dozens of buttons.
import QtQuick
import QtQuick.Controls
import ".."
Loader {
    id: tp
    property bool on: false
    property string text
    property int wait: 400
    active: on && text !== "" && hub.visible
    sourceComponent: Component {
        ToolTip {
            id: tip
            parent: tp.parent
            delay: tp.wait; margins: 10
            leftPadding: 14; rightPadding: 14; topPadding: 9; bottomPadding: 10
            text: tp.text
            contentItem: LabelText { width: Math.min(implicitWidth, 340); text: tip.text; font.pixelSize: 14; font.weight: Font.DemiBold; color: hub.solidInk; wrapMode: Text.Wrap; maximumLineCount: 5; lineHeight: 1.1 }
            background: Rectangle { radius: 14; color: hub.solid }
            implicitWidth: Math.min(contentItem.implicitWidth, 340) + 28
            Component.onCompleted: open()
        }
    }
}
