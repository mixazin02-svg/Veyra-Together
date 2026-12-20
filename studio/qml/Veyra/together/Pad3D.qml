// SPDX-License-Identifier: GPL-3.0-only
// 11.5: the gamepad in 3D, in a soft photo studio. Drag to turn it, the
// wheel brings it closer, the menu shows it from a side, the dots repaint it.
// Pressed buttons light up, sticks tilt and triggers move with the live input.
// Loaded by PadCheck through a Loader: without Qt Quick 3D it falls back to
// the flat PadView.
import QtQuick
import QtQuick.Controls
import QtQuick3D
import ".."
Item {
    id: p3
    readonly property bool modelReady: pad.status === Loader3D.Ready && !!pad.item && !!pad.item.pad && !!pad.item.pad.parts && pad.item.pad.parts.length > 0
    readonly property bool modelFailed: pad.status === Loader3D.Error || (pad.status === Loader3D.Ready && !modelReady)
    // 12.1: the model loaded, but did the GPU draw it? A grab of the scene
    // with no opaque pixel means a driver that renders nothing without an error.
    property bool renderBlank: false
    property bool renderChecked: false
    property int probes: 0
    property int lastProbe: -1
    onModelChanged: { renderChecked = false; renderBlank = false; probes = 0 }
    // counted in frames, not by a timer: it looks once 1.5 s of frames were drawn
    FrameAnimation {
        id: probeClock
        property real since: 0
        running: p3.modelReady && p3.visible && !p3.renderChecked && p3.width > 64 && p3.height > 40
        onRunningChanged: since = 0
        onTriggered: {
            since += frameTime
            if (since < 1.5) return
            since = 0
            v3.grabToImage(r => { probeImg.source = ""; probeImg.source = r.url }, Qt.size(96, 60))
        }
    }
    Image {
        id: probeImg
        width: 96; height: 60; visible: false; cache: false; asynchronous: false
        onStatusChanged: if (status === Image.Ready) probe.requestPaint()
    }
    Canvas {
        id: probe
        // painted only while it is drawn: nearly invisible, under the scene
        width: 96; height: 60; opacity: 0.01; z: -1; enabled: false
        onPaint: {
            if (probeImg.status !== Image.Ready) return
            const c = getContext("2d")
            c.clearRect(0, 0, width, height)
            c.drawImage(probeImg, 0, 0, width, height)
            const d = c.getImageData(0, 0, width, height).data
            let n = 0
            for (let i = 3; i < d.length; i += 4) if (d[i] > 16) n++
            probeImg.source = ""
            p3.probes++
            p3.lastProbe = n
            // a pad covers hundreds of these pixels; two blank grabs in a row are the verdict
            if (n >= 40) { p3.renderBlank = false; p3.renderChecked = true }
            else if (p3.probes >= 2) { p3.renderBlank = true; p3.renderChecked = true; console.warn("Together 3D drew nothing on", GraphicsInfo.api, "- showing 2D") }
        }
    }
    // 12.1: «Качество 3D» in the pad check: the low one has no shadows and less smoothing
    readonly property bool lowQuality: hub.pad3dLow
    objectName: "pad3d"
    property string model: "series"  // PadView's names: series one x360 ps5 ps4 ps3 switch
    property var st: null             // padview.go: { b, ax, lt, rt }
    property bool live: true
    property bool expanded: false
    property bool bare: false // 11.5: the hero of the home screen: no controls over it
    signal expand(bool on)
    readonly property string geom: ({ series: "series", one: "one", x360: "x360", ps5: "ps5", ps4: "ps4", ps3: "ps3", switch: "switch" })[model] || "series"
    // 11.5: a model of your own from my-pads (mypads.go) wins over the built-in one
    property var broken: ({})
    // Older personal packs supplied one Series model for all Xbox controllers.
    readonly property string customGeom: hub.myPads.models[geom] && !broken[geom] ? geom
        : (geom === "one" || geom === "x360") && hub.myPads.models.series && !broken.series ? "series" : ""
    readonly property bool mine: customGeom !== ""

    // colours of each kind; the light strip and the glow follow the accent
    readonly property var palettes: ({
        // 11.10: the first colour of the Series, DualSense, DualShock 4 and 3 is the one of the Blender model (glb_pads.py)
        ps5: [
            { t: hub.tr("Белый"), shell: "#e7eaf1", core: "#1c1e24", face: "#c6c9d0", glyph: "#525460", stick: "#111218", stickTop: "#24252a" },
            { t: hub.tr("Чёрный"), shell: "#1f2024", core: "#131417", face: "#2b2d32", glyph: "#7d838d" },
            { t: hub.tr("Красный"), shell: "#a3192c", core: "#17181b", face: "#26272b", glyph: "#8a8f98" },
            { t: hub.tr("Синий"), shell: "#7fa6e6", core: "#1b1d24", face: "#e3e8f2", glyph: "#8e97a8" },
            { t: hub.tr("Фиолетовый"), shell: "#5b3fbf", core: "#16151c", face: "#27252e", glyph: "#8c88a0" },
            { t: hub.tr("Розовый"), shell: "#ec8fb5", core: "#1d1a1d", face: "#f3e6ec", glyph: "#a5939b" }
        ],
        ps4: [
            { t: hub.tr("Чёрный"), shell: "#1f2024", core: "#232429", face: "#313238", glyph: "#888", glyph0: "#579dff", glyph1: "#ff3f46", glyph2: "#ff8bcb", glyph3: "#30e5bb", stick: "#24252a", stickTop: "#17181e" },
            { t: hub.tr("Белый"), shell: "#eceef1", core: "#1d1e22", face: "#2a2c31", glyph: "#888", glyph0: "#7c9ce6", glyph1: "#e5585f", glyph2: "#d983c9", glyph3: "#43c39b" },
            { t: hub.tr("Синий"), shell: "#294c8f", core: "#141824", face: "#25324a", glyph: "#888", glyph0: "#9db6ee", glyph1: "#ef7a80", glyph2: "#e3a2d6", glyph3: "#6fd4b2" },
            { t: hub.tr("Красный"), shell: "#9c1b2a", core: "#1a1214", face: "#3a2025", glyph: "#888", glyph0: "#9db6ee", glyph1: "#ff9da2", glyph2: "#e3a2d6", glyph3: "#6fd4b2" }
        ],
        series: [
            { t: hub.tr("Чёрный"), shell: "#1f2024", core: "#111218", face: "#313238", glyph: "#eff2f7", glyph0: "#86e939", glyph1: "#ff4040", glyph2: "#1ca4ff", glyph3: "#ffda35", stick: "#17181e", stickTop: "#24252a" },
            { t: hub.tr("Белый"), shell: "#edeff2", core: "#232428", face: "#26272b", glyph: "#d0d3d9", glyph0: "#46c25d", glyph1: "#e5484d", glyph2: "#3d7bff", glyph3: "#f2b632" },
            { t: hub.tr("Синий"), shell: "#2f6fd6", core: "#18233a", face: "#16233d", glyph: "#c2cee5", glyph0: "#7ee08f", glyph1: "#ff8a8e", glyph2: "#9cc0ff", glyph3: "#ffd57a" },
            { t: hub.tr("Красный"), shell: "#c41f30", core: "#2b1316", face: "#2a1416", glyph: "#e4c2c6", glyph0: "#7ee08f", glyph1: "#ff8a8e", glyph2: "#9cc0ff", glyph3: "#ffd57a" },
            { t: hub.tr("Салатовый"), shell: "#c9dd3f", core: "#24261c", face: "#25261f", glyph: "#d8dca8", glyph0: "#46c25d", glyph1: "#e5484d", glyph2: "#3d7bff", glyph3: "#f2b632" }
        ],
        ps3: [
            { t: hub.tr("Чёрный"), shell: "#111218", core: "#232429", face: "#3f4045", glyph: "#888", glyph0: "#579dff", glyph1: "#ff3f46", glyph2: "#ff8bcb", glyph3: "#30e5bb", stick: "#090a12", stickTop: "#24252a" },
            { t: hub.tr("Белый"), shell: "#eceef1", core: "#d9dce1", face: "#e3e5e9", glyph: "#888", glyph0: "#579dff", glyph1: "#ff3f46", glyph2: "#ff8bcb", glyph3: "#30e5bb", stick: "#e6e8ec", stickTop: "#d4d7dc" },
            { t: hub.tr("Серебристый"), shell: "#b9bdc4", core: "#8e939b", face: "#a7abb2", glyph: "#888", glyph0: "#3f7fe0", glyph1: "#d9343c", glyph2: "#d66aa8", glyph3: "#1fae8c" },
            { t: hub.tr("Красный"), shell: "#9c1b2a", core: "#6e1420", face: "#2a1416", glyph: "#888", glyph0: "#9db6ee", glyph1: "#ff9da2", glyph2: "#e3a2d6", glyph3: "#6fd4b2" },
            { t: hub.tr("Синий"), shell: "#294c8f", core: "#1d3567", face: "#25324a", glyph: "#888", glyph0: "#9db6ee", glyph1: "#ef7a80", glyph2: "#e3a2d6", glyph3: "#6fd4b2" }
        ],
        // 11.7: the 360 has glossy coloured face buttons, light sticks on the white one and a silver guide
        x360: [
            { t: hub.tr("Белый"), shell: "#f1f2f4", core: "#c9ccd2", face: "#d8dbe0", glyph: "#f6f7f9", guide: "#b9bdc4", stick: "#d4d7dc", stickTop: "#c3c7cd",
              face0: "#3fae49", face1: "#d8333c", face2: "#2f6fd6", face3: "#e9b725" },
            { t: hub.tr("Чёрный"), shell: "#1e1f23", core: "#2b2d32", face: "#26272b", glyph: "#f0f1f3", guide: "#8d9199",
              face0: "#2f8c3a", face1: "#b3262e", face2: "#2457ad", face3: "#c9971b" }
        ],
        switch: [
            { t: hub.tr("Чёрный"), shell: "#2a2c31", core: "#17181b", face: "#1d1e22", glyph: "#c7cad0", shellRough: 0.25 },
            { t: hub.tr("Белый"), shell: "#eceef1", core: "#24262a", face: "#27292d", glyph: "#d0d3d9" },
            { t: hub.tr("Синий"), shell: "#2fa7e0", core: "#17252e", face: "#1a2a33", glyph: "#d4e9f4" },
            { t: hub.tr("Красный"), shell: "#e8453c", core: "#2a1514", face: "#2a1716", glyph: "#f3d2cf" }
        ]
    })
    readonly property var colors: palettes[geom] || palettes.series
    // 11.7: models with a light (DualSense strips, DualShock 4 bar, the 360 ring) take a player colour
    readonly property bool hasLight: geom === "ps5" || geom === "ps4" || geom === "x360"
    readonly property var lights: [
        { t: hub.tr("Акцент"), c: "" }, { t: hub.tr("Синий"), c: "#2f7bff" }, { t: hub.tr("Красный"), c: "#ff3b3b" },
        { t: hub.tr("Зелёный"), c: "#36d66b" }, { t: hub.tr("Розовый"), c: "#ff5fb8" }
    ]
    readonly property color lightColor: hub.padLight !== "" ? hub.padLight : hub.mint
    readonly property int colorAt: Math.max(0, Math.min(Math.floor(Number(hub.padColors[geom])) || 0, colors.length - 1))
    readonly property var paint: {
        const c = colors[colorAt], o = { stick: "#1f2024", stickTop: "#2a2b30", dark: "#0f1012", light: hub.mint }
        for (const k in c) if (k !== "t") o[k] = c[k]
        return o
    }

    // ---- the camera: views, dragging, zoom ----
    readonly property var views: [
        { v: "studio", t: hub.tr("Студия"), yaw: 0, pitch: 12, zoom: 1, at: [0, 0, 0] },
        { v: "front", t: hub.tr("Спереди"), yaw: 0, pitch: 0, zoom: 1, at: [0, 0, 0] },
        { v: "back", t: hub.tr("Сзади"), yaw: 180, pitch: -8, zoom: 1, at: [0, 0, 0] },
        { v: "top", t: hub.tr("Сверху"), yaw: 0, pitch: 82, zoom: 1.05, at: [0, 0, 0] },
        { v: "bottom", t: hub.tr("Снизу"), yaw: 0, pitch: -78, zoom: 1.05, at: [0, 0, 0] },
        { v: "side", t: hub.tr("Сбоку"), yaw: -90, pitch: 4, zoom: 1.05, at: [0, 0, 0] },
        { v: "rt", t: hub.tr("Правый курок"), yaw: 150, pitch: 22, zoom: 2.3, at: [44, 34, -16] },
        { v: "lt", t: hub.tr("Левый курок"), yaw: -150, pitch: 22, zoom: 2.3, at: [-44, 34, -16] }
    ]
    property string view: "studio"
    property real yaw: 0
    property real pitch: 12
    property real zoom: 1
    property vector3d at: Qt.vector3d(0, 0, 0)
    property bool easing: false
    property real spin: 0 // the slow turn of the studio view
    function show(v) {
        const w = views.find(x => x.v === v) || views[0]
        view = w.v
        easing = hub.motion
        // the short way round
        let y = w.yaw + (w.v === "studio" ? spin : 0)
        while (y - yaw > 180) y -= 360
        while (y - yaw < -180) y += 360
        yaw = y; pitch = w.pitch; zoom = w.zoom; at = Qt.vector3d(w.at[0], w.at[1], w.at[2])
        settle.restart()
    }
    function reset() { spin = 0; show("studio") }
    Timer { id: settle; interval: 700; onTriggered: p3.easing = false }
    Behavior on yaw { enabled: p3.easing; NumberAnimation { duration: 650; easing.type: Easing.InOutCubic } }
    Behavior on pitch { enabled: p3.easing; NumberAnimation { duration: 650; easing.type: Easing.InOutCubic } }
    Behavior on zoom { enabled: p3.easing; NumberAnimation { duration: 650; easing.type: Easing.InOutCubic } }
    Behavior on at { enabled: p3.easing; Vector3dAnimation { duration: 650; easing.type: Easing.InOutCubic } }

    // the studio view turns slowly while nobody touches it; a press brings the face round
    readonly property bool pressing: !!st && live && (st.b !== 0 || st.ax.some(a => Math.abs(a) > 0.3) || st.lt > 0.1 || st.rt > 0.1)
    property bool quiet: true
    function touch() { quiet = false; idle.restart() }
    Timer { id: idle; interval: 2500; onTriggered: p3.quiet = true }
    onPressingChanged: if (pressing) {
        touch()
        const back = Math.abs((((yaw % 360) + 540) % 360) - 180) < 100
        if (view === "studio" && back) { spin = 0; show("studio") }
    }
    Timer {
        running: p3.view === "studio" && p3.visible && hub.ambient && p3.Window.active && !drag.active && !p3.easing && p3.quiet
        interval: 33; repeat: true
        onTriggered: { p3.yaw += 0.25; p3.spin += 0.25 }
    }

    // ---- the soft floor shadow and the scene ----
    Canvas {
        id: floor
        anchors.horizontalCenter: parent.horizontalCenter
        y: parent.height * 0.76
        width: parent.width * 0.5 / Math.max(0.8, p3.zoom) * (0.7 + 0.3 * Math.abs(Math.cos(p3.yaw * Math.PI / 180)))
        height: width * 0.16
        opacity: (hub.light ? 0.30 : 0.6) / Math.max(1, p3.zoom * p3.zoom) * (1 - Math.min(0.6, Math.abs(p3.pitch) / 120))
        onPaint: {
            const c = getContext("2d")
            c.reset()
            c.save()
            c.scale(1, height / width)
            const g = c.createRadialGradient(width / 2, width / 2, 0, width / 2, width / 2, width / 2)
            g.addColorStop(0, "rgba(0,0,0,0.9)")
            g.addColorStop(0.45, "rgba(0,0,0,0.35)")
            g.addColorStop(1, "rgba(0,0,0,0)")
            c.fillStyle = g
            c.fillRect(0, 0, width, width)
            c.restore()
        }
        onWidthChanged: requestPaint()
    }
    View3D {
        id: v3
        anchors.fill: parent
        camera: cam
        environment: SceneEnvironment {
            backgroundMode: SceneEnvironment.Transparent
            antialiasingMode: p3.lowQuality ? SceneEnvironment.NoAA : SceneEnvironment.MSAA
            antialiasingQuality: SceneEnvironment.High
            lightProbe: Texture { source: "pad3d/studio.hdr" }
            probeExposure: hub.light ? 0.9 : 0.7
        }
        PerspectiveCamera { id: cam; z: (p3.bare ? 300 : 330) / p3.zoom; fieldOfView: 30; clipNear: 5; clipFar: 2000 }
        DirectionalLight { eulerRotation: Qt.vector3d(-42, -28, 0); brightness: 0.85; castsShadow: !p3.lowQuality; shadowMapQuality: Light.ShadowMapQualityHigh; shadowFactor: 30 }
        DirectionalLight { eulerRotation: Qt.vector3d(-8, 145, 0); brightness: 0.28 }
        Node {
            id: turn
            y: 6
            eulerRotation: Qt.vector3d(p3.pitch, p3.yaw, 0)
            Node {
                position: p3.at.times(-1)
                Loader3D {
                    id: pad
                    source: p3.mine ? hub.myPads.dir + "Pad_" + p3.customGeom + ".qml" : "pad3d/Pad_" + p3.geom + ".qml"
                    asynchronous: false
                    onLoaded: p3.bind()
                    onStatusChanged: if (status === Loader3D.Error && p3.mine) { const b = Object.assign({}, p3.broken); b[p3.customGeom] = true; p3.broken = b }
                }
            }
        }
    }
    // 11.6: who made the model (CAD models used with their authors' permission)
    readonly property var credit: pad.item && pad.item.pad && pad.item.pad.credit ? pad.item.pad.credit : null
    function bind() {
        if (!pad.item) return
        pad.item.st = Qt.binding(() => p3.st)
        pad.item.paint = Qt.binding(() => p3.paint)
        pad.item.accent = Qt.binding(() => hub.mint)
        pad.item.light = Qt.binding(() => p3.lightColor)
        pad.item.live = Qt.binding(() => p3.live)
    }

    // ---- input: drag turns, the wheel zooms, a double click resets ----
    DragHandler {
        id: drag
        target: null
        property real y0: 0
        property real p0: 0
        onActiveChanged: if (active) { p3.easing = false; y0 = p3.yaw; p0 = p3.pitch; if (p3.view !== "studio") p3.view = "free" }
        onTranslationChanged: if (active) {
            p3.yaw = y0 + translation.x * 0.45
            p3.pitch = Math.max(-89, Math.min(89, p0 + translation.y * 0.4))
            p3.touch()
        }
    }
    WheelHandler {
        onWheel: event => { p3.easing = false; p3.zoom = Math.max(0.7, Math.min(3, p3.zoom * (event.angleDelta.y > 0 ? 1.1 : 1 / 1.1))); p3.touch() }
    }
    TapHandler { acceptedButtons: Qt.LeftButton; onDoubleTapped: p3.reset() }
    HoverHandler { cursorShape: drag.active ? Qt.ClosedHandCursor : Qt.OpenHandCursor }

    // ---- the controls over the scene ----
    Row {
        anchors.top: parent.top; anchors.right: parent.right; anchors.margins: 12
        visible: !p3.bare
        spacing: 8
        IconBtn { glyph: "spin"; tip: hub.tr("Студия: медленное вращение"); on: p3.view === "studio"; onClicked: p3.show(p3.view === "studio" ? "front" : "studio") }
        IconBtn { glyph: "reset"; tip: hub.tr("Сбросить вид"); onClicked: p3.reset() }
        IconBtn { glyph: p3.expanded ? "shrink" : "expand"; tip: p3.expanded ? hub.tr("Обычный размер") : hub.tr("Крупно"); onClicked: p3.expand(!p3.expanded) }
    }
    LabelText {
        objectName: "padCredit"
        anchors.left: parent.left; anchors.top: parent.top; anchors.margins: 14
        visible: !!p3.credit && !p3.bare
        text: p3.credit ? hub.tr("Модель: ") + p3.credit.by + (String(p3.credit.url || "").indexOf("grabcad") >= 0 ? " · GrabCAD" : "") : ""
        font.pixelSize: 11; font.underline: credit.hovered && !!(p3.credit && p3.credit.url); color: hub.dim
        ToolTip.visible: credit.hovered; ToolTip.text: p3.credit ? hub.tr("С разрешения автора, только для некоммерческого использования") + (p3.credit.url ? "\n" + p3.credit.url : "") : ""
        HoverHandler { id: credit; cursorShape: p3.credit && p3.credit.url ? Qt.PointingHandCursor : Qt.ArrowCursor }
        TapHandler { onTapped: if (p3.credit && p3.credit.url) Qt.openUrlExternally(p3.credit.url) }
    }
    Column {
        anchors.left: parent.left; anchors.bottom: parent.bottom; anchors.margins: 14
        spacing: 3
        visible: p3.width > 520 && !p3.bare
        Row { spacing: 6; NavIcon { width: 14; height: 14; name: "mouse"; color: hub.dim } LabelText { text: hub.tr("Тяните, чтобы вращать"); font.pixelSize: 11; color: hub.dim } }
        Row { spacing: 6; NavIcon { width: 14; height: 14; name: "spin"; color: hub.dim } LabelText { text: hub.tr("Колесо — ближе, двойной щелчок — сброс"); font.pixelSize: 11; color: hub.dim } }
    }
    // colour dots
    Column {
        anchors.horizontalCenter: parent.horizontalCenter; anchors.bottom: parent.bottom; anchors.bottomMargin: 10
        visible: !p3.bare
        spacing: 4
        Row {
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: 10
            Repeater {
                model: p3.colors
                AbstractButton {
                    id: dot
                    width: 22; height: 22
                    hoverEnabled: true
                    Accessible.name: modelData.t
                    ToolTip.visible: hovered; ToolTip.text: modelData.t; ToolTip.delay: 300
                    onClicked: { const m = Object.assign({}, hub.padColors); m[p3.geom] = index; hub.padColors = m }
                    background: Item {
                        Rectangle { anchors.centerIn: parent; width: 22; height: 22; radius: 11; color: "transparent"; border.width: 1.5; border.color: index === p3.colorAt ? hub.mint : "transparent" }
                        Rectangle {
                            anchors.centerIn: parent; width: 15; height: 15; radius: 7.5
                            color: modelData.shell; border.color: Qt.rgba(0, 0, 0, 0.18)
                            scale: dot.hovered ? 1.15 : 1
                            Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 120 } }
                        }
                    }
                    HoverHandler { cursorShape: Qt.PointingHandCursor }
                }
            }
        }
        LabelText { anchors.horizontalCenter: parent.horizontalCenter; text: p3.colors[p3.colorAt].t; font.pixelSize: 11; color: hub.dim }
        Row {
            anchors.horizontalCenter: parent.horizontalCenter
            visible: p3.hasLight
            spacing: 7
            LabelText { anchors.verticalCenter: parent.verticalCenter; text: hub.tr("Подсветка"); font.pixelSize: 11; color: hub.dim }
            Repeater {
                model: p3.lights
                AbstractButton {
                    id: ld
                    objectName: "padLight" + index
                    width: 16; height: 16
                    hoverEnabled: true
                    Accessible.name: hub.tr("Подсветка") + ": " + modelData.t
                    ToolTip.visible: hovered; ToolTip.text: modelData.t; ToolTip.delay: 300
                    onClicked: hub.padLight = modelData.c
                    background: Item {
                        Rectangle { anchors.centerIn: parent; width: 16; height: 16; radius: 8; color: "transparent"; border.width: 1.5; border.color: hub.padLight === modelData.c ? hub.ink : "transparent" }
                        Rectangle {
                            anchors.centerIn: parent; width: 10; height: 10; radius: 5
                            color: modelData.c !== "" ? modelData.c : hub.mint
                            scale: ld.hovered ? 1.2 : 1
                            Behavior on scale { enabled: hub.motion; NumberAnimation { duration: 120 } }
                        }
                    }
                    HoverHandler { cursorShape: Qt.PointingHandCursor }
                }
            }
        }
    }
    // the view menu, as a pill
    AbstractButton {
        id: viewBtn
        visible: !p3.bare
        anchors.right: parent.right; anchors.bottom: parent.bottom; anchors.margins: 12
        implicitWidth: viewRow.implicitWidth + 26; implicitHeight: 34
        hoverEnabled: true
        onClicked: viewMenu.opened ? viewMenu.close() : viewMenu.open()
        background: Rectangle { radius: height / 2; color: viewBtn.hovered ? hub.raised : hub.glass; border.color: viewMenu.opened ? hub.mint : hub.hair; border.width: viewMenu.opened ? 1.5 : 1 }
        contentItem: Item {
            Row {
                id: viewRow
                anchors.centerIn: parent; spacing: 6
                NavIcon { width: 15; height: 15; name: "cube"; color: hub.ink; anchors.verticalCenter: parent.verticalCenter }
                LabelText { text: (p3.views.find(x => x.v === p3.view) || { t: hub.tr("Свободный вид") }).t; font.pixelSize: 12; font.weight: Font.DemiBold; anchors.verticalCenter: parent.verticalCenter }
                NavIcon { width: 13; height: 13; name: "down"; color: hub.dim; anchors.verticalCenter: parent.verticalCenter }
            }
        }
        HoverHandler { cursorShape: Qt.PointingHandCursor }
        Popup {
            id: viewMenu
            y: -height - 8; x: parent.width - width
            width: 190; padding: 6
            background: Rectangle { radius: 14; color: hub.paper; border.color: hub.hair }
            contentItem: Column {
                spacing: 1
                Repeater {
                    model: p3.views
                    AbstractButton {
                        id: vi
                        width: 178; height: 32
                        hoverEnabled: true
                        onClicked: { p3.show(modelData.v); viewMenu.close() }
                        background: Rectangle { radius: 9; color: vi.hovered ? hub.raised : "transparent" }
                        contentItem: Item {
                            LabelText { anchors.left: parent.left; anchors.leftMargin: 10; anchors.verticalCenter: parent.verticalCenter; text: modelData.t; font.pixelSize: 12; color: modelData.v === p3.view ? hub.mintInk : hub.ink }
                            NavIcon { visible: modelData.v === p3.view; anchors.right: parent.right; anchors.rightMargin: 8; anchors.verticalCenter: parent.verticalCenter; width: 14; height: 14; name: "check"; color: hub.mintInk }
                        }
                    }
                }
            }
        }
    }
}
