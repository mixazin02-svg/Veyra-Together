// SPDX-License-Identifier: GPL-3.0-only
// 17.0: what the whole window lies on: a frame of the last game with the friend
// you look at (cover.go keeps it), or one of our own drawings (scenes/). The
// files are made for the words over them: dark or light where the words are.
// A plain picture, made once for the size of the window: nothing is counted
// here while a game runs.
import QtQuick
import QtQuick.Window
import ".."
Item {
    id: bd
    objectName: "backdrop"
    readonly property bool ready: shownPic.status === Image.Ready // verify_runtime.py asks
    property string art
    property bool calm: false // a page to read: only the colours of the picture
    function named(a) { return a + (calm ? "-calm" : "-") + (hub.light ? "light" : "dark") + ".jpg" }
    readonly property string want: named(art)
    onWantChanged: Qt.callLater(show)
    Component.onCompleted: show()
    // the width to make the picture for, in real pixels, once the window rests
    readonly property int px: Math.min(1920, Math.round(Math.max(width, height * 16 / 9) * Screen.devicePixelRatio))
    onPxChanged: rest.restart()
    Timer { id: rest; interval: 220; onTriggered: bd.show() }
    property Item shownPic: two
    function show() {
        if (width < 10 || art === "") return
        const old = shownPic, next = old === one ? two : one
        if (!fade.running && old.said === want && old.px === px) return
        if (next.said === want && next.px === px && next.status === Image.Loading) return
        fade.stop()
        if (old.opacity < 1) old.opacity = 1
        next.opacity = 0; next.z = 1; old.z = 0
        next.px = px
        next.said = want
        next.source = want
        if (next.status === Image.Ready) come(next)
    }
    function come(pic) {
        if (pic.said !== want || shownPic === pic) return
        shownPic = pic
        if (!hub.motion || hub.wholeWindow || (pic === one ? two : one).status !== Image.Ready) { pic.opacity = 1; done() }
        else { fade.target = pic; fade.restart() }
    }
    function done() { const old = shownPic === one ? two : one; old.said = ""; old.source = "" } // eight megabytes each
    NumberAnimation { id: fade; property: "opacity"; from: 0; to: 1; duration: 420; easing.type: Easing.InOutQuad; onFinished: bd.done() }
    component Pic: Image {
        id: pic
        property string said
        property int px: 0
        width: bd.width; height: bd.height
        fillMode: Image.PreserveAspectCrop; horizontalAlignment: Image.AlignLeft
        asynchronous: true; cache: false
        sourceSize.width: px
        onStatusChanged: {
            if (status === Image.Ready) bd.come(pic)
            else if (status === Image.Error && said) { // the file has just been removed
                said = bd.want; source = bd.named(hub.sceneOf(""))
            }
        }
    }
    Rectangle { anchors.fill: parent; color: hub.bg }
    Pic { id: one }
    Pic { id: two }
    // the game starts, control changes hands: a breath of light
    function flash() { if (hub.motion && !hub.wholeWindow) glow.restart() }
    Rectangle {
        id: light
        anchors.fill: parent; z: 2; color: hub.accent; opacity: 0; visible: opacity > 0
        NumberAnimation { id: glow; target: light; property: "opacity"; from: 0.22; to: 0; duration: 900; easing.type: Easing.OutCubic }
    }
}
