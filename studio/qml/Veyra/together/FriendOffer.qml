// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 10.7: during a session: offer or accept friendship
Column {
    visible: !!hub.fr.live
    spacing: 8
    LabelText {
        visible: !!hub.fr.incoming
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 13; font.weight: Font.DemiBold; color: hub.mintInk
        text: hub.tr("Вас добавляют в друзья: ") + "«" + (hub.fr.incoming || "") + "»"
    }
    Flow {
        width: parent.width; spacing: 8
        Btn { objectName: "friendAccept"; visible: !!hub.fr.incoming; highlight: true; implicitHeight: 36; glyph: "right"; text: hub.tr("Принять"); onClicked: hub.frCall({ op: "friend-accept", on: true }) }
        Btn { visible: !!hub.fr.incoming; flat: true; implicitHeight: 36; text: hub.tr("Нет"); onClicked: hub.frCall({ op: "friend-accept", on: false }) }
        Btn {
            objectName: "friendOffer"
            visible: !hub.fr.incoming && !hub.fr.sent && !hub.partner
            flat: true; implicitHeight: 36; glyph: "right"; text: hub.tr("Добавить в друзья")
            onClicked: hub.frCall({ op: "friend-offer" })
        }
    }
    LabelText {
        visible: !!hub.fr.note
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
        text: hub.trGo(hub.fr.note || "")
    }
}
