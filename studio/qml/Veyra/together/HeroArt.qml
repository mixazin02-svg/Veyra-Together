// SPDX-License-Identifier: GPL-3.0-only
// 11.2: the console and the gamepad, drawn; two layers: the gamepad sways a
// little while the screen is idle, rings spread like a radar while the room
// waits for the friend.
import QtQuick
import ".."
Item {
    id: art
    property bool calling: false // rings spread while a room waits
    readonly property real k: Math.min(width/436,height/303)
    property bool lively: true
    property real sway: 0
    property real bob: 0
    SequentialAnimation on sway {
        running: art.visible && hub.ambient && art.lively
        loops: Animation.Infinite
        NumberAnimation { to: 1.6; duration: 2100; easing.type: Easing.InOutSine }
        NumberAnimation { to: -1.6; duration: 4200; easing.type: Easing.InOutSine }
        NumberAnimation { to: 0; duration: 2100; easing.type: Easing.InOutSine }
    }
    SequentialAnimation on bob {
        running: art.visible && hub.ambient && art.lively
        loops: Animation.Infinite
        NumberAnimation { to: -3.5; duration: 1700; easing.type: Easing.InOutSine }
        NumberAnimation { to: 0; duration: 1700; easing.type: Easing.InOutSine }
    }
    Canvas {
        readonly property bool day: hub.light
        onDayChanged: requestPaint()
        anchors.fill: parent
        onWidthChanged: requestPaint()
        onHeightChanged: requestPaint()
        onPaint: {
            const c=getContext("2d")
            c.reset()
            c.translate(width/2,height*0.47)
            const k=art.k
            c.scale(k,k)
            function dot(x,y,r,col) { c.fillStyle=col; c.beginPath(); c.arc(x,y,r,0,Math.PI*2); c.fill() }
            function shape(points,col) {
                c.beginPath(); c.moveTo(points[0],points[1])
                for(let j=2;j<points.length;j+=2)c.lineTo(points[j],points[j+1])
                c.closePath(); c.fillStyle=col; c.fill()
            }
            c.save(); c.scale(1,0.42)
            for(let i=0;i<5;i++){
                c.lineWidth=1.5; c.strokeStyle=day ? "rgba(60,150,110,0.22)" : "rgba(146,245,194,0.18)"
                c.beginPath(); c.arc(0,98,97+i*23,0,Math.PI*2); c.stroke()
            }
            c.restore()
            shape([-108,67,0,96,98,60,10,39],day ? "rgba(40,70,62,0.16)" : "#162b26")
            c.save(); c.translate(-15,-12);c.transform(1,0.22,0,1,0,0)
            shape([-58,-82,-13,-110,104,-110,58,-82],"#fafdfb")
            if (day) { c.strokeStyle = "#c3d0cc"; c.lineWidth = 1.2; c.stroke() }
            shape([58,-82,104,-110,104,61,58,89],"#869998")
            const face=c.createLinearGradient(-58,-82,58,89);face.addColorStop(0,day?"#e9f1ee":"#e4eeeb");face.addColorStop(1,day?"#c2d1cd":"#ccdad6")
            c.fillStyle=face;c.fillRect(-58,-82,116,171)
            dot(0,-24,49,"#192122")
            for(let y=-66;y<20;y+=5)for(let x=-42;x<=42;x+=5)
                if(x*x+(y+24)*(y+24)<1920)dot(x,y,1.35,"#3d4746")
            dot(-44,74,4,"#899b98");dot(-44,74,2,"#a4f6c6")
            c.fillStyle="#566360";c.fillRect(23,71,16,5)
            c.restore()
        }
    }
    Repeater {
        model: 3
        Item {
            id: ring
            property real p: 0
            visible: art.calling && hub.motion
            x: art.width/2; y: art.height*0.47 + 98*0.42*art.k
            SequentialAnimation on p {
                running: ring.visible && hub.ambient
                PauseAnimation { duration: index * 900 }
                NumberAnimation { from: 0; to: 1; duration: 2700; loops: Animation.Infinite; easing.type: Easing.OutSine }
            }
            transform: Scale { yScale: 0.42 }
            Rectangle {
                readonly property real r: (97 + ring.p * 120) * art.k
                x: -r; y: -r; width: r*2; height: r*2; radius: r
                color: "transparent"; border.width: 2.4; border.color: hub.mint
                opacity: (1 - ring.p) * 0.6
            }
        }
    }
    Canvas {
        id: padArt
        anchors.fill: parent
        transform: [
            Rotation { origin.x: art.width/2 + 63*art.k; origin.y: art.height*0.47 + 57*art.k; angle: art.sway },
            Translate { y: art.bob }
        ]
        onWidthChanged: requestPaint()
        onHeightChanged: requestPaint()
        onPaint: {
            const c=getContext("2d")
            c.reset()
            c.translate(width/2,height*0.47)
            const k=art.k
            c.scale(k,k)
            function dot(x,y,r,col) { c.fillStyle=col; c.beginPath(); c.arc(x,y,r,0,Math.PI*2); c.fill() }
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
}
