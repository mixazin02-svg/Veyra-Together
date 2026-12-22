// SPDX-License-Identifier: GPL-3.0-only
// 13.4: «Отчёт о проблеме» (report.go): one file for the author, no codes or keys in it.
import QtQuick
import QtQuick.Controls
import ".."
Btn {
    objectName: "problemReport"
    glyph: hub.rep.file ? "check" : hub.rep.error ? "warn" : "report"
    enabled: !hub.rep.busy
    text: hub.rep.busy ? hub.tr("Собираю отчёт…") : hub.rep.file ? hub.tr("Отчёт готов · показать файл") : hub.rep.error ? hub.trGo(hub.rep.error) : hub.tr("Отчёт о проблеме")
    ToolTip.visible: hovered; ToolTip.delay: 400
    ToolTip.text: hub.rep.file ? hub.rep.file : hub.tr("Соберёт файл с цифрами и событиями этого ПК. Кодов, ключей и паролей в нём нет.")
    onClicked: hub.repCall(hub.rep.file ? "report-show" : "report")
}
