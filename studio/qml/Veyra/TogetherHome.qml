// SPDX-License-Identifier: GPL-3.0-only
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Rectangle {
    property var vyTogether: null
    property var vyView: null
    id: hub
    property bool choosing: true
    onChoosingChanged: scroll.contentY = 0
    color: bg
    signal page(string route)
    signal classic()
    // 9.3.2: theme and accent follow the panel (view.json through TogetherBridge)
    readonly property bool light: !!vyView && vyView.light === true
    readonly property color accent: vyView && /^#[0-9a-f]{6}$/i.test(vyView.accent || "") ? vyView.accent : "#9af4c0"
    readonly property color bg: light ? "#f4f6f8" : "#101214"
    readonly property color ink: light ? "#16191d" : "#f6f7fa"
    readonly property color dim: light ? "#59616c" : "#acb4bf"
    readonly property color sub: light ? "#3d4a46" : "#c5d3cf"
    readonly property color line: light ? "#dde1e6" : "#2a2e33"
    readonly property color mint: accent
    // accent as text: darker on the light theme to stay readable
    readonly property color mintInk: light ? Qt.darker(accent, 2.1) : accent
    function tone(c) { return light ? Qt.darker(c, 1.9) : c }
    readonly property bool slim: width < 820
    readonly property bool narrow: width < 640
    function open(mode) {
        vyTogether.text = mode
        vyTogether.trigger()
        vyTogether.text = ""
    }
    component LabelText: Text {
        color: hub.ink
        font.family: "Segoe UI"
        font.pixelSize: 14
        elide: Text.ElideRight
    }
    component Btn: AbstractButton {
        id: b
        property string glyph
        property bool highlight: false
        property bool flat: false
        implicitWidth: row.implicitWidth + 32
        implicitHeight: 42
        hoverEnabled: true
        background: Rectangle {
            radius: 11
            color: b.highlight ? (b.hovered ? Qt.lighter(hub.mint, 1.12) : hub.mint) : b.hovered ? (hub.light ? "#e7eaee" : "#343a42") : b.flat ? "transparent" : (hub.light ? "#ffffff" : "#282c32")
            border.width: b.visualFocus ? 2 : 0
            border.color: "#95aaff"
            opacity: b.down ? 0.7 : 1
        }
        contentItem: Item {
            Row {
                id: row
                anchors.centerIn: parent
                spacing: 9
                VIcon { name: b.glyph; size: 18; color: label.color; anchors.verticalCenter: parent.verticalCenter }
                LabelText { id: label; text: b.text; font.weight: Font.DemiBold; color: b.highlight ? "#0e2b1d" : hub.ink }
            }
        }
        HoverHandler { cursorShape: Qt.PointingHandCursor }
    }
    component Tile: AbstractButton {
        id: t
        property string glyph
        property string hint
        property color tint: hub.mint
        property bool primary: false
        property string art: ""
        readonly property color ink: hub.tone(tint)
        Layout.fillWidth: true
        Layout.preferredWidth: 1
        Layout.preferredHeight: hub.slim ? 112 : 140
        hoverEnabled: true
        background: Rectangle {
            color: hub.light ? (t.down ? "#e6ebe9" : t.hovered ? "#f7f9fa" : "#ffffff") : (t.down ? "#202a29" : t.hovered ? "#22272c" : "#181b1f")
            radius: 16
            border.color: t.hovered || t.visualFocus ? t.ink : t.primary ? Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.45) : hub.line
            gradient: t.primary ? primaryFill : null
            Gradient {
                id: primaryFill
                orientation: Gradient.Horizontal
                GradientStop { position: 0; color: Qt.tint(hub.light ? "#ffffff" : "#181b1f", Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, t.hovered ? 0.24 : 0.17)) }
                GradientStop { position: 1; color: Qt.tint(hub.light ? "#ffffff" : "#181b1f", Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.04)) }
            }
        }
        contentItem: Item {
            // 9.3.2: a line illustration in the tile's colour, behind the text
            Canvas {
                id: artCanvas
                visible: t.art !== ""
                // kept above the title and hint so the text never sits on the art
                height: Math.max(0, parent.height - 72); width: Math.min(height * 1.45, parent.width * 0.5)
                anchors.right: parent.right; anchors.rightMargin: 40
                anchors.top: parent.top; anchors.topMargin: 10
                opacity: t.hovered ? 0.7 : 0.42
                Behavior on opacity { NumberAnimation { duration: 140 } }
                property color c: t.ink
                onCChanged: requestPaint()
                onWidthChanged: requestPaint()
                onHeightChanged: requestPaint()
                onPaint: {
                    const g = getContext("2d")
                    g.reset()
                    const s = Math.min(width / 150, height / 104)
                    g.translate(width - 150 * s, height - 104 * s)
                    g.scale(s, s)
                    g.strokeStyle = c
                    g.fillStyle = c
                    g.lineWidth = 2.4
                    g.lineCap = "round"
                    g.lineJoin = "round"
                    const rr = (x, y, w, h, r) => { g.beginPath(); g.roundedRect(x, y, w, h, r, r); g.stroke() }
                    const pad = (x, y, k) => {
                        g.beginPath()
                        g.moveTo(x + 14 * k, y); g.lineTo(x + 46 * k, y)
                        g.bezierCurveTo(x + 58 * k, y, x + 62 * k, y + 8 * k, x + 64 * k, y + 20 * k)
                        g.bezierCurveTo(x + 66 * k, y + 34 * k, x + 58 * k, y + 40 * k, x + 50 * k, y + 32 * k)
                        g.lineTo(x + 44 * k, y + 26 * k); g.lineTo(x + 16 * k, y + 26 * k); g.lineTo(x + 10 * k, y + 32 * k)
                        g.bezierCurveTo(x + 2 * k, y + 40 * k, x - 6 * k, y + 34 * k, x - 4 * k, y + 20 * k)
                        g.bezierCurveTo(x - 2 * k, y + 8 * k, x + 2 * k, y, x + 14 * k, y)
                        g.closePath(); g.stroke()
                        g.beginPath(); g.moveTo(x + 10 * k, y + 13 * k); g.lineTo(x + 20 * k, y + 13 * k)
                        g.moveTo(x + 15 * k, y + 8 * k); g.lineTo(x + 15 * k, y + 18 * k); g.stroke()
                        g.beginPath(); g.arc(x + 44 * k, y + 10 * k, 2.4 * k, 0, 7); g.fill()
                        g.beginPath(); g.arc(x + 50 * k, y + 16 * k, 2.4 * k, 0, 7); g.fill()
                    }
                    const screen = (x, y, w, h) => {
                        rr(x, y, w, h, 6)
                        g.beginPath(); g.moveTo(x + w / 2, y + h); g.lineTo(x + w / 2, y + h + 9)
                        g.moveTo(x + w / 2 - 14, y + h + 9); g.lineTo(x + w / 2 + 14, y + h + 9); g.stroke()
                    }
                    const waves = (x, y, n) => {
                        for (let i = 1; i <= n; i++) { g.beginPath(); g.arc(x, y, 7 * i, -0.8, 0.8); g.stroke() }
                    }
                    if (t.art === "owner") {
                        rr(16, 22, 38, 64, 7); g.beginPath(); g.arc(35, 46, 10, 0, 7); g.stroke()
                        screen(70, 18, 70, 46)
                        g.beginPath(); g.moveTo(58, 56); g.lineTo(68, 52); g.stroke()
                    } else if (t.art === "guest") {
                        pad(52, 44, 1.2)
                        waves(128, 34, 3)
                    } else if (t.art === "invite") {
                        screen(6, 20, 54, 38); screen(90, 20, 54, 38)
                        g.setLineDash([5, 6]); g.beginPath(); g.moveTo(64, 39); g.lineTo(86, 39); g.stroke(); g.setLineDash([])
                        g.beginPath(); g.arc(75, 39, 4, 0, 7); g.fill()
                    } else if (t.art === "join") {
                        rr(80, 12, 54, 80, 8)
                        g.beginPath(); g.moveTo(20, 52); g.lineTo(96, 52); g.moveTo(84, 40); g.lineTo(98, 52); g.lineTo(84, 64); g.stroke()
                    } else if (t.art === "pad") {
                        pad(36, 34, 1.5)
                    } else if (t.art === "image") {
                        rr(18, 12, 116, 78, 9)
                        g.beginPath(); g.moveTo(26, 82); g.lineTo(58, 46); g.lineTo(80, 68); g.lineTo(96, 54); g.lineTo(126, 82); g.stroke()
                        g.beginPath(); g.arc(104, 32, 8, 0, 7); g.stroke()
                    }
                }
            }
            VIcon { x: 18; y: 17; size: 23; name: t.glyph; color: t.ink }
            VIcon { anchors.right: parent.right; anchors.rightMargin: 15; y: 19; size: 17; name: "right"; color: t.hovered ? t.ink : "#888f99" }
            Column {
                x: 18; width: parent.width - 30; anchors.bottom: parent.bottom; anchors.bottomMargin: 17; spacing: 5
                LabelText { width: parent.width; text: t.text; font.weight: Font.DemiBold; font.pixelSize: 17 }
                LabelText { width: parent.width; text: t.hint; color: hub.dim; font.pixelSize: 13 }
            }
        }
        HoverHandler { cursorShape: Qt.PointingHandCursor }
    }
    Canvas {
        // Same soft glow as the Together panel (style.css, body background).
        anchors.fill: parent
        property color glow: Qt.tint(hub.bg, Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, hub.light ? 0.22 : 0.12))
        onGlowChanged: requestPaint()
        onWidthChanged: requestPaint()
        onHeightChanged: requestPaint()
        onPaint: {
            const c = getContext("2d")
            c.reset()
            const g = c.createRadialGradient(width*0.12, -120, 0, width*0.12, -120, Math.max(700, width*0.8))
            g.addColorStop(0, glow); g.addColorStop(0.7, hub.bg); g.addColorStop(1, hub.bg)
            c.fillStyle = g; c.fillRect(0, 0, width, height)
        }
    }
    Flickable {
        id: scroll
        anchors.fill: parent
        anchors.topMargin: 54
        contentWidth: width
        contentHeight: Math.max(height, body.implicitHeight + 42)
        clip: true
        boundsBehavior: Flickable.StopAtBounds
        ScrollBar.vertical: ScrollBar {}
        ColumnLayout {
            id: body
            width: Math.min(scroll.width - (hub.slim ? 32 : 88), hub.choosing ? 890 : 1100)
            x: Math.round((scroll.width-width)/2)
            y: Math.max(10, Math.round((scroll.height-height)/2)-14)
            spacing: 18
            RowLayout {
                Layout.fillWidth: true
                spacing: 10
                Canvas {
                    implicitWidth: 32; implicitHeight: 32
                    onPaint: {
                        let c=getContext("2d")
                        c.fillStyle="#9af4c0"; c.beginPath(); c.moveTo(0,4); c.lineTo(9,4); c.lineTo(16,18); c.lineTo(23,4); c.lineTo(32,4); c.lineTo(16,32); c.closePath(); c.fill()
                        c.fillStyle="#afa7ff"; c.beginPath(); c.arc(16,6,3.8,0,Math.PI*2); c.fill()
                    }
                }
                LabelText { text: "Veyra Together"; font.pixelSize: 22; font.weight: Font.DemiBold; font.letterSpacing: -0.5 }
                Rectangle {
                    implicitWidth: ver.implicitWidth + 14; implicitHeight: 21; radius: 6; color: hub.light ? "#e3e7ec" : "#2a2f35"
                    LabelText { id: ver; anchors.centerIn: parent; text: "9.3.2 α"; font.pixelSize: 11; color: hub.dim }
                }
                Item { Layout.fillWidth: true }
                Btn { visible: !hub.choosing; objectName:"backRoles"; text: hub.narrow ? "Роли" : "Сменить роль"; glyph:"layers"; flat:true; onClicked: hub.choosing = true }
                Btn { visible: !hub.choosing && !hub.narrow; text: hub.narrow ? "" : "Настройки"; glyph: "settings"; flat: true; objectName: "settings"; Accessible.name: "Настройки"; onClicked: hub.page("set") }
            }
            Rectangle {
                Layout.fillWidth: true
                Layout.preferredHeight: Math.max(hub.slim ? 234 : 278, (hub.choosing ? chooseText.implicitHeight : ownerText.implicitHeight) + 48)
                radius: 21
                gradient: Gradient {
                    orientation: Gradient.Horizontal
                    GradientStop { position: 0; color: Qt.tint(hub.light ? "#ffffff" : "#16191c", Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.08)) }
                    GradientStop { position: 1; color: Qt.tint(hub.light ? "#ffffff" : "#16191c", Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.2)) }
                }
                border.color: Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, hub.light ? 0.5 : 0.28)
                Canvas {
                    visible: !hub.narrow
                    width: Math.min(parent.width*0.43,448); height: parent.height
                    anchors.right: parent.right
                    onWidthChanged: requestPaint()
                    onHeightChanged: requestPaint()
                    onPaint: {
                        const c=getContext("2d")
                        c.reset()
                        c.translate(width/2,height*0.47)
                        const k=Math.min(width/436,height/303)
                        c.scale(k,k)
                        function dot(x,y,r,col) { c.fillStyle=col; c.beginPath(); c.arc(x,y,r,0,Math.PI*2); c.fill() }
                        function shape(points,col) {
                            c.beginPath(); c.moveTo(points[0],points[1])
                            for(let j=2;j<points.length;j+=2)c.lineTo(points[j],points[j+1])
                            c.closePath(); c.fillStyle=col; c.fill()
                        }
                        c.save(); c.scale(1,0.42)
                        for(let i=0;i<5;i++){
                            c.lineWidth=1.5; c.strokeStyle="rgba(146,245,194,0.18)"
                            c.beginPath(); c.arc(0,98,97+i*23,0,Math.PI*2); c.stroke()
                        }
                        c.restore()
                        shape([-108,67,0,96,98,60,10,39],"#162b26")
                        c.save(); c.translate(-15,-12);c.transform(1,0.22,0,1,0,0)
                        shape([-58,-82,-13,-110,104,-110,58,-82],"#fafdfb")
                        shape([58,-82,104,-110,104,61,58,89],"#869998")
                        c.fillStyle="#dae6e3";c.fillRect(-58,-82,116,171)
                        dot(0,-24,49,"#192122")
                        for(let y=-66;y<20;y+=5)for(let x=-42;x<=42;x+=5)
                            if(x*x+(y+24)*(y+24)<1920)dot(x,y,1.35,"#3d4746")
                        dot(-44,74,4,"#899b98");dot(-44,74,2,"#a4f6c6")
                        c.fillStyle="#566360";c.fillRect(23,71,16,5)
                        c.restore()
                        c.save();c.translate(63,57);c.rotate(-0.15)
                        c.beginPath();c.moveTo(-44,-36);c.bezierCurveTo(-68,-35,-82,49,-62,49);c.bezierCurveTo(-49,50,-40,21,-24,20);c.lineTo(24,20);c.bezierCurveTo(40,21,49,50,62,49);c.bezierCurveTo(82,49,68,-35,44,-36);c.closePath()
                        c.fillStyle="#f1f5f4";c.fill();c.strokeStyle="#acbeba";c.lineWidth=2;c.stroke()
                        for (const pt of [[-43,-13],[19,4]]) { dot(pt[0],pt[1],11,"#414e4e");dot(pt[0],pt[1],8,"#202a2a") }
                        dot(0,-23,6,"#53605e")
                        c.fillStyle="#273333";c.fillRect(-24,-5,7,21);c.fillRect(-31,2,21,7)
                        dot(43,-22,4.6,"#c49e48");dot(34,-13,4.6,"#5696df");dot(52,-13,4.6,"#e6756e");dot(43,-4,4.6,"#59b681")
                        c.restore()
                    }
                }
                Column {
                    id: chooseText
                    visible: hub.choosing
                    x: hub.slim ? 21 : 34
                    anchors.verticalCenter: parent.verticalCenter
                    width: parent.width * (hub.narrow ? 1 : 0.61) - x*2
                    spacing: 15
                    LabelText { text: "СОВМЕСТНАЯ ИГРА"; color: hub.mintInk; font.pixelSize: 12; font.letterSpacing: 1.8; font.weight: Font.DemiBold }
                    LabelText { text: "Выбери роль"; font.weight: Font.DemiBold; font.pixelSize: hub.slim ? 30 : 40; font.letterSpacing: -1 }
                    LabelText { width: parent.width; text: "Если Xbox подключён к этому ПК, выбери владельца. Есть код от друга? Заходи как гость."; color: hub.sub; wrapMode: Text.Wrap; font.pixelSize: 15; lineHeight: 1.25 }
                }
                Column {
                    id: ownerText
                    visible: !hub.choosing
                    x: hub.slim ? 21 : 34
                    width: parent.width - x*2
                    anchors.verticalCenter: parent.verticalCenter
                    spacing: 13
                    Row {
                        spacing: 8
                        Rectangle { width:8; height:8; radius:4; anchors.verticalCenter: parent.verticalCenter; color: veyra.running ? hub.mint : "#a8b8b4" }
                        LabelText { color: hub.sub; font.pixelSize:13; text: veyra.running ? "Идёт воспроизведение" : veyra.hasSource ? "Источник выбран" : "Источник не выбран" }
                    }
                    LabelText { text: veyra.hasSource ? "Вернуться к видео" : "Играть с консоли"; font.pixelSize: hub.slim ? 27 : 36; font.weight: Font.DemiBold; font.letterSpacing: -0.7 }
                    LabelText { width: parent.width*(hub.narrow ? 1 : 0.61); color: hub.sub; text: veyra.hasCaptureSession ? veyra.captureSessionSummary : "Видео с карты захвата и управление через Xbox V2" ; wrapMode: Text.Wrap; maximumLineCount: 2 }
                    Flow {
                        // The order of work for the owner; the first step reflects the real source state.
                        width: parent.width
                        spacing: 6
                        Repeater {
                            model: [
                                { n: "1", t: "Карта захвата", done: veyra.hasSource },
                                { n: "2", t: "Xbox V2", done: false },
                                { n: "3", t: "Пригласить друга", done: false }
                            ]
                            Row {
                                spacing: 6
                                Rectangle {
                                    width: 20; height: 20; radius: 10
                                    color: modelData.done ? hub.mint : "transparent"
                                    border.color: modelData.done ? hub.mint : "#6f8a82"
                                    anchors.verticalCenter: parent.verticalCenter
                                    LabelText { anchors.centerIn: parent; text: modelData.done ? "✓" : modelData.n; font.pixelSize: 11; font.weight: Font.DemiBold; color: modelData.done ? "#0e2b1d" : hub.sub }
                                }
                                LabelText { text: modelData.t; font.pixelSize: 13; color: modelData.done ? hub.mintInk : hub.sub; anchors.verticalCenter: parent.verticalCenter }
                                LabelText { visible: index < 2; text: "—"; color: "#5d6f69"; font.pixelSize: 13; anchors.verticalCenter: parent.verticalCenter; leftPadding: 2; rightPadding: 2 }
                            }
                        }
                    }
                    Item { width: 1; height: 2 }
                    Row {
                        spacing: 9
                        Btn { objectName:"capture"; glyph: veyra.hasSource ? "play" : "video"; highlight:true; text: veyra.hasSource ? "Открыть видео" : "Карта захвата"; onClicked: veyra.hasSource ? hub.page("min") : veyra.openCaptureDialog() }
                        Btn { objectName:"xbox"; glyph:"gamepad"; text:"Xbox V2"; onClicked: veyra.openXboxDialog() }
                    }
                }
            }
            GridLayout {
                visible: hub.choosing
                Layout.fillWidth: true
                columns: hub.narrow ? 1 : 2
                columnSpacing: 14
                rowSpacing: 12
                Tile { objectName:"chooseHost"; glyph:"cast"; art:"owner"; text:"Я владелец"; hint:"Настроить Xbox и пригласить друга"; onClicked: hub.choosing = false }
                Tile { objectName:"chooseGuest"; glyph:"gamepad"; art:"guest"; tint:"#b8b1ff"; text:"Я гость"; hint:"Ввести код и проверить геймпад"; onClicked: hub.open("join") }
            }
            GridLayout {
                visible: !hub.choosing
                Layout.fillWidth: true; columns: hub.slim ? 2 : 4; columnSpacing: 12; rowSpacing: 12
                Tile { objectName:"host"; glyph:"cast"; art:"invite"; primary: true; text:"Пригласить друга"; hint:"Создать комнату"; onClicked: hub.open("host") }
                Tile { objectName:"join"; glyph:"right"; art:"join"; text:"Стать гостем"; hint:"Войти по коду друга"; tint:"#b8b1ff"; onClicked: hub.open("join") }
                Tile { objectName:"pad"; glyph:"gamepad"; art:"pad"; text:"Геймпады"; hint:"Кнопки, стики и вибрация"; tint:"#a8c9ff"; onClicked: hub.open("pad") }
                Tile { objectName:"image"; glyph:"sliders"; art:"image"; text:"Изображение"; hint:"Масштаб, цвет и эффекты"; tint:"#f3ca93"; onClicked: hub.page("pro") }
            }
            Flow {
                visible: !hub.choosing
                Layout.fillWidth: true; spacing: 4
                Btn { glyph:"folder"; text:"Файл"; flat:true; onClicked: veyra.openFileDialog() }
                Btn { glyph:"monitor"; text:"Захват экрана"; flat:true; onClicked: veyra.openScreenCaptureDialog() }
                Btn { visible: veyra.hasSource; glyph:"video"; text:"Сменить карту"; flat:true; onClicked: veyra.openCaptureDialog() }
                Btn { glyph:"layers"; text:"Все источники"; flat:true; onClicked: hub.classic() }
            }
        }
    }
}
