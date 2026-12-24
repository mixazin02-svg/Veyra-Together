// SPDX-License-Identifier: GPL-3.0-only
// 11.2: part of the Together shell (together/Shell.qml); "hub" is the shell.
// The big hero title: a new state ("Подключение…" → "Сверьте число" → "Идёт
// показ") rises into place instead of replacing the old one at once.
import QtQuick
import ".."
LabelText {
    id: ht
    wrapMode: Text.Wrap
    font.weight: Font.DemiBold
    font.letterSpacing: -1.3; lineHeight: 1.05
    transform: Translate { id: shift }
    property bool ready: false
    Component.onCompleted: ready = true
    onTextChanged: if (ready && hub.motion) rise.restart()
    ParallelAnimation {
        id: rise
        NumberAnimation { target: ht; property: "opacity"; from: 0; to: 1; duration: 240; easing.type: Easing.OutCubic }
        NumberAnimation { target: shift; property: "y"; from: 10; to: 0; duration: 320; easing.type: Easing.OutBack; easing.overshoot: 1.2 }
    }
}
