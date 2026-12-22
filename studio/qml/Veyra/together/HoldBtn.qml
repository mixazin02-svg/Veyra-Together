// SPDX-License-Identifier: GPL-3.0-only
// 14.0: a button for what must not happen by a stray click: hold it until it
// fills. Space or Enter held on the keyboard works too; with "Меньше анимаций"
// a plain click is enough.
import QtQuick
import QtQuick.Controls
import ".."
Btn {
    id: h
    property int hold: 650
    property bool hinted: false // pressed too shortly: the button says what to do
    property string rest // its own words
    signal held()
    text: hinted ? hub.tr("Удерживайте кнопку") : rest
    Accessible.description: hub.tr("Удерживайте кнопку")
    function begin() { if (!hub.motion) return; back.stop(); go.duration = hold * (1 - fill); go.start() }
    function letGo() { if (!go.running) return; go.stop(); hinted = true; hintOff.restart(); back.start() }
    // sliding off the button lets go of it as well
    onPressedChanged: if (pressed) begin(); else letGo()
    onActiveFocusChanged: if (!activeFocus && !pressed) letGo()
    onClicked: if (!hub.motion) held()
    Keys.onPressed: event => {
        if (event.key !== Qt.Key_Return && event.key !== Qt.Key_Enter) return
        event.accepted = true
        if (event.isAutoRepeat) return
        if (hub.motion) begin(); else held()
    }
    Keys.onReleased: event => {
        if (event.key !== Qt.Key_Return && event.key !== Qt.Key_Enter) return
        event.accepted = true
        if (!event.isAutoRepeat) letGo()
    }
    onVisibleChanged: { go.stop(); back.stop(); fill = 0; hinted = false }
    NumberAnimation { id: go; target: h; property: "fill"; to: 1; easing.type: Easing.InOutQuad; onFinished: { h.fill = 0; h.held() } }
    NumberAnimation { id: back; target: h; property: "fill"; to: 0; duration: 260; easing.type: Easing.OutCubic }
    Timer { id: hintOff; interval: 1600; onTriggered: h.hinted = false }
}
