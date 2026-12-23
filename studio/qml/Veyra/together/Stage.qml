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
    anchors.fill: parent
    color: "#050607"
    Item {
        id: videoArea
        // 11.2: the video takes its new size at once (VTPlay moves its window
        // once); only the bar below animates into the space
        anchors { left: parent.left; right: parent.right; top: parent.top; bottom: parent.bottom; bottomMargin: bar.shown ? 60 : 8 }
        onWidthChanged: Qt.callLater(hub.sendView)
        onHeightChanged: Qt.callLater(hub.sendView)
        Column {
            anchors.centerIn: parent; spacing: 14
            Spinner { anchors.horizontalCenter: parent.horizontalCenter; on: stage.visible; size: 30; color: "#8c95a2" }
            LabelText { text: hub.tr("ждём кадры"); color: "#8c95a2"; font.pixelSize: 14 }
        }
    }
    // 11.0: the bar can hide to a thin strip; pointing at the strip brings it
    // back (the video is a window of its own, so the bar cannot float over it)
    Rectangle {
        id: bar
        objectName: "stageBar"
        readonly property bool shown: !hub.barHidden || peek
        readonly property bool roomy: hub.width >= 1000 && !hub.compact
        property bool peek: false
        anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
        height: shown ? 60 : 8
        Behavior on height { enabled: hub.motion; NumberAnimation { duration: 200; easing.type: Easing.OutCubic } }
        clip: true
        color: hub.paper
        Rectangle { anchors { left: parent.left; right: parent.right; top: parent.top } height: 1; color: hub.hair }
        HoverHandler {
            id: barHover
            onHoveredChanged: if (hovered) { bar.peek = true; peekOff.stop() } else peekOff.restart()
        }
        Timer { id: peekOff; interval: 1200; onTriggered: bar.peek = false }
        Rectangle {
            opacity: bar.shown ? 0 : 1
            Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 160 } }
            anchors.centerIn: parent; width: 56; height: 3; radius: 2; color: hub.dim
        }
        RowLayout {
            visible: opacity > 0
            opacity: bar.shown ? 1 : 0
            Behavior on opacity { enabled: hub.motion; NumberAnimation { duration: 180 } }
            anchors { left: parent.left; right: parent.right; top: parent.top; leftMargin: 16; rightMargin: 12 }
            height: 60
            spacing: 6
            // who holds the gamepad
            Rectangle {
                implicitWidth: who.implicitWidth + 28; implicitHeight: 34; radius: 17
                color: hub.gs.armed ? Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.16) : hub.raised
                Row {
                    id: who
                    anchors.centerIn: parent; spacing: 8
                    NavIcon { name: "pad"; width: 17; height: 17; color: hub.gs.armed ? hub.mintInk : hub.dim; anchors.verticalCenter: parent.verticalCenter }
                    LabelText { text: hub.gs.armed ? hub.tr("Вы управляете") : hub.tr("Играет владелец"); font.pixelSize: 13; font.weight: Font.DemiBold; color: hub.gs.armed ? hub.mintInk : hub.sub }
                }
            }
            // 14.2: "Дай поиграть" (ask.go)
            Btn {
                objectName: "stageAsk"
                readonly property bool waits: hub.gs.ask === "wait"
                visible: !!hub.gs.canAsk
                implicitHeight: 34; live: !hub.gs.armed && !waits; flat: !live
                text: hub.gs.armed ? hub.tr("Вернуть") : waits ? hub.tr("Просим… отменить") : hub.gs.ask === "no" ? hub.tr("Пока не отдаёт") : hub.tr("Дай поиграть")
                ToolTip.visible: hovered; ToolTip.delay: 400
                ToolTip.text: hub.gs.armed ? hub.tr("Вернуть геймпад другу") : hub.tr("Попросить управление у друга")
                onClicked: hub.askPad(hub.gs.armed ? "back" : waits ? "cancel" : "control")
            }
            LabelText {
                Layout.fillWidth: true; Layout.leftMargin: 8; elide: Text.ElideRight; font.pixelSize: 13; color: hub.verdictSide(hub.gs.verdict) !== "fine" ? hub.warnInk : hub.dim
                text: hub.verdictSide(hub.gs.verdict) !== "fine" ? hub.trGo(hub.gs.verdict)
                    : (hub.gs.frames ? Math.round(hub.gs.fps) + hub.tr(" к/с · ") + (hub.gs.rate || 0).toFixed(1) + hub.tr(" Мбит/с") : hub.tr("ждём кадры")) + (hub.gs.rtt ? "  ·  " + hub.gs.rtt + hub.tr(" мс") : "")
            }
            Btn { objectName: "stageFriend"; visible: !!hub.fr.incoming; highlight: true; implicitHeight: 36; glyph: "friends"; text: hub.tr("Принять в друзья ") + "«" + (hub.fr.incoming || "") + "»"; onClicked: hub.frCall({ op: "friend-accept", on: true }) }
            IconBtn { visible: !!hub.gs.audio; glyph: hub.gs.muted ? "mute" : "sound"; tip: hub.gs.muted ? hub.tr("Включить звук") : hub.tr("Выключить звук"); onClicked: hub.guestCall({ op: "audio", mute: !hub.gs.muted }) }
            StudioSlider {
                visible: !!hub.gs.audio && bar.roomy
                implicitWidth: 96; from: 0; to: 100; stepSize: 5; value: hub.gs.volume === undefined ? 100 : hub.gs.volume
                opacity: hub.gs.muted ? 0.4 : 1
                Accessible.name: hub.tr("Громкость")
                onMoved: hub.guestCall({ op: "audio", volume: Math.round(value) })
            }
            Rectangle { implicitWidth: 1; implicitHeight: 24; color: hub.hair; Layout.leftMargin: 4; Layout.rightMargin: 4 }
            IconBtn { objectName: "stageMenu"; glyph: "more"; tip: hub.tr("Меню поверх игры (F4)"); onClicked: hub.padRead("menu-toggle") }
            IconBtn { glyph: "diag"; on: hub.gameHud; tip: hub.tr("Цифры поверх игры (F3)"); onClicked: hub.gameHud = !hub.gameHud }
            Btn { objectName: "stageDown"; visible: bar.roomy; flat: true; implicitHeight: 36; text: hub.tr("Качество −"); ToolTip.visible: hovered; ToolTip.delay: 400; ToolTip.text: hub.tr("Попросить картинку легче"); onClicked: hub.guestCall({ op: "quality", dir: "down" }) }
            Btn { objectName: "stageUp"; visible: bar.roomy; flat: true; implicitHeight: 36; text: "+"; Accessible.name: hub.tr("Попросить картинку лучше"); ToolTip.visible: hovered; ToolTip.delay: 400; ToolTip.text: hub.tr("Попросить картинку лучше"); onClicked: hub.guestCall({ op: "quality", dir: "up" }) }
            IconBtn { objectName: "stageHide"; glyph: hub.barHidden ? "expand" : "shrink"; tip: hub.barHidden ? hub.tr("Закрепить панель") : hub.tr("Скрыть панель"); onClicked: { hub.barHidden = !hub.barHidden; bar.peek = false } }
            IconBtn { glyph: "sliders"; tip: hub.tr("Подробности и настройки"); onClicked: hub.details = true }
            EndBtn { objectName: "stageEnd"; Layout.leftMargin: 4; tall: 36; onEnded: hub.guestCall({ op: "stop" }) }
        }
    }
}
