// SPDX-License-Identifier: GPL-3.0-only
import QtQuick
import QtQuick.Controls.Basic
Column {
    id: box
    objectName: "padTuning"
    spacing: 16
    property var pad: hub.localPad
    readonly property var cfg: pad && pad.tuning ? pad.tuning : null
    readonly property var indices: [0,1,2,3,4,5,8,9,10,11,12,13,14,15]
    readonly property var names: hub.padNames(hub.autoModel(pad))
    readonly property var xbox: hub.padNames("series")
    property string note: ""
    readonly property int slot: pad ? pad.slot : -1
    onSlotChanged: { note = ""; measure.stop(); drift = -1 }
    property int drift: -1
    Timer {
        id: measure; interval: 50; repeat: true; property int count: 0
        onTriggered: {
            if (!box.pad || !box.visible) { stop(); box.drift = -1; return }
            const a = box.pad.ax
            box.drift = Math.max(box.drift, Math.ceil(100 * Math.max(Math.hypot(a[0], a[1]), Math.hypot(a[2], a[3]))))
            if (++count >= 40) stop()
        }
    }
    function txt(ru,en) { return hub.en ? en : ru }
    function save(key, val) {
        if (!cfg) return
        const data = JSON.parse(JSON.stringify(cfg))
        if (key) data[key] = val
        const res = hub.studioAction({op:key ? "pad-tune" : "pad-reset", slot:slot, tuning:data})
        note = res.ok ? txt("Сохранено","Saved") : txt("Не удалось сохранить профиль","Could not save profile")
        if (res.ok) hub.padLocal = hub.padRead("pad-view") || hub.padLocal
    }
    function opts(values) { return values.map(n => ({v:n,t:n+"%"})) }
    LabelText {
        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 20; font.weight: Font.DemiBold; font.family: hub.display; font.letterSpacing: -0.4
        text: box.txt("Профиль геймпада","Controller profile") + "   ·   " + (box.pad && box.pad.battery >= 0 ? box.pad.battery + "%" : box.pad && box.pad.power === 2 ? "USB" : box.txt("Заряд неизвестен","Battery unknown")) + (box.cfg && !box.cfg.vibration ? box.txt("   ·   Вибрация выключена","   ·   Rumble off") : hub.gs.rumbleState > 0 ? box.txt("   ·   Вибрация принята","   ·   Rumble accepted") : hub.gs.rumbleState < 0 ? box.txt("   ·   Сбой вибрации","   ·   Rumble failed") : "")
    }
    LabelText { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 15; color: hub.sub; lineHeight: 1.15; text: box.txt("Выше показаны исходные нажатия. Мёртвые зоны и раскладка применяются при передаче другу.","The tester shows raw input. Dead zones and mapping apply to outgoing input.") }
    Flow {
        width: parent.width; spacing: 12
        Btn { text: measure.running ? box.txt("Отпустите стики…","Release sticks…") : box.txt("Замер дрейфа · 2 с","Drift test · 2 s"); enabled: !measure.running; onClicked: { box.drift=0; measure.count=0; measure.start() } }
        LabelText { visible: box.drift >= 0; y: 13; font.pixelSize: 16; text: box.txt("Максимум  ","Peak  ") + box.drift + "%" }
    }
    Choice { label: box.txt("Стики","Sticks"); current: box.cfg ? box.cfg.stick : 10; options: box.opts([0,5,10,15,20,25,30]); onPicked: v => box.save("stick",v) }
    Choice { label: box.txt("Курки","Triggers"); current: box.cfg ? box.cfg.trigger : 0; options: box.opts([0,5,10,15,20,25,30]); onPicked: v => box.save("trigger",v) }
    Choice { label: box.txt("Вибрация","Rumble"); current: box.cfg ? box.cfg.vibration : 100; options: box.opts([0,25,50,75,100]); onPicked: v => box.save("vibration",v) }
    Flow {
        width: parent.width; spacing: 10
        DropList { id: physical; model: box.indices.map(n => box.names[n]); Accessible.name: box.txt("Кнопка","Button") }
        LabelText { text:" → Xbox "; topPadding: 13 }
        DropList { id: target; model: box.indices.map(n => box.xbox[n]); Accessible.name: box.txt("Назначение","Target") }
        Btn {
            text: box.txt("Поменять местами","Swap assignments")
            onClicked: {
                const f = box.indices[physical.currentIndex], t = box.indices[target.currentIndex]
                if (f === undefined || t === undefined || !box.cfg) return
                const m = box.cfg.map.slice(), old = m.indexOf(t)
                if (old < 0) return
                m[old] = m[f]; m[f] = t; box.save("map",m)
            }
        }
        Btn { flat: true; text: box.txt("Сбросить профиль","Reset profile"); onClicked: box.save("",null) }
    }
    LabelText { visible: text.trim() !== ""; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 15; color: hub.mintInk; text: (box.cfg ? box.indices.filter(n => box.cfg.map[n] !== n).map(n => box.names[n] + " → " + box.xbox[box.cfg.map[n]]).join("   ·   ") : "") + "   " + box.note }
}
