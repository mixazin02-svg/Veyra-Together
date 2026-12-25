// SPDX-License-Identifier: GPL-3.0-only
// 17.0: a heading: heavy and close, the letters nearer to each other the larger it is.
import QtQuick
LabelText {
    property real size: 24
    font.pixelSize: size
    font.weight: size < 24 ? Font.DemiBold : Font.Bold
    font.letterSpacing: -size * 0.02
    lineHeight: 1.05
}
