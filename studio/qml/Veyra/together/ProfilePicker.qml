// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// 11.0: the quality profile of the owner (Shell.qml profiles)
Column {
    id: pp
    objectName: "profilePicker"
    spacing: 6
    readonly property var cur: hub.profiles.find(x => x.v === hub.ownProfile) || hub.profiles[1]
    LabelText { text: hub.tr("Профиль"); color: hub.dim; font.pixelSize: 13 }
    Flow {
        width: parent.width; spacing: 6
        Repeater {
            model: hub.profiles
            Btn {
                objectName: "profile-" + modelData.v
                flat: modelData.v !== hub.ownProfile
                implicitHeight: 32
                text: hub.tr(modelData.t)
                onClicked: modelData.v === "custom" ? hub.ownCustom() : hub.pickProfile(modelData.v)
            }
        }
    }
    LabelText { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim; text: hub.tr(pp.cur.hint) }
}
