// SPDX-License-Identifier: GPL-3.0-only
// 14.0: your code for a friend and the field for theirs, in one place
// (friendcall.go): once added, one press is enough for every next game.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."
SectionCard {
    id: af
    objectName: "addFriend"
    property bool bare: false // on the start page: only the two fields
    title: bare ? "" : hub.tr("Добавить друга")
    hint: bare ? "" : hub.tr("Один раз обменяйтесь кодами. Дальше вы зовёте друг друга одной кнопкой.")
    GridLayout {
        width: parent.width; columns: width < 560 ? 1 : 2; columnSpacing: 14; rowSpacing: 12
        AbstractButton {
            id: mine
            property bool copied: false
            Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.preferredHeight: 96
            hoverEnabled: true; enabled: !!hub.fr.code
            Accessible.name: hub.tr("Скопировать ваш код друга")
            onClicked: { hub.copyText(hub.fr.code); copied = true; copiedTimer.restart() }
            Timer { id: copiedTimer; interval: 1800; onTriggered: mine.copied = false }
            background: Rectangle { radius: 14; color: mine.hovered ? hub.lift : hub.raised; border.width: mine.visualFocus ? 3 : 0; border.color: hub.ink; Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } } }
            contentItem: Item {
                Column {
                    anchors { left: parent.left; leftMargin: 20; right: act.left; rightMargin: 12; verticalCenter: parent.verticalCenter } spacing: 1
                    LabelText { width: parent.width; text: mine.copied ? hub.tr("Скопировано, отправьте другу") : hub.tr("Ваш код для друга"); color: mine.copied ? hub.mintInk : hub.sub; font.pixelSize: 15 }
                    HeadText { objectName: "friendCode"; width: parent.width; text: hub.fr.code || "…"; size: mine.width > 330 ? 32 : 26; font.letterSpacing: 0.5 }
                }
                NavIcon { id: act; anchors { right: parent.right; rightMargin: 20; verticalCenter: parent.verticalCenter } name: mine.copied ? "check" : "copy"; width: 24; height: 24; color: mine.copied ? hub.mintInk : hub.ink }
            }
            HoverHandler { cursorShape: Qt.PointingHandCursor }
        }
        Rectangle {
            Layout.fillWidth: true; Layout.preferredWidth: 1; Layout.preferredHeight: 96
            radius: 14; color: hub.raised; border.width: codeField.activeFocus ? 2 : 0; border.color: hub.ink
            LabelText { x: 20; y: 16; width: parent.width - 40; text: hub.tr("Код друга"); color: hub.sub; font.pixelSize: 15 }
            Field {
                id: codeField
                objectName: "friendCodeIn"
                x: 2; y: 34; width: parent.width - addBtn.width - 26; implicitHeight: 54
                background: Item { }
                maximumLength: 12
                placeholderText: "K7QM-4XHT"
                font.capitalization: Font.AllUppercase
                font.pixelSize: mine.width > 330 ? 27 : 22; font.weight: Font.ExtraBold; font.letterSpacing: 0.5
                onAccepted: if (addBtn.enabled) addBtn.clicked()
            }
            Btn {
                id: addBtn
                objectName: "friendAdd"
                anchors { right: parent.right; rightMargin: 16 } y: 34; implicitHeight: 46
                glyph: "plus"; text: hub.tr("Добавить"); highlight: enabled
                enabled: codeField.text.replace(/[\s-]/g, "").length === 8 && !hub.fr.asking
                onClicked: { hub.frCall({ op: "friend-add", code: codeField.text }); codeField.text = "" }
            }
        }
    }
    LabelText {
        visible: !!hub.fr.callNote
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 15
        // «Нет связи…», «Не удалось…», «Друг не ответил…»: something to do about it
        color: /^(Нет|Не|Друг|Код|Это)\s/.test(hub.fr.callNote || "") ? hub.warnInk : hub.mintInk
        text: hub.trGo(hub.fr.callNote || "")
    }
}
