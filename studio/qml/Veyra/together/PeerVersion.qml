// SPDX-License-Identifier: GPL-3.0-only
// 13.3: part of the Together shell (together/Shell.qml); "hub" is the shell.
// The other PC runs a different Together: what that costs and who updates.
import QtQuick
import ".."
Note {
    id: pv
    objectName: "peerVersion"
    readonly property var st: hub.owning ? hub.ow : hub.gs
    readonly property bool mine: st.peerAge === "new" // this PC is the older one
    visible: hub.liveNow && (st.peerAge === "old" || mine)
    kind: "warn"
    title: (pv.mine ? hub.tr("У друга Together новее вашей") : hub.tr("У друга старая версия Together")) + (pv.st.peer ? " · " + pv.st.peer : "")
    text: pv.mine ? hub.tr("Обновитесь после сеанса: защита от потерь работает в полную силу, только когда версии одинаковые.")
                  : hub.tr("Играть можно, но на плохой сети картинка будет хуже. Попросите друга обновиться: «Обновления» → «Проверить сейчас».")
    action: pv.mine ? hub.tr("Обновления") : ""
    onActed: hub.go("updates")
}
