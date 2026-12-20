// SPDX-License-Identifier: GPL-3.0-only
// 11.0: part of the Together shell (together/Shell.qml); "hub" is the shell.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
Column {
    id: pc
    property bool remote: false // the owner: what reached this PC from the friend
    Component.onCompleted: hub.loadMyPads() // 11.5: models just put into my-pads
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
    Column {
        visible: !pc.remote && hub.section === "pad" && (!hub.can3d || stage.failed)
        width: parent.width
        spacing: 6
        LabelText {
            width: parent.width
            wrapMode: Text.Wrap
            color: hub.sub
            text: !hub.can3d
                ? (hub.en ? "Software rendering is active. Check GPU settings for 3D models." : "Сейчас включена программная отрисовка. Для 3D-моделей проверьте настройки GPU.")
                : (hub.en ? "Could not load the 3D viewer. See logs/veyra-qml.log." : "Не удалось загрузить 3D. Подробности в logs/veyra-qml.log.")
        }
        Btn {
            objectName: "padOpenSettings"
            visible: !hub.can3d || stage.failed
            glyph: "settings"
            text: hub.en ? "3D settings" : "Настройки 3D"
            onClicked: hub.go("settings")
        }
    }
    // 11.2: the drawing shakes while the vibration test runs
    function shake() { if (hub.motion) shakeAnim.restart() }
    // 11.5: the gamepad in 3D (Pad3D); the flat drawing where Qt Quick 3D is missing
    Item {
        id: stage
        width: parent.width
        height: !threeD ? padPic.implicitHeight : hub.pad3dBig && !pc.remote ? Math.max(440, pc.Window.height - 240) : Math.round(Math.min(440, Math.max(300, width * 0.58)))
        readonly property bool threeD: l3.status === Loader.Ready && !!l3.item && l3.item.modelReady
        readonly property bool failed: l3.status === Loader.Error || (!!l3.item && l3.item.modelFailed)
        onFailedChanged: if (failed && pc.visible) console.warn("Together 3D model unavailable, showing 2D", pc.model)
        Behavior on height { enabled: hub.motion && stage.threeD; NumberAnimation { duration: 320; easing.type: Easing.OutCubic } }
        transform: Translate { id: jolt }
        SequentialAnimation {
            id: shakeAnim
            loops: 6
            NumberAnimation { target: jolt; property: "x"; to: 3; duration: 25 }
            NumberAnimation { target: jolt; property: "x"; to: -3; duration: 50 }
            NumberAnimation { target: jolt; property: "x"; to: 0; duration: 25 }
        }
        Loader {
            id: l3
            visible: stage.threeD
            objectName: pc.remote ? "pad3dRemote" : "pad3dLocal"
            anchors.fill: parent
            active: hub.can3d && pc.visible
            source: "Pad3D.qml"
            onLoaded: {
                item.model = Qt.binding(() => pc.model)
                item.st = Qt.binding(() => pc.entry)
                item.live = Qt.binding(() => !!pc.entry && pc.fresh)
                item.expanded = Qt.binding(() => hub.pad3dBig && !pc.remote)
                item.expand.connect(on => hub.pad3dBig = on)
            }
        }
        PadView {
            id: padPic
            visible: !stage.threeD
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
    LabelText { visible: pc.warn !== ""; width: parent.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.light ? "#9a5b00" : "#f3ca93"; text: pc.warn }
    Flow {
        width: parent.width; spacing: 6
        Btn { highlight: hub.padModel === "auto"; flat: hub.padModel !== "auto"; implicitHeight: 36; text: hub.tr("Авто"); onClicked: hub.padModel = "auto" }
        Repeater {
            model: ["series", "one", "x360", "ps5", "ps4", "ps3", "switch"]
            AbstractButton {
                id: chip
                implicitWidth: chipRow.implicitWidth + 24; implicitHeight: 36
                hoverEnabled: true
                readonly property bool on: hub.padModel === modelData
                readonly property bool guessed: hub.padModel === "auto" && pc.model === modelData // 11.5.2: auto pick = outline only
                ToolTip.visible: hovered; ToolTip.text: hub.padArt[modelData].name
                Accessible.name: hub.padArt[modelData].name
                onClicked: hub.padModel = modelData
                background: Rectangle { radius: height / 2; color: chip.on ? hub.ink : chip.hovered ? hub.raised : "transparent"; border.color: chip.on || chip.guessed ? hub.ink : hub.hair; border.width: chip.visualFocus || chip.guessed ? 1.5 : 1 }
                contentItem: Item {
                    Row {
                        id: chipRow
                        anchors.centerIn: parent; spacing: 6
                        TintImage { anchors.verticalCenter: parent.verticalCenter; height: 20; width: hub.padArt[modelData].iconRatio * 20; source: Qt.resolvedUrl("../pads/" + (modelData === "ps3" ? "ps4" : modelData) + "/icon.png"); tint: chip.on ? hub.paper : hub.ink }
                        LabelText { anchors.verticalCenter: parent.verticalCenter; text: ({ series: "Series", one: "One", x360: "360", ps5: "PS5", ps4: "PS4", ps3: "PS3", switch: "Switch" })[modelData]; font.pixelSize: 12; font.weight: chip.on || chip.guessed ? Font.DemiBold : Font.Normal; color: chip.on ? hub.paper : chip.guessed ? hub.ink : hub.sub }
                    }
                }
            }
        }
    }
}
