// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: "Сеть": the route of the next session and TURN
ColumnLayout {
    spacing: 16
    SectionCard {
        objectName: "netRoute"
        glyph: "net"; title: hub.tr("Как соединяться")
        hint: hub.tr("Интернет: прямое соединение (P2P), встреча через сервер PeerJS. Локальная сеть: оба ПК в одной сети. TURN: через ретранслятор, когда прямое соединение не проходит. Tailscale: только через вашу сеть Tailscale, когда он включён на обоих ПК; при «Интернете» Tailscale тоже выбирается сам, если доступен.")
        Choice {
            options: [{ v: "auto", t: hub.tr("Интернет") }, { v: "lan", t: hub.tr("Локальная сеть") }, { v: "turn", t: "TURN" }, { v: "tailscale", t: "Tailscale" }]
            current: hub.owning ? hub.ownRoute : hub.guestRoute
            onPicked: v => { hub.ownRoute = v; hub.guestRoute = v }
        }
        TurnSetup { visible: hub.guestRoute === "turn" || hub.ownRoute === "turn"; width: parent.width; label: hub.ow.turn || hub.gs.turn || "" }
    }
    SectionCard {
        objectName: "backupServer"
        glyph: "link"; title: hub.en ? "Backup PeerJS server" : "Резервный сервер PeerJS"
        hint: hub.en ? "Optional. Set the same trusted WSS base URL on both PCs. Leave blank for the default service. You can also exchange invitations manually." : "Необязательно. Укажите на обоих ПК одинаковый базовый адрес доверенного сервера WSS. Пустое поле оставляет стандартный сервис. Без сервера можно обменяться приглашением и ответом."
        Field { id: backup; placeholderText: "wss://example.org/"; maximumLength: 240; text: hub.nativeGuest ? (hub.studioAction({op:"studio-read"}).backup || "") : ""; onTextEdited: backupResult.text = "" }
        Btn {
            glyph: "check"; text: hub.en ? "Save for next session" : "Сохранить для следующего сеанса"
            onClicked: {
                const ok = hub.studioAction({op:"server-save",backup:backup.text.trim()}).ok
                backupResult.text = ok ? (hub.en ? "Saved" : "Сохранено") : (hub.en ? "Check WSS address and write permissions" : "Проверьте адрес WSS и право записи настроек")
            }
        }
        LabelText { id: backupResult; width: parent.width; wrapMode: Text.Wrap; visible: !!text }
    }
    SectionCard {
        objectName: "netNow"
        glyph: "diag"; title: hub.tr("Сейчас")
        Flow {
            width: parent.width; spacing: 28
            Stat { label: hub.tr("Маршрут"); value: hub.routeName }
            Stat { label: hub.tr("Пинг"); value: hub.num(hub.sessionUp ? (hub.owning ? hub.ow.rtt : hub.gs.rtt) : undefined, " мс") }
            Stat { label: hub.tr("Сервер встреч"); value: { const m = hub.owning ? hub.ow.meeting : hub.gs.meeting; return !hub.sessionUp ? "—" : m === "offline" ? hub.tr("не нужен (приглашение)") : m === "backup" ? (hub.en ? "Backup" : "Резервный") : m === "primary" ? "PeerJS" : "—" } }
        }
    }
}
