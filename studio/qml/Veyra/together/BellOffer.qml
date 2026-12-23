// SPDX-License-Identifier: GPL-3.0-only
// 14.2: asked once, next to the friends: hear them while Veyra is closed
// (bell.go), and then whether Windows starts the icon by itself.
import QtQuick
import QtQuick.Layouts
Note {
    id: bo
    objectName: "bellOffer"
    property bool more: false // the second question
    readonly property bool first: hub.bell.mode === ""
    visible: hub.bell.can === true && !!(hub.fr.list || []).length && (first || more)
    Layout.fillWidth: true; Layout.preferredHeight: visible ? implicitHeight : 0
    kind: "info"
    title: first ? hub.tr("Слышать друзей, когда Veyra закрыта?") : hub.tr("Включать вместе с Windows?")
    text: first ? hub.tr("У часов появится маленький значок. Друг позовёт, придёт уведомление Windows, а нажатие на него откроет Veyra и сразу подключит.")
                : hub.tr("Значок уже у часов. Если он будет запускаться сам, звонок дойдёт и после перезагрузки.")
    action: first ? hub.tr("Включить") : hub.tr("Да")
    actionGlyph: first ? "bell" : "check"
    other: hub.tr("Не нужно")
    onActed: if (first) { more = true; hub.bellCall({ op: "bell-set", mode: "on" }) } else { more = false; hub.bellCall({ op: "bell-auto", on: true }) }
    onDeclined: if (first) hub.bellCall({ op: "bell-set", mode: "off" }); else more = false
}
