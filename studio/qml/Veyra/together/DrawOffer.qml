// SPDX-License-Identifier: GPL-3.0-only
// 17.1: the processor draws the screens: "2D" was chosen here once, or Veyra was
// started past Veyra.exe. Everything moves in jerks then, and nobody looks for the
// reason in the settings. Asked until it is answered; the answer is in view.json.
import QtQuick
import QtQuick.Layouts
Note {
    objectName: "drawOffer"
    visible: hub.section === "home" && hub.softDraw && hub.drawKept === false && !hub.sessionUp && !hub.summaryUp && !hub.upBusy
        && !!hub.vyView && typeof hub.vyView.restart === "function" && typeof hub.vyView.saveUiBackend === "function"
    Layout.fillWidth: true; Layout.maximumWidth: 860; Layout.preferredHeight: visible ? implicitHeight : 0
    kind: "info"
    title: hub.tr("Экраны рисует процессор, поэтому всё движется рывками")
    text: hub.tr("Видеокарта сделает это быстрее. Veyra перезапустится. Вернуть как было можно в «Настройках».")
    action: hub.tr("Перейти на видеокарту")
    actionGlyph: "reset"
    other: hub.tr("Оставить")
    onActed: if (hub.vyView.saveUiBackend("d3d11")) hub.vyView.restart()
    onDeclined: hub.drawCall("keep")
}
