// SPDX-License-Identifier: GPL-3.0-only
// 15.0: the friend's six digits go into six capsules. A long invitation or a
// friend's own code pasted here turns it into a plain field.
import QtQuick
import QtQuick.Controls.Basic // 11.0: the Windows style ignores a custom background
import ".."
TextField {
    id: ce
    // 10.3: six digits, or a whole VC3 invitation pasted from the chat
    readonly property bool invite: /^\s*(VT4|VC3)/i.test(text)
    // 14.1: the friend's own code (K7QM-4XHT) typed here is a friend request
    readonly property bool person: /^[A-HJ-NP-Z2-9]{8}$/i.test(text.replace(/[\s-]/g, ""))
    readonly property bool digits: !invite && /^[\d\s-]+$/.test(text) && text.replace(/\D/g, "").length < 8
    readonly property string six: digits ? text.replace(/\D/g, "").slice(0, 6) : ""
    readonly property bool tiles: text === "" || digits
    readonly property bool ready: invite ? text.length > 40 : digits && text.replace(/\D/g, "").length === 6
    width: parent ? parent.width : 0; height: tiles ? tile * 1.22 : 60
    readonly property real gap: 8
    readonly property real tile: Math.min(84, (width - gap * 5 - 10) / 6)
    color: tiles ? "transparent" : hub.ink
    font.family: hub.face; font.pixelSize: 16; font.weight: Font.DemiBold
    leftPadding: tiles ? 4 : 24; rightPadding: tiles ? 4 : 24
    selectionColor: tiles ? "transparent" : hub.accent; selectedTextColor: tiles ? "transparent" : hub.onAccent
    cursorDelegate: Rectangle { width: 2; color: hub.ink; visible: ce.cursorVisible && !ce.tiles }
    Accessible.name: hub.tr("Код от друга")
    background: Item {
        Rectangle { visible: !ce.tiles; anchors.fill: parent; radius: height / 2; color: hub.light ? hub.raised : hub.well; border.color: hub.ink; border.width: ce.activeFocus ? 2 : 0 }
        Repeater {
            model: ce.tiles ? 6 : 0
            Rectangle {
                id: cap
                readonly property bool full: index < ce.six.length
                readonly property bool next: ce.activeFocus && index === Math.min(5, ce.six.length)
                x: index * (ce.tile + ce.gap) + (index > 2 ? 10 : 0); width: ce.tile; height: ce.height; radius: ce.tile * 0.34
                color: full ? hub.ink : hub.light ? hub.raised : hub.well
                border.width: next && !full ? 2 : 0; border.color: hub.ink
                Behavior on color { enabled: hub.motion; ColorAnimation { duration: 120 } }
                LabelText { anchors.centerIn: parent; text: ce.six.charAt(index); font.family: hub.display; font.weight: Font.DemiBold; font.pixelSize: ce.tile * 0.5; color: hub.bg }
                Rectangle { visible: !cap.full; anchors.centerIn: parent; width: cap.next ? 3 : 14; height: cap.next ? ce.tile * 0.42 : 4; radius: 2; color: cap.next ? hub.ink : hub.dim; opacity: cap.next ? 1 : 0.5 }
            }
        }
    }
}
