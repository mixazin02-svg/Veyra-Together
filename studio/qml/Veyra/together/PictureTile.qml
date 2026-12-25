// SPDX-License-Identifier: GPL-3.0-only
// 18.0: what a friend gets from you: the size and the frames a second
import QtQuick
import ".."
Tile {
    id: pt
    title: hub.tr("Картинка"); leads: "video"
    says: title + " " + hub.ownHeight + "p" + hub.ownFps
    Digits { x: pt.pad; y: pt.top0 + Math.max(0, (pt.height - pt.top0 - pt.pad - 18 - height) / 2); text: hub.ownHeight + "p" + hub.ownFps; size: pt.height < 130 ? 28 : 35; room: pt.width - 2 * pt.pad }
    LabelText { x: pt.pad; y: pt.height - pt.pad - height + 3; width: pt.width - 2 * pt.pad; font.pixelSize: 13; color: hub.sub; text: (hub.sourceOn ? hub.tr("игра идёт в Veyra") : hub.tr("в Veyra пока пусто")) + (hub.ownCodec !== "auto" ? ", " + hub.codecName(hub.ownCodec) : "") }
}
