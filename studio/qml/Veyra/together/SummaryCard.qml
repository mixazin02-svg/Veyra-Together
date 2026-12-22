// SPDX-License-Identifier: GPL-3.0-only
// 13.4: what the game was like (summary.go): shown when a session ends.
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
    Layout.preferredHeight: col.implicitHeight + 48
    radius: 26
    wash: fine ? hub.mint : hub.warnInk; washed: hub.light ? 0.16 : 0.1
    Column {
        id: col
        anchors { left: parent.left; right: parent.right; top: parent.top; margins: 24 }
        spacing: 16
        Row {
            width: parent.width; spacing: 14
            Avatar { id: face; visible: !!sum.s.friend; size: 46; name: sum.s.friend || "" }
            Column {
                width: parent.width - (face.visible ? 60 : 0) - 52; spacing: 3
                anchors.verticalCenter: parent.verticalCenter
                LabelText { width: parent.width; text: hub.tr("Игра окончена"); font.pixelSize: 22; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.4 }
                LabelText {
                    width: parent.width; color: hub.sub; font.pixelSize: 14
                    text: (sum.minutes >= 60 ? Math.floor(sum.minutes / 60) + hub.tr(" ч ") + (sum.minutes % 60 ? sum.minutes % 60 + hub.tr(" мин") : "") : sum.minutes + hub.tr(" мин"))
                        + (sum.s.friend ? " · " + sum.s.friend : "") + " · " + (sum.s.role === "owner" ? hub.tr("вы показывали") : hub.tr("вы были в гостях"))
                }
            }
            IconBtn { anchors.verticalCenter: parent.verticalCenter; glyph: "x"; tip: hub.tr("Закрыть"); onClicked: hub.summarySeen = sum.s.id }
        }
        GridLayout {
            width: parent.width; columns: width < 560 ? 2 : 4; columnSpacing: 10; rowSpacing: 10
            Repeater {
                model: [
                    { t: hub.tr("Пинг"), v: sum.s.ping + hub.tr(" мс"), n: hub.tr("до ") + sum.s.ping95 + hub.tr(" мс"), k: hub.grade(sum.s.ping, 45, 90) },
                    { t: hub.tr("Кадры"), v: Math.round(sum.s.fps) + hub.tr(" к/с"), n: sum.s.rate.toFixed(1) + hub.tr(" Мбит/с"), k: hub.grade(-sum.s.fps, -50, -28) },
                    { t: hub.tr("Потери сети"), v: sum.s.loss.toFixed(1) + " %", n: sum.s.hurt ? hub.tr("видно было ") + sum.s.hurt + hub.tr(" с") : hub.tr("на картинке не видно"), k: hub.grade(sum.s.loss, 1.5, 5) },
                    { t: hub.tr("Обрывы связи"), v: String(sum.s.drops), n: sum.s.drops ? hub.tr("связь вернулась сама") : hub.tr("ни одного"), k: sum.s.drops ? (sum.s.drops > 2 ? "bad" : "warn") : "good" }
                ]
                Rectangle {
                    Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.preferredHeight: 82; radius: 16
                    color: hub.light ? "#99ffffff" : Qt.rgba(hub.well.r, hub.well.g, hub.well.b, 0.75)
                    Column {
                        anchors { left: parent.left; right: parent.right; verticalCenter: parent.verticalCenter; leftMargin: 14; rightMargin: 10 }
                        spacing: 2
                        LabelText { text: modelData.t; color: hub.dim; font.pixelSize: 12 }
                        LabelText { text: modelData.v; font.pixelSize: 20; font.weight: Font.DemiBold; font.family: hub.display; color: modelData.k === "warn" ? hub.warnInk : modelData.k === "bad" ? hub.badInk : hub.ink }
                        LabelText { width: parent.width; text: modelData.n; color: hub.dim; font.pixelSize: 12 }
                    }
                }
            }
        }
        Note {
            kind: sum.fine ? "good" : "warn"
            title: sum.s.share && !sum.fine ? hub.tr("Больше всего мешало") + " · " + sum.s.share + hub.tr(" % времени") : hub.trGo(sum.s.verdict)
            text: sum.s.share && !sum.fine ? hub.trGo(sum.s.verdict) : ""
        }
        Flow {
            width: parent.width; spacing: 9
            Btn {
                visible: sum.friendId !== ""; highlight: true; glyph: sum.s.role === "owner" ? "cast" : "right"
                text: hub.tr("Сыграть ещё"); onClicked: { hub.summarySeen = sum.s.id; sum.s.role === "owner" ? hub.friendShow(sum.friendId) : hub.friendJoin(sum.friendId) }
            }
            ReportButton { flat: sum.fine }
        }
    }
}
