// SPDX-License-Identifier: GPL-3.0-only
// 14.0: your code for a friend and the field for theirs, in one place
// (friendcall.go): once added, one press is enough for every next game.
// 18.0: two tiles, beside each other or one over the other.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
GridLayout {
    id: af
    objectName: "addFriend"
    property bool stacked: width < 760
    property real tall: 132 // of one tile
    columns: stacked ? 1 : 2; columnSpacing: hub.gap; rowSpacing: hub.gap
    Tile {
        id: mine
        property bool copied: false
        Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.fillHeight: true; Layout.preferredHeight: af.tall
        title: hub.tr("Ваш код"); aside: hub.tr("скажите другу один раз")
        readonly property bool aloft: height > 118 // the code under the title, not beside the button
        Digits { objectName: "friendCode"; x: mine.pad; y: mine.top0 + Math.max(0, (mine.height - mine.top0 - mine.pad - height) / 2); text: hub.fr.code || "-"; size: 35; room: mine.width - 2 * mine.pad - copy.width - 16 }
        Btn {
            id: copy
            anchors { right: parent.right; bottom: parent.bottom; rightMargin: mine.pad; bottomMargin: Math.max(mine.pad, (mine.height - mine.top0 - height) / 2) }
            enabled: !!hub.fr.code; glyph: mine.copied ? "check" : "copy"; text: mine.width < 400 ? "" : mine.copied ? hub.tr("Скопировано") : hub.tr("Скопировать")
            Accessible.name: hub.tr("Скопировать ваш код друга")
            implicitWidth: mine.width < 400 ? 46 : 164
            onClicked: { hub.copyText(hub.fr.code); mine.copied = true; copiedTimer.restart() }
        }
        Timer { id: copiedTimer; interval: 1800; onTriggered: mine.copied = false }
    }
    Tile {
        id: theirs
        Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.fillHeight: true; Layout.preferredHeight: af.tall
        title: hub.tr("Код друга")
        // «Нет связи…», «Не удалось…», «Друг не ответил…»: something to do about it
        readonly property bool amiss: /^(Нет|Не|Друг|Код|Это)\s/.test(hub.fr.callNote || "")
        Field {
            id: codeField
            objectName: "friendCodeIn"
            x: theirs.pad; width: theirs.width - 2 * theirs.pad - addBtn.width - 10; implicitHeight: 50
            y: theirs.top0 + Math.max(0, (theirs.height - theirs.top0 - theirs.pad - height - (say.visible ? say.height + 6 : 0)) / 2)
            maximumLength: 12
            placeholderText: "K7QM-4XHT"
            font.capitalization: Font.AllUppercase
            font.pixelSize: theirs.width > 400 ? 20 : 17; font.letterSpacing: 0.5
            onAccepted: if (addBtn.enabled) addBtn.clicked()
        }
        Btn {
            id: addBtn
            objectName: "friendAdd"
            anchors { right: parent.right; rightMargin: theirs.pad; verticalCenter: codeField.verticalCenter }
            implicitHeight: 50
            text: hub.tr("Добавить"); highlight: enabled
            enabled: codeField.text.replace(/[\s-]/g, "").length === 8 && !hub.fr.asking
            onClicked: { hub.frCall({ op: "friend-add", code: codeField.text }); codeField.text = "" }
        }
        LabelText {
            id: say
            visible: !!hub.fr.callNote
            x: theirs.pad; y: codeField.y + codeField.height + 6; width: theirs.width - 2 * theirs.pad; wrapMode: Text.Wrap; maximumLineCount: 2; font.pixelSize: 13
            color: theirs.amiss ? hub.warnInk : hub.fine
            text: hub.trGo(hub.fr.callNote || "")
        }
    }
}
