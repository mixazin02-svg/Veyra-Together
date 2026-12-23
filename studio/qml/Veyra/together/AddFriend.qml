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
    title: hub.tr("Добавить друга")
    hint: hub.tr("Один раз обменяйтесь кодами. Дальше вы зовёте друг друга одной кнопкой.")
    AbstractButton {
        id: mine
        property bool copied: false
        width: parent.width; height: 78
        hoverEnabled: true; enabled: !!hub.fr.code
        Accessible.name: hub.tr("Скопировать ваш код друга")
        onClicked: { hub.copyText(hub.fr.code); copied = true; copiedTimer.restart() }
        Timer { id: copiedTimer; interval: 1800; onTriggered: mine.copied = false }
        background: Rectangle { radius: 20; color: mine.hovered ? hub.lift : hub.raised; border.width: mine.visualFocus ? 2 : 0; border.color: hub.mintInk; Behavior on color { enabled: hub.motion; ColorAnimation { duration: 140 } } }
        contentItem: Item {
            Column {
                anchors { left: parent.left; leftMargin: 20; right: act.left; rightMargin: 10; verticalCenter: parent.verticalCenter } spacing: 2
                LabelText { text: hub.tr("Ваш код"); color: hub.dim; font.pixelSize: 12 }
                LabelText { objectName: "friendCode"; width: parent.width; text: hub.fr.code || "…"; font.pixelSize: 25; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: 1.2 }
            }
            Row {
                id: act
                anchors { right: parent.right; rightMargin: 20; verticalCenter: parent.verticalCenter } spacing: 8
                NavIcon { name: mine.copied ? "check" : "copy"; width: 18; height: 18; color: mine.copied ? hub.mintInk : hub.sub }
                LabelText { visible: af.width > 380; text: mine.copied ? hub.tr("Скопировано") : hub.tr("Копировать"); color: mine.copied ? hub.mintInk : hub.sub; font.weight: Font.DemiBold; font.pixelSize: 13 }
            }
        }
        HoverHandler { cursorShape: Qt.PointingHandCursor }
    }
    RowLayout {
        width: parent.width; spacing: 9
        Field {
            id: codeField
            objectName: "friendCodeIn"
            Layout.fillWidth: true; Layout.preferredHeight: 44
            placeholderText: hub.tr("Код друга")
            maximumLength: 12
            font.capitalization: text ? Font.AllUppercase : Font.MixedCase
            font.pixelSize: 14; font.weight: text ? Font.DemiBold : Font.Normal; font.letterSpacing: text ? 1.5 : 0
            onAccepted: if (addBtn.enabled) addBtn.clicked()
        }
        Btn {
            id: addBtn
            objectName: "friendAdd"
            implicitHeight: 44
            glyph: "plus"; text: hub.tr("Добавить"); highlight: enabled
            enabled: codeField.text.replace(/[\s-]/g, "").length === 8 && !hub.fr.asking
            onClicked: { hub.frCall({ op: "friend-add", code: codeField.text }); codeField.text = "" }
        }
    }
    LabelText {
        visible: !!hub.fr.callNote
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 13
        // «Нет связи…», «Не удалось…», «Друг не ответил…»: something to do about it
        color: /^(Нет|Не|Друг|Код|Это)\s/.test(hub.fr.callNote || "") ? hub.warnInk : hub.mintInk
        text: hub.trGo(hub.fr.callNote || "")
    }
}
