// SPDX-License-Identifier: GPL-3.0-only
// 11.10: what works in the owner's session right now. 13.4: before a session
// the check (CheckCard.qml) does this job.
import QtQuick
import ".."
Column {
    id: check
    objectName: "readiness"
    spacing: 14
    readonly property var o: hub.ow
    readonly property bool sourceOn: typeof veyra !== "undefined" && !!veyra && !!veyra.hasSource && !!veyra.running
    readonly property string sound: o.audioState || ""
    readonly property bool linked: o.xbox === "ready" || !!(o.oberon && o.oberon.ready)
    readonly property bool received: !!o.armed && o.inputAgeMs >= 0 && o.inputAgeMs < 1500
    Repeater {
        model: [
            { i: "video", ok: check.sourceOn || o.phase === "live", t: hub.tr("Видео"), line: o.rate ? (o.vheight || o.height || 1080) + "p" + (o.vfps || "") + " · " + hub.dec(o.rate, 1) + hub.tr(" Мбит/с") + (o.encoder ? " · " + o.encoder : "") + (o.vcodec ? " · " + (o.vcodec === "av1" ? "AV1" : o.vcodec === "hevc" ? "H.265" : "H.264") : "") : check.sourceOn ? hub.tr("идёт в Veyra") : hub.tr("запустите видео с карты захвата") },
            { i: "sound", ok: check.sound === "signal" && !o.guestSilent && !o.guestMuted, t: hub.tr("Звук игры"), line: check.sound === "silent" ? hub.tr("тишина — проверьте громкость игры") : check.sound === "waiting" ? hub.tr("Veyra не отдаёт звук — проверьте её выход") : check.sound !== "signal" ? hub.tr("ещё не идёт") : !o.guestPad || !o.audio ? hub.tr("идёт") : !o.guestAudio ? hub.tr("ждём ответа от друга") : o.guestMuted ? hub.tr("доходит, но друг выключил его у себя") : o.guestSilent ? hub.tr("доходит, но у друга тишина") : hub.tr("друг слышит") },
            { i: "pad", ok: !!o.guestPad, t: hub.tr("Геймпад друга"), line: o.guestPad ? o.guestPad + (o.guestFocus === false ? hub.tr(" · друг свернул окно игры") : "") : hub.tr("не подключён") },
            { i: "swap", ok: check.linked && (!o.armed || check.received), t: hub.tr("Управление"), line: !check.linked ? hub.tr("подключите Xbox V2 или Oberon") : !o.armed ? hub.tr("у вас · Xbox готов") : check.received ? hub.tr("у друга · нажатия доходят") : hub.tr("у друга · нажатий пока нет") }
        ]
        Item {
            required property var modelData
            width: check.width; height: Math.max(44, words.implicitHeight)
            Rectangle {
                id: tag
                width: 44; height: 44; radius: 12
                color: modelData.ok ? hub.raised : Qt.rgba(hub.warnInk.r, hub.warnInk.g, hub.warnInk.b, 0.16)
                NavIcon { anchors.centerIn: parent; width: 22; height: 22; name: modelData.i; color: modelData.ok ? hub.ink : hub.warnInk }
            }
            Column {
                id: words
                anchors { left: tag.right; leftMargin: 16; right: parent.right; verticalCenter: parent.verticalCenter }
                spacing: 0
                LabelText { width: parent.width; text: modelData.t; font.pixelSize: 14; color: hub.sub }
                LabelText { width: parent.width; wrapMode: Text.Wrap; text: modelData.line; font.pixelSize: 16; font.weight: Font.Bold; color: modelData.ok ? hub.ink : hub.warnInk }
            }
        }
    }
    // how loud the game is now
    Rectangle {
        width: parent.width; height: 6; radius: 3; color: hub.raised; visible: !!check.o.audio
        Rectangle { width: Math.max(6, parent.width * Math.min(100, check.o.level || 0) / 100); height: 6; radius: 3; color: hub.mintInk; Behavior on width { enabled: hub.motion; NumberAnimation { duration: 260 } } }
    }
}
