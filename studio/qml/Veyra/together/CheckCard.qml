// SPDX-License-Identifier: GPL-3.0-only
// 13.4: the check before a game by one button (precheck.go): what works, what
// does not, and the way to fix it.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
Card {
    id: cc
    objectName: "checkCard"
    // "owner", "guest", or "" to ask who is going to show
    property string role: ""
    readonly property string shown: role || hub.chk.role || ""
    readonly property var items: !role || hub.chk.role === role ? hub.chk.items || [] : []
    readonly property bool running: hub.chk.running && items.length > 0
    readonly property int bad: items.filter(x => x.state === "bad").length
    readonly property int warn: items.filter(x => x.state === "warn").length
    readonly property real pairW: col.width > 380 ? Math.min(220, (col.width - 9) / 2) : col.width
    readonly property bool done: items.length > 0 && !running
    readonly property var names: ({ source: hub.tr("Видео"), encoder: hub.tr("Сжатие видео"), sound: hub.tr("Звук игры"), control: "Xbox", meeting: hub.tr("Встреча с друзьями"), path: hub.tr("Соединение"), version: hub.tr("Версия"), pad: hub.tr("Геймпад"), speaker: hub.tr("Звук у вас"), decoder: hub.tr("Показ видео") })
    function fix(where) {
        if (where === "source") veyra.openCaptureDialog()
        else if (where === "xbox") veyra.openXboxDialog()
        else hub.go(where)
    }
    Layout.fillWidth: true
    Layout.preferredHeight: col.implicitHeight + 44
    implicitHeight: col.implicitHeight + 44
    Column {
        id: col
        anchors { left: parent.left; right: parent.right; top: parent.top; margins: 22 }
        spacing: 13
        Row {
            width: parent.width; spacing: 12
            Rectangle {
                width: 34; height: 34; radius: 11
                readonly property color t: cc.done && cc.bad ? hub.badInk : cc.done && cc.warn ? hub.warnInk : hub.mintInk
                color: Qt.rgba(t.r, t.g, t.b, 0.14)
                NavIcon { anchors.centerIn: parent; visible: !cc.running; width: 19; height: 19; name: cc.done && (cc.bad || cc.warn) ? "warn" : "shield"; color: parent.t }
                Spinner { anchors.centerIn: parent; on: cc.running; size: 18 }
            }
            Column {
                width: parent.width - 46; spacing: 3; anchors.verticalCenter: parent.verticalCenter
                LabelText {
                    width: parent.width; font.pixelSize: 17; font.weight: Font.DemiBold; font.family: hub.display
                    text: cc.running ? hub.tr("Проверяю…") : !cc.done ? hub.tr("Готовы к игре?") : cc.bad ? hub.tr("Сначала исправьте это") : cc.warn ? hub.tr("Играть можно") : hub.tr("Всё готово к игре")
                }
                LabelText {
                    width: parent.width; wrapMode: Text.Wrap; color: hub.dim; font.pixelSize: 13
                    text: cc.done && !cc.running ? (cc.bad || cc.warn ? hub.tr("Стоит посмотреть: ") + (cc.bad + cc.warn) : hub.tr("Проверено: ") + cc.items.length) : hub.tr("Проверю видео, звук, геймпад и связь за несколько секунд.")
                }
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
                    width: 20; height: 20; y: 0
                    Spinner { anchors.centerIn: parent; on: line.it.state === "wait"; size: 14; color: hub.dim }
                    NavIcon { anchors.centerIn: parent; visible: line.it.state !== "wait"; width: 17; height: 17; name: line.it.state === "ok" ? "check" : line.it.state === "warn" ? "warn" : "x"; color: line.it.state === "ok" ? hub.mintInk : line.it.state === "warn" ? hub.warnInk : hub.badInk }
                }
                Column {
                    id: body
                    x: 30; width: parent.width - 30; spacing: 3
                    RowLayout {
                        width: parent.width; spacing: 8
                        LabelText { text: cc.names[line.it.id] || line.it.id; font.weight: Font.DemiBold; font.pixelSize: 14; color: line.it.state === "wait" ? hub.dim : hub.ink }
                        LabelText { Layout.fillWidth: true; horizontalAlignment: Text.AlignRight; text: line.it.note || ""; color: hub.dim; font.pixelSize: 12 }
                    }
                    LabelText { visible: !line.calm; width: parent.width; wrapMode: Text.Wrap; text: hub.trGo(line.it.text); font.pixelSize: 13; color: hub.sub; lineHeight: 1.1 }
                    Btn {
                        visible: !line.calm && !!line.it.fix; implicitHeight: 32; glyph: "right"
                        text: ({ source: hub.tr("Карта захвата"), xbox: "Xbox V2", net: hub.tr("Сеть"), pad: hub.tr("Проверка геймпада"), video: hub.tr("Видео и звук"), updates: hub.tr("Обновления") })[line.it.fix] || hub.tr("Открыть")
                        onClicked: cc.fix(line.it.fix)
                    }
                }
            }
        }
        Flow {
            width: parent.width; spacing: 9
            Btn { objectName: "checkOwner"; width: cc.role || cc.done ? implicitWidth : cc.pairW; visible: !cc.running && (cc.role === "owner" || !cc.role); highlight: !cc.role && !cc.done; glyph: cc.done && cc.shown === "owner" ? "reset" : "cast"; text: cc.role || cc.done && cc.shown === "owner" ? (cc.done ? hub.tr("Проверить ещё раз") : hub.tr("Проверить")) : hub.tr("Я показываю"); onClicked: hub.check("owner") }
            Btn { objectName: "checkGuest"; width: cc.role || cc.done ? implicitWidth : cc.pairW; visible: !cc.running && (cc.role === "guest" || !cc.role); glyph: cc.done && cc.shown === "guest" ? "reset" : "pad"; text: cc.role || cc.done && cc.shown === "guest" ? (cc.done ? hub.tr("Проверить ещё раз") : hub.tr("Проверить")) : hub.tr("Я подключаюсь"); onClicked: hub.check("guest") }
        }
    }
}
