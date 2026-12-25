// SPDX-License-Identifier: GPL-3.0-only
// 14.0: a number whose digits roll to the new value, each in its own window,
// so the eye catches the change without reading the whole number again.
import QtQuick
import ".."
Row {
    id: rt
    property string text
    property real size: 27
    property color color: hub.ink
    property int weight: Font.ExtraBold
    height: Math.ceil(size * 1.25)
    TextMetrics { id: wide; font.family: hub.face; font.letterSpacing: -rt.size * 0.02; font.pixelSize: rt.size; font.weight: rt.weight; text: "0" }
    Repeater {
        model: rt.text.length
        Item {
            id: cell
            // counted from the right: 9 → 10 keeps the ones where they are
            readonly property string ch: rt.text.charAt(index)
            readonly property bool digit: ch >= "0" && ch <= "9"
            width: digit ? Math.round(wide.advanceWidth * 0.93) : other.implicitWidth; height: rt.height; clip: true
            Text { id: other; visible: !cell.digit; text: cell.ch; color: rt.color; font: wide.font; height: rt.height; verticalAlignment: Text.AlignVCenter }
            Column {
                visible: cell.digit
                y: cell.digit ? -parseInt(cell.ch) * rt.height : 0
                Behavior on y { enabled: hub.rolling && rt.visible && cell.digit; NumberAnimation { duration: 420; easing.type: Easing.OutCubic } }
                Repeater {
                    model: cell.digit ? 10 : 0
                    Text { x: -rt.size * 0.1; width: cell.width + rt.size * 0.2; height: rt.height; horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter; text: index; color: rt.color; font: wide.font }
                }
            }
        }
    }
}
