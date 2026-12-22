// SPDX-License-Identifier: GPL-3.0-only
// 11.0: "Обновления": the installed and the newest version (updater.go)
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
ColumnLayout {
    spacing: 16
    SectionCard {
        objectName: "updInfo"
        readonly property string now: (hub.up.current || "").replace(/^v/, "")
        readonly property string next: (hub.up.latest || "").replace(/^v/, "")
        glyph: next ? "updates" : "check"
        title: next ? hub.tr("Вышла версия ") + next : hub.tr("У вас последняя версия")
        hint: hub.tr("Скачивается только то, что изменилось. Если связь оборвётся, загрузка продолжится с того же места. Настройки и друзья сохраняются.")
        Flow {
            width: parent.width; spacing: 34
            Stat { label: hub.tr("Установлена"); value: hub.ver(hub.up.current) }
            Stat { label: hub.tr("Последняя"); value: hub.up.latest ? hub.ver(hub.up.latest) : hub.up.current ? hub.tr("эта же") : "—" }
            Stat { label: hub.tr("Канал"); value: hub.tr("Альфа (GitHub)") }
            // 13.4: a small update instead of the whole package (updatelist.go)
            Stat { visible: !!hub.up.state.full; label: hub.tr("Скачано"); value: hub.mb(hub.up.state.total) + hub.tr(" вместо ") + hub.mb(hub.up.state.full); tint: hub.mintInk }
        }
        Btn { objectName: "updCheck"; glyph: "reset"; text: hub.tr("Проверить сейчас"); enabled: !hub.upBusy; onClicked: hub.upCall({ op: "update-check" }) }
    }
    SectionCard {
        glyph: "shield"; title: hub.tr("Как это устроено")
        hint: hub.tr("Каждый файл сверяется по контрольной сумме SHA-256 до установки. Если что-то не сошлось или установка прервалась, возвращаются прежние файлы. Обновитесь на обоих ПК: одинаковые версии лучше держат плохую сеть.")
    }
}
