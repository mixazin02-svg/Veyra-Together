// SPDX-License-Identifier: GPL-3.0-only
// 14.0: copies a text and says so; the main button until it has been pressed.
import QtQuick
import ".."
Btn {
    id: c
    property string words
    property string what
    property bool copied: false
    onWhatChanged: copied = false
    highlight: !copied; glyph: copied ? "check" : "copy"
    text: copied ? hub.tr("Скопировано") : words
    onPressed: { hub.copyText(what); copied = true }
    Keys.onReturnPressed: { hub.copyText(what); copied = true; clicked() }
}
