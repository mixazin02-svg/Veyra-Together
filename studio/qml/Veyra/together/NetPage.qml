// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: "Сеть": the route of the next session and TURN. 14.0: one line per way
// with what it is for, instead of a paragraph about all four. 16.0: the chosen line is ink.
ColumnLayout {
    id: np
    spacing: 36
    readonly property string route: hub.owning ? hub.ownRoute : hub.guestRoute
    SetGroup {
        objectName: "netRoute"
        title: hub.tr("Как соединяться")
        Column {
            id: ways
            width: parent.width; spacing: 4
            Repeater {
                model: [
                    { v: "auto", i: "net", t: hub.tr("Интернет"), n: hub.tr("Напрямую между ПК. Подходит почти всегда; Tailscale выбирается сам, если он включён у обоих.") },
                    { v: "lan", i: "home", t: hub.tr("Локальная сеть"), n: hub.tr("Оба ПК в одной домашней сети.") },
                    { v: "turn", i: "swap", t: "TURN", n: hub.tr("Через сервер-посредник, когда напрямую не выходит.") },
                    { v: "tailscale", i: "shield", t: "Tailscale", n: hub.tr("Только через вашу сеть Tailscale: она должна быть включена на обоих ПК.") }
                ]
                AbstractButton {
                    id: way
                    readonly property bool on: np.route === modelData.v
                    readonly property color said: on ? hub.bg : hub.ink
                    objectName: "route-" + modelData.v
                    width: ways.width; height: words.implicitHeight + 32
                    hoverEnabled: true
                    Accessible.role: Accessible.RadioButton
                    Accessible.name: modelData.t
                    Accessible.checked: on
                    onClicked: { hub.ownRoute = modelData.v; hub.guestRoute = modelData.v }
                    background: Rectangle { x: -18; width: way.width + 36; radius: 22; color: way.on ? hub.ink : way.hovered ? hub.raised : "transparent"; border.width: way.visualFocus ? 3 : 0; border.color: hub.mintInk; Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } } }
                    contentItem: Item {
                        NavIcon { x: 2; anchors.verticalCenter: parent.verticalCenter; width: 28; height: 28; name: modelData.i; color: way.said }
                        Column {
                            id: words
                            x: 50; width: parent.width - 50 - 66; spacing: 3; anchors.verticalCenter: parent.verticalCenter
                            LabelText { width: parent.width; text: modelData.t; font.pixelSize: 19; font.weight: Font.DemiBold; color: way.said }
                            LabelText { width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 4; text: modelData.n; color: way.said; opacity: 0.74; font.pixelSize: 15; lineHeight: 1.12 }
                        }
                        // the socket the wire goes into
                        Socket { anchors { right: parent.right; verticalCenter: parent.verticalCenter } size: 40; kind: 0; tone: hub.kinOf("").b; asleep: !way.on; edge: way.on ? hub.bg : hub.edge }
                    }
                    HoverHandler { cursorShape: Qt.PointingHandCursor }
                }
            }
        }
        TurnSetup { visible: hub.guestRoute === "turn" || hub.ownRoute === "turn"; width: parent.width; label: hub.ow.turn || hub.gs.turn || "" }
    }
    SetGroup {
        objectName: "netNow"
        visible: hub.sessionUp
        title: hub.tr("Сейчас")
        SetRow { label: hub.tr("Маршрут"); LabelText { text: hub.routeName; font.weight: Font.DemiBold; font.pixelSize: 17 } }
        SetRow { label: hub.tr("Пинг"); LabelText { text: hub.num(hub.sessionUp ? (hub.owning ? hub.ow.rtt : hub.gs.rtt) : undefined, " мс"); font.weight: Font.DemiBold; font.pixelSize: 17 } }
        SetRow { label: hub.tr("Где встретились"); LabelText { font.weight: Font.DemiBold; font.pixelSize: 17; text: { const s = hub.owning ? hub.ow : hub.gs; return !hub.sessionUp ? "—" : s.meeting === "offline" ? hub.tr("без сервера") : hub.trGo(s.ways || "—") } } }
    }
    SetGroup {
        objectName: "backupServer"
        title: hub.en ? "Your own meeting server" : "Свой сервер встреч"
        note: hub.en ? "Optional. Together already looks for your friend through several public servers at once. If you run a PeerJS server, set its WSS address on both PCs." : "Необязательно: Together и так ищет друга сразу через несколько общих серверов. Если у вас есть свой сервер PeerJS, укажите его адрес WSS на обоих ПК."
        RowLayout {
            width: parent.width; spacing: 10
            Field { id: backup; Layout.fillWidth: true; placeholderText: "wss://example.org/"; maximumLength: 240; text: hub.nativeGuest ? (hub.studioAction({op:"studio-read"}).backup || "") : ""; onTextEdited: backupResult.text = "" }
            Btn {
                implicitHeight: 54; text: hub.tr("Сохранить")
                onClicked: {
                    const ok = hub.studioAction({op:"server-save",backup:backup.text.trim()}).ok
                    backupResult.text = ok ? (hub.en ? "Saved, from the next session" : "Сохранено, со следующего сеанса") : (hub.en ? "Check WSS address and write permissions" : "Проверьте адрес WSS и право записи настроек")
                }
            }
        }
        LabelText { id: backupResult; width: parent.width; wrapMode: Text.Wrap; visible: !!text; font.pixelSize: 15 }
    }
}
