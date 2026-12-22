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
    onPressed: { if (hub.motion) { back.stop(); go.duration = hold * (1 - fill); go.start() } }
    onReleased: if (go.running) { go.stop(); hinted = true; hintOff.restart(); back.start() }
    onCanceled: { go.stop(); back.start() }
    onClicked: if (!hub.motion) held()
    Keys.onReturnPressed: event => { if (!event.isAutoRepeat && hub.motion) { back.stop(); go.duration = hold * (1 - fill); go.start() } else if (!hub.motion) held() }
    Keys.onReleased: event => { if (event.key === Qt.Key_Return && !event.isAutoRepeat && go.running) { go.stop(); hinted = true; hintOff.restart(); back.start() } }
    onVisibleChanged: { go.stop(); back.stop(); fill = 0; hinted = false }
    NumberAnimation { id: go; target: h; property: "fill"; to: 1; easing.type: Easing.InOutQuad; onFinished: { h.fill = 0; h.held() } }
    NumberAnimation { id: back; target: h; property: "fill"; to: 0; duration: 260; easing.type: Easing.OutCubic }
    Timer { id: hintOff; interval: 1600; onTriggered: h.hinted = false }
}
