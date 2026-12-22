// SPDX-License-Identifier: GPL-3.0-only
// 13.4: how the game went (summary.go), until it is closed or the next one
// starts. 14.0: the time you played is the main thing, the numbers follow.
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
    radius: 30
    StageGlow { anchors.fill: parent; radius: sum.radius; cy: 0.15; tone: sum.fine ? hub.mint : hub.warnInk; strength: 0.85 }
    IconBtn { anchors { right: parent.right; top: parent.top; margins: 16 } glyph: "x"; tip: hub.tr("Закрыть"); onClicked: hub.summarySeen = sum.s.id }
    Column {
        id: col
        anchors { left: parent.left; right: parent.right; top: parent.top; topMargin: 32; leftMargin: 28; rightMargin: 28 }
        spacing: 0
        Row {
            anchors.horizontalCenter: parent.horizontalCenter; spacing: -12
            Avatar { size: 58; name: hub.fr.me || "V" }
            Avatar { visible: !!sum.s.friend; size: 58; name: sum.s.friend || "" }
        }
        Item { width: 1; height: 16 }
        LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; color: hub.sub; text: (sum.s.friend ? hub.tr("Игра окончена") + " · " + sum.s.friend : hub.tr("Игра окончена")) + " · " + (sum.s.role === "owner" ? hub.tr("вы показывали") : hub.tr("вы были в гостях")) }
        LabelText {
            width: parent.width; horizontalAlignment: Text.AlignHCenter; font.pixelSize: 46; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -1.4
            text: sum.minutes >= 60 ? Math.floor(sum.minutes / 60) + hub.tr(" ч ") + (sum.minutes % 60 ? sum.minutes % 60 + hub.tr(" мин") : "") : sum.minutes + hub.tr(" мин")
        }
        Item { width: 1; height: 6 }
        LabelText {
            anchors.horizontalCenter: parent.horizontalCenter; width: Math.min(parent.width, 600); horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; font.pixelSize: 15; lineHeight: 1.15
            color: sum.fine ? hub.sub : hub.warnInk
            text: hub.trGo(sum.s.verdict) + (sum.s.share && !sum.fine ? " " + hub.tr("Так было ") + sum.s.share + hub.tr(" % времени") + "." : "")
        }
        Item { width: 1; height: 26 }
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
                    Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.preferredHeight: 66
                    Rectangle { visible: index % parent.parent.columns > 0; width: 1; height: 44; y: 11; color: hub.ink; opacity: 0.1 }
                    Column {
                        width: parent.width - 12; x: 6; spacing: 2
                        LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: modelData.t; color: hub.dim; font.pixelSize: 12 }
                        LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: modelData.v; font.pixelSize: 22; font.weight: Font.DemiBold; font.family: hub.display; color: modelData.k === "warn" ? hub.warnInk : modelData.k === "bad" ? hub.badInk : hub.ink }
                        LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: modelData.n; color: hub.dim; font.pixelSize: 12 }
                    }
                }
            }
        }
        Item { width: 1; height: 26 }
        Row {
            anchors.horizontalCenter: parent.horizontalCenter; spacing: 10
            Btn {
                visible: sum.friendId !== ""; highlight: true; implicitHeight: 46; glyph: sum.s.role === "owner" ? "cast" : "pad"
                text: hub.tr("Сыграть ещё"); onClicked: { hub.summarySeen = sum.s.id; sum.s.role === "owner" ? hub.friendShow(sum.friendId) : hub.friendJoin(sum.friendId) }
            }
            ReportButton { implicitHeight: 46 }
        }
    }
}
