// SPDX-License-Identifier: GPL-3.0-only
// 13.4: how the game went (summary.go), until it is closed or the next one
// starts. 14.0: the time you played is the main thing, the numbers follow.
// 17.0: a scene of its own over the last picture of that game.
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
    readonly property bool low: tall < 560
    readonly property string friendId: { const f = hub.friendNamed(s.friend); return f && !f.blocked ? f.id : "" }
    function shut() { hub.summarySeen = s.id; hub.leaveRole(); hub.go("home") }
    Layout.fillWidth: true
    Layout.preferredHeight: Math.max(tall, col.implicitHeight + numbers.height + 40)
    Column {
        id: col
        readonly property real room: sum.wide ? sum.width * 0.62 : sum.width
        width: room
        y: Math.max(0, (numbers.y - 20 - implicitHeight) * 0.55)
        spacing: 0
        LabelText { width: parent.width; color: hub.sub; font.pixelSize: 17; font.weight: Font.DemiBold; text: hub.tr("Игра окончена") + (sum.s.friend ? " · " + sum.s.friend : "") + " · " + (sum.s.role === "owner" ? hub.tr("вы показывали") : hub.tr("вы были в гостях")) }
        Item { width: 1; height: sum.low ? 4 : 10 }
        HeroTitle { room: col.room; most: hub.titleSize; text: hub.tr("Играли ") + (hub.spanOf(Math.max(60, sum.s.seconds)) || "") }
        Item { width: 1; height: sum.low ? 6 : 12 }
        LabelText {
            width: Math.min(parent.width, 680); wrapMode: Text.Wrap; font.pixelSize: sum.low || !sum.wide ? 17 : 21; lineHeight: 1.25
            color: sum.fine ? hub.sub : hub.warnInk
            text: hub.trGo(sum.s.verdict) + (sum.s.share && !sum.fine ? " " + hub.tr("Так было ") + sum.s.share + hub.tr(" % времени") + "." : "")
        }
        // 16.2: where most of the stalls broke, and that they came once a minute
        Repeater {
            model: [sum.s.place || "", sum.s.beat || ""].filter(t => t)
            LabelText { topPadding: 8; width: Math.min(parent.width, 680); wrapMode: Text.Wrap; font.pixelSize: 16; lineHeight: 1.2; color: hub.sub; text: hub.trGo(modelData) }
        }
        Item { width: 1; height: sum.low ? 18 : 30 }
        Flow {
            id: acts
            width: sum.width; spacing: 12
            readonly property int tall: sum.low ? 54 : 62
            Btn {
                objectName: "sumAgain"
                visible: sum.friendId !== ""; highlight: true; implicitHeight: acts.tall; glyph: sum.s.role === "owner" ? "phone" : "pad"
                text: hub.tr("Сыграть ещё"); onClicked: { hub.summarySeen = sum.s.id; sum.s.role === "owner" ? hub.friendShow(sum.friendId) : hub.friendJoin(sum.friendId) }
            }
            Btn { objectName: "sumClose"; implicitHeight: acts.tall; highlight: sum.friendId === ""; glyph: "check"; text: hub.tr("Готово"); onClicked: sum.shut() }
            ReportButton { implicitHeight: acts.tall; flat: true }
        }
    }
    Grid {
        id: numbers
        anchors { left: parent.left; bottom: parent.bottom; bottomMargin: 18 }
        columns: sum.width < 620 ? 2 : 4; columnSpacing: sum.width < 1000 ? 36 : 56; rowSpacing: 16
        Repeater {
            model: [
                { t: hub.tr("пинг"), v: String(sum.s.ping), u: hub.tr("мс"), n: hub.tr("до ") + sum.s.ping95 + hub.tr(" мс"), k: hub.grade(sum.s.ping, 45, 90) },
                { t: hub.tr("кадров в секунду"), v: String(Math.round(sum.s.fps)), u: "", n: hub.dec(sum.s.rate, 1) + hub.tr(" Мбит/с"), k: hub.grade(-sum.s.fps, -50, -28) },
                { t: hub.tr("потери"), v: hub.dec(sum.s.loss, 1), u: "%", n: sum.s.hurt ? hub.tr("видно было ") + sum.s.hurt + hub.tr(" с") : hub.tr("на картинке не видно"), k: hub.grade(sum.s.loss, 1.5, 5) },
                { t: hub.tr("обрывы связи"), v: String(sum.s.drops), u: "", n: sum.s.drops ? hub.tr("связь вернулась сама") : hub.tr("ни одного"), k: sum.s.drops ? (sum.s.drops > 2 ? "bad" : "warn") : "" }
            ]
            Column {
                spacing: 0
                readonly property color tone: modelData.k === "warn" ? hub.warnInk : modelData.k === "bad" ? hub.badInk : hub.ink
                Row { spacing: 6; HeadText { id: v; size: 40; lineHeight: 1; text: modelData.v; color: parent.parent.tone } LabelText { visible: modelData.u !== ""; anchors.baseline: v.baseline; text: modelData.u; font.pixelSize: 17; font.weight: Font.Bold; color: v.color } }
                LabelText { text: modelData.t; color: hub.sub; font.pixelSize: 15 }
                LabelText { text: modelData.n; color: hub.sub; font.pixelSize: 14 }
            }
        }
    }
}
