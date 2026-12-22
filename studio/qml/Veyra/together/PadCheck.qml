// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
Column {
    id: pc
    property bool chips: true // offer the choice of the drawing
    property bool remote: false // the owner: what reached this PC from the friend
    readonly property var entry: remote ? (hub.padRemote.ageMs >= 0 ? hub.padRemote : null) : hub.localPad
    readonly property string model: hub.padModel !== "auto" ? hub.padModel : remote ? "series" : hub.autoModel(entry)
    readonly property bool fresh: !remote || (hub.padRemote.ageMs >= 0 && hub.padRemote.ageMs < 1500)
    readonly property bool pressed: !!entry && (entry.b !== 0 || entry.ax.some(a => Math.abs(a) > 0.3) || entry.lt > 0.1 || entry.rt > 0.1)
    // held buttons and a stick that rests off-centre (drift)
    property var since: []
    property var rest: [0, 0, 0, 0]
    property string warn: ""
    onEntryChanged: {
        if (!entry) { since = []; warn = ""; return }
        const now = Date.now(), s = since.slice(), names = hub.padNames(model)
        let w = ""
        for (let i = 0; i < 16; i++) {
            if ((entry.b >> i) & 1) { if (!s[i]) s[i] = now; else if (now - s[i] > 6000 && !w) w = hub.tr("Кнопка ") + names[i] + hub.tr(" зажата дольше 6 с. Если вы её не держите, она залипла.") }
            else s[i] = 0
        }
        since = s
        for (let j = 0; j < 2 && !w; j++) {
            const x = entry.ax[j * 2], y = entry.ax[j * 2 + 1], m = Math.sqrt(x * x + y * y), r = rest.slice()
            if (m > 0.07 && m < 0.35 && Math.abs(m - (r[j * 2] || 0)) < 0.02) {
                r[j * 2 + 1] = r[j * 2 + 1] || now
                if (now - r[j * 2 + 1] > 3000) w = (j ? hub.tr("Правый") : hub.tr("Левый")) + hub.tr(" стик в покое смещён на ") + Math.round(m * 100) + hub.tr(" %. Это дрейф: увеличьте мёртвую зону или почистите стик.")
            } else r[j * 2 + 1] = 0
            r[j * 2] = m
            rest = r
        }
        warn = w
    }
    spacing: 10
    Row {
        spacing: 8
        Rectangle { width: 8; height: 8; radius: 4; anchors.verticalCenter: parent.verticalCenter; color: pc.entry && pc.fresh ? hub.mint : hub.hair }
        LabelText {
            font.pixelSize: 14; font.weight: Font.DemiBold
            color: pc.entry && pc.fresh ? hub.mintInk : hub.dim
            text: pc.remote
                ? (hub.padRemote.ageMs < 0 ? hub.tr("От друга ещё не приходил ввод")
                   : !pc.fresh ? hub.tr("Ввод от друга не приходит ") + Math.round(hub.padRemote.ageMs / 1000) + hub.tr(" с")
                   : pc.pressed ? hub.tr("Нажатия друга доходят") : hub.tr("Друг на связи, кнопки отпущены"))
                : (!pc.entry ? hub.tr("Подключите геймпад")
                   : hub.padLocal.focus === false ? hub.tr("Окно Veyra не активно: кнопки не читаются")
                   : pc.pressed ? hub.tr("Ввод обнаружен") : hub.tr("Нажмите любую кнопку"))
        }
    }
    // 11.2: the drawing shakes while the vibration test runs
    function shake() { if (hub.motion) shakeAnim.restart() }
    // 12.2: the flat drawing only (the 3D gamepads are gone)
    Item {
        id: stage
        width: parent.width
        height: padPic.implicitHeight
        transform: Translate { id: jolt }
        SequentialAnimation {
            id: shakeAnim
            loops: 6
            NumberAnimation { target: jolt; property: "x"; to: 3; duration: 25 }
            NumberAnimation { target: jolt; property: "x"; to: -3; duration: 50 }
            NumberAnimation { target: jolt; property: "x"; to: 0; duration: 25 }
        }
        PadView {
            id: padPic
            objectName: pc.remote ? "padRemote" : "padLocal"
            width: Math.min(parent.width, 560)
            anchors.horizontalCenter: parent.horizontalCenter
            model: pc.model
            st: pc.entry
            opacity: pc.entry && pc.fresh ? 1 : 0.55
        }
    }
    LabelText {
        width: parent.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.sub
        text: {
            if (!pc.entry) return ""
            const n = hub.padNames(pc.model), on = []
            for (let i = 0; i < 16; i++) if ((pc.entry.b >> i) & 1) on.push(n[i])
            const f = v => (v < -0.005 ? "−" : "") + Math.abs(v).toFixed(2)
            const a = pc.entry.ax
            return (on.length ? hub.tr("Нажато: ") + on.join(", ") : hub.tr("Ничего не нажато"))
                + "   ·   L " + f(a[0]) + " / " + f(a[1]) + "   R " + f(a[2]) + " / " + f(a[3])
                + "   ·   " + n[6] + " " + Math.round(pc.entry.lt * 100) + "%  " + n[7] + " " + Math.round(pc.entry.rt * 100) + "%"
        }
    }
    LabelText { visible: pc.warn !== ""; width: parent.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.warnInk; text: pc.warn }
    // which gamepad to draw: found by itself, or chosen
    Fold {
        visible: pc.chips
        width: parent.width; title: hub.tr("Рисунок геймпада")
        note: (hub.padModel === "auto" ? hub.tr("Авто") + " · " : "") + hub.padArt[pc.model].name
        Flow {
            width: parent.width; spacing: 8
            Repeater {
                model: ["auto", "series", "one", "x360", "ps5", "ps4", "ps3", "switch"]
                AbstractButton {
                    id: chip
                    readonly property var art: modelData === "auto" ? null : hub.padArt[modelData]
                    readonly property bool on: hub.padModel === modelData
                    implicitWidth: chipRow.implicitWidth + 26; implicitHeight: 38
                    hoverEnabled: true
                    ToolTip.visible: hovered && !!art; ToolTip.text: art ? art.name : ""
                    Accessible.name: art ? art.name : hub.tr("Авто")
                    onClicked: hub.padModel = modelData
                    background: Rectangle {
                        radius: 12; color: chip.on ? Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, hub.light ? 0.28 : 0.13) : chip.hovered ? hub.lift : hub.raised
                        border.color: chip.on || chip.visualFocus ? hub.mintInk : hub.hair; border.width: chip.on || chip.visualFocus ? 1.5 : 1
                    }
                    contentItem: Item {
                        Row {
                            id: chipRow
                            anchors.centerIn: parent; spacing: 7
                            TintImage { visible: !!chip.art; anchors.verticalCenter: parent.verticalCenter; height: 20; width: chip.art ? chip.art.iconRatio * 20 : 0; source: chip.art ? Qt.resolvedUrl("../pads/" + (modelData === "ps3" ? "ps4" : modelData) + "/icon.png") : ""; tint: chip.on ? hub.mintInk : hub.sub }
                            LabelText { anchors.verticalCenter: parent.verticalCenter; text: ({ auto: hub.tr("Авто"), series: "Series", one: "One", x360: "360", ps5: "PS5", ps4: "PS4", ps3: "PS3", "switch": "Switch" })[modelData]; font.pixelSize: 13; font.weight: chip.on ? Font.DemiBold : Font.Medium; color: chip.on ? hub.mintInk : hub.sub }
                        }
                    }
                    HoverHandler { cursorShape: Qt.PointingHandCursor }
                }
            }
        }
    }
}
