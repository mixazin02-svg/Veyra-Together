// SPDX-License-Identifier: GPL-3.0-only
// 13.4: whether the owner hears the game too (mute_windows.go)
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Column {
    width: parent ? parent.width : 0
    spacing: 10
    Choice { objectName: "ownHear"; label: hub.tr("Звук у вас"); options: [{ v: true, t: hub.tr("Слышать игру") }, { v: false, t: hub.tr("Не слышать") }]; current: hub.ow.hear !== false; onPicked: v => hub.ownCall({ op: "owner-hear", on: v }) }
    LabelText {
        visible: text !== ""
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 14
        color: hub.ow.mute === "fail" ? hub.warnInk : hub.dim
        text: hub.ow.mute === "ok" ? hub.tr("Звук игры слышит только друг.")
            : hub.ow.mute === "fail" ? hub.tr("Звук Veyra был открыт до запуска Together, поэтому выключить его только у вас не вышло — вы пока слышите игру. Переподключите Xbox в Veyra, и звук останется только у друга.")
            : hub.ow.hear === false ? hub.tr("Во время показа звук игры будет только у друга, у вас — тишина.") : ""
    }
}
