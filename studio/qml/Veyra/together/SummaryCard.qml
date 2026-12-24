// SPDX-License-Identifier: GPL-3.0-only
// 13.4: how the game went (summary.go), until it is closed or the next one
// starts. 14.0: the time you played is the main thing, the numbers follow.
// 16.0: the wire between you rests, the plug is out.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Card {
    id: sum
    objectName: "summaryCard"
    // the last one stays while the card closes
    property var s: hub.summary || ({ seconds: 0, ping: 0, ping95: 0, loss: 0, fps: 0, rate: 0, hurt: 0, drops: 0, share: 0, side: "fine", verdict: "", friend: "", role: "guest" })
    readonly property bool fine: s.side === "fine"
    readonly property int minutes: Math.max(1, Math.round(s.seconds / 60))
    readonly property string friendId: { for (const f of (hub.fr.list || [])) if (s.friend && f.name === s.friend && !f.blocked) return f.id; return "" }
    Layout.fillWidth: true
    Layout.preferredHeight: col.implicitHeight + 64
    wash: hub.warnInk; washed: sum.fine ? 0 : 0.1
    IconBtn { anchors { right: parent.right; top: parent.top; topMargin: 20; rightMargin: sum.boxed ? 20 : 0 } glyph: "x"; solid: true; tip: hub.tr("Закрыть"); onClicked: hub.summarySeen = sum.s.id }
    Column {
        id: col
        anchors { left: parent.left; right: parent.right; top: parent.top; topMargin: 30; leftMargin: sum.inset; rightMargin: sum.inset }
        spacing: 0
        Item {
            anchors.horizontalCenter: parent.horizontalCenter
            width: Math.min(parent.width, 420); height: 96
            Cable {
                anchors.fill: parent; anchors.margins: -10
                thick: 15; a: hub.wireA; b: hub.kinOf(sum.s.friend).b; kind: hub.kinOf(sum.s.friend).kind; out: 1
                twin: true
                way: { const w = width - 20, m = 46; return [10 + 70, m, 10 + 0.24 * w, m, 10 + 0.36 * w, m + 44, 10 + 0.46 * w, m + 44, 10 + 0.60 * w, m + 44, 10 + 0.68 * w, m, 10 + w - 72, m] }
            }
            Socket { size: 76; name: hub.fr.me || "V" }
            Socket { anchors.right: parent.right; size: 76; name: sum.s.friend || ""; unknown: !sum.s.friend; asleep: true }
        }
        Item { width: 1; height: 16 }
        LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; color: hub.sub; font.pixelSize: 16; text: (sum.s.friend ? hub.tr("Игра окончена") + " · " + sum.s.friend : hub.tr("Игра окончена")) + " · " + (sum.s.role === "owner" ? hub.tr("вы показывали") : hub.tr("вы были в гостях")) }
        LabelText {
            width: parent.width; horizontalAlignment: Text.AlignHCenter; font.pixelSize: hub.narrow ? 48 : 72; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -2.4
            text: sum.minutes >= 60 ? Math.floor(sum.minutes / 60) + hub.tr(" ч ") + (sum.minutes % 60 ? sum.minutes % 60 + hub.tr(" мин") : "") : sum.minutes + hub.tr(" мин")
        }
        Item { width: 1; height: 6 }
        LabelText {
            anchors.horizontalCenter: parent.horizontalCenter; width: Math.min(parent.width, 600); horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; font.pixelSize: 17; lineHeight: 1.2
            color: sum.fine ? hub.sub : hub.warnInk
            text: hub.trGo(sum.s.verdict) + (sum.s.share && !sum.fine ? " " + hub.tr("Так было ") + sum.s.share + hub.tr(" % времени") + "." : "")
        }
        // 16.2: where most of the stalls broke, and that they came once a minute
        Repeater {
            model: [sum.s.place || "", sum.s.beat || ""].filter(t => t)
            LabelText {
                anchors.horizontalCenter: parent.horizontalCenter; topPadding: 8; width: Math.min(parent.width, 600)
                horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; font.pixelSize: 15; lineHeight: 1.2; color: hub.sub; text: hub.trGo(modelData)
            }
        }
        Item { width: 1; height: 30 }
        GridLayout {
            width: parent.width; columns: width < 560 ? 2 : 4; columnSpacing: 0; rowSpacing: 18
            Repeater {
                model: [
                    { t: hub.tr("Пинг"), v: sum.s.ping + hub.tr(" мс"), n: hub.tr("до ") + sum.s.ping95 + hub.tr(" мс"), k: hub.grade(sum.s.ping, 45, 90) },
                    { t: hub.tr("Кадры"), v: Math.round(sum.s.fps) + hub.tr(" к/с"), n: sum.s.rate.toFixed(1) + hub.tr(" Мбит/с"), k: hub.grade(-sum.s.fps, -50, -28) },
                    { t: hub.tr("Потери сети"), v: sum.s.loss.toFixed(1) + " %", n: sum.s.hurt ? hub.tr("видно было ") + sum.s.hurt + hub.tr(" с") : hub.tr("на картинке не видно"), k: hub.grade(sum.s.loss, 1.5, 5) },
                    { t: hub.tr("Обрывы связи"), v: String(sum.s.drops), n: sum.s.drops ? hub.tr("связь вернулась сама") : hub.tr("ни одного"), k: sum.s.drops ? (sum.s.drops > 2 ? "bad" : "warn") : "good" }
                ]
                Item {
                    Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.preferredHeight: 80
                    Rectangle { visible: index % parent.parent.columns > 0; width: 2; height: 52; y: 14; color: hub.hair }
                    Column {
                        width: parent.width - 12; x: 6; spacing: 2
                        LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: modelData.t; color: hub.sub; font.pixelSize: 14 }
                        LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: modelData.v; font.pixelSize: 26; font.letterSpacing: -0.8; font.weight: Font.DemiBold; font.family: hub.display; color: modelData.k === "warn" ? hub.warnInk : modelData.k === "bad" ? hub.badInk : hub.ink }
                        LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: modelData.n; color: hub.dim; font.pixelSize: 13 }
                    }
                }
            }
        }
        Item { width: 1; height: 30 }
        Row {
            anchors.horizontalCenter: parent.horizontalCenter; spacing: 10
            Btn {
                visible: sum.friendId !== ""; highlight: true; implicitHeight: 56; glyph: sum.s.role === "owner" ? "cast" : "pad"
                text: hub.tr("Сыграть ещё"); onClicked: { hub.summarySeen = sum.s.id; sum.s.role === "owner" ? hub.friendShow(sum.friendId) : hub.friendJoin(sum.friendId) }
            }
            ReportButton { implicitHeight: 56 }
        }
    }
}
