// SPDX-License-Identifier: GPL-3.0-only
// 18.0: the gamepad of this PC and its charge
import QtQuick
import ".."
Tile {
    id: pt
    objectName: "padTile"
    readonly property var pad0: hub.guestPad
    readonly property bool wired: !!pad0 && pad0.power === 2
    readonly property int charge: pad0 && !wired && typeof pad0.battery === "number" && pad0.battery >= 0 ? pad0.battery : -1
    title: hub.tr("Геймпад"); leads: "pad"
    says: title + ", " + note.text
    Digits { id: led; x: pt.pad; y: pt.top0 + Math.max(0, (pt.height - pt.top0 - pt.pad - 18 - height) / 2); text: !pt.pad0 ? "-" : pt.charge >= 0 ? pt.charge + "%" : pt.wired ? "USB" : "OK"; size: pt.height < 130 ? 28 : 35; color: pt.pad0 ? hub.ink : hub.dim }
    DotBar { visible: pt.charge >= 0 && pt.width > led.width + width + 2 * pt.pad + 12; columns: 6; rows: 4; one: 100 / 24; pitch: pt.height < 130 ? 7 : 9; value: pt.charge; color: pt.charge <= 15 ? hub.badInk : hub.blue; x: pt.width - pt.pad - width; anchors.verticalCenter: led.verticalCenter }
    LabelText { id: note; x: pt.pad; y: pt.height - pt.pad - height + 3; width: pt.width - 2 * pt.pad; font.pixelSize: 13; color: hub.sub; text: !pt.pad0 ? hub.tr("не подключён") : (pt.pad0.name || "").replace(/ ?Wireless Controller/, "") || hub.tr("подключён") }
}
