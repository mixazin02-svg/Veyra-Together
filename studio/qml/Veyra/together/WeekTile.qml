// SPDX-License-Identifier: GPL-3.0-only
// 18.0: the last seven days with a friend, a dot is ten minutes (more, when a day would not fit)
import QtQuick
import Together 1.0
import ".."
Tile {
    id: wt
    objectName: "weekTile"
    property var f: null
    readonly property var days: hub.weekOf(f)
    readonly property real sum: days.reduce((a, b) => a + b, 0)
    readonly property int rows: height < 150 ? 3 : 4
    readonly property int one: { const m = Math.max.apply(null, days); for (const n of [10, 15, 20, 30, 60]) if (m <= n * rows * 3) return n; return 120 }
    readonly property real pitch: Math.max(6, Math.floor(Math.min((width - 2 * pad) / 27, (height - top0 - pad - 20) / rows, 18)))
    title: hub.tr("Вместе за неделю")
    aside: sum < 1 ? hub.tr("ещё не играли") : width < 400 ? hub.spanOf(sum * 60) : hub.tr("точка — ") + one + hub.tr(" мин, всего ") + hub.spanOf(sum * 60)
    says: title + ", " + (sum < 1 ? aside : hub.spanOf(sum * 60))
    Repeater {
        model: 7
        Item {
            x: wt.pad + index * (wt.width - 2 * wt.pad - width) / 6; y: wt.top0 + 4 + Math.max(0, (wt.height - wt.top0 - wt.pad - 22 - day.height) / 2); width: day.width
            DotGrid {
                id: day
                columns: 3; rows: wt.rows; pitch: wt.pitch; rest: hub.unlit; palette: [String(hub.toneOf(wt.f ? wt.f.id : ""))]
                cells: {
                    const n = Math.ceil(wt.days[index] / wt.one - 0.3)
                    let s = ""
                    for (let r = rows - 1; r >= 0; r--) for (let c = 0; c < 3; c++) s += r * 3 + c < n ? "0" : "-"
                    return s
                }
            }
            LabelText { x: (day.width - width) / 2; y: day.height + 4; text: hub.dayLetter(6 - index); font.pixelSize: 13; color: index === 6 ? hub.ink : hub.sub }
        }
    }
}
