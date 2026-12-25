// SPDX-License-Identifier: GPL-3.0-only
// 17.0: a heading: heavy and close, the letters nearer to each other the larger it is.
import QtQuick
import ".."
LabelText {
    property real size: 24
    font.pixelSize: size
    font.weight: Font.ExtraBold
    font.letterSpacing: -size * 0.028
    lineHeight: 1.05
}
