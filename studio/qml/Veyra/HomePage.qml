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
        anchors.fill: parent
        visible: root.together && !root.originalMenu
        onPage: route => root.requestPage(route)
        onClassic: root.originalMenu = true
        id: hub
        property bool choosing: true
        onChoosingChanged: scroll.contentY = 0
        color: "#101214"
        signal page(string route)
        signal classic()
        readonly property color ink: "#f6f7fa"
        readonly property color dim: "#acb4bf"
        readonly property color mint: "#9af4c0"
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
                color: b.highlight ? (b.hovered ? "#c1ffdb" : hub.mint) : b.hovered ? "#343a42" : b.flat ? "transparent" : "#282c32"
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
            Layout.fillWidth: true
            Layout.preferredWidth: 1
            Layout.preferredHeight: hub.slim ? 112 : 140
            hoverEnabled: true
            background: Rectangle {
                color: t.down ? "#202a29" : t.hovered ? "#24282d" : "#191c20"
                radius: 16
                border.color: t.hovered || t.visualFocus ? t.tint : "#2d3136"
            }
            contentItem: Item {
                VIcon { x: 18; y: 17; size: 23; name: t.glyph; color: t.tint }
                VIcon { anchors.right: parent.right; anchors.rightMargin: 15; y: 19; size: 17; name: "right"; color: t.hovered ? t.tint : "#888f99" }
                Column {
                    x: 18; width: parent.width - 30; anchors.bottom: parent.bottom; anchors.bottomMargin: 17; spacing: 5
                    LabelText { width: parent.width; text: t.text; font.weight: Font.DemiBold; font.pixelSize: 17 }
                    LabelText { width: parent.width; text: t.hint; color: hub.dim; font.pixelSize: 13 }
                }
            }
            HoverHandler { cursorShape: Qt.PointingHandCursor }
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
                    Item { Layout.fillWidth: true }
                    Btn { visible: !hub.choosing; objectName:"backRoles"; text: hub.narrow ? "Роли" : "Сменить роль"; glyph:"layers"; flat:true; onClicked: hub.choosing = true }
                    Btn { visible: !hub.choosing && !hub.narrow; text: hub.narrow ? "" : "Настройки"; glyph: "settings"; flat: true; objectName: "settings"; Accessible.name: "Настройки"; onClicked: hub.page("set") }
                }
                Rectangle {
                    Layout.fillWidth: true
                    Layout.preferredHeight: hub.slim ? 234 : 278
                    radius: 21
                    gradient: Gradient {
                        orientation: Gradient.Horizontal
                        GradientStop { position: 0; color: "#192523" }
                        GradientStop { position: 1; color: "#213b36" }
                    }
                    border.color: "#344944"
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
                        visible: hub.choosing
                        x: hub.slim ? 21 : 34
                        anchors.verticalCenter: parent.verticalCenter
                        width: parent.width * (hub.narrow ? 1 : 0.61) - x*2
                        spacing: 15
                        LabelText { text: "СОВМЕСТНАЯ ИГРА"; color: hub.mint; font.pixelSize: 12; font.letterSpacing: 1.8; font.weight: Font.DemiBold }
                        LabelText { text: "Выбери роль"; font.weight: Font.DemiBold; font.pixelSize: hub.slim ? 30 : 40; font.letterSpacing: -1 }
                        LabelText { width: parent.width; text: "Если Xbox подключён к этому ПК, выбери владельца. Есть код от друга? Заходи как гость."; color:"#c5d3cf"; wrapMode: Text.Wrap; font.pixelSize: 15; lineHeight: 1.25 }
                    }
                    Column {
                        visible: !hub.choosing
                        x: hub.slim ? 21 : 34
                        width: parent.width - x*2
                        anchors.verticalCenter: parent.verticalCenter
                        spacing: 13
                        Row {
                            spacing: 8
                            Rectangle { width:8; height:8; radius:4; anchors.verticalCenter: parent.verticalCenter; color: veyra.running ? hub.mint : "#a8b8b4" }
                            LabelText { color:"#c5dbd4"; font.pixelSize:13; text: veyra.running ? "Идёт воспроизведение" : veyra.hasSource ? "Источник выбран" : "Источник не выбран" }
                        }
                        LabelText { text: veyra.hasSource ? "Вернуться к видео" : "Играть с консоли"; font.pixelSize: hub.slim ? 27 : 36; font.weight: Font.DemiBold; font.letterSpacing: -0.7 }
                        LabelText { width: parent.width*(hub.narrow ? 1 : 0.61); color: "#c5d3cf"; text: veyra.hasCaptureSession ? veyra.captureSessionSummary : "Видео с карты захвата и управление через Xbox V2" ; wrapMode: Text.Wrap; maximumLineCount: 2 }
                        Item { width: 1; height: 4 }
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
                    Tile { objectName:"chooseHost"; glyph:"cast"; text:"Я владелец"; hint:"Настроить Xbox и пригласить друга"; onClicked: hub.choosing = false }
                    Tile { objectName:"chooseGuest"; glyph:"gamepad"; tint:"#b8b1ff"; text:"Я гость"; hint:"Ввести код и проверить геймпад"; onClicked: hub.open("join") }
                }
                GridLayout {
                    visible: !hub.choosing
                    Layout.fillWidth: true; columns: hub.slim ? 2 : 4; columnSpacing: 12; rowSpacing: 12
                    Tile { objectName:"host"; glyph:"cast"; text:"Пригласить друга"; hint:"Создать комнату"; onClicked: hub.open("host") }
                    Tile { objectName:"join"; glyph:"right"; text:"Стать гостем"; hint:"Войти по коду друга"; tint:"#b8b1ff"; onClicked: hub.open("join") }
                    Tile { objectName:"pad"; glyph:"gamepad"; text:"Геймпады"; hint:"Кнопки, стики и вибрация"; tint:"#a8c9ff"; onClicked: hub.open("pad") }
                    Tile { objectName:"image"; glyph:"sliders"; text:"Изображение"; hint:"Масштаб, цвет и эффекты"; tint:"#f3ca93"; onClicked: hub.page("pro") }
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
