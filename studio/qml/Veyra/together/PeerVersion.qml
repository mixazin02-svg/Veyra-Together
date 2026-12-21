// SPDX-License-Identifier: GPL-3.0-only
// 13.3: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import ".."
// The other PC runs a different Together: what that costs and who updates.
Rectangle {
    id: pv
    objectName: "peerVersion"
    readonly property var st: hub.owning ? hub.ow : hub.gs
    readonly property bool mine: st.peerAge === "new" // this PC is the older one
    visible: hub.liveNow && (st.peerAge === "old" || mine)
    height: visible ? col.implicitHeight + 24 : 0
    radius: 14
    color: hub.light ? "#fff1dc" : "#3a2a12"
    border.color: hub.light ? "#f0c27a" : "#7a5522"
    Column {
        id: col
        anchors { left: parent.left; right: parent.right; verticalCenter: parent.verticalCenter; margins: 14 }
        spacing: 8
        LabelText {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 14; font.weight: Font.DemiBold
            color: hub.light ? "#7a4500" : "#f3ca93"
            text: (pv.mine ? hub.tr("У друга Together новее вашей") : hub.tr("У друга старая версия Together")) + (pv.st.peer ? " · " + pv.st.peer : "")
        }
        LabelText {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.sub
            text: pv.mine ? hub.tr("Обновитесь после сеанса: защита от потерь работает в полную силу, только когда версии одинаковые.")
                          : hub.tr("Играть можно, но на плохой сети картинка будет хуже. Попросите друга обновиться: «Обновления» → «Проверить сейчас».")
        }
        Btn { objectName: "peerUpdate"; visible: pv.mine; glyph: "right"; text: hub.tr("Обновления"); onClicked: hub.go("updates") }
    }
}
