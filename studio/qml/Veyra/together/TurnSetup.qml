// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 10.2: the native owner screen (owner.go)
// 10.2: TURN without the panel (turn.go); keys stay on this PC. 10.5: the owner uses it too.
Column {
    id: ts
    property string label
    width: parent.width; spacing: 8
    Row {
        visible: !!ts.label && !turnForm.editing
        spacing: 8
        LabelText { text: "TURN: " + (ts.label || ""); color: hub.mintInk; font.pixelSize: 13; anchors.verticalCenter: parent.verticalCenter; width: Math.min(implicitWidth, 220) }
        Btn { flat: true; implicitHeight: 30; text: hub.tr("Изменить"); onClicked: turnForm.editing = true }
        Btn { flat: true; implicitHeight: 30; text: hub.tr("Забыть"); onClicked: { hub.guestCall({ op: "turn", turn: { kind: "" } }); hub.ownCall({ op: "owner-state" }) } }
    }
    Column {
        id: turnForm
        property bool editing: false
        property string kind: "metered"
        visible: !ts.label || editing
        width: parent.width; spacing: 6
        Row {
            spacing: 6
            Repeater {
                model: [{ v: "metered", t: "Metered" }, { v: "custom", t: hub.tr("Свой TURN") }]
                Btn { flat: turnForm.kind !== modelData.v; text: modelData.t; implicitHeight: 30; onClicked: turnForm.kind = modelData.v }
            }
        }
        Field { id: turnProject; visible: turnForm.kind === "metered"; placeholderText: hub.tr("Имя приложения или имя.metered.live") }
        Field { id: turnKey; visible: turnForm.kind === "metered"; placeholderText: "TURN API Key"; echoMode: TextInput.Password }
        Field { id: turnUrl; visible: turnForm.kind === "custom"; placeholderText: "turns:relay.example.org:443?transport=tcp" }
        Row {
            visible: turnForm.kind === "custom"; width: parent.width; spacing: 6
            Field { id: turnUser; width: (parent.width - 6) / 2; placeholderText: hub.tr("Логин") }
            Field { id: turnPass; width: (parent.width - 6) / 2; placeholderText: hub.tr("Пароль"); echoMode: TextInput.Password }
        }
        Btn {
            implicitHeight: 32; glyph: "settings"; text: hub.tr("Сохранить")
            onClicked: {
                hub.guestCall({ op: "turn", turn: { kind: turnForm.kind, project: turnProject.text, apiKey: turnKey.text, url: turnUrl.text, user: turnUser.text, pass: turnPass.text } })
                if (!hub.gs.error) { turnForm.editing = false; turnKey.text = ""; turnPass.text = "" }
                    hub.ownCall({ op: "owner-state" })
            }
        }
    }
    LabelText { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 11; color: hub.dim; text: hub.tr("Только через TURN: адрес ПК не виден другу. Ключи хранятся на этом ПК и не попадают в приглашение.") }
}
