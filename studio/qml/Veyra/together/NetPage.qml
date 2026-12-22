// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: "Сеть": the route of the next session and TURN. 14.0: one line per way
// with what it is for, instead of a paragraph about all four.
ColumnLayout {
    id: np
    spacing: 26
    readonly property string route: hub.owning ? hub.ownRoute : hub.guestRoute
    SetGroup {
        objectName: "netRoute"
        title: hub.tr("Как соединяться")
        Repeater {
            model: [
                { v: "auto", t: hub.tr("Интернет"), n: hub.tr("Напрямую между ПК. Подходит почти всегда; Tailscale выбирается сам, если он включён у обоих.") },
                { v: "lan", t: hub.tr("Локальная сеть"), n: hub.tr("Оба ПК в одной домашней сети.") },
                { v: "turn", t: "TURN", n: hub.tr("Через сервер-посредник, когда напрямую не выходит.") },
                { v: "tailscale", t: "Tailscale", n: hub.tr("Только через вашу сеть Tailscale: она должна быть включена на обоих ПК.") }
            ]
            AbstractButton {
                id: way
                readonly property bool on: np.route === modelData.v
                objectName: "route-" + modelData.v
                width: parent.width; height: words.implicitHeight
                hoverEnabled: true
                Accessible.role: Accessible.RadioButton
                Accessible.name: modelData.t
                Accessible.checked: on
                onClicked: { hub.ownRoute = modelData.v; hub.guestRoute = modelData.v }
                background: Rectangle { visible: way.hovered || way.visualFocus; anchors.fill: parent; anchors.margins: -10; radius: 14; color: way.hovered ? Qt.rgba(hub.ink.r, hub.ink.g, hub.ink.b, 0.04) : "transparent"; border.width: way.visualFocus ? 2 : 0; border.color: hub.mintInk }
                contentItem: Item {
                    Column {
                        id: words
                        width: parent.width - 50; spacing: 2
                        LabelText { width: parent.width; text: modelData.t; font.weight: way.on ? Font.DemiBold : Font.Normal }
                        LabelText { width: parent.width; wrapMode: Text.Wrap; text: modelData.n; color: hub.dim; font.pixelSize: 12 }
                    }
                    Rectangle {
                        anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                        width: 22; height: 22; radius: 11; color: way.on ? hub.ink : "transparent"; border.width: way.on ? 0 : 2; border.color: hub.lift
                        NavIcon { anchors.centerIn: parent; visible: way.on; name: "check"; width: 14; height: 14; color: hub.bg }
                    }
                }
                HoverHandler { cursorShape: Qt.PointingHandCursor }
            }
        }
        TurnSetup { visible: hub.guestRoute === "turn" || hub.ownRoute === "turn"; width: parent.width; label: hub.ow.turn || hub.gs.turn || "" }
    }
    SetGroup {
        objectName: "netNow"
        visible: hub.sessionUp
        title: hub.tr("Сейчас")
        SetRow { label: hub.tr("Маршрут"); LabelText { text: hub.routeName; font.weight: Font.DemiBold } }
        SetRow { label: hub.tr("Пинг"); LabelText { text: hub.num(hub.sessionUp ? (hub.owning ? hub.ow.rtt : hub.gs.rtt) : undefined, " мс"); font.weight: Font.DemiBold } }
        SetRow { label: hub.tr("Сервер встреч"); LabelText { font.weight: Font.DemiBold; text: { const m = hub.owning ? hub.ow.meeting : hub.gs.meeting; return !hub.sessionUp ? "—" : m === "offline" ? hub.tr("не нужен (приглашение)") : m === "backup" ? (hub.en ? "Backup" : "Резервный") : m === "primary" ? "PeerJS" : "—" } } }
    }
    SetGroup {
        objectName: "backupServer"
        title: hub.en ? "Backup PeerJS server" : "Резервный сервер PeerJS"
        note: hub.en ? "Optional. Set the same trusted WSS base URL on both PCs. Leave blank for the default service. You can also exchange invitations manually." : "Необязательно. Укажите на обоих ПК одинаковый базовый адрес доверенного сервера WSS. Пустое поле оставляет стандартный сервис. Без сервера можно обменяться приглашением и ответом."
        RowLayout {
            width: parent.width; spacing: 10
            Field { id: backup; Layout.fillWidth: true; placeholderText: "wss://example.org/"; maximumLength: 240; text: hub.nativeGuest ? (hub.studioAction({op:"studio-read"}).backup || "") : ""; onTextEdited: backupResult.text = "" }
            Btn {
                implicitHeight: 40; text: hub.tr("Сохранить")
                onClicked: {
                    const ok = hub.studioAction({op:"server-save",backup:backup.text.trim()}).ok
                    backupResult.text = ok ? (hub.en ? "Saved, from the next session" : "Сохранено, со следующего сеанса") : (hub.en ? "Check WSS address and write permissions" : "Проверьте адрес WSS и право записи настроек")
                }
            }
        }
        LabelText { id: backupResult; width: parent.width; wrapMode: Text.Wrap; visible: !!text; font.pixelSize: 13 }
    }
}
