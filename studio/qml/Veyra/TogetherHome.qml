// SPDX-License-Identifier: GPL-3.0-only
import QtQuick

// 11.0: the Together screen lives in together/ (Shell.qml and one file per
// part); this wrapper is what sync_home.py inlines into HomePage.qml.
Rectangle {
    property var vyTogether: null
    property var vyView: null
    id: togetherHub
    signal page(string route)
    signal classic()
    color: "transparent"
    Loader {
        id: togetherShell
        anchors.fill: parent
        source: Qt.resolvedUrl("together/Shell.qml")
        onLoaded: {
            item.vyTogether = Qt.binding(() => togetherHub.vyTogether)
            item.vyView = Qt.binding(() => togetherHub.vyView)
            item.page.connect(route => togetherHub.page(route))
            item.classic.connect(() => togetherHub.classic())
        }
        onStatusChanged: if (status === Loader.Error) console.warn("Together shell failed to load")
    }
}
