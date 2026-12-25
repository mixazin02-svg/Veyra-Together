// SPDX-License-Identifier: GPL-3.0-only
// 16.3: a page of the shell. It is made when it is opened for the first time and
// kept: before that all of them were made at the start, 4400 items at once, and
// every one of them listened to a game it did not show.
// 17.1: the mouse over its name in the menu is enough to begin: the page is made
// between the frames and is there when the click comes, not 20 to 60 ms after it.
import QtQuick
import QtQuick.Layouts
Loader {
    property bool on: false
    property bool opened: false
    property bool soon: false
    onSoonChanged: if (soon) opened = true
    asynchronous: !on // a click does not wait for the rest of it to come in parts
    onOnChanged: if (on) opened = true
    Component.onCompleted: if (on) opened = true
    active: opened
    visible: on
    Layout.fillWidth: true
}
