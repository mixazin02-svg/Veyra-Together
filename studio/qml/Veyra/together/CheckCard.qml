// SPDX-License-Identifier: GPL-3.0-only
// 13.4: the check before a game by one button (precheck.go): what works, what
// does not, and the way to fix it.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Item {
    id: cc
    objectName: "checkCard"
    // "owner", "guest", or "" to ask who is going to show
    property string role: ""
    readonly property string now: { for (const x of items) if (x.state === "wait") return names[x.id] || ""; return "" }
    readonly property string shown: role || hub.chk.role || ""
    readonly property var items: !role || hub.chk.role === role ? hub.chk.items || [] : []
    readonly property bool running: hub.chk.running && items.length > 0
    readonly property int bad: items.filter(x => x.state === "bad").length
    readonly property int warn: items.filter(x => x.state === "warn").length
    readonly property real pairW: col.width > 380 ? Math.min(240, (col.width - 10) / 2) : col.width
    readonly property bool done: items.length > 0 && !running
    readonly property var names: ({ source: hub.tr("Видео"), encoder: hub.tr("Сжатие видео"), sound: hub.tr("Звук игры"), control: "Xbox", meeting: hub.tr("Встреча с друзьями"), path: hub.tr("Соединение"), version: hub.tr("Версия"), pad: hub.tr("Геймпад"), speaker: hub.tr("Звук у вас"), decoder: hub.tr("Показ видео") })
    function fix(where) {
        if (where === "source") veyra.openCaptureDialog()
        else if (where === "xbox") veyra.openXboxDialog()
        else hub.go(where)
    }
    Layout.fillWidth: true
    Layout.preferredHeight: col.implicitHeight + 26
    implicitHeight: col.implicitHeight
    Column {
        id: col
        width: parent.width
        spacing: 18
        Column {
            width: parent.width - (cc.role ? 0 : 50); spacing: 6 // the sheet has its way out in the corner
            HeadText {
                width: parent.width; size: 24; wrapMode: Text.Wrap; maximumLineCount: 2
                text: cc.running ? hub.tr("Проверяю…") : !cc.done ? hub.tr("Готовы к игре?") : cc.bad ? hub.tr("Сначала исправьте это") : cc.warn ? hub.tr("Играть можно") : hub.tr("Всё готово к игре")
            }
            LabelText {
                width: parent.width; wrapMode: Text.Wrap; color: hub.sub; font.pixelSize: 15; lineHeight: 1.2
                text: cc.done && !cc.running ? (cc.bad || cc.warn ? hub.tr("Стоит посмотреть: ") + (cc.bad + cc.warn) : hub.tr("Проверено: ") + cc.items.length) : cc.running && cc.now ? cc.now : hub.tr("Проверю видео, звук, геймпад и связь за несколько секунд.")
            }
        }
        // how far the check has come; when it is over, how it went
        Rectangle {
            visible: cc.items.length > 0
            width: parent.width; height: 6; radius: 3; color: hub.raised
            Rectangle {
                readonly property real p: cc.items.length ? cc.items.filter(x => x.state !== "wait").length / cc.items.length : 0
                width: Math.max(6, parent.width * p); height: 6; radius: 3
                color: cc.running ? hub.solid : cc.bad ? hub.badInk : cc.warn ? hub.warnInk : hub.mintInk
                Behavior on width { enabled: hub.motion; NumberAnimation { duration: 320; easing.type: Easing.OutCubic } }
            }
        }
        Repeater {
            model: cc.items.length
            Item {
                id: line
                readonly property var it: cc.items[index] || ({ id: "", state: "wait", text: "" })
                // all is well: one line is enough; the rest says what to do
                readonly property bool calm: it.state === "ok" || it.state === "wait"
                width: col.width; height: body.implicitHeight
                Item {
                    width: 24; height: 24; y: 0
                    Spinner { anchors.centerIn: parent; on: line.it.state === "wait"; size: 17; color: hub.dim }
                    NavIcon { id: mark; anchors.centerIn: parent; visible: line.it.state !== "wait"; onVisibleChanged: if (visible && hub.motion) pop.restart(); NumberAnimation { id: pop; target: mark; property: "scale"; from: 0.3; to: 1; duration: 260; easing.type: Easing.OutBack } width: 21; height: 21; name: line.it.state === "ok" ? "check" : line.it.state === "warn" ? "warn" : "x"; color: line.it.state === "ok" ? hub.mintInk : line.it.state === "warn" ? hub.warnInk : hub.badInk }
                }
                Column {
                    id: body
                    x: 36; width: parent.width - 36; spacing: 6
                    RowLayout {
                        width: parent.width; spacing: 8
                        LabelText { text: cc.names[line.it.id] || line.it.id; font.weight: Font.Bold; font.pixelSize: 16; color: line.it.state === "wait" ? hub.dim : hub.ink }
                        LabelText { Layout.fillWidth: true; horizontalAlignment: Text.AlignRight; text: line.it.note || ""; color: hub.sub; font.pixelSize: 14 }
                    }
                    LabelText { visible: !line.calm; width: parent.width; wrapMode: Text.Wrap; text: hub.trGo(line.it.text); font.pixelSize: 15; color: hub.sub; lineHeight: 1.18 }
                    Btn {
                        visible: !line.calm && !!line.it.fix; implicitHeight: 42; highlight: line.it.state === "bad"; glyph: "right"
                        text: ({ source: hub.tr("Карта захвата"), xbox: "Xbox V2", net: hub.tr("Сеть"), pad: hub.tr("Проверка геймпада"), video: hub.tr("Видео и звук"), updates: hub.tr("Обновления") })[line.it.fix] || hub.tr("Открыть")
                        onClicked: cc.fix(line.it.fix)
                    }
                }
            }
        }
        Flow {
            width: parent.width; spacing: 10
            Btn { objectName: "checkOwner"; width: cc.role || cc.done ? implicitWidth : cc.pairW; visible: !cc.running && (cc.role === "owner" || !cc.role); implicitHeight: 48; glyph: cc.done && cc.shown === "owner" ? "reset" : "cast"; text: cc.role || cc.done && cc.shown === "owner" ? (cc.done ? hub.tr("Проверить ещё раз") : hub.tr("Проверить")) : hub.tr("Я показываю"); onClicked: hub.check("owner") }
            Btn { objectName: "checkGuest"; width: cc.role || cc.done ? implicitWidth : cc.pairW; visible: !cc.running && (cc.role === "guest" || !cc.role); implicitHeight: 48; glyph: cc.done && cc.shown === "guest" ? "reset" : "pad"; text: cc.role || cc.done && cc.shown === "guest" ? (cc.done ? hub.tr("Проверить ещё раз") : hub.tr("Проверить")) : hub.tr("Я подключаюсь"); onClicked: hub.check("guest") }
        }
    }
}
