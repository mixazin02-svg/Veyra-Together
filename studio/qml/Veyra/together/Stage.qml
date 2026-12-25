// SPDX-License-Identifier: GPL-3.0-only
// 10.4: the guest's video, full page, inside Veyra, and the bar under it.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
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
    color: "#050508"
    Item {
        id: videoArea
        // 11.2: the video takes its new size at once (VTPlay moves its window
        // once); only the bar below animates into the space
        anchors { left: parent.left; right: parent.right; top: parent.top; bottom: parent.bottom; bottomMargin: bar.shown ? 76 : 8 }
        onWidthChanged: Qt.callLater(hub.sendView)
        onHeightChanged: Qt.callLater(hub.sendView)
        // the picture is on its way: the wire from the edge feels for the friend's socket
        Cable {
            visible: stage.waiting
            y: wait.y - 40; width: parent.width / 2; height: 300 // not the whole screen: it is painted while the video starts
            readonly property real m: 100
            thick: 22; edge: "#050508"; pin: "#d9d6cd"; shaded: false; a: hub.wireA; b: hub.wireB; kind: hub.kinOf(hub.partner).kind
            way: [-50, m + 120, width * 0.32, m + 160, width * 0.60, m, width - 52, m]
            out: feel
            property real feel: 1
            SequentialAnimation on feel {
                running: stage.waiting && hub.motion; loops: Animation.Infinite
                NumberAnimation { to: 0.3; duration: 420; easing.type: Easing.InOutQuad }
                NumberAnimation { to: 1; duration: 520; easing.type: Easing.InOutQuad }
                PauseAnimation { duration: 900 }
            }
        }
        Column {
            id: wait
            visible: stage.waiting
            anchors.centerIn: parent; spacing: 20
            Socket { anchors.horizontalCenter: parent.horizontalCenter; size: 120; name: hub.partner; unknown: !hub.partner; ring: stage.waiting; edge: "#f6f3ea"; back: "#050508" }
            Spinner { anchors.horizontalCenter: parent.horizontalCenter; on: stage.waiting; size: 44; color: "#ffffff" }
            LabelText { anchors.horizontalCenter: parent.horizontalCenter; text: hub.tr("ждём кадры"); color: "#d9d8e2"; font.pixelSize: 18; font.weight: Font.Medium }
        }
    }
    // 11.0: the bar can hide to a thin strip; pointing at the strip brings it
    // back (the video is a window of its own, so the bar cannot float over it)
    Rectangle {
        id: bar
        objectName: "stageBar"
        readonly property bool shown: !hub.barHidden || peek
        readonly property bool roomy: hub.width >= 1180 && !hub.compact
        readonly property bool tight: hub.width < 760 // the rest is in the menu over the game (F4)
        property bool peek: false
        anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
        height: shown ? 76 : 8
        Behavior on height { enabled: hub.motion; NumberAnimation { duration: 200; easing.type: Easing.OutCubic } }
        clip: true
        color: hub.bg
        HoverHandler {
            id: barHover
            onHoveredChanged: if (hovered) { bar.peek = true; peekOff.stop() } else peekOff.restart()
        }
        Timer { id: peekOff; interval: 1200; onTriggered: bar.peek = false }
        Rectangle {
            opacity: bar.shown ? 0 : 1
            Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 160 } }
            anchors.centerIn: parent; width: 64; height: 4; radius: 2; color: hub.dim
        }
        RowLayout {
            visible: opacity > 0
            opacity: bar.shown ? 1 : 0
            Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 180 } }
            anchors { left: parent.left; right: parent.right; top: parent.top; leftMargin: 16; rightMargin: 16 }
            height: 76
            spacing: 8
            // who holds the gamepad
            Rectangle {
                implicitWidth: bar.tight && hub.gs.canAsk ? 48 : who.implicitWidth + 26; implicitHeight: 48; radius: 24
                color: hub.gs.armed ? hub.mint : hub.paper; border.width: 2.5; border.color: hub.edge
                Row {
                    id: who
                    x: 6; anchors.verticalCenter: parent.verticalCenter; spacing: 10
                    // the one who plays now
                    Socket { size: 36; name: hub.gs.armed ? hub.fr.me || "V" : hub.partner; unknown: !hub.gs.armed && !hub.partner; anchors.verticalCenter: parent.verticalCenter }
                    LabelText { visible: !bar.tight || !hub.gs.canAsk; anchors.verticalCenter: parent.verticalCenter; text: hub.gs.armed ? hub.tr("Вы управляете") : hub.tr("Играет владелец"); font.pixelSize: 15; font.weight: Font.DemiBold; color: hub.gs.armed ? hub.onAccent : hub.ink }
                }
            }
            // 14.2: "Дай поиграть" (ask.go)
            Btn {
                objectName: "stageAsk"
                readonly property bool waits: hub.gs.ask === "wait"
                visible: !!hub.gs.canAsk
                implicitHeight: 48; live: !hub.gs.armed && !waits; flat: !live
                text: hub.gs.armed ? hub.tr("Вернуть") : waits ? hub.tr("Просим… отменить") : hub.gs.ask === "no" ? hub.tr("Пока не отдаёт") : hub.tr("Дай поиграть")
                ToolTip.visible: hovered; ToolTip.delay: 400
                ToolTip.text: hub.gs.armed ? hub.tr("Вернуть геймпад другу") : hub.tr("Попросить управление у друга")
                onClicked: hub.askPad(hub.gs.armed ? "back" : waits ? "cancel" : "control")
            }
            LabelText {
                Layout.fillWidth: true; Layout.leftMargin: 8; elide: Text.ElideRight; font.pixelSize: 15; color: hub.verdictSide(hub.gs.verdict) !== "fine" ? hub.warnInk : hub.dim
                text: hub.verdictSide(hub.gs.verdict) !== "fine" ? hub.trGo(hub.gs.verdict)
                    : (hub.gs.frames ? Math.round(hub.gs.fps) + hub.tr(" к/с · ") + (hub.gs.rate || 0).toFixed(1) + hub.tr(" Мбит/с") : hub.tr("ждём кадры")) + (hub.gs.rtt ? "  ·  " + hub.gs.rtt + hub.tr(" мс") : "")
            }
            Btn { objectName: "stageFriend"; visible: !!hub.fr.incoming; highlight: true; implicitHeight: 48; glyph: "friends"; text: hub.tr("Принять в друзья ") + "«" + (hub.fr.incoming || "") + "»"; onClicked: hub.frCall({ op: "friend-accept", on: true }) }
            IconBtn { implicitWidth: 48; implicitHeight: 48; visible: !!hub.gs.audio; glyph: hub.gs.muted ? "mute" : "sound"; tip: hub.gs.muted ? hub.tr("Включить звук") : hub.tr("Выключить звук"); onClicked: hub.guestCall({ op: "audio", mute: !hub.gs.muted }) }
            StudioSlider {
                visible: !!hub.gs.audio && bar.roomy
                implicitWidth: 110; from: 0; to: 100; stepSize: 5; value: hub.gs.volume === undefined ? 100 : hub.gs.volume
                opacity: hub.gs.muted ? 0.4 : 1
                Accessible.name: hub.tr("Громкость")
                onMoved: hub.guestCall({ op: "audio", volume: Math.round(value) })
            }
            Rectangle { implicitWidth: 1; implicitHeight: 30; color: hub.hair; Layout.leftMargin: 4; Layout.rightMargin: 4 }
            IconBtn { implicitWidth: 48; implicitHeight: 48; objectName: "stageMenu"; glyph: "more"; tip: hub.tr("Меню поверх игры (F4)"); onClicked: hub.padRead("menu-toggle") }
            IconBtn { implicitWidth: 48; implicitHeight: 48; visible: !bar.tight; glyph: "diag"; on: hub.gameHud; tip: hub.tr("Цифры поверх игры (F3)"); onClicked: hub.gameHud = !hub.gameHud }
            Btn { objectName: "stageDown"; visible: bar.roomy; flat: true; implicitHeight: 48; text: hub.tr("Качество −"); ToolTip.visible: hovered; ToolTip.delay: 400; ToolTip.text: hub.tr("Попросить картинку легче"); onClicked: hub.guestCall({ op: "quality", dir: "down" }) }
            IconBtn { objectName: "stageUp"; visible: bar.roomy; implicitWidth: 48; implicitHeight: 48; glyph: "plus"; tip: hub.tr("Попросить картинку лучше"); onClicked: hub.guestCall({ op: "quality", dir: "up" }) }
            IconBtn { implicitWidth: 48; implicitHeight: 48; objectName: "stageHide"; visible: !bar.tight; glyph: hub.barHidden ? "expand" : "shrink"; tip: hub.barHidden ? hub.tr("Закрепить панель") : hub.tr("Скрыть панель"); onClicked: { hub.barHidden = !hub.barHidden; bar.peek = false } }
            IconBtn { implicitWidth: 48; implicitHeight: 48; glyph: "sliders"; tip: hub.tr("Подробности и настройки"); onClicked: hub.details = true }
            EndBtn { objectName: "stageEnd"; Layout.leftMargin: 4; tall: 48; onEnded: hub.guestCall({ op: "stop" }) }
        }
    }
}
