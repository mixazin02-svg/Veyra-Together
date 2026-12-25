// SPDX-License-Identifier: GPL-3.0-only
// 16.3: a page of the shell. It is made when it is opened for the first time and
// kept: before that all of them were made at the start, 4400 items at once, and
// every one of them listened to a game it did not show.
import QtQuick
import QtQuick.Layouts
Loader {
    property bool on: false
    property bool opened: false
    onOnChanged: if (on) opened = true
    Component.onCompleted: if (on) opened = true
    active: opened
    visible: on
    Layout.fillWidth: true
}
