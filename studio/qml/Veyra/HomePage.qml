// 首页, rebuilt from the design (pages-a.js PAGES.home + pages.css .home).
//
// The design is: a large logo, a two-line greeting, a 4-up grid of source cards
// (164x124 each), a "continue last capture" row, and a row of recent chips.
// The logo in the dock returns here; there is no other home affordance.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Effects

VPage {
    property var vyTogether: null
    property var vyView: null
    id: root
    readonly property bool together: typeof vyTogether !== "undefined" && vyTogether !== null
    property bool originalMenu: false
    onCurrentChanged: if (!current) originalMenu = false
    signal requestPage(string page)
    signal requestOnboarding()
    signal requestGuide()
    readonly property Item onboardingEntry: guideEntry
    readonly property alias sourceViewport: homeScroll
    readonly property bool compact: height < 500
    function captureCard() {
        for (let i = 0; i < sourceCards.count; ++i) {
            const slot = sourceCards.itemAt(i)
            if (slot && slot.modelData.act === "capture") return slot.card
        }
        return null
    }
    // The coffee line under the title: Main opens 设置 → 赞助作者.
    signal requestSponsor()
    // Main.qml keeps the home logo / wordmark hidden while the startup intro flies a
    // copy of it in, and aims that copy at these items.
    property bool introHold: false
    readonly property Item wordmarkItem: wordmark
    readonly property Item classicLogoItem: logoImg
    readonly property Item classicTitleItem: classicTitle

    Flickable {
        id: homeScroll
        visible: !root.together || root.originalMenu
        objectName: "source-card-scroll"
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.top: parent.top
        anchors.bottom: guideRow.top
        anchors.bottomMargin: 8
        contentWidth: width
        contentHeight: Math.max(height, homeContent.implicitHeight + 24)
        flickableDirection: Flickable.VerticalFlick
        boundsBehavior: Flickable.StopAtBounds
        clip: true
        ScrollBar.vertical: VScrollBar { }
    }

    ColumnLayout {
        id: homeContent
        parent: homeScroll.contentItem
        anchors.horizontalCenter: parent.horizontalCenter
        y: Math.max(root.compact ? 8 : 12, Math.round((homeScroll.height - height) / 2))
        spacing: root.compact ? 8 : 24

        // .home .mark: 128px wide, drop-shadow(0 0 20px rgba(255,255,255,.35)) and the
        // 4.5s "breathe" loop: at 50% the glow is 30px at .55 and the mark scales 1.02.
        // MultiEffect blur is 0..1 of blurMax (32px): 20px = .625, 30px = .94.
        // The layer is padded 40px on every side so the glow has room (a layer on the
        // bare image clips the shadow to the image's own bounds). Negative margins
        // keep the layout the same as a plain 128px image.
        Item {
            id: mark
            visible: !Theme.dusk
            Layout.alignment: Qt.AlignHCenter
            Layout.topMargin: -40
            Layout.bottomMargin: -40
            implicitWidth: logoImg.implicitWidth + 80
            implicitHeight: logoImg.implicitHeight + 80
            property real breath: 0
            scale: 1 + 0.02 * breath
            // Only while the home page shows on GPU UI; in software UI mode keep the
            // idle home page completely static (0 presents/s) so CPU stays at 0%.
            SequentialAnimation on breath {
                running: !Theme.reduced && mark.visible && !root.introHold && !(typeof vySoftwareUi !== "undefined" && vySoftwareUi)
                loops: Animation.Infinite
                NumberAnimation { to: 1; duration: Theme.d(2250); easing.type: Easing.InOutSine }
                NumberAnimation { to: 0; duration: Theme.d(2250); easing.type: Easing.InOutSine }
            }
            Image {
                id: logoImg
                objectName: "home-logo"
                anchors.centerIn: parent
                source: Theme.logoImage
                sourceSize.width: root.compact ? 42 : 128
                fillMode: Image.PreserveAspectFit
                opacity: root.introHold ? 0 : 1
            }
            // A sibling MultiEffect, not layer.effect: Qt recreates a layer's effect item on
            // a screen DPI change while it walks the parent's children, and the walk then touched
            // the deleted item (crash moving the window to a 200 % monitor, field 2026-10-01).
            MultiEffect {
                source: logoImg
                anchors.fill: logoImg
                visible: !root.introHold && !Theme.light
                shadowEnabled: true
                shadowColor: Theme.dusk ? "#F396CE" : "#FFFFFF"
                shadowHorizontalOffset: 0
                shadowVerticalOffset: 0
                blurMax: 64
                shadowBlur: 0.625 + 0.3125 * mark.breath
                shadowOpacity: (Theme.dusk ? 0.22 : 0.35) + 0.2 * mark.breath
            }
        }

        // 日落: the user's wordmark (tools/qt_probe/make-wordmark-dusk.py) in place of the gamepad
        // and the title, a baked glow breathing behind it (the software scene graph draws no
        // MultiEffect). 0.24 of the page height, 130..210 px, so short windows keep the cards.
        Item {
            id: duskMark
            visible: Theme.dusk
            Layout.alignment: Qt.AlignHCenter
            implicitWidth: wordmark.width
            implicitHeight: wordmark.height
            property real breath: 0
            // Only while it shows on GPU UI; keep software UI idle at 0 presents/s.
            SequentialAnimation on breath {
                running: !Theme.reduced && duskMark.visible && !root.introHold && !(typeof vySoftwareUi !== "undefined" && vySoftwareUi)
                loops: Animation.Infinite
                NumberAnimation { to: 1; duration: Theme.d(2250); easing.type: Easing.InOutSine }
                NumberAnimation { to: 0; duration: Theme.d(2250); easing.type: Easing.InOutSine }
            }
            Image {
                // wordmark-dusk-glow.png is the wordmark's box grown by 186/1164 of its width.
                readonly property real pad: wordmark.width * 186 / 1164
                x: -pad
                y: -pad
                width: wordmark.width + 2 * pad
                height: wordmark.height + 2 * pad
                source: "wordmark-dusk-glow.png"
                opacity: root.introHold ? 0 : 0.16 + 0.14 * duskMark.breath
            }
            Image {
                id: wordmark
                objectName: "home-wordmark"
                height: Math.round(root.compact ? Math.min(90, root.height * 0.15)
                                               : Math.max(130, Math.min(210, root.height * 0.24)))
                width: Math.round(height * 1164 / 969)
                source: "wordmark-dusk.png"
                sourceSize: Qt.size(width, height)
                opacity: root.introHold ? 0 : 1
            }
        }

        // .hello: .h1 plus a muted line. The line asks for a coffee; the whole of it
        // opens the sponsor section of 设置.
        ColumnLayout {
            id: hello
            Layout.alignment: Qt.AlignHCenter
            spacing: 6
            Text {
                id: classicTitle
                objectName: "home-title"
                Layout.alignment: Qt.AlignHCenter
                visible: !Theme.dusk                    // the dusk wordmark says it
                opacity: root.introHold ? 0 : 1
                text: "Veyra NR Video"
                color: Theme.t1
                font.family: Theme.fontUi
                font.pixelSize: Theme.fsH1
                font.weight: Font.DemiBold; font.variableAxes: Theme.axesDemiBold
            }
            Item {
                id: sponsorLine
                objectName: "home-sponsor"
                Layout.alignment: Qt.AlignHCenter
                opacity: root.introHold ? 0 : 1
                Behavior on opacity { NumberAnimation { duration: Theme.d(260) } }
                implicitWidth: sponsorRow.implicitWidth
                implicitHeight: sponsorRow.implicitHeight
                Row {
                    id: sponsorRow
                    spacing: 5
                    Text {
                        anchors.verticalCenter: parent.verticalCenter
                        text: qsTr("本软件开源免费，如果对你有帮助，你可以 →")
                        color: sponsorHover.hovered ? Theme.t1 : Theme.t2
                        font.family: Theme.fontUi
                        font.pixelSize: Theme.fsBody
                    }
                    VIcon {
                        anchors.verticalCenter: parent.verticalCenter
                        name: "coffee"
                        size: 14
                        color: Theme.accent
                    }
                    Text {
                        anchors.verticalCenter: parent.verticalCenter
                        text: qsTr("请作者喝杯咖啡")
                        color: Theme.accent
                        font.family: Theme.fontUi
                        font.pixelSize: Theme.fsBody
                        font.weight: Font.Medium
                        font.underline: sponsorHover.hovered
                    }
                }
                HoverHandler { id: sponsorHover; cursorShape: Qt.PointingHandCursor }
                TapHandler {
                    onTapped: {
                        veyra.logUi("ui-sponsor", "home link")
                        root.requestSponsor()
                    }
                }
            }
        }

        VButton {
            objectName: "home-playlist"
            Layout.alignment: Qt.AlignHCenter
            text: qsTr("播放列表 · 导入文件夹"); iconName: "list"
            onClicked: veyra.showPlaylist()
        }

        // .srcgrid: 164px cards, gap 12. Six cards since PC and Xbox streaming (1044 wide,
        // fits a 1280 window); a narrower window wraps them onto a second row.
        Flow {
            id: srcGrid
            Layout.alignment: Qt.AlignHCenter
            Layout.preferredWidth: Math.min(1044, root.width - 48)
            spacing: root.compact ? 8 : 12
            readonly property int cardWidth: root.compact
                ? Math.max(1, Math.min(164, Math.floor((Layout.preferredWidth - 5 * spacing) / 6))) : 164
            readonly property int cardHeight: root.compact ? 80 : 124
            // Capture subtitles name the last device. Remote Play always names
            // both supported transports, including before a console is saved.
            // Only the subtitle follows the live state. The cards themselves are a fixed
            // list: when the whole array was one binding, every Xbox / PC state change
            // (polling after sign-in) destroyed and rebuilt all six cards, and a click
            // landing during the rebuild was lost (field report 2026-10-02).
            function cardSub(act) {
                switch (act) {
                case "file": return qsTr("MP4 · MKV · 图片")
                case "capture": return veyra.hasCaptureSession ? veyra.captureSessionSummary.split(" · ")[0] : qsTr("HDMI 采集设备")
                case "ps5": return qsTr("PSN 远程 / 局域网")
                case "moonlight": return veyra.moonlight && veyra.moonlight.state.lastLabel ? veyra.moonlight.state.lastLabel : qsTr("Sunshine 主机")
                case "xbox": return veyra.xbox && veyra.xbox.state.lastLabel ? veyra.xbox.state.lastLabel : qsTr("账号登录 · 实验")
                default: return qsTr("窗口或显示器")
                }
            }
            Repeater {
                id: sourceCards
                model: [
                    { glyph: "folder", title: qsTr("打开视频"), act: "file" },
                    { glyph: "video", title: qsTr("采集卡"), act: "capture" },
                    { glyph: "gamepad", title: qsTr("PS5 / PS4 串流"), act: "ps5" },
                    { glyph: "cast", title: qsTr("PC 串流"), act: "moonlight" },
                    { glyph: "gamepad", title: qsTr("Xbox 串流"), act: "xbox" },
                    { glyph: "monitor", title: qsTr("屏幕捕获"), act: "screen" }
                ]
                // The layout owns the slot's position, so the card inside it is free to
                // move its own y for the hover lift (a y set on a layout child is
                // overwritten); the entrance rise goes on the slot.
                delegate: Item {
                    id: slot
                    required property var modelData
                    required property int index
                    readonly property alias card: srcCard
                    implicitWidth: srcGrid.cardWidth
                    implicitHeight: srcGrid.cardHeight
                    VRise { page: root; target: slot; d: 2 + slot.index }
                  Rectangle {
                    id: srcCard
                    objectName: "home-source-" + modelData.act
                    readonly property var modelData: slot.modelData
                    // .srccard: 164x124, radius 14, content pinned top and bottom.
                    width: slot.width
                    height: slot.height
                    radius: Theme.rCard
                    color: cardHover.hovered ? Theme.card2 : Theme.card
                    border.width: 1
                    border.color: activeFocus ? Theme.accent : cardHover.hovered ? Theme.stroke2 : Theme.stroke
                    activeFocusOnTab: true
                    Accessible.role: Accessible.Button
                    Accessible.name: sourceTitle.text
                    Accessible.description: sourceSubtitle.text
                    Accessible.onPressAction: activate()
                    function activationKey(key) {
                        return key === Qt.Key_Return || key === Qt.Key_Enter || key === Qt.Key_Space
                    }
                    Keys.onShortcutOverride: event => {
                        if (activationKey(event.key)) event.accepted = true
                    }
                    Keys.onPressed: event => {
                        if (!activationKey(event.key)) return
                        event.accepted = true
                        if (!event.isAutoRepeat) activate()
                    }
                    onActiveFocusChanged: {
                        if (!activeFocus) return
                        const top = mapToItem(homeScroll.contentItem, 0, 0).y
                        const bottom = top + height
                        const offset = bottom > homeScroll.contentY + homeScroll.height
                            ? bottom - homeScroll.height : Math.min(top, homeScroll.contentY)
                        homeScroll.contentY = Math.max(0, Math.min(offset, homeScroll.contentHeight - homeScroll.height))
                    }
                    function activate() {
                        veyra.logUi("ui-source", "home card act=" + modelData.act)
                        switch (modelData.act) {
                        case "file": veyra.openFileDialog(); break
                        case "capture": veyra.openCaptureDialog(); break
                        case "ps5": veyra.openPs5Dialog(); break
                        case "moonlight": veyra.openMoonlightDialog(); break
                        case "xbox": veyra.openXboxDialog(); break
                        case "screen": veyra.openScreenCaptureDialog(); break
                        }
                    }
                    // .srccard:hover { transform: translateY(-4px) }
                    y: cardHover.hovered ? -4 : 0
                    Behavior on y { NumberAnimation { duration: Theme.d(500); easing.bezierCurve: Theme.spring } }
                    scale: cardTap.pressed ? 0.97 : 1.0
                    Behavior on scale { NumberAnimation { duration: Theme.d(500); easing.bezierCurve: Theme.spring } }

                    ColumnLayout {
                        anchors.fill: parent
                        anchors.margins: root.compact ? 8 : 14
                        spacing: 0
                        Rectangle {
                            // .srccard .ico: 34x34, radius 10, translucent plate.
                            implicitWidth: 34
                            implicitHeight: 34
                            radius: 10
                            color: Theme.tint(0.06)
                            VIcon {
                                anchors.centerIn: parent
                                name: modelData.glyph
                            }
                        }
                        Item { Layout.fillHeight: true }
                        ColumnLayout {
                            spacing: 3
                            Text {
                                Layout.fillWidth: true
                                Layout.minimumWidth: 0
                                elide: Text.ElideRight
                                id: sourceTitle
                                text: modelData.title
                                color: Theme.t1
                                font.family: Theme.fontUi
                                font.pixelSize: Theme.fsBody
                                font.weight: Font.Medium
                            }
                            Text {
                                Layout.fillWidth: true
                                Layout.minimumWidth: 0
                                elide: Text.ElideRight
                                id: sourceSubtitle
                                text: srcGrid.cardSub(modelData.act)
                                color: Theme.t3
                                font.family: Theme.fontUi
                                font.pixelSize: Theme.fsSmall
                            }
                        }
                    }
                    // PS5 手柄控制 is switched on for the capture card.
                    VTag {
                        anchors.top: parent.top
                        anchors.right: parent.right
                        anchors.margins: 12
                        visible: modelData.act === "capture" && veyra.ps5Control.enabled === true
                        text: qsTr("PS5 手柄")
                        kind: "acc"
                    }
                    HoverHandler { id: cardHover; cursorShape: Qt.PointingHandCursor }
                    ToolTip.visible: cardHover.hovered && (sourceTitle.truncated || sourceSubtitle.truncated)
                    ToolTip.text: sourceTitle.text + " · " + sourceSubtitle.text
                    TapHandler {
                        id: cardTap
                        onTapped: srcCard.activate()
                    }
                  }
                }
            }
        }

        VButton {
            objectName: "home-network"
            Layout.alignment: Qt.AlignHCenter
            text: qsTr("播放地址…")
            iconName: "cast"
            onClicked: veyra.openNetworkDialog()
        }

        // .resume: 692 wide, an accent-tinted gradient plate, shown only when a
        // capture session was actually used before. Nothing invented: the text is
        // the recorded session, and the row is absent when there is none.
        Rectangle {
            id: resume
            objectName: "home-resume"
            Layout.alignment: Qt.AlignHCenter
            // The last source actually used: capture card, PS5 or screen capture.
            readonly property var last: veyra.lastSource
            visible: last.kind !== undefined
            implicitWidth: srcGrid.width
            implicitHeight: 54
            radius: 14
            border.width: 1
            border.color: Theme.stroke
            gradient: Gradient {
                orientation: Gradient.Horizontal
                GradientStop { position: 0.0; color: Theme.accentSoft }
                GradientStop { position: 1.0; color: Theme.tint(0.03) }
            }
            RowLayout {
                anchors.fill: parent
                anchors.leftMargin: 14
                anchors.rightMargin: 10
                spacing: 14
                Rectangle {
                    implicitWidth: 34; implicitHeight: 34; radius: 10
                    color: Theme.accentSoft
                    VIcon {
                        anchors.centerIn: parent
                        name: resume.last.kind === "screen" ? "monitor" : resume.last.kind === "capture" ? "video" : "gamepad"
                        color: Theme.accent
                    }
                }
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 2
                    Text {
                        text: qsTr("继续上次")
                        color: Theme.t1
                        font.family: Theme.fontUi
                        font.pixelSize: Theme.fsBody
                        font.weight: Font.DemiBold; font.variableAxes: Theme.axesDemiBold
                    }
                    Text {
                        Layout.fillWidth: true
                        text: resume.last.summary || ""
                        color: Theme.t2
                        font.family: Theme.fontUi
                        font.pixelSize: 12
                        elide: Text.ElideRight
                    }
                }
                VButton {
                    text: qsTr("开始")
                    iconName: "play"
                    primary: true
                    onClicked: veyra.resumeLastSource()
                }
            }
        }

        // .recent: 692 wide, left-aligned, wrapping; "最近" in --v-t3 then 28px chips
        // with a film/image icon. Present only when there are recent files; a chip
        // whose file is gone is dimmed and does nothing (clicking it cannot open it).
        // Custom: a "清空" action sits at the right edge of this block, so it lines up
        // with 继续上次's "开始" button above it, and it wears the same primary button.
        // Anchored Item rather than a layout: the chips' own width is what a layout
        // would use for its implicit size, and the long file names then widened the
        // whole column and pushed the button out of line.
        // It confirms first, because the list is a convenience the user may still want.
        Item {
            id: recentBlock
            Layout.alignment: Qt.AlignHCenter
            Layout.preferredWidth: srcGrid.width
            implicitHeight: recent.height
            Layout.preferredHeight: implicitHeight
            visible: veyra.recentFiles.length > 0
            Flow {
                id: recent
                anchors.left: parent.left
                anchors.right: clearRecent.left
                anchors.rightMargin: 12
                anchors.top: parent.top
                spacing: 8
                Text {
                    height: 28
                    verticalAlignment: Text.AlignVCenter
                    text: qsTr("最近")
                    color: Theme.t3
                    font.family: Theme.fontUi
                    font.pixelSize: 12
                }
                Repeater {
                    model: veyra.recentFiles
                    delegate: Rectangle {
                        id: chip
                        required property var modelData
                        readonly property bool isImage: !modelData.network && /\.(png|jpe?g|bmp|webp|tiff?)$/i.test(modelData.path)
                    width: Math.min(recent.width, chipRow.implicitWidth + 22)
                    height: 28
                    radius: 99
                    opacity: modelData.exists ? 1 : 0.45
                    color: chipHover.hovered && modelData.exists ? Theme.tint(0.08) : Theme.tint(0.04)
                    border.width: 1
                    border.color: Theme.stroke
                    RowLayout {
                        id: chipRow
                        anchors.fill: parent
                        anchors.leftMargin: 11
                        anchors.rightMargin: 11
                        spacing: 7
                        VIcon {
                            name: chip.isImage ? "image" : "film"
                            size: 14
                            color: chipText.color
                        }
                        Text {
                            id: chipText
                            Layout.fillWidth: true
                            Layout.minimumWidth: 0
                            elide: Text.ElideMiddle
                            text: modelData.label
                            color: chipHover.hovered && modelData.exists ? Theme.t1 : Theme.t2
                            font.family: Theme.fontUi
                            font.pixelSize: 12
                        }
                    }
                    ToolTip.visible: chipHover.hovered && (!modelData.exists || chipText.truncated)
                    ToolTip.text: modelData.exists ? modelData.label : qsTr("文件已不存在")
                    HoverHandler { id: chipHover; cursorShape: modelData.exists ? Qt.PointingHandCursor : Qt.ArrowCursor }
                    TapHandler { onTapped: if (modelData.exists) veyra.openPath(modelData.path) }
                }
            }
            }
            VButton {
                id: clearRecent
                objectName: "home-clear-recent"
                // Same right inset as the resume card's own row (10), so this button's
                // right edge lands exactly on 开始's.
                anchors.right: parent.right
                anchors.rightMargin: 10
                anchors.top: parent.top
                text: qsTr("清空")
                iconName: "trash"
                primary: true
                tip: qsTr("只清空这个列表，不会删除文件。")
                onClicked: clearRecentConfirm.open()
            }
        }
    }

    Row {
        id: guideRow
        visible: homeScroll.visible
        anchors.left: parent.left
        anchors.bottom: parent.bottom
        anchors.margins: 16
        spacing: 4
        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: qsTr("第一次使用？")
            color: Theme.t2
            font.family: Theme.fontUi
            font.pixelSize: Theme.fsBody
        }
        VButton {
            id: guideEntry
            objectName: "home-onboarding"
            text: qsTr("查看新手引导")
            activeFocusOnTab: true
            Accessible.role: Accessible.Button
            Accessible.name: text
            border.width: activeFocus ? 2 : 1
            border.color: activeFocus ? Theme.accent : Theme.stroke2
            onClicked: {
                forceActiveFocus()
                root.requestOnboarding()
            }
        }
        VButton {
            objectName: "home-guide"
            ghost: true
            text: qsTr("画质与采集速查指南")
            onClicked: root.requestGuide()
        }
    }

    // [data-in] entrance order from pages-a.js (the source cards rise from their delegate, --d 2-5).
    Rectangle {
        property var vyTogether: root.vyTogether
        property var vyView: root.vyView
        anchors.fill: parent
        visible: root.together && !root.originalMenu
        onPage: route => root.requestPage(route)
        onClassic: root.originalMenu = true
        id: hub
        property bool choosing: true
        onChoosingChanged: scroll.contentY = 0
        // 10.0: the native guest (no WebView2) when VeyraLink offers it
        property bool guesting: false
        // 10.2: the native owner (owner.go), stage 2 without WebView2
        property bool owning: false
        onOwningChanged: scroll.contentY = 0
        property var ow: ({ phase: "idle" })
        property string ownRoute: "auto"
        property int ownHeight: 1080
        property int ownRate: 20
        property string ownSource: "frame"
        // 10.5: frame rate and automatic quality; during the stream every pick goes
        // straight to the running encoder (owner-set, video9.go liveState).
        property int ownFps: 60
        property bool ownAuto: true
        readonly property var pictures: [{ v: "1080/60", t: "1080p60" }, { v: "720/60", t: "720p60" }, { v: "720/30", t: "720p30" }]
        readonly property var rates: [{ v: 5, t: "5" }, { v: 10, t: "10" }, { v: 20, t: "20" }, { v: 35, t: "35" }, { v: 50, t: "50" }]
        function pickPicture(v) { const p = v.split("/"); ownHeight = +p[0]; ownFps = +p[1] }
        function ownSet() {
            ownCall({ op: "owner-set", height: ownHeight, fps: ownFps, rate: ownRate, source: ownSource, auto: ownAuto })
        }
        function ownCall(cmd) {
            if (!nativeGuest) return
            try { ow = JSON.parse(vyView.guest(JSON.stringify(cmd))) } catch (e) {}
        }
        onOwChanged: if (ow.phase === "idle" && ow.height) { ownHeight = ow.height; ownRate = ow.bitrate || ownRate; ownFps = ow.fps || 60; ownSource = ow.source || ownSource; ownAuto = ow.auto !== false }
        readonly property bool ownLive: ["opening", "waiting", "invite", "connecting", "check", "starting", "live", "resuming"].indexOf(ow.phase) >= 0
        Timer {
            interval: hub.ownLive ? 300 : 1000
            running: hub.owning && hub.visible
            repeat: true
            triggeredOnStart: true
            onTriggered: hub.ownCall({ op: "owner-state" })
        }
        onGuestingChanged: { scroll.contentY = 0; if (guesting) guestCall({ op: "pads" }) }
        readonly property bool nativeGuest: !!vyView && typeof vyView.guest === "function"
        property var gs: ({ phase: "idle", pads: [], slot: -1, volume: 100 })
        property string guestRoute: "auto"
        // 10.4: the guest's video inside the Veyra window (embed.go): VTPlay is a
        // child window placed over videoArea; "Подробности" hides it.
        property bool details: false
        readonly property bool watchable: guesting && gs.embed !== false && !!gs.video && guestLive
        readonly property bool watching: watchable && !details
        onWatchingChanged: Qt.callLater(sendView)
        onWatchableChanged: if (!watchable) details = false
        onVisibleChanged: Qt.callLater(sendView)
        function sendView() {
            if (!nativeGuest) return
            const show = watching && visible && videoArea.width > 16
            let r = { x: 0, y: 0, w: 0, h: 0, show: show }
            if (show) {
                const p = videoArea.mapToItem(null, 0, 0), d = Screen.devicePixelRatio
                r = { x: Math.round(p.x * d), y: Math.round(p.y * d), w: Math.round(videoArea.width * d), h: Math.round(videoArea.height * d), show: true }
            }
            guestCall({ op: "view", view: r })
        }
        Timer { interval: 600; repeat: true; running: hub.watchable; onTriggered: hub.sendView() }
        // 10.2: English for the Qt screens (the panel's language, view.json)
        readonly property bool en: !!vyView && vyView.lang === "en"
        readonly property var enWords: ({" · кадр ": " · frame ", " · обновление в один клик": " · one-click update", " Гц": " Hz", " Мбит/с": " Mbit/s", " или ": " or ", " к/с · ": " fps · ", " мс": " ms", " установлена — перезапустите Veyra": " installed — restart Veyra", ", порт ": ", port ", ". Настройки и друзья сохранятся.": ". Settings and friends are kept.", "50 Мбит/с": "50 Mbit/s", "Metered не вернул адреса TURN. Проверьте ключ TURN в кабинете.": "Metered returned no TURN addresses. Check the TURN key in your dashboard.", "Metered не выдал настройки TURN. Проверьте имя приложения, ключ и доступ к сервису.": "Metered gave no TURN settings. Check the app name, the key and access to the service.", "Native RTP недоступен на этом ПК.": "Native RTP is not available on this PC.", "Native уже запущен в панели Together.": "Native is already running in the Together panel.", "Oberon": "Oberon", "Oberon на Xbox подключён и принимает ввод.": "Oberon on the Xbox is connected and takes input.", "TURN не выдал адрес ретранслятора. Проверьте настройки TURN.": "TURN gave no relay address. Check the TURN settings.", "USB или Bluetooth: Xbox, DualSense, Switch Pro и другие": "USB or Bluetooth: Xbox, DualSense, Switch Pro and others", "VeyraLink не запущен.": "VeyraLink is not running.", "Xbox готов к вводу": "Xbox ready for input", "Xbox не подключён: включите Oberon или нажмите «Xbox V2»": "Xbox not connected: turn on Oberon or press “Xbox V2”", "Xbox не подключён: нажмите «Xbox V2» или включите Oberon в панели": "Xbox not connected: press “Xbox V2” or turn on Oberon in the panel", "Авто при плохой связи": "Auto on a bad connection", "Без браузера": "No browser", "Битрейт": "Bitrate", "Битрейт меняется сразу, картинка и источник — с паузой около секунды.": "The bitrate changes at once; the picture and source after a pause of about a second.", "В описании релиза нет контрольной суммы пакета. Скачайте его вручную.": "The release notes have no pack checksum. Download it manually.", "В приложении Oberon Remote Input на Xbox введите адрес этого ПК: ": "In the Oberon Remote Input app on the Xbox, enter this PC's address: ", "В релизе нет пакета обновления.": "The release has no update pack.", "ВЛАДЕЛЕЦ · БЕЗ БРАУЗЕРА": "OWNER · NO BROWSER", "Введите шесть цифр кода комнаты.": "Enter the six digits of the room code.", "Введите шесть цифр от владельца или вставьте приглашение VC3. Видео откроется в окне плеера, звук игры — без браузера и WebView2.": "Enter the six digits from the owner or paste a VC3 invitation. Video opens in the player window, game sound plays without a browser or WebView2.", "Ввести код и проверить геймпад": "Enter the code and test the gamepad", "Ввод": "Input", "Ввод обнаружен": "Input detected", "Вернуть управление": "Take control back", "Вернуться к видео": "Back to video", "Версия ": "Version ", "Видео": "Video", "Видео откроется прямо в этом окне.": "Video opens right in this window.", "Видео с карты захвата и управление через Xbox V2": "Video from the capture card and control through Xbox V2", "Видео уже идёт в другом сеансе Together.": "Video is already running in another Together session.", "Видео: в окне Veyra": "Video: in the Veyra window", "Видео: отдельное окно": "Video: separate window", "Включить звук": "Unmute", "Войти по коду": "Join with a code", "Войти по коду друга": "Join with a friend's code", "Войти по приглашению": "Join by invitation", "Восстанавливаем RTP…": "Restoring RTP…", "Время ожидания истекло. Создайте новое приглашение.": "Time is up. Create a new invitation.", "Все источники": "All sources", "Вставить приглашение и проверить геймпад": "Paste the invitation and test the gamepad", "Вставьте приглашение": "Paste the invitation", "Вставьте приглашение VC3 целиком, от VC3. до последнего символа.": "Paste the whole VC3 invitation, from VC3. to the last character.", "Вставьте приглашение от владельца. Видео и звук игры — прямо в окне Veyra, без браузера.": "Paste the owner's invitation. Video and game sound play right in the Veyra window, without a browser.", "Вставьте приглашение целиком: от первой буквы до последнего символа.": "Paste the whole invitation: from the first letter to the last character.", "Второй ПК закрыл Native. Повторите сеанс.": "The other PC closed Native. Start the session again.", "Второй ПК не вернулся. Начните новый сеанс.": "The other PC did not come back. Start a new session.", "Вы получите одно приглашение: отправьте его другу в чат. Он вставит его в Veyra Together как гость.": "You get one invitation: send it to your friend in a chat. They paste it in Veyra Together as a guest.", "Вы управляете": "You are in control", "Вы управляете Xbox.": "You are controlling the Xbox.", "Выбери роль": "Choose a role", "Выберите Metered или свой TURN.": "Choose Metered or your own TURN.", "Выключить Oberon": "Turn off Oberon", "Выключить звук": "Mute", "Выше": "Higher", "Вышла версия ": "Version available: ", "ГОСТЬ · БЕЗ БРАУЗЕРА": "GUEST · NO BROWSER", "Геймпад найден": "Gamepad found", "Геймпады": "Gamepads", "Гость не поддерживает кодек. Попробуй H.264.": "The guest does not support the codec. Try H.264.", "Готовим ответ на приглашение…": "Preparing the answer to the invitation…", "Готовим приглашение, до 12 секунд…": "Preparing the invitation, up to 12 seconds…", "Готовим приглашение…": "Preparing the invitation…", "Данные для замера": "Measurement data", "Друг входит как гость: Veyra Together 10.3 без браузера или панель Together с плеером Together. Для TURN, WebView2-видео и лаборатории качества откройте панель.": "Your friend joins as a guest: Veyra Together 10.3 without a browser, or the Together panel with the Together player. For TURN, WebView2 video and the quality lab, open the panel.", "Друг завершил сеанс.": "Your friend ended the session.", "Друг не вернулся. Создайте комнату заново.": "Your friend did not come back. Open the room again.", "Друг не принял трансляцию.": "Your friend did not accept the stream.", "Друг отказался от Native RTP. Этот режим показывает видео только через Native RTP: используйте панель Together с WebView2.": "Your friend declined Native RTP. This mode streams only over Native RTP: use the Together panel with WebView2.", "Друг отказался от видео Native RTP. Попросите его обновить Veyra Together до этой версии.": "Your friend declined Native RTP video. Ask them to update Veyra Together to this version.", "Друг подключается…": "Your friend is connecting…", "Друг попросил повысить качество — повышаем, если позволяет ваш лимит.": "Your friend asked for better quality — raising it within your limit.", "Друг попросил снизить качество — снижаем.": "Your friend asked for lower quality — lowering it.", "Другой геймпад": "Next gamepad", "Если Xbox подключён к этому ПК, выбери владельца. Есть код от друга? Заходи как гость.": "If the Xbox is connected to this PC, choose owner. Got a code from a friend? Join as a guest.", "Если друг прислал ответ — вставьте его сюда": "If your friend sent an answer, paste it here", "Ждём друга в той же комнате…": "Waiting for your friend in the same room…", "Ждём согласия друга на видеоканал Native RTP…": "Waiting for your friend to accept the Native RTP video channel…", "Ждём соединения со вторым ПК…": "Waiting for the connection to the other PC…", "Ждём, когда владелец вставит ответ VR3…": "Waiting for the owner to paste the VR3 answer…", "Забыть": "Forget", "Завершить": "End", "Загрузка обновления ": "Downloading update ", "Загрузка прервалась.": "The download stopped.", "Загрузка прервалась: нет связи.": "The download stopped: no connection.", "Задержка по участкам": "Latency by stage", "Заменено файлов: ": "Files replaced: ", "Запасной вариант: панель Together": "Fallback: the Together panel", "Запрашиваем TURN…": "Requesting TURN…", "Запуск видео…": "Starting video…", "Захват экрана": "Screen capture", "Звук": "Sound", "Играть с консоли": "Play from the console", "Игрок": "Player", "Идёт воспроизведение": "Playing", "Идёт показ": "Streaming", "Идёт показ. Передавайте управление только тому, кому доверяете.": "Streaming. Hand over control only to someone you trust.", "Изменить": "Change", "Изображение": "Picture", "Имя приложения или имя.metered.live": "App name or name.metered.live", "Интернет": "Internet", "Источник": "Source", "Источник выбран": "Source selected", "Источник не выбран": "No source selected", "Кадр Veyra": "Veyra frame", "Как выбрано": "As chosen", "Карта захвата": "Capture card", "Картинка": "Picture", "Качество": "Quality", "Качество ниже": "Lower quality", "Качество показа": "Stream quality", "Клавиатура выключена": "Keyboard off", "Клавиатура как геймпад": "Keyboard as gamepad", "Кнопки, стики и вибрация": "Buttons, sticks and rumble", "Код комнаты": "Room code", "Код комнаты или приглашение VC3": "Room code or VC3 invitation", "Кодировщик NVENC недоступен. Обновите драйвер NVIDIA или выберите другой источник.": "The NVENC encoder is unavailable. Update the NVIDIA driver or choose another source.", "Комната": "Room", "Комната открыта": "Room is open", "Комната прямо из Veyra": "A room right from Veyra", "Комната прямо из Veyra: видео Native RTP с кадра Veyra, звук игры и управление Xbox без панели в браузере.": "A room right from Veyra: Native RTP video of the Veyra frame, game sound and Xbox control without the browser panel.", "Контрольная сумма не совпала. Пакет не установлен.": "The checksum did not match. The pack was not installed.", "Логин": "Username", "Локальная сеть": "Local network", "Масштаб, цвет и эффекты": "Scale, colour and effects", "Мбит/с": "Mbit/s", "Назад": "Back", "Назовите владельцу число «Сверка» и дождитесь показа.": "Tell the owner the “Check” number and wait for the stream.", "Назовите другу код комнаты. Он вводит его в Veyra Together как гость.": "Tell your friend the room code. They enter it in Veyra Together as a guest.", "Настроить Xbox и пригласить друга": "Set up the Xbox and invite a friend", "Настройки": "Settings", "Настройте TURN: Metered или свой сервер.": "Set up TURN: Metered or your own server.", "Не удалось записать файл обновления.": "Could not write the update file.", "Не удалось начать показ.": "Could not start streaming.", "Не удалось открыть проигрыватель.": "Could not open the player.", "Не удалось распаковать пакет: нет места или доступа.": "Could not unpack: no space or no access.", "Не удалось связать два ПК. Проверьте сеть, доступность PeerJS и ограничения NAT.": "Could not connect the two PCs. Check the network, PeerJS access and NAT limits.", "Не удалось согласовать соединение.": "Could not negotiate the connection.", "Не удалось согласовать трансляцию. Попробуйте подключиться заново.": "Could not negotiate the stream. Try connecting again.", "Не удалось сохранить настройки TURN.": "Could not save the TURN settings.", "Не хватает места на диске.": "Not enough disk space.", "Неверный размер пакета.": "Wrong pack size.", "Нет доступа к папке настроек.": "No access to the settings folder.", "Нет доступа на запись в папку Veyra.": "No write access to the Veyra folder.", "Нет кадров RTP.": "No RTP frames.", "Нет кадров RTP. Проверь соединение и кодек.": "No RTP frames. Check the connection and the codec.", "Нет ни одного сетевого адреса. Проверьте подключение к сети.": "No network address at all. Check the network connection.", "Нет ответа RTP": "No RTP answer", "Нет ответа от второго ПК.": "No answer from the other PC.", "Нет прямого соединения для видео. Попробуйте сеть TURN.": "No direct connection for the video. Try the TURN network.", "Нет связи с GitHub.": "No connection to GitHub.", "Нужен полный ответ VR3 именно на это приглашение.": "A complete VR3 answer to this very invitation is needed.", "Нужна панель в браузере? ": "Need the browser panel? ", "Обновить": "Update", "Обновление работает только в сборке Veyra Together.": "Updating works only in the Veyra Together build.", "Обновление уже идёт.": "An update is already running.", "Одно приглашение в чат": "One invitation in the chat", "Окно VTPlay закрыто. Завершите сеанс и подключитесь снова.": "The VTPlay window is closed. End the session and connect again.", "Окно Veyra": "Veyra window", "Окно Veyra недоступно: откройте видео в Veyra и не сворачивайте окно.": "The Veyra window is unavailable: open the video in Veyra and do not minimize the window.", "Ответ VR3 для владельца": "VR3 answer for the owner", "Ответ VR3 от друга": "VR3 answer from your friend", "Ответ готов": "Answer ready", "Ответ для владельца": "Answer for the owner", "Ответ от друга": "Answer from your friend", "Открываем комнату…": "Opening the room…", "Открыть видео": "Open video", "Открыть комнату": "Open the room", "Открыть панель Together": "Open the Together panel", "Отправьте ответ VR3 владельцу и оставьте окно открытым. Когда он вставит ответ, появится число для сверки.": "Send the VR3 answer to the owner and keep this window open. When they paste it, the check number appears.", "Отправьте приглашение другу в чат. Обычно больше ничего не нужно: друг вставит его и подключится.": "Send the invitation to your friend in a chat. Usually nothing else is needed: they paste it and connect.", "Отправьте приглашение другу. Когда он пришлёт ответ VR3, вставьте его ниже.": "Send the invitation to your friend. When they send a VR3 answer, paste it below.", "Ошибка RTP": "RTP error", "Ошибка native WebRTC": "Native WebRTC error", "Ошибка видеодекодера.": "Video decoder error.", "Пакет больше заявленного размера.": "The pack is larger than stated.", "Пакет повреждён.": "The pack is damaged.", "Пакет скачан не полностью.": "The pack was not fully downloaded.", "Пароль": "Password", "Пауза. Попросите владельца проверить активное окно.": "Paused. Ask the owner to check the active window.", "Перед комнатой": "Before the room", "Передавайте управление только тому, кому доверяете. Ctrl+Alt+F12 сразу отключает ввод.": "Hand over control only to someone you trust. Ctrl+Alt+F12 cuts input at once.", "Передать управление": "Hand over control", "Перезапустить": "Restart", "Переподключение": "Reconnecting", "Повторить": "Retry", "Подключение Native RTP…": "Connecting Native RTP…", "Подключение к PeerJS…": "Connecting to PeerJS…", "Подключение…": "Connecting…", "Подключите геймпад": "Connect a gamepad", "Подключиться": "Connect", "Подробности": "Details", "Показ восстановлен. Управление у вас: передайте его снова, когда будете готовы.": "Streaming restored. Control is with you: hand it over again when ready.", "Показ начался. Дождитесь передачи управления.": "The stream has started. Wait for control to be handed over.", "Попросили владельца повысить качество.": "Asked the owner for better quality.", "Попросили владельца снизить качество.": "Asked the owner for lower quality.", "Попросить качество ниже": "Ask for lower quality", "Порт 26401 занят. Закрой другой пульт Oberon на этом ПК и попробуй снова.": "Port 26401 is busy. Close the other Oberon remote on this PC and try again.", "Поток RTP завершён.": "The RTP stream ended.", "Поток кадра Veyra остановлен. Проверьте камеру Veyra и драйвер NVIDIA или выберите источник «Окно Veyra».": "The Veyra frame stream stopped. Check the Veyra camera and the NVIDIA driver, or choose the “Veyra window” source.", "Пригласить друга": "Invite a friend", "Приглашение": "Invitation", "Приглашение VC3": "VC3 invitation", "Приглашение готово": "Invitation ready", "Приглашение от друга": "Invitation from your friend", "Приглашение работает без сервера встреч: отправьте текст VC3 другу в чат, он пришлёт ответ VR3.": "An invitation works without the meeting server: send the VC3 text to your friend in a chat, they send back a VR3 answer.", "Применить ответ": "Apply the answer", "Пробел — A, C/X/V — B/X/Y, WASD и IJKL — стики, стрелки — крестовина, Q/E — бамперы, Shift/R — курки, Enter — Menu, Backspace — View.": "Space — A, C/X/V — B/X/Y, WASD and IJKL — sticks, arrows — D-pad, Q/E — bumpers, Shift/R — triggers, Enter — Menu, Backspace — View.", "Проверьте адрес TURN. Например, turns:relay.example.org:443?transport=tcp": "Check the TURN address. For example, turns:relay.example.org:443?transport=tcp", "Проверьте код. Если он верный, попросите владельца нажать «Если код не работает».": "Check the code. If it is right, ask the owner to press “If the code does not work”.", "Проверьте приглашение VC3.": "Check the VC3 invitation.", "Проверьте приглашение: комнаты с таким кодом нет. Попросите владельца пригласить вас заново.": "Check the invitation: there is no room with this code. Ask the owner to invite you again.", "Проверяем ключ прошлого сеанса…": "Checking the previous session key…", "Проигрыватель закрыт. При ошибке отключи GPU-вывод.": "The player closed. If it failed, turn off GPU output.", "Работает, когда активно окно Veyra или плеера.": "Works while the Veyra or player window is active.", "Размер": "Size", "Релиз не найден.": "Release not found.", "Роли": "Roles", "СОВМЕСТНАЯ ИГРА": "PLAY TOGETHER", "Сверка": "Check", "Сверка · ключ ✓": "Check · key ✓", "Сверьте число": "Compare the number", "Сверьте число с другом. Если совпало, начните показ.": "Compare the number with your friend. If it matches, start streaming.", "Свой TURN": "Own TURN", "Связь прервалась · кнопки отпущены · восстанавливаем…": "Connection lost · buttons released · restoring…", "Связь с другом потеряна.": "Lost the connection to your friend.", "Сеанс восстановлен: ключ прошлого сеанса совпал. Ждём показ, управление снова у владельца.": "Session restored: the previous session key matched. Waiting for the stream; control is back with the owner.", "Сеанс восстановлен: ключ совпал. Показ продолжается, управление у вас.": "Session restored: the key matched. Streaming continues; control is with you.", "Сеанс завершён.": "Session ended.", "Сеанс остановлен.": "Session stopped.", "Сеанс прерван или окно свёрнуто.": "The session was interrupted or the window is minimized.", "Сейчас: ": "Now: ", "Сервер PeerJS недоступен.": "The PeerJS server is unreachable.", "Сервер PeerJS недоступен. Проверьте интернет или попросите владельца создать приглашение без PeerJS.": "The PeerJS server is unreachable. Check the Internet or ask the owner for an invitation without PeerJS.", "Сервер PeerJS недоступен. Проверьте интернет или создайте приглашение в панели Together.": "The PeerJS server is unreachable. Check the Internet or create an invitation in the Together panel.", "Сервер встреч недоступен — подключаемся по приглашению напрямую…": "The meeting server is unreachable — connecting directly by the invitation…", "Сеть": "Network", "Скачаем только файлы Together и проверим контрольную сумму.": "Only the Together files are downloaded, and the checksum is verified.", "Скопировано": "Copied", "Скопировать ответ": "Copy the answer", "Скопировать приглашение": "Copy the invitation", "Сменить карту": "Change card", "Сменить роль": "Change role", "Собираем сетевые адреса, до 12 секунд…": "Gathering network addresses, up to 12 seconds…", "Согласуем зашифрованный видеоканал…": "Negotiating the encrypted video channel…", "Соединение RTP потеряно.": "The RTP connection was lost.", "Соединение не установлено. Проверьте сеть обоих ПК; если не помогает, гостю нужен TURN.": "No connection. Check the network of both PCs; if that does not help, the guest needs TURN.", "Соединение не установлено. Проверьте, что владелец вставил ответ VR3; если не помогает, нужен TURN.": "No connection. Check that the owner pasted the VR3 answer; if that does not help, TURN is needed.", "Создать комнату": "Create a room", "Создать приглашение": "Create an invitation", "Сохранить": "Save", "Способ": "Method", "Стать гостем": "Join as guest", "Тест вибрации": "Rumble test", "Только через TURN: адрес ПК не виден другу. Ключи хранятся на этом ПК и не попадают в приглашение.": "Relay only: your PC's address stays hidden. Keys stay on this PC and never go into an invitation.", "Укажите имя приложения Metered и TURN API Key.": "Enter the Metered app name and the TURN API Key.", "Управление в фоне: вкл": "Background control: on", "Управление в фоне: выкл": "Background control: off", "Управление передано вам.": "Control handed to you.", "Управление у вас.": "Control is with you.", "Управление у владельца.": "Control is with the owner.", "Управление у друга": "Your friend is in control", "Управление у друга. Держите окно Veyra активным или включите управление в фоне.": "Your friend is in control. Keep the Veyra window active or turn on background control.", "Устанавливаем защищённое соединение…": "Setting up a secure connection…", "Установка обновления…": "Installing update…", "Файл": "File", "Числа совпали — начать показ": "The numbers match — start streaming", "Число должно совпасть с числом «Сверка» у друга. Если нет — завершите сеанс: подключился кто-то другой.": "The number must match your friend's “Check” number. If not, end the session: someone else connected.", "Эта версия не новее установленной.": "This version is not newer than the installed one.", "Это не пакет обновления Veyra Together.": "This is not a Veyra Together update pack.", "Я владелец": "I'm the owner", "Я гость": "I'm a guest", "Язык": "Language", "без звука": "no sound", "владелец ": "owner ", "ещё не идёт": "not running yet", "ждём кадры": "waiting for frames", "звук Veyra": "Veyra sound", "идёт": "active", "напрямую": "direct", "сеть ≈ ": "network ≈ ", "у вас": "with you", "у владельца": "with the owner", "через TURN": "via TURN", "через канал сеанса": "through the session channel"})
        function tr(s) { return en && enWords[s] !== undefined ? enWords[s] : s }
        // Messages from VeyraLink: whole texts, then the few with a room code or a number.
        function trGo(s) {
            if (!en || !s) return s
            if (enWords[s] !== undefined) return enWords[s]
            let m
            if ((m = /^Восстанавливаем сеанс (\d+)…$/.exec(s))) return "Restoring session " + m[1] + "…"
            if ((m = /^Ждём второй ПК в комнате (\d+)…$/.exec(s))) return "Waiting for the other PC in room " + m[1] + "…"
            if ((m = /^Связь восстановлена через ([\d.]+) с$/.exec(s))) return "Connection restored in " + m[1] + " s"
            if ((m = /^(.*) Переподключаемся автоматически…$/.exec(s))) return trGo(m[1]) + " Reconnecting automatically…"
            if ((m = /^(.*) Ждём друга в той же комнате…$/.exec(s))) return trGo(m[1]) + " Waiting for your friend in the same room…"
            if ((m = /^Сервер встреч недоступен \((.*)\), поэтому другу нужно будет прислать ответ\./.exec(s))) return "The meeting server is unreachable (" + m[1] + "), so your friend will need to send an answer. Send the invitation and paste the answer below."
            if ((m = /^Захват видео остановлен \((.*)\)\. Попробуйте другой источник или размер\.$/.exec(s))) return "Video capture stopped (" + m[1] + "). Try another source or size."
            if ((m = /^Ошибка запуска кодировщика (.*)$/.exec(s))) return "Could not start the encoder " + m[1]
            if ((m = /^Сервер встреч не ответил · попытка (\d) из 3…$/.exec(s))) return "The meeting server did not answer · try " + m[1] + " of 3…"
            if ((m = /^Сервер встреч PeerJS недоступен: (.*)\. (Выберите|Попросите)/.exec(s))) {
                const why = { "сервер отклонил регистрацию комнаты": "the server refused the room", "сервер не ответил за 10 секунд": "no answer in 10 seconds", "ошибка защищённого соединения (TLS): антивирус, прокси или провайдер подменяет сертификат": "secure connection (TLS) failed: an antivirus, proxy or provider replaces the certificate", "сервер отказал в подключении": "the server refused the connection", "соединение сброшено: сервер или провайдер блокирует его": "the connection was reset: the server or the provider blocks it", "прокси Windows не пропустил соединение": "the Windows proxy blocked the connection" }
                const h = /^сервер ответил ошибкой HTTP (\d+)(.*)$/.exec(m[1])
                const r = h ? "the server answered HTTP " + h[1] + h[2] : why[m[1]] || (/^не найден адрес (.*) \(DNS\)$/.test(m[1]) ? "address not found (DNS)" : m[1].replace(/^нет связи с сервером/, "no connection to the server"))
                return "The PeerJS meeting server is unreachable: " + r + ". " + (m[2] === "Выберите" ? "Choose the “Invitation” method: it works without a server." : "Ask the owner for a VC3 invitation: it works without a server.")
            }
            return s
        }
        function guestCall(cmd) {
            if (!nativeGuest) return
            try { gs = JSON.parse(vyView.guest(JSON.stringify(cmd))) } catch (e) {}
        }
        readonly property bool guestLive: ["connecting", "reply", "check", "waiting", "playing", "resuming"].indexOf(gs.phase) >= 0
        readonly property var guestPad: {
            const pads = gs.pads || []
            for (let i = 0; i < pads.length; i++) if (gs.slot < 0 || pads[i].slot === gs.slot) return pads[i]
            return null
        }
        Timer {
            interval: hub.guestLive ? 250 : 400
            running: hub.guesting && hub.visible
            repeat: true
            triggeredOnStart: true
            onTriggered: hub.guestCall({ op: "state" })
        }
        // 10.2: one-click update (updater.go), through the same VeyraLink channel
        property var up: ({ current: "", latest: "", name: "", state: { phase: "idle" } })
        readonly property bool upBusy: ["downloading", "installing"].indexOf(up.state.phase) >= 0
        function upCall(cmd) {
            if (!nativeGuest) return
            try { up = Object.assign({}, up, JSON.parse(vyView.guest(JSON.stringify(cmd)))) } catch (e) {}
        }
        Timer {
            interval: hub.upBusy ? 500 : 15000
            running: hub.visible && hub.nativeGuest
            repeat: true
            triggeredOnStart: true
            onTriggered: hub.upCall({ op: hub.upBusy || hub.up.state.phase === "ready" ? "update" : "update-check" })
        }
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
                opacity: !b.enabled ? 0.45 : b.down ? 0.7 : 1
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
        component Field: TextField {
            id: f
            width: parent.width; height: 36
            font.family: "Segoe UI"; font.pixelSize: 13
            color: hub.ink
            placeholderTextColor: hub.light ? "#9aa3ad" : "#5d656e"
            background: Rectangle { radius: 9; color: hub.light ? "#f1f3f6" : "#0f1113"; border.color: f.activeFocus ? hub.mint : hub.line }
            leftPadding: 10
        }
        // 10.3: a long VC3 / VR3 text, wrapped, with copy
        component CodeBox: ScrollView {
            id: cb
            property alias text: area.text
            property alias readOnly: area.readOnly
            property alias placeholderText: area.placeholderText
            property bool copied: false
            function copyAll() { area.selectAll(); area.copy(); area.deselect(); copied = true }
            width: parent.width; height: 76
            clip: true
            TextArea {
                id: area
                wrapMode: TextEdit.WrapAnywhere
                selectByMouse: true
                font.family: "Consolas"; font.pixelSize: 11
                color: hub.ink
                placeholderTextColor: hub.light ? "#9aa3ad" : "#5d656e"
                background: Rectangle { radius: 9; color: hub.light ? "#f1f3f6" : "#0f1113"; border.color: area.activeFocus ? hub.mint : hub.line }
                onTextChanged: cb.copied = false
            }
        }
        component Card: Rectangle {
            radius: 16
            color: hub.light ? "#ffffff" : "#181b1f"
            border.color: hub.line
        }
        component Stat: Column {
            property string label
            property string value
            property color tint: hub.ink
            spacing: 3
            LabelText { text: parent.label; color: hub.dim; font.pixelSize: 12 }
            LabelText { text: parent.value; color: parent.tint; font.pixelSize: 15; font.weight: Font.DemiBold }
        }
        // 10.0: the native guest screen (stage 1 of the plan without WebView2)
        component GuestPanel: GridLayout {
            id: gp
            columns: hub.slim ? 1 : 2
            columnSpacing: 14
            rowSpacing: 12
            readonly property var pad: hub.guestPad
            readonly property bool pressed: !!pad && (pad.buttons !== 0 || pad.axes.some((a, i) => i < 4 ? Math.abs(a) > 9000 : a > 3000))
            Card {
                Layout.fillWidth: true
                Layout.preferredWidth: 1
                Layout.preferredHeight: Math.max(sessionCard.Layout.preferredHeight, padCol.implicitHeight + 40)
                Column {
                    id: padCol
                    anchors.fill: parent; anchors.margins: 20; spacing: 12
                    Row {
                        spacing: 8
                        Rectangle { width: 8; height: 8; radius: 4; anchors.verticalCenter: parent.verticalCenter; color: gp.pad ? hub.mint : "#a8b8b4" }
                        LabelText { text: gp.pad ? (gp.pressed ? hub.tr("Ввод обнаружен") : hub.tr("Геймпад найден")) : hub.tr("Подключите геймпад"); color: gp.pad ? hub.mintInk : hub.dim; font.pixelSize: 13; font.weight: Font.DemiBold }
                    }
                    Canvas {
                        id: padArt
                        width: parent.width; height: 132
                        property var p: gp.pad
                        property color c: hub.mint
                        onPChanged: requestPaint()
                        onCChanged: requestPaint()
                        onWidthChanged: requestPaint()
                        onPaint: {
                            const g = getContext("2d")
                            g.reset()
                            const s = Math.min(width / 260, height / 132)
                            g.translate((width - 260 * s) / 2, 0); g.scale(s, s)
                            g.lineWidth = 2.4; g.strokeStyle = hub.light ? "#9aa6a2" : "#56625f"; g.fillStyle = hub.light ? "#eef2f1" : "#22282a"
                            g.beginPath()
                            g.moveTo(70, 12); g.lineTo(190, 12)
                            g.bezierCurveTo(228, 12, 244, 40, 250, 80); g.bezierCurveTo(256, 122, 226, 132, 206, 106)
                            g.lineTo(186, 86); g.lineTo(74, 86); g.lineTo(54, 106)
                            g.bezierCurveTo(34, 132, 4, 122, 10, 80); g.bezierCurveTo(16, 40, 32, 12, 70, 12)
                            g.closePath(); g.fill(); g.stroke()
                            const b = p ? p.buttons : 0, ax = p ? p.axes : [0, 0, 0, 0, 0, 0]
                            const on = (i) => (b & (1 << i)) !== 0
                            const dot = (x, y, r, lit) => { g.beginPath(); g.arc(x, y, r, 0, 7); g.fillStyle = lit ? c : (hub.light ? "#cfd8d5" : "#3a4442"); g.fill() }
                            // face buttons: bottom, right, left, top (A B X Y)
                            dot(196, 58, 7, on(0)); dot(212, 42, 7, on(1)); dot(180, 42, 7, on(2)); dot(196, 26, 7, on(3))
                            // d-pad
                            dot(64, 30, 5, on(12)); dot(64, 54, 5, on(13)); dot(52, 42, 5, on(14)); dot(76, 42, 5, on(15))
                            // sticks follow the axes
                            const stick = (x, y, sx, sy, lit) => {
                                g.beginPath(); g.arc(x, y, 14, 0, 7); g.strokeStyle = hub.light ? "#9aa6a2" : "#56625f"; g.stroke()
                                dot(x + 9 * sx / 32768, y + 9 * sy / 32768, 7, lit || Math.abs(sx) > 9000 || Math.abs(sy) > 9000)
                            }
                            stick(98, 64, ax[0], ax[1], on(10)); stick(162, 64, ax[2], ax[3], on(11))
                            // triggers and bumpers
                            g.fillStyle = c
                            g.globalAlpha = 0.25 + 0.75 * Math.max(0, ax[4]) / 32767; g.fillRect(52, 0, 34, 6)
                            g.globalAlpha = 0.25 + 0.75 * Math.max(0, ax[5]) / 32767; g.fillRect(174, 0, 34, 6)
                            g.globalAlpha = 1
                            dot(80, 14, 4, on(4)); dot(180, 14, 4, on(5))
                        }
                    }
                    LabelText {
                        // 10.2: the panel's keys (keypad.go)
                        visible: !!hub.gs.keyboard
                        width: parent.width; wrapMode: Text.Wrap; horizontalAlignment: Text.AlignHCenter; font.pixelSize: 11; color: hub.dim
                        text: hub.tr("Пробел — A, C/X/V — B/X/Y, WASD и IJKL — стики, стрелки — крестовина, Q/E — бамперы, Shift/R — курки, Enter — Menu, Backspace — View.") + " " + hub.tr("Работает, когда активно окно Veyra или плеера.")
                    }
                    LabelText { width: parent.width; horizontalAlignment: Text.AlignHCenter; text: gp.pad ? gp.pad.name : hub.tr("USB или Bluetooth: Xbox, DualSense, Switch Pro и другие"); color: gp.pad ? hub.ink : hub.dim; font.weight: gp.pad ? Font.DemiBold : Font.Normal; font.pixelSize: 13 }
                    Flow {
                        width: parent.width
                        spacing: 6
                        Btn { flat: true; glyph: "gamepad"; text: hub.tr("Тест вибрации"); enabled: !!gp.pad; onClicked: hub.guestCall({ op: "rumble" }) }
                        Btn { objectName: "guestKeys"; flat: !hub.gs.keyboard; glyph: "settings"; text: hub.gs.keyboard ? hub.tr("Клавиатура как геймпад") : hub.tr("Клавиатура выключена"); onClicked: hub.guestCall({ op: "keyboard", on: !hub.gs.keyboard }) }
                        Btn {
                            visible: (hub.gs.pads || []).length > 1; flat: true; glyph: "right"; text: hub.tr("Другой геймпад")
                            onClicked: {
                                const pads = hub.gs.pads, cur = gp.pad ? pads.findIndex(x => x.slot === gp.pad.slot) : -1
                                hub.guestCall({ op: "slot", slot: pads[(cur + 1) % pads.length].slot })
                            }
                        }
                    }
                }
            }
            Card {
                id: sessionCard
                Layout.fillWidth: true
                Layout.preferredWidth: 1
                Layout.preferredHeight: Math.max(268, (hub.guestLive ? liveCol.implicitHeight : prepCol.implicitHeight) + 40)
                // before the session: code and connect
                Column {
                    id: prepCol
                    visible: !hub.guestLive
                    anchors.fill: parent; anchors.margins: 20; spacing: 12
                    LabelText { text: hub.tr("Приглашение от друга"); color: hub.dim; font.pixelSize: 13 }
                    TextField {
                        id: codeField
                        objectName: "guestCode"
                        // 10.3: six digits, or a whole VC3 invitation pasted from the chat
                        readonly property bool invite: /^\s*(VT4|VC3)/i.test(text)
                        width: parent.width
                        height: 56
                        placeholderText: hub.tr("Вставьте приглашение")
                        font.family: "Segoe UI"; font.pixelSize: invite || !text ? 15 : 26; font.weight: Font.DemiBold; font.letterSpacing: invite || !text ? 0 : 6
                        color: hub.ink
                        placeholderTextColor: hub.light ? "#b4bcc4" : "#4b525b"
                        background: Rectangle { radius: 12; color: hub.light ? "#f1f3f6" : "#0f1113"; border.color: codeField.activeFocus ? hub.mint : hub.line; border.width: codeField.activeFocus ? 2 : 1 }
                        leftPadding: 16
                        onAccepted: connectBtn.clicked()
                    }
                    Row {
                        spacing: 6
                        LabelText { text: hub.tr("Сеть"); color: hub.dim; font.pixelSize: 13; anchors.verticalCenter: parent.verticalCenter; rightPadding: 6 }
                        Repeater {
                            model: [{ v: "auto", t: hub.tr("Интернет") }, { v: "lan", t: hub.tr("Локальная сеть") }, { v: "turn", t: "TURN" }]
                            Btn { flat: hub.guestRoute !== modelData.v; text: modelData.t; implicitHeight: 32; onClicked: hub.guestRoute = modelData.v }
                        }
                    }
                    TurnSetup { visible: hub.guestRoute === "turn"; width: parent.width; label: hub.gs.turn || "" }
                    Btn {
                        id: connectBtn
                        objectName: "guestConnect"
                        width: parent.width
                        highlight: true; glyph: "right"; text: hub.tr("Подключиться")
                        enabled: (codeField.invite ? codeField.text.length > 40 : codeField.text.replace(/\D/g, "").length === 6) && (hub.guestRoute !== "turn" || !!hub.gs.turn)
                        onClicked: hub.guestCall({ op: "start", code: codeField.text, route: hub.guestRoute })
                    }
                    LabelText {
                        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
                        text: hub.tr("Видео откроется прямо в этом окне.")
                    }
                    Row {
                        spacing: 14
                        LabelText {
                            text: hub.gs.embed === false ? hub.tr("Видео: отдельное окно") : hub.tr("Видео: в окне Veyra"); color: hub.mintInk; font.pixelSize: 12; font.underline: true
                            TapHandler { onTapped: hub.guestCall({ op: "embed", on: hub.gs.embed === false }) }
                            HoverHandler { cursorShape: Qt.PointingHandCursor }
                        }
                    }
                }
                // during the session
                Column {
                    id: liveCol
                    visible: hub.guestLive
                    anchors.fill: parent; anchors.margins: 20; spacing: 14
                    Btn {
                        visible: hub.watchable && hub.details
                        width: parent.width; highlight: true; glyph: "play"; text: hub.tr("Вернуться к видео")
                        onClicked: hub.details = false
                    }
                    // 10.3: the answer to a VC3 invitation, for the owner
                    Column {
                        visible: hub.gs.phase === "reply"
                        width: parent.width; spacing: 8
                        LabelText { text: hub.tr("Ответ для владельца"); color: hub.dim; font.pixelSize: 13 }
                        CodeBox { id: replyOut; objectName: "guestReply"; text: hub.gs.reply || ""; readOnly: true }
                        Btn {
                            objectName: "guestCopyReply"
                            highlight: true; glyph: "right"; text: replyOut.copied ? hub.tr("Скопировано") : hub.tr("Скопировать ответ")
                            onClicked: { replyOut.copyAll(); hub.guestCall({ op: "copied" }) }
                        }
                    }
                    Row {
                        spacing: 18
                        Stat { label: hub.tr("Комната"); value: hub.gs.room || "—" }
                        Stat { label: hub.gs.resumed ? hub.tr("Сверка · ключ ✓") : hub.tr("Сверка"); value: hub.gs.check ? hub.gs.check.slice(0, 3) + " " + hub.gs.check.slice(3) : "······"; tint: hub.mintInk }
                        Stat { label: "RTT"; value: (hub.gs.rtt ? hub.gs.rtt + hub.tr(" мс") : "—") + (hub.gs.relay ? " · " + hub.tr("через TURN") : "") }
                    }
                    Row {
                        spacing: 18
                        Stat { label: hub.tr("Видео"); value: hub.gs.frames ? Math.round(hub.gs.fps) + hub.tr(" к/с · ") + hub.gs.rate.toFixed(1) + hub.tr(" Мбит/с") : hub.tr("ждём кадры") }
                        Stat { label: hub.tr("Ввод"); value: hub.gs.armed ? (hub.gs.input === "native" ? hub.tr("напрямую") : hub.tr("через канал сеанса")) + (hub.gs.inputRtt ? " · " + hub.gs.inputRtt + hub.tr(" мс") : "") + (hub.gs.pollHz ? " · " + hub.gs.pollHz + hub.tr(" Гц") : "") : hub.tr("у владельца"); tint: hub.gs.armed ? hub.mintInk : hub.ink }
                    }
                    // 10.1: where the time goes (MEASURE-RU.md)
                    Stat {
                        visible: !!hub.gs.frames
                        label: hub.tr("Задержка по участкам")
                        value: (hub.gs.ownerMs ? hub.tr("владелец ") + hub.gs.ownerMs.toFixed(1) + " · " : "") + hub.tr("сеть ≈ ") + Math.round((hub.gs.rtt || 0) / 2) + (hub.gs.spreadMs ? hub.tr(" · кадр ") + hub.gs.spreadMs.toFixed(1) : "") + hub.tr(" мс")
                    }
                    Row {
                        spacing: 10
                        visible: hub.gs.video === "rtp" && hub.gs.phase === "playing"
                        Btn { flat: true; implicitHeight: 34; glyph: "sliders"; text: hub.tr("Попросить качество ниже"); onClicked: hub.guestCall({ op: "quality", dir: "down" }) }
                        Btn { flat: true; implicitHeight: 34; text: hub.tr("Выше"); onClicked: hub.guestCall({ op: "quality", dir: "up" }) }
                        LabelText { visible: !!hub.gs.note; text: hub.trGo(hub.gs.note || ""); color: hub.dim; font.pixelSize: 12; anchors.verticalCenter: parent.verticalCenter }
                    }
                    Row {
                        spacing: 10
                        visible: !!hub.gs.audio
                        Btn { flat: true; implicitHeight: 34; glyph: "music"; text: hub.gs.muted ? hub.tr("Включить звук") : hub.tr("Выключить звук"); onClicked: hub.guestCall({ op: "audio", mute: !hub.gs.muted }) }
                        Slider {
                            width: 130; from: 0; to: 100; stepSize: 5
                            value: hub.gs.volume
                            anchors.verticalCenter: parent.verticalCenter
                            onPressedChanged: if (!pressed) hub.guestCall({ op: "audio", volume: Math.round(value) })
                        }
                    }
                    LabelText { visible: !!hub.gs.player; width: parent.width; text: hub.gs.player || ""; color: hub.dim; font.pixelSize: 11; elide: Text.ElideRight }
                    Row {
                        spacing: 9
                        Btn { objectName: "guestEnd"; glyph: "x"; text: hub.tr("Завершить"); onClicked: hub.guestCall({ op: "stop" }) }
                        Btn {
                            flat: true; glyph: "info"; text: copied ? hub.tr("Скопировано") : hub.tr("Данные для замера")
                            property bool copied: false
                            // MEASURE-RU.md: versions, RTT, input and video counters as JSON in the clipboard
                            onClicked: {
                                clip.text = hub.vyView.guest(JSON.stringify({ op: "measure" }))
                                clip.selectAll(); clip.copy(); clip.text = ""
                                copied = true; copiedTimer.restart()
                            }
                            Timer { id: copiedTimer; interval: 1800; onTriggered: parent.copied = false }
                            TextEdit { id: clip; visible: false }
                        }
                    }
                }
            }
        }
        // 10.2: the native owner screen (owner.go)
        // 10.2: TURN without the panel (turn.go); keys stay on this PC. 10.5: the owner uses it too.
        component TurnSetup: Column {
            id: ts
            property string label
            width: parent.width; spacing: 8
            Row {
                visible: !!ts.label && !turnForm.editing
                spacing: 8
                LabelText { text: "TURN: " + (ts.label || ""); color: hub.mintInk; font.pixelSize: 13; anchors.verticalCenter: parent.verticalCenter; width: Math.min(implicitWidth, 220) }
                Btn { flat: true; implicitHeight: 30; text: hub.tr("Изменить"); onClicked: turnForm.editing = true }
                Btn { flat: true; implicitHeight: 30; text: hub.tr("Забыть"); onClicked: { hub.guestCall({ op: "turn", turn: { kind: "" } }); hub.ownCall({ op: "owner-state" }) } }
            }
            Column {
                id: turnForm
                property bool editing: false
                property string kind: "metered"
                visible: !ts.label || editing
                width: parent.width; spacing: 6
                Row {
                    spacing: 6
                    Repeater {
                        model: [{ v: "metered", t: "Metered" }, { v: "custom", t: hub.tr("Свой TURN") }]
                        Btn { flat: turnForm.kind !== modelData.v; text: modelData.t; implicitHeight: 30; onClicked: turnForm.kind = modelData.v }
                    }
                }
                Field { id: turnProject; visible: turnForm.kind === "metered"; placeholderText: hub.tr("Имя приложения или имя.metered.live") }
                Field { id: turnKey; visible: turnForm.kind === "metered"; placeholderText: "TURN API Key"; echoMode: TextInput.Password }
                Field { id: turnUrl; visible: turnForm.kind === "custom"; placeholderText: "turns:relay.example.org:443?transport=tcp" }
                Row {
                    visible: turnForm.kind === "custom"; width: parent.width; spacing: 6
                    Field { id: turnUser; width: (parent.width - 6) / 2; placeholderText: hub.tr("Логин") }
                    Field { id: turnPass; width: (parent.width - 6) / 2; placeholderText: hub.tr("Пароль"); echoMode: TextInput.Password }
                }
                Btn {
                    implicitHeight: 32; glyph: "settings"; text: hub.tr("Сохранить")
                    onClicked: {
                        hub.guestCall({ op: "turn", turn: { kind: turnForm.kind, project: turnProject.text, apiKey: turnKey.text, url: turnUrl.text, user: turnUser.text, pass: turnPass.text } })
                        if (!hub.gs.error) { turnForm.editing = false; turnKey.text = ""; turnPass.text = "" }
                            hub.ownCall({ op: "owner-state" })
                    }
                }
            }
            LabelText { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 11; color: hub.dim; text: hub.tr("Только через TURN: адрес ПК не виден другу. Ключи хранятся на этом ПК и не попадают в приглашение.") }
        }
        component Choice: Row {
            id: ch
            property string label
            property var options: []
            property var current
            signal picked(var v)
            spacing: 6
            LabelText { text: ch.label; color: hub.dim; font.pixelSize: 13; width: 92; anchors.verticalCenter: parent.verticalCenter }
            Repeater {
                model: ch.options
                Btn { flat: modelData.v !== ch.current; text: modelData.t; implicitHeight: 32; onClicked: ch.picked(modelData.v) }
            }
        }
        component OwnerPanel: GridLayout {
            columns: hub.slim ? 1 : 2
            columnSpacing: 14
            rowSpacing: 12
            Card {
                Layout.fillWidth: true
                Layout.preferredWidth: 1
                Layout.preferredHeight: Math.max(300, (hub.ownLive ? roomCol.implicitHeight : setupCol.implicitHeight) + 40, liveCard.implicitH)
                Column {
                    id: setupCol
                    visible: !hub.ownLive
                    anchors.fill: parent; anchors.margins: 20; spacing: 10
                    LabelText { text: hub.tr("Перед комнатой"); color: hub.dim; font.pixelSize: 13 }
                    Choice { label: hub.tr("Сеть"); options: [{ v: "auto", t: hub.tr("Интернет") }, { v: "lan", t: hub.tr("Локальная сеть") }, { v: "turn", t: "TURN" }]; current: hub.ownRoute; onPicked: v => hub.ownRoute = v }
                    TurnSetup { visible: hub.ownRoute === "turn"; width: parent.width; label: hub.ow.turn || "" }
                    Choice { label: hub.tr("Источник"); options: [{ v: "frame", t: hub.tr("Кадр Veyra") }, { v: "window", t: hub.tr("Окно Veyra") }]; current: hub.ownSource; onPicked: v => { hub.ownSource = v; hub.ownSet() } }
                    Choice { label: hub.tr("Картинка"); options: hub.pictures; current: hub.ownHeight + "/" + hub.ownFps; onPicked: v => { hub.pickPicture(v); hub.ownSet() } }
                    Choice { label: hub.tr("Мбит/с"); options: hub.rates; current: hub.ownRate; onPicked: v => { hub.ownRate = v; hub.ownSet() } }
                    Choice { label: hub.tr("Качество"); options: [{ v: true, t: hub.tr("Авто при плохой связи") }, { v: false, t: hub.tr("Как выбрано") }]; current: hub.ownAuto; onPicked: v => { hub.ownAuto = v; hub.ownSet() } }
                    Btn {
                        objectName: "ownStart"
                        width: parent.width; highlight: true; glyph: "cast"; text: hub.tr("Пригласить друга")
                        enabled: hub.ownRoute !== "turn" || !!hub.ow.turn
                        onClicked: hub.ownCall({ op: "owner-start", route: hub.ownRoute, height: hub.ownHeight, fps: hub.ownFps, rate: hub.ownRate, source: hub.ownSource, auto: hub.ownAuto, invite: true })
                    }
                    LabelText {
                        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
                        text: hub.tr("Вы получите одно приглашение: отправьте его другу в чат. Он вставит его в Veyra Together как гость.")
                    }
                }
                Column {
                    id: roomCol
                    visible: hub.ownLive
                    anchors.fill: parent; anchors.margins: 20; spacing: 12
                    LabelText { visible: hub.ow.mode !== "invite"; text: hub.tr("Код комнаты"); color: hub.dim; font.pixelSize: 13 }
                    LabelText {
                        visible: hub.ow.mode !== "invite"
                        objectName: "ownCode"
                        text: hub.ow.code ? hub.ow.code.slice(0, 3) + " " + hub.ow.code.slice(3) : "··· ···"
                        font.pixelSize: 40; font.weight: Font.DemiBold; font.letterSpacing: 5; color: hub.mintInk
                    }
                    // 10.3: VC3 invitation and the friend's VR3 answer (invite.go)
                    Column {
                        visible: hub.ow.phase === "invite"
                        width: parent.width; spacing: 8
                        LabelText { text: hub.tr("Приглашение"); color: hub.dim; font.pixelSize: 13 }
                        CodeBox { id: inviteOut; objectName: "ownInvite"; text: hub.ow.invite || ""; readOnly: true }
                        Btn { objectName: "ownCopy"; glyph: "right"; text: inviteOut.copied ? hub.tr("Скопировано") : hub.tr("Скопировать приглашение"); onClicked: inviteOut.copyAll() }
                        LabelText { width: parent.width; wrapMode: Text.Wrap; text: hub.ow.code ? hub.tr("Если друг прислал ответ — вставьте его сюда") : hub.tr("Ответ от друга"); color: hub.dim; font.pixelSize: 13 }
                        CodeBox { id: replyIn; objectName: "ownReply"; placeholderText: "VR3.…"; height: hub.ow.code ? 48 : 76 }
                        Btn {
                            objectName: "ownApply"
                            width: parent.width; highlight: !hub.ow.code; glyph: "play"; text: hub.tr("Применить ответ")
                            enabled: /^\s*VR3/i.test(replyIn.text)
                            onClicked: hub.ownCall({ op: "owner-reply", code: replyIn.text })
                        }
                    }
                    Row {
                        visible: !!hub.ow.check
                        spacing: 18
                        Stat { label: hub.ow.resumed ? hub.tr("Сверка · ключ ✓") : hub.tr("Сверка"); value: hub.ow.check ? hub.ow.check.slice(0, 3) + " " + hub.ow.check.slice(3) : ""; tint: hub.mintInk }
                        Stat { label: "RTT"; value: hub.ow.rtt ? hub.ow.rtt + hub.tr(" мс") : "—" }
                    }
                    Btn {
                        objectName: "ownApprove"
                        visible: hub.ow.phase === "check"
                        width: parent.width; highlight: true; glyph: "play"; text: hub.tr("Числа совпали — начать показ")
                        onClicked: hub.ownCall({ op: "owner-approve" })
                    }
                    LabelText {
                        visible: hub.ow.phase === "check"
                        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
                        text: hub.tr("Число должно совпасть с числом «Сверка» у друга. Если нет — завершите сеанс: подключился кто-то другой.")
                    }
                    Btn { objectName: "ownEnd"; glyph: "x"; text: hub.tr("Завершить"); onClicked: hub.ownCall({ op: "owner-stop" }) }
                }
            }
            Card {
                id: liveCard
                readonly property real implicitH: liveOwn.implicitHeight + 40
                Layout.fillWidth: true
                Layout.preferredWidth: 1
                Layout.preferredHeight: Math.max(300, (hub.ownLive ? roomCol.implicitHeight : setupCol.implicitHeight) + 40, implicitH)
                Column {
                    id: liveOwn
                    anchors.fill: parent; anchors.margins: 20; spacing: 14
                    Row {
                        spacing: 8
                        Rectangle { width: 8; height: 8; radius: 4; anchors.verticalCenter: parent.verticalCenter; color: hub.ow.xbox === "ready" ? hub.mint : "#a8b8b4" }
                        LabelText { text: hub.ow.xbox === "ready" ? hub.tr("Xbox готов к вводу") : hub.tr("Xbox не подключён: включите Oberon или нажмите «Xbox V2»"); color: hub.ow.xbox === "ready" ? hub.mintInk : hub.dim; font.pixelSize: 13; font.weight: Font.DemiBold; width: liveOwn.width - 20; elide: Text.ElideRight }
                    }
                    Row {
                        spacing: 18
                        Stat { label: hub.tr("Видео"); value: hub.ow.rate ? hub.ow.rate.toFixed(1) + hub.tr(" Мбит/с") + " · " + (hub.ow.vheight || hub.ow.height || 1080) + "p" + (hub.ow.vfps || "") : hub.tr("ещё не идёт") }
                        Stat { label: hub.tr("Звук"); value: hub.ow.audio ? hub.tr("звук Veyra") : hub.tr("без звука") }
                        Stat { label: hub.tr("Ввод"); value: !hub.ow.armed ? hub.tr("у вас") : (hub.ow.input === "native" ? hub.tr("напрямую") : hub.tr("через канал сеанса")) + (hub.ow.inputAgeMs >= 0 && hub.ow.inputAgeMs < 1500 ? " · " + hub.tr("идёт") : ""); tint: hub.ow.armed ? hub.mintInk : hub.ink }
                    }
                    LabelText { visible: !!hub.ow.video; width: parent.width; text: hub.ow.video || ""; color: hub.dim; font.pixelSize: 11; wrapMode: Text.Wrap; maximumLineCount: 3 }
                    // 10.5: quality during the stream
                    Column {
                        objectName: "ownQuality"
                        visible: ["starting", "live"].indexOf(hub.ow.phase) >= 0
                        width: parent.width; spacing: 8
                        LabelText { text: hub.tr("Качество показа"); color: hub.dim; font.pixelSize: 13 }
                        Choice { label: hub.tr("Картинка"); options: hub.pictures; current: hub.ownHeight + "/" + hub.ownFps; onPicked: v => { hub.pickPicture(v); hub.ownSet() } }
                        Choice { label: hub.tr("Мбит/с"); options: hub.rates; current: hub.ownRate; onPicked: v => { hub.ownRate = v; hub.ownSet() } }
                        Choice { label: hub.tr("Источник"); options: [{ v: "frame", t: hub.tr("Кадр Veyra") }, { v: "window", t: hub.tr("Окно Veyra") }]; current: hub.ownSource; onPicked: v => { hub.ownSource = v; hub.ownSet() } }
                        Choice { label: hub.tr("Качество"); options: [{ v: true, t: hub.tr("Авто при плохой связи") }, { v: false, t: hub.tr("Как выбрано") }]; current: hub.ownAuto; onPicked: v => { hub.ownAuto = v; hub.ownSet() } }
                        LabelText {
                            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
                            text: (hub.ow.target ? hub.tr("Сейчас: ") + hub.ow.vheight + "p" + hub.ow.vfps + " · " + hub.ow.target + hub.tr(" Мбит/с") + (hub.ow.encoder ? " · " + hub.ow.encoder : "") + ". " : "") + hub.tr("Битрейт меняется сразу, картинка и источник — с паузой около секунды.")
                        }
                        LabelText { visible: !!hub.ow.note; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.mintInk; text: hub.trGo(hub.ow.note || "") }
                    }
                    // 10.5: Oberon Remote Input without the panel (oberon.go)
                    Column {
                        objectName: "ownOberon"
                        visible: !!hub.ow.oberon && hub.ow.oberon.on
                        width: parent.width; spacing: 6
                        LabelText {
                            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.sub
                            text: hub.ow.oberon && hub.ow.oberon.ready ? hub.tr("Oberon на Xbox подключён и принимает ввод.")
                                : hub.tr("В приложении Oberon Remote Input на Xbox введите адрес этого ПК: ") + ((hub.ow.oberon && hub.ow.oberon.addresses || []).join(hub.tr(" или ")) || "—") + hub.tr(", порт ") + (hub.ow.oberon ? hub.ow.oberon.port : 26401) + "."
                        }
                        Choice { label: hub.tr("Игрок"); options: [{ v: 0, t: "1" }, { v: 1, t: "2" }, { v: 2, t: "3" }, { v: 3, t: "4" }]; current: hub.ow.oberon ? hub.ow.oberon.slot : 0; onPicked: v => hub.ownCall({ op: "owner-oberon", slot: v }) }
                    }
                    Flow {
                        width: parent.width; spacing: 9
                        Btn {
                            objectName: "ownOberonToggle"
                            glyph: "gamepad"; flat: !(hub.ow.oberon && hub.ow.oberon.on)
                            text: hub.ow.oberon && hub.ow.oberon.on ? hub.tr("Выключить Oberon") : hub.tr("Oberon")
                            onClicked: hub.ownCall({ op: "owner-oberon", on: !(hub.ow.oberon && hub.ow.oberon.on) })
                        }
                        Btn { visible: hub.ow.xbox !== "ready" && !(hub.ow.oberon && hub.ow.oberon.on) && typeof veyra !== "undefined" && !!veyra; glyph: "gamepad"; text: "Xbox V2"; onClicked: veyra.openXboxDialog() }
                        Btn {
                            objectName: "ownArm"
                            enabled: hub.ow.phase === "live"
                            highlight: !hub.ow.armed; glyph: "gamepad"
                            text: hub.ow.armed ? hub.tr("Вернуть управление") : hub.tr("Передать управление")
                            onClicked: hub.ownCall({ op: "owner-arm", on: !hub.ow.armed })
                        }
                        Btn {
                            visible: !!hub.ow.armed
                            flat: !hub.ow.background; glyph: "layers"
                            text: hub.ow.background ? hub.tr("Управление в фоне: вкл") : hub.tr("Управление в фоне: выкл")
                            onClicked: hub.ownCall({ op: "owner-background", on: !hub.ow.background })
                        }
                    }
                    LabelText {
                        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: 12; color: hub.dim
                        text: hub.tr("Передавайте управление только тому, кому доверяете. Ctrl+Alt+F12 сразу отключает ввод.")
                    }
                }
            }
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
                        LabelText { id: ver; anchors.centerIn: parent; text: "10.5 α"; font.pixelSize: 11; color: hub.dim }
                    }
                    Item { Layout.fillWidth: true }
                    // 10.2: a guest without the panel chooses the language here (view.json)
                    Btn { visible: hub.nativeGuest && !hub.guestLive; objectName: "lang"; flat: true; implicitHeight: 34; text: hub.en ? "RU" : "EN"; Accessible.name: hub.tr("Язык"); onClicked: hub.guestCall({ op: "lang", code: hub.en ? "ru" : "en" }) }
                    Btn { visible: !hub.choosing && !hub.guestLive && !hub.ownLive; objectName:"backRoles"; text: hub.owning ? hub.tr("Назад") : hub.narrow ? hub.tr("Роли") : hub.tr("Сменить роль"); glyph:"layers"; flat:true; onClicked: { if (hub.owning) { hub.owning = false; return } hub.guesting = false; hub.choosing = true } }
                    Btn { visible: !hub.choosing && !hub.guesting && !hub.owning && !hub.narrow; text: hub.narrow ? "" : hub.tr("Настройки"); glyph: "settings"; flat: true; objectName: "settings"; Accessible.name: hub.tr("Настройки"); onClicked: hub.page("set") }
                }
                Rectangle {
                    id: updateBar
                    objectName: "updateBar"
                    readonly property string phase: hub.up.state.phase
                    visible: !hub.guestLive && (phase === "ready" || hub.upBusy || !!hub.up.latest)
                    Layout.fillWidth: true
                    Layout.preferredHeight: 58
                    radius: 14
                    color: Qt.tint(hub.light ? "#ffffff" : "#16191c", Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.12))
                    border.color: Qt.rgba(hub.mint.r, hub.mint.g, hub.mint.b, 0.35)
                    RowLayout {
                        anchors.fill: parent; anchors.leftMargin: 16; anchors.rightMargin: 10; spacing: 12
                        VIcon { name: "play"; size: 18; color: hub.mintInk }
                        Column {
                            Layout.fillWidth: true
                            spacing: 4
                            LabelText {
                                width: parent.width; elide: Text.ElideRight; font.weight: Font.DemiBold
                                text: updateBar.phase === "ready" ? hub.tr("Версия ") + (hub.up.state.tag || "").replace(/^v/, "") + hub.tr(" установлена — перезапустите Veyra")
                                    : updateBar.phase === "downloading" ? hub.tr("Загрузка обновления ") + (hub.up.state.tag || "").replace(/^v/, "") + (hub.up.state.total ? " · " + Math.floor(100 * hub.up.state.got / hub.up.state.total) + "%" : "…")
                                    : updateBar.phase === "installing" ? hub.tr("Установка обновления…")
                                    : hub.tr("Вышла версия ") + (hub.up.latest || "").replace(/^v/, "") + hub.tr(" · обновление в один клик")
                            }
                            LabelText {
                                width: parent.width; elide: Text.ElideRight; font.pixelSize: 12
                                color: updateBar.phase === "error" ? "#e06c6c" : hub.dim
                                visible: text !== ""
                                text: updateBar.phase === "error" ? hub.trGo(hub.up.state.error)
                                    : hub.up.startError ? hub.trGo(hub.up.startError)
                                    : updateBar.phase === "ready" ? hub.tr("Заменено файлов: ") + hub.up.state.files + hub.tr(". Настройки и друзья сохранятся.")
                                    : updateBar.phase === "idle" ? hub.tr("Скачаем только файлы Together и проверим контрольную сумму.") : ""
                            }
                            Rectangle {
                                visible: updateBar.phase === "downloading"
                                width: parent.width; height: 4; radius: 2; color: hub.line
                                Rectangle { height: 4; radius: 2; color: hub.mint; width: hub.up.state.total ? parent.width * hub.up.state.got / hub.up.state.total : 0 }
                            }
                        }
                        Btn {
                            objectName: "updateNow"
                            visible: updateBar.phase === "idle" || updateBar.phase === "error"
                            highlight: true; glyph: "right"
                            text: updateBar.phase === "error" ? hub.tr("Повторить") : hub.tr("Обновить")
                            onClicked: hub.upCall({ op: "update-start", tag: hub.up.state.tag && updateBar.phase === "error" ? hub.up.state.tag : hub.up.latest })
                        }
                        Btn {
                            objectName: "restartVeyra"
                            visible: updateBar.phase === "ready" && !!hub.vyView && typeof hub.vyView.restart === "function"
                            highlight: true; glyph: "play"; text: hub.tr("Перезапустить")
                            onClicked: hub.vyView.restart()
                        }
                    }
                }
                Rectangle {
                    Layout.fillWidth: true
                    Layout.preferredHeight: Math.max(hub.slim ? 234 : 278, (hub.choosing ? chooseText.implicitHeight : hub.guesting ? guestText.implicitHeight : hub.owning ? ownText.implicitHeight : ownerText.implicitHeight) + 48)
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
                        LabelText { text: hub.tr("СОВМЕСТНАЯ ИГРА"); color: hub.mintInk; font.pixelSize: 12; font.letterSpacing: 1.8; font.weight: Font.DemiBold }
                        LabelText { text: hub.tr("Выбери роль"); font.weight: Font.DemiBold; font.pixelSize: hub.slim ? 30 : 40; font.letterSpacing: -1 }
                        LabelText { width: parent.width; text: hub.tr("Если Xbox подключён к этому ПК, выбери владельца. Есть код от друга? Заходи как гость."); color: hub.sub; wrapMode: Text.Wrap; font.pixelSize: 15; lineHeight: 1.25 }
                    }
                    Column {
                        id: guestText
                        visible: hub.guesting
                        x: hub.slim ? 21 : 34
                        anchors.verticalCenter: parent.verticalCenter
                        width: parent.width * (hub.narrow ? 1 : 0.61) - x*2
                        spacing: 13
                        LabelText { text: hub.tr("ГОСТЬ · БЕЗ БРАУЗЕРА"); color: hub.mintInk; font.pixelSize: 12; font.letterSpacing: 1.8; font.weight: Font.DemiBold }
                        LabelText {
                            width: parent.width; wrapMode: Text.Wrap
                            text: hub.gs.phase === "playing" ? (hub.gs.armed ? hub.tr("Вы управляете") : hub.tr("Идёт показ")) : hub.gs.phase === "check" ? hub.tr("Сверьте число") : hub.gs.phase === "resuming" ? hub.tr("Переподключение") : hub.gs.phase === "reply" ? hub.tr("Ответ готов") : hub.guestLive ? hub.tr("Подключение…") : hub.tr("Войти по приглашению")
                            font.pixelSize: hub.slim ? 27 : 36; font.weight: Font.DemiBold; font.letterSpacing: -0.7
                        }
                        LabelText {
                            width: parent.width; color: hub.gs.error ? "#ff9d94" : hub.sub; wrapMode: Text.Wrap; maximumLineCount: 4; font.pixelSize: 15; lineHeight: 1.2
                            text: hub.trGo(hub.gs.error || hub.gs.text) || hub.tr("Вставьте приглашение от владельца. Видео и звук игры — прямо в окне Veyra, без браузера.")
                        }
                    }
                    Column {
                        id: ownText
                        visible: hub.owning
                        x: hub.slim ? 21 : 34
                        anchors.verticalCenter: parent.verticalCenter
                        width: parent.width * (hub.narrow ? 1 : 0.61) - x*2
                        spacing: 13
                        LabelText { text: hub.tr("ВЛАДЕЛЕЦ · БЕЗ БРАУЗЕРА"); color: hub.mintInk; font.pixelSize: 12; font.letterSpacing: 1.8; font.weight: Font.DemiBold }
                        LabelText {
                            width: parent.width; wrapMode: Text.Wrap
                            text: hub.ow.phase === "live" ? (hub.ow.armed ? hub.tr("Управление у друга") : hub.tr("Идёт показ")) : hub.ow.phase === "check" ? hub.tr("Сверьте число") : hub.ow.phase === "starting" ? hub.tr("Запуск видео…") : hub.ow.phase === "resuming" ? hub.tr("Переподключение") : hub.ow.phase === "invite" ? hub.tr("Приглашение готово") : hub.ow.phase === "connecting" ? hub.tr("Подключение…") : hub.ow.phase === "waiting" || hub.ow.phase === "opening" ? hub.tr("Комната открыта") : hub.tr("Пригласить друга")
                            font.pixelSize: hub.slim ? 27 : 36; font.weight: Font.DemiBold; font.letterSpacing: -0.7
                        }
                        LabelText {
                            width: parent.width; color: hub.ow.error ? "#ff9d94" : hub.sub; wrapMode: Text.Wrap; maximumLineCount: 4; font.pixelSize: 15; lineHeight: 1.2
                            text: hub.trGo(hub.ow.error || hub.ow.text) || hub.tr("Комната прямо из Veyra: видео Native RTP с кадра Veyra, звук игры и управление Xbox без панели в браузере.")
                        }
                    }
                    Column {
                        id: ownerText
                        visible: !hub.choosing && !hub.guesting && !hub.owning
                        x: hub.slim ? 21 : 34
                        width: parent.width - x*2
                        anchors.verticalCenter: parent.verticalCenter
                        spacing: 13
                        Row {
                            spacing: 8
                            Rectangle { width:8; height:8; radius:4; anchors.verticalCenter: parent.verticalCenter; color: veyra.running ? hub.mint : "#a8b8b4" }
                            LabelText { color: hub.sub; font.pixelSize:13; text: veyra.running ? hub.tr("Идёт воспроизведение") : veyra.hasSource ? hub.tr("Источник выбран") : hub.tr("Источник не выбран") }
                        }
                        LabelText { text: veyra.hasSource ? hub.tr("Вернуться к видео") : hub.tr("Играть с консоли"); font.pixelSize: hub.slim ? 27 : 36; font.weight: Font.DemiBold; font.letterSpacing: -0.7 }
                        LabelText { width: parent.width*(hub.narrow ? 1 : 0.61); color: hub.sub; text: veyra.hasCaptureSession ? veyra.captureSessionSummary : hub.tr("Видео с карты захвата и управление через Xbox V2") ; wrapMode: Text.Wrap; maximumLineCount: 2 }
                        Flow {
                            // The order of work for the owner; the first step reflects the real source state.
                            width: parent.width
                            spacing: 6
                            Repeater {
                                model: [
                                    { n: "1", t: hub.tr("Карта захвата"), done: veyra.hasSource },
                                    { n: "2", t: "Xbox V2", done: false },
                                    { n: "3", t: hub.tr("Пригласить друга"), done: false }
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
                            Btn { objectName:"capture"; glyph: veyra.hasSource ? "play" : "video"; highlight:true; text: veyra.hasSource ? hub.tr("Открыть видео") : hub.tr("Карта захвата"); onClicked: veyra.hasSource ? hub.page("min") : veyra.openCaptureDialog() }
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
                    Tile { objectName:"chooseHost"; glyph:"cast"; art:"owner"; text:hub.tr("Я владелец"); hint:hub.tr("Настроить Xbox и пригласить друга"); onClicked: hub.choosing = false }
                    Tile { objectName:"chooseGuest"; glyph:"gamepad"; art:"guest"; tint:"#b8b1ff"; text:hub.tr("Я гость"); hint:hub.tr("Вставить приглашение и проверить геймпад"); enabled: hub.nativeGuest; onClicked: { hub.choosing = false; hub.guesting = true } }
                }
                GuestPanel { visible: hub.guesting; Layout.fillWidth: true }
                GridLayout {
                    visible: !hub.choosing && !hub.guesting && !hub.owning
                    Layout.fillWidth: true; columns: 2; columnSpacing: 12; rowSpacing: 12
                    Tile { objectName:"host"; enabled: hub.nativeGuest; glyph:"cast"; art:"invite"; primary: true; text:hub.tr("Пригласить друга"); hint:hub.tr("Одно приглашение в чат"); onClicked: hub.owning = true }
                    Tile { objectName:"image"; glyph:"sliders"; art:"image"; text:hub.tr("Изображение"); hint:hub.tr("Масштаб, цвет и эффекты"); tint:"#f3ca93"; onClicked: hub.page("pro") }
                }
                OwnerPanel { visible: hub.owning; Layout.fillWidth: true }
                Flow {
                    visible: !hub.choosing && !hub.guesting && !hub.ownLive
                    Layout.fillWidth: true; spacing: 4
                    Btn { glyph:"folder"; text:hub.tr("Файл"); flat:true; onClicked: veyra.openFileDialog() }
                    Btn { glyph:"monitor"; text:hub.tr("Захват экрана"); flat:true; onClicked: veyra.openScreenCaptureDialog() }
                    Btn { visible: veyra.hasSource; glyph:"video"; text:hub.tr("Сменить карту"); flat:true; onClicked: veyra.openCaptureDialog() }
                    Btn { glyph:"layers"; text:hub.tr("Все источники"); flat:true; onClicked: hub.classic() }
                }
            }
        }
        // 10.4: the guest's video, full page, inside Veyra
        Rectangle {
            id: stage
            visible: hub.watching
            anchors.fill: parent
            color: "#050607"
            Item {
                id: videoArea
                anchors { left: parent.left; right: parent.right; top: parent.top; bottom: bar.top }
                onWidthChanged: Qt.callLater(hub.sendView)
                onHeightChanged: Qt.callLater(hub.sendView)
                LabelText { anchors.centerIn: parent; text: hub.tr("ждём кадры"); color: "#6b737c"; font.pixelSize: 14 }
            }
            Rectangle {
                id: bar
                anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
                height: 58
                color: hub.light ? "#ffffff" : "#121417"
                RowLayout {
                    anchors.fill: parent; anchors.leftMargin: 18; anchors.rightMargin: 12; spacing: 14
                    Rectangle { width: 8; height: 8; radius: 4; color: hub.gs.armed ? hub.mint : "#a8b8b4" }
                    LabelText {
                        Layout.fillWidth: true; elide: Text.ElideRight; font.pixelSize: 13; color: hub.sub
                        text: (hub.gs.armed ? hub.tr("Вы управляете") : hub.tr("Управление у владельца.")) + "  ·  " + (hub.gs.frames ? Math.round(hub.gs.fps) + hub.tr(" к/с · ") + (hub.gs.rate || 0).toFixed(1) + hub.tr(" Мбит/с") : hub.tr("ждём кадры")) + (hub.gs.rtt ? "  ·  RTT " + hub.gs.rtt + hub.tr(" мс") : "")
                    }
                    Btn { visible: !!hub.gs.audio; flat: true; implicitHeight: 36; glyph: "music"; text: hub.gs.muted ? hub.tr("Включить звук") : hub.tr("Выключить звук"); onClicked: hub.guestCall({ op: "audio", mute: !hub.gs.muted }) }
                    Btn { objectName: "stageDown"; flat: true; implicitHeight: 36; glyph: "sliders"; text: hub.tr("Качество ниже"); onClicked: hub.guestCall({ op: "quality", dir: "down" }) }
                    Btn { objectName: "stageUp"; flat: true; implicitHeight: 36; text: hub.tr("Выше"); onClicked: hub.guestCall({ op: "quality", dir: "up" }) }
                    Btn { flat: true; implicitHeight: 36; glyph: "settings"; text: hub.tr("Подробности"); onClicked: hub.details = true }
                    Btn { objectName: "stageEnd"; implicitHeight: 36; glyph: "x"; text: hub.tr("Завершить"); onClicked: hub.guestCall({ op: "stop" }) }
                }
            }
        }
    }
    VButton {
        anchors.right: parent.right
        anchors.bottom: parent.bottom
        anchors.margins: 16
        visible: root.together && root.originalMenu
        text: "На главную"
        iconName: "home"
        onClicked: root.originalMenu = false
    }
    VRise { target: mark; d: 0 }
    VRise { target: hello; d: 1 }
    VRise { target: resume; d: 6 }
    VRise { target: recent; d: 7 }

    // Custom: clearing the home page's recent list. It only drops the history (the
    // files stay on disk), so the question says so, and the accept button repeats
    // the action word from the button that opened it.
    VConfirm {
        id: clearRecentConfirm
        objectName: "home-clear-recent-confirm"
        glyph: "film"
        title: qsTr("清空最近播放记录？")
        text: qsTr("只清空这个列表，不会删除文件。")
        acceptText: qsTr("清空")
        rejectText: qsTr("取消")
        onAccepted: veyra.clearRecentFiles()
    }
}
