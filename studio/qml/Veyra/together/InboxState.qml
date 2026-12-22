// SPDX-License-Identifier: GPL-3.0-only
// 12.1: whether friend requests to this PC's code can arrive right now
import QtQuick
import ".."
Row {
    objectName: "friendInbox"
    spacing: 7
    readonly property int st: !hub.fr.online ? 0 : hub.fr.inbox ? 2 : 1
    Rectangle { width: 7; height: 7; radius: 3.5; anchors.verticalCenter: parent.verticalCenter; color: parent.st === 2 ? hub.mintInk : parent.st === 1 ? hub.warnInk : hub.dim }
    LabelText { text: parent.st === 2 ? hub.tr("вы в сети") : parent.st === 1 ? hub.tr("подключаемся…") : hub.tr("нет связи"); font.pixelSize: 13; color: hub.dim }
}
