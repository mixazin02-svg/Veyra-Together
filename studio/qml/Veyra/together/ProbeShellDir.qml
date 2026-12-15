// SPDX-License-Identifier: GPL-3.0-only
// 11.0 experiment: a Together screen file loaded by URL next to HomePage.qml,
// using a sibling file type and a type of the Veyra module.
import QtQuick
import ".."
Item {
    ProbeBtn { id: b }
    VIcon { name: "x"; size: 12 }
    Component.onCompleted: console.warn("Together probe split-dir " + b.tag)
}
