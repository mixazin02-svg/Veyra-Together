// SPDX-License-Identifier: GPL-3.0-only
// 13.4: how the game went (summary.go), until it is closed or the next one starts.
// 18.0: a board: how long, and the numbers of the evening beside it.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Item {
    id: sum
    objectName: "summaryCard"
    property real tall: 560
    // the last one stays while the page changes
    property var s: hub.summary || ({ seconds: 0, ping: 0, ping95: 0, loss: 0, fps: 0, rate: 0, hurt: 0, drops: 0, share: 0, side: "fine", verdict: "", friend: "", role: "guest" })
    readonly property bool fine: s.side === "fine"
    readonly property bool wide: width >= 760
    readonly property var friend: hub.friendNamed(s.friend)
    readonly property string friendId: friend && !friend.blocked ? friend.id : ""
    function shut() { hub.summarySeen = s.id; hub.leaveRole(); hub.go("home") }
    Layout.fillWidth: true
    Layout.preferredHeight: wide ? Math.max(tall, 460, col.height + 120) : board.y + board.height
    Card {
        id: main
        readonly property int pad: hub.slim ? 22 : 36
        width: sum.wide ? Math.round((sum.width - hub.gap) * (sum.width > 1040 ? 0.58 : 0.565)) : sum.width
        height: sum.wide ? sum.height : col.height + 150
        Wave {
            anchors.fill: parent; who: sum.friendId
            hole: Qt.rect(-40, -40, head.x + head.implicitWidth + 60, head.y + 74); soft: 50
            pitch: Math.max(8, Math.min(14, Math.round(main.width / 78)))
            below: Qt.point(Math.max(0.12, col.y / main.height - 0.1), Math.min(0.98, (col.y + span.height) / main.height))
        }
        LabelText { id: head; x: main.pad; y: hub.slim ? 20 : 28; width: parent.width - 2 * x; font.pixelSize: 15; font.weight: Font.DemiBold; text: hub.tr("Игра окончена") + (sum.s.friend ? " · " + sum.s.friend : "") + " · " + (sum.s.role === "owner" ? hub.tr("вы показывали") : hub.tr("вы были в гостях")) }
        Column {
            id: col
            x: main.pad; width: main.width - 2 * main.pad; y: main.height - height - (hub.slim ? 20 : 30)
            spacing: hub.slim ? 12 : 16
            DotTitle { id: span; room: col.width; most: Math.min(main.width * 0.14, main.height * 0.2); least: 36; text: hub.spanOf(Math.max(60, sum.s.seconds)) }
            LabelText {
                width: Math.min(parent.width, 700); wrapMode: Text.Wrap; font.pixelSize: 16; lineHeight: 1.22
                color: sum.fine ? hub.sub : hub.warnInk
                text: hub.trGo(sum.s.verdict) + (sum.s.share && !sum.fine ? " " + hub.tr("Так было ") + sum.s.share + hub.tr(" % времени") + "." : "")
            }
            // 16.2: where most of the stalls broke, and that they came once a minute
            Repeater {
                model: [sum.s.place || "", sum.s.beat || ""].filter(t => t)
                LabelText { width: Math.min(col.width, 700); wrapMode: Text.Wrap; font.pixelSize: 15; lineHeight: 1.2; color: hub.sub; text: hub.trGo(modelData) }
            }
            Flow {
                id: acts
                width: parent.width; spacing: 8
                readonly property int tall: main.height < 520 ? 48 : 54
                Btn {
                    objectName: "sumAgain"
                    visible: sum.friendId !== ""; highlight: true; implicitHeight: acts.tall
                    text: hub.tr("Сыграть ещё"); onClicked: { hub.summarySeen = sum.s.id; sum.s.role === "owner" ? hub.friendShow(sum.friendId) : hub.friendJoin(sum.friendId) }
                }
                Btn { objectName: "sumClose"; implicitHeight: acts.tall; highlight: sum.friendId === ""; text: hub.tr("Готово"); onClicked: sum.shut() }
                ReportButton { implicitHeight: acts.tall; flat: true }
            }
        }
    }
    Board {
        id: board
        main: main; wide: sum.wide; tall: 480
        PingTile { width: board.half; height: board.h1; ms: sum.s.ping; note: hub.tr("мс, бывало до ") + sum.s.ping95 }
        NumberTile { x: board.x2; width: board.half; height: board.h1; title: hub.tr("Кадры"); number: String(Math.round(sum.s.fps)); note: hub.dec(sum.s.rate, 1) + hub.tr(" Мбит/с"); grade: hub.grade(-sum.s.fps, -50, -28) }
        NumberTile { y: board.y2; width: board.half; height: board.h2; title: hub.tr("Потери"); number: hub.dec(sum.s.loss, 1); unit: "%"; note: sum.s.hurt ? hub.tr("видно было ") + sum.s.hurt + hub.tr(" с") : hub.tr("на картинке не видно"); grade: hub.grade(sum.s.loss, 1.5, 5) }
        NumberTile { x: board.x2; y: board.y2; width: board.half; height: board.h2; title: hub.tr("Обрывы связи"); number: String(sum.s.drops); note: sum.s.drops ? hub.tr("связь вернулась сама") : hub.tr("ни одного"); grade: sum.s.drops ? (sum.s.drops > 2 ? "bad" : "warn") : "" }
        WeekTile { y: board.y3; width: board.width; height: board.h3; f: sum.friend }
    }
}
