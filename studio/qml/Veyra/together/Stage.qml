// SPDX-License-Identifier: GPL-3.0-only
// 10.4: the guest's video, full page, inside Veyra, and the bar under it.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import Together 1.0
import ".."
Rectangle {
    id: stage
    property alias area: videoArea
    visible: hub.watching
    // 16.3: only while no frame has come. The video lies over all this in a
    // window of its own, and Qt went on painting the pulse under it, sixty
    // times a second for the whole game, with the processor.
    readonly property bool waiting: visible && !hub.gs.frames
    anchors.fill: parent
    color: "#050507"
    // 18.0: dots around the game in the colours of its last frame (cover.go), still:
    // they are painted anew only when that frame or the window changes
    readonly property bool framed: !hub.barHidden && width > 900
    DotHalo {
        anchors.fill: parent
        source: hub.artNow; colors: hub.waveOf(hub.withId); rest: "#1c1c22"
        pitch: stage.width > 1500 ? 14 : 11
        hole: Qt.rect(videoArea.x - 5, videoArea.y - 5, videoArea.width + 10, videoArea.height + 10)
        reach: Math.max(120, stage.width * 0.16)
    }
    Item {
        id: videoArea
        // 11.2: the video takes its new size at once (VTPlay moves its window
        // once); only the bar below animates into the space. 18.0: it is as large as
        // sixteen to nine fits; what is left, and a narrow edge while the bar is
        // there, belongs to the dots
        readonly property real low: bar.shown ? bar.tall : 8
        readonly property real edge: stage.framed ? Math.round(stage.width * 0.018) : 0
        readonly property real most: Math.min(stage.width - 2 * edge, (stage.height - low - (edge ? edge + 4 : 0)) * 16 / 9)
        width: Math.round(most); height: Math.round(most * 9 / 16)
        x: Math.round((stage.width - width) / 2); y: Math.round((stage.height - low - height + (edge ? edge - 4 : 0)) / 2)
        onWidthChanged: Qt.callLater(hub.sendView)
        onHeightChanged: Qt.callLater(hub.sendView)
        onXChanged: Qt.callLater(hub.sendView)
        onYChanged: Qt.callLater(hub.sendView)
        Rectangle { anchors.fill: parent; color: "#0a0a0e" }
        // the picture is on its way
        Loader {
            anchors.fill: parent
            active: stage.waiting
            sourceComponent: Component {
                Item {
                    Column {
                        anchors.centerIn: parent; spacing: 20; width: parent.width - 40
                        Sign { anchors.horizontalCenter: parent.horizontalCenter; size: Math.min(150, stage.height * 0.2); over: true; f: hub.friendNamed(hub.partner) || { name: hub.partner || "?" } }
                        DotTitle { visible: !!hub.partner; anchors.horizontalCenter: parent.horizontalCenter; room: Math.min(parent.width, 800); most: 90; text: hub.partner; color: "#ffffff" }
                        Row {
                            anchors.horizontalCenter: parent.horizontalCenter; spacing: 12
                            Spinner { on: stage.waiting; size: 20; color: "#ffffff"; anchors.verticalCenter: parent.verticalCenter }
                            LabelText { text: hub.tr("Подключаемся к игре, ждём кадры"); color: "#c4c4cd"; font.pixelSize: 17 }
                        }
                    }
                }
            }
        }
    }
    // 11.0: the bar can hide to a thin strip; pointing at the strip brings it
    // back (the video is a window of its own, so the bar cannot float over it)
    Rectangle {
        id: bar
        objectName: "stageBar"
        readonly property int tall: 88
        readonly property color onHue: 0.3 * hub.hue.r + 0.59 * hub.hue.g + 0.11 * hub.hue.b > 0.5 ? "#0b0b0f" : "#ffffff"
        readonly property bool shown: !hub.barHidden || peek
        readonly property bool roomy: hub.width >= 1180 && !hub.compact
        readonly property bool tight: hub.width < 760 // the rest is in the menu over the game (F4)
        property bool peek: false
        // the video is a window of its own and would cover a tip over a button: the
        // word about it takes the place of the numbers while the pointer is there
        property string hint
        property Item hinted: null
        function say(item, words) { if (item.hovered) { hinted = item; hint = words } else if (hinted === item) { hinted = null; hint = "" } }
        anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
        height: shown ? tall : 8
        Behavior on height { enabled: hub.motion; NumberAnimation { duration: 200; easing.type: Easing.OutCubic } }
        clip: true
        color: "transparent"
        component BarIcon: IconBtn { pops: false; implicitWidth: 48; implicitHeight: 48; onHoveredChanged: bar.say(this, tip); onTipChanged: if (hovered) bar.say(this, tip) }
        HoverHandler {
            id: barHover
            onHoveredChanged: if (hovered) { bar.peek = true; peekOff.stop() } else peekOff.restart()
        }
        Timer { id: peekOff; interval: 1200; onTriggered: bar.peek = false }
        Rectangle { visible: bar.shown; x: Math.max(8, videoArea.x); width: parent.width - 2 * x; y: 9; height: 68; radius: 34; color: hub.tile }
        Rectangle {
            opacity: bar.shown ? 0 : 1
            Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 160 } }
            anchors.centerIn: parent; width: 64; height: 4; radius: 2; color: hub.sub
        }
        RowLayout {
            visible: opacity > 0
            opacity: bar.shown ? 1 : 0
            Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 180 } }
            anchors { left: parent.left; right: parent.right; top: parent.top; leftMargin: Math.max(8, videoArea.x) + 10; rightMargin: Math.max(8, videoArea.x) + 10 }
            height: bar.tall - 2
            spacing: 8
            // who holds the gamepad
            Rectangle {
                implicitWidth: bar.tight && hub.gs.canAsk ? 48 : who.implicitWidth + 32; implicitHeight: 48; radius: 24
                color: hub.gs.armed ? hub.hue : hub.raised
                Row {
                    id: who
                    x: bar.tight && hub.gs.canAsk ? 13 : 16; anchors.verticalCenter: parent.verticalCenter; spacing: 10
                    NavIcon { width: 22; height: 22; name: hub.gs.armed ? "pad" : "person"; color: hub.gs.armed ? bar.onHue : hub.ink; anchors.verticalCenter: parent.verticalCenter }
                    LabelText { visible: !bar.tight || !hub.gs.canAsk; anchors.verticalCenter: parent.verticalCenter; text: hub.gs.armed ? hub.tr("Вы управляете") : hub.partner ? hub.plays(hub.partner) : hub.tr("Играет владелец"); width: Math.min(implicitWidth, 200); font.pixelSize: 16; font.weight: Font.DemiBold; color: hub.gs.armed ? bar.onHue : hub.ink }
                }
            }
            // 14.2: "Дай поиграть" (ask.go)
            Btn {
                objectName: "stageAsk"
                readonly property bool waits: hub.gs.ask === "wait"
                visible: !!hub.gs.canAsk
                implicitHeight: 48; live: !hub.gs.armed && !waits; flat: !live
                text: hub.gs.armed ? hub.tr("Вернуть") : waits ? hub.tr("Просим… отменить") : hub.gs.ask === "no" ? hub.tr("Пока не отдаёт") : hub.tr("Дай поиграть")
                onHoveredChanged: bar.say(this, hub.gs.armed ? hub.tr("Вернуть геймпад другу") : hub.tr("Попросить управление у друга"))
                onClicked: hub.askPad(hub.gs.armed ? "back" : waits ? "cancel" : "control")
            }
            LabelText {
                readonly property bool fine: hub.verdictSide(hub.gs.verdict) === "fine"
                Layout.fillWidth: true; Layout.leftMargin: 8; font.pixelSize: 15; color: bar.hint ? hub.ink : fine ? hub.sub : hub.warnInk
                wrapMode: Text.Wrap; maximumLineCount: 2; lineHeight: 1.05
                text: bar.hint ? bar.hint : !fine ? hub.trGo(hub.gs.verdict)
                    : (hub.gs.frames ? Math.round(hub.gs.fps) + hub.tr(" к/с · ") + hub.dec(hub.gs.rate || 0, 1) + hub.tr(" Мбит/с") : hub.tr("ждём кадры")) + (hub.gs.rtt ? "  ·  " + hub.gs.rtt + hub.tr(" мс") : "")
            }
            Btn { objectName: "stageFriend"; visible: !!hub.fr.incoming; highlight: true; implicitHeight: 48; glyph: "friends"; text: hub.tr("Принять в друзья ") + "«" + (hub.fr.incoming || "") + "»"; onClicked: hub.frCall({ op: "friend-accept", on: true }) }
            BarIcon { visible: !!hub.gs.audio; glyph: hub.gs.muted ? "mute" : "sound"; tip: hub.gs.muted ? hub.tr("Включить звук") : hub.tr("Выключить звук"); onClicked: hub.guestCall({ op: "audio", mute: !hub.gs.muted }) }
            StudioSlider {
                visible: !!hub.gs.audio && bar.roomy
                implicitWidth: 110; from: 0; to: 100; stepSize: 5; value: hub.gs.volume === undefined ? 100 : hub.gs.volume
                opacity: hub.gs.muted ? 0.4 : 1
                Accessible.name: hub.tr("Громкость")
                onMoved: hub.guestCall({ op: "audio", volume: Math.round(value) })
            }
            Rectangle { implicitWidth: 1; implicitHeight: 30; color: hub.hair; Layout.leftMargin: 4; Layout.rightMargin: 4 }
            BarIcon { objectName: "stageMenu"; glyph: "more"; tip: hub.tr("Меню поверх игры (F4)"); onClicked: hub.padRead("menu-toggle") }
            BarIcon { visible: !bar.tight; glyph: "diag"; on: hub.gameHud; tip: hub.tr("Цифры поверх игры (F3)"); onClicked: hub.gameHud = !hub.gameHud }
            Btn { objectName: "stageDown"; visible: bar.roomy; flat: true; implicitHeight: 48; text: hub.tr("Качество −"); onHoveredChanged: bar.say(this, hub.tr("Попросить картинку легче")); onClicked: hub.guestCall({ op: "quality", dir: "down" }) }
            BarIcon { objectName: "stageUp"; visible: bar.roomy; glyph: "plus"; tip: hub.tr("Попросить картинку лучше"); onClicked: hub.guestCall({ op: "quality", dir: "up" }) }
            BarIcon { objectName: "stageHide"; visible: !bar.tight; glyph: hub.barHidden ? "expand" : "shrink"; tip: hub.barHidden ? hub.tr("Закрепить панель") : hub.tr("Скрыть панель"); onClicked: { hub.barHidden = !hub.barHidden; bar.peek = false } }
            BarIcon { glyph: "sliders"; tip: hub.tr("Подробности и настройки"); onClicked: hub.details = true }
            EndBtn { objectName: "stageEnd"; Layout.leftMargin: 4; tall: 48; onEnded: hub.guestCall({ op: "stop" }) }
        }
    }
}
