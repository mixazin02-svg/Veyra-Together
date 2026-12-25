// SPDX-License-Identifier: GPL-3.0-only
// 11.0: the Together shell, loaded by TogetherHome.qml; every screen part lives
// in its own file next to it and reaches the state as "hub".
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
// The parent Veyra module exports a different SettingsPage.
import "." as TogetherScreens
import "words.js" as Words

Rectangle {
    property var vyTogether: null
    property var vyView: null
    id: hub
    objectName: "togetherShell"
    property bool choosing: true
    onChoosingChanged: { scroll.contentY = 0; enter() }
    // 11.0: the pages. "play" holds the role choice and the guest/owner
    // screens (choosing, guesting, owning); the others are pages of their own.
    property string section: "home"
    onSectionChanged: { scroll.contentY = 0; enter(); if (section === "devices") guestCall({ op: "pads" }) }
    // 14.0: four entries in the menu (m); the pages of one entry are tabs (SubTabs.qml).
    readonly property var sections: [
        { k: "home", t: "С кем играем?", m: "home" }, { k: "play", t: "Игра", m: "home" }, { k: "friends", t: "Друзья", m: "friends" },
        { k: "pad", t: "Проверка", m: "pad" }, { k: "devices", t: "Устройства", m: "pad" },
        { k: "settings", t: "Общие", m: "settings" }, { k: "video", t: "Видео и звук", m: "settings" }, { k: "net", t: "Сеть", m: "settings" }, { k: "updates", t: "Обновления", m: "settings" }, { k: "diag", t: "Диагностика", m: "settings" }
    ]
    readonly property var menu: [{ k: "home", t: "Играть" }, { k: "friends", t: "Друзья" }, { k: "pad", t: "Геймпад" }, { k: "settings", t: "Настройки" }]
    readonly property string menuAt: { for (const x of sections) if (x.k === section) return x.m; return "home" }
    readonly property var subPages: { const l = sections.filter(x => x.m === menuAt); return menuAt !== "home" && l.length > 1 ? l : [] }
    function go(k) { section = k }
    // an entry of the menu: a running game comes before the start page
    function openMenu(k) { if (k === "home" && sessionUp) { section = "play"; return } if (k === "home") leaveRole(); if (menuAt !== k || k === "home") section = k }
    function leaveRole() { if (sessionUp) return; guesting = false; owning = false; choosing = true }
    function sectionTitle() {
        if (section === "play" && owning) return tr("Показать свою игру")
        if (section === "play" && guesting) return tr("Подключиться к другу")
        if (section === "play") return tr("С кем играем?")
        for (const x of subPages.length ? menu : sections) if (x.k === (subPages.length ? menuAt : section)) return tr(x.t)
        return ""
    }
    function sectionMark(k) {
        if (k === "home") return sessionUp && menuAt !== "home"
        if (k === "friends") return !!fr.incoming || (fr.requests || []).length > 0
        if (k === "settings") return menuAt !== "settings" && sectionMark("updates")
        if (k === "updates") return !!up.latest || up.state.phase === "ready"
        return false
    }
    function startOwner() { choosing = false; guesting = false; owning = true; section = "play" }
    function startGuest() { choosing = false; owning = false; guesting = true; section = "play" }
    readonly property string versionText: "16.3.0 α"
    // 11.2: motion. Transitions stay short (0.1-0.3 s). Loops (pulses, the
    // radar, spinners, the swaying gamepad) run only while this screen is shown
    // and no video plays: VTPlay renders then, and its frames come first.
    // 16.3: and not during a game at all: Veyra draws its screens with the
    // processor by default, and the game, the encoder and the decoder need it.
    // "Меньше анимаций" (view.json, assist.go viewMotion) turns all of it off.
    property bool lessMotion: false
    readonly property bool motion: !lessMotion
    readonly property bool ambient: motion && visible && !watching && !liveNow && !wholeWindow
    // At a Windows scale of 125 or 150 % Qt's software renderer paints the whole
    // window for any change, however small: a dot that moves costs a full picture
    readonly property bool wholeWindow: GraphicsInfo.api === GraphicsInfo.Software && Math.abs(Screen.devicePixelRatio - Math.round(Screen.devicePixelRatio)) > 0.01
    // how smooth it is on this PC, for the report (screenwatch.go): what draws
    // the window, and every time this timer came late
    readonly property string drawnBy: GraphicsInfo.api === GraphicsInfo.Software ? "software" : GraphicsInfo.api === GraphicsInfo.Direct3D11 ? "d3d11" : GraphicsInfo.api === GraphicsInfo.Direct3D12 ? "d3d12" : "other"
    Timer {
        property double last: 0
        property string told: ""
        interval: 250; repeat: true; running: hub.visible && hub.nativeGuest
        onRunningChanged: last = 0
        onTriggered: {
            const now = Date.now(), late = last ? now - last - interval : 0, view = Math.round(hub.width) + "x" + Math.round(hub.height) + " at " + Screen.devicePixelRatio.toFixed(2)
            last = now
            if (late >= 120 || told !== view) try { vyView.guest(JSON.stringify({ op: "ui", draw: drawnBy, window: view, stall: Math.round(late) })) } catch (e) {}
            told = view
        }
    }
    // numbers that roll to the new value: the ping changes all the time in a game
    readonly property bool rolling: ambient
    function loadMotion(code) {
        if (!nativeGuest) return
        try { lessMotion = JSON.parse(vyView.guest(JSON.stringify({ op: "motion", code: code || "" }))).less === true } catch (e) {}
    }
    // 14.0: later, once nativeGuest knows the new view too: before, the choice
    // was read too early after a start and "Меньше" was forgotten
    onVyViewChanged: Qt.callLater(loadMotion, "")
    // a page or a role appears: fade in and rise a little
    function enter() { if (motion) pageIn.restart() }
    // the session went live, or control changed hands: a short glow on the hero
    function flash() { if (motion) hero.flash() }
    readonly property bool busy: owning ? ["connecting", "starting", "resuming"].indexOf(ow.phase) >= 0
        : guesting && ["connecting", "waiting", "resuming"].indexOf(gs.phase) >= 0
    readonly property bool calling: owning ? ["opening", "waiting", "invite"].indexOf(ow.phase) >= 0 : guesting && gs.phase === "reply"
    readonly property bool liveNow: (owning && ow.phase === "live") || (guesting && gs.phase === "playing")
    readonly property bool armedNow: liveNow && (owning ? !!ow.armed : !!gs.armed)
    onLiveNowChanged: if (liveNow) { hist = { ping: [], fps: [], rate: [], loss: [] }; flash(); if (!liveSince) liveSince = Date.now() }
    // 14.0: how long the game has been going; a short break in the line does not start it anew
    property double liveSince: 0
    property int liveSec: 0
    onSessionUpChanged: if (!sessionUp) { liveSince = 0; liveSec = 0 }
    Timer { interval: 1000; repeat: true; triggeredOnStart: true; running: hub.liveSince > 0 && hub.visible; onTriggered: hub.liveSec = Math.round((Date.now() - hub.liveSince) / 1000) }
    readonly property string liveTime: { const p = n => String(n).padStart(2, "0"), h = Math.floor(liveSec / 3600); return (h ? h + ":" + p(Math.floor(liveSec / 60) % 60) : String(Math.floor(liveSec / 60))) + ":" + p(liveSec % 60) }
    // the colour of the state: it lights the stage, the ring and the line (Hero.qml)
    readonly property bool trouble: { const v = owning ? ow.verdict : gs.verdict; return liveNow && !!v && verdictSide(v) !== "fine" }
    readonly property color stateTone: !sessionUp ? "transparent" : trouble ? warnInk : liveNow ? mint : violet
    onArmedNowChanged: if (armedNow) flash()
    // 11.2: a colour for a number where less is better: up to good is "good",
    // up to warn is "warn", above that "bad" (negate both for more-is-better)
    function grade(x, good, warn) {
        if (typeof x !== "number" || !isFinite(x) || x === 0) return ""
        return x <= good ? "good" : x <= warn ? "warn" : "bad"
    }
    // 13.3: the verdict (nethealth.go): green while all is well, amber when it
    // names what is in the way; dark: over the video, whatever the theme
    function verdictColor(v, dark) {
        if (v === "Сеть и оба ПК справляются.") return dark ? "#a6f6cf" : hub.mintInk
        return dark ? "#f2bd63" : hub.warnInk
    }
    // 13.4: whose trouble a verdict names, seen from this PC (summary.go verdictSide)
    function verdictSide(v) {
        if (!v || v === "Сеть и оба ПК справляются." || v === "Сеть теряет пакеты, но кадры восстанавливаются.") return "fine"
        if (/^Мешает ПК друга|^Рвётся у друга|от владельца приходит мало кадров/.test(v)) return "there"
        if (/^Мешает этот ПК|^Рвётся у вас|^Veyra на этом ПК/.test(v)) return "here"
        return "net"
    }
    // 16.2: a PC and its router (homelink.go): the usual answer, the slowest of
    // the last five seconds, and by what
    function homeText(h) {
        if (!h) return "—"
        return (h.via === "wifi" ? "Wi-Fi" : tr("кабель")) + " · " + (h.lost ? tr("потеряно ") + h.lost : Math.max(1, Math.round(h.ms)) + tr(" мс, до ") + Math.max(1, Math.round(h.peak)))
    }
    function homeGrade(h) { return !h ? "" : h.lost || h.peak >= Math.max(30, 4 * h.ms) ? "bad" : h.peak >= 15 ? "warn" : "good" }
    // a number for the screens: "—" when it is not known, never 0
    function num(x, unit, digits) {
        if (typeof x !== "number" || !isFinite(x)) return "—"
        return (digits ? x.toFixed(digits) : Math.round(x)) + (unit ? tr(unit) : "")
    }
    function ver(v) { return (v || "").replace(/^v/, "") || "—" }
    function mb(n) { const x = (n || 0) / 1048576; return (en ? x.toFixed(x < 20 ? 1 : 0) : x.toFixed(x < 20 ? 1 : 0).replace(".", ",")) + tr(" МБ") }
    readonly property string routeName: {
        if (!sessionUp) return "—"
        const st = owning ? ow : gs
        const p = st.diag && st.diag.path || st.path
        // 11.0: the selected ICE pair (icePath) when known, else the chosen route
        if (p) return p === "turn" ? "TURN" : p === "lan" ? "LAN" : p === "tailscale" ? "Tailscale" : "P2P"
        if (st.relay || st.route === "turn") return "TURN"
        if (st.route === "tailscale") return "Tailscale"
        return st.route === "lan" ? tr("Локальная сеть") : "P2P"
    }
    // 15.0: the menu is a dock at the bottom; the pages scroll behind it
    readonly property int dockH: watching ? 0 : 104
    // 10.0: the native guest (no WebView2) when VeyraLink offers it
    property bool guesting: false
    // 10.2: the native owner (owner.go), stage 2 without WebView2
    property bool owning: false
    onOwningChanged: { scroll.contentY = 0; enter(); if (owning) section = "play" }
    property var ow: ({ phase: "idle" })
    property string ownRoute: "auto"
    property int ownHeight: 1080
    property int ownRate: 20
    property string ownSource: "frame"
    // 10.5: frame rate and automatic quality; during the stream every pick goes
    // straight to the running encoder (owner-set, video9.go liveState).
    property int ownFps: 60
    property bool ownAuto: true
    // 11.4: no presets. ownProfile now only says how long the guest waits for
    // a lost packet (rtpguest.go lossWait): latency, balanced or weak.
    property string ownProfile: "balanced"
    // 11.9: auto (H.265 when the friend and this GPU can), h264 or hevc
    property string ownCodec: "auto"
    function lossMode() { return ["latency", "balanced", "weak"].indexOf(ownProfile) >= 0 ? ownProfile : "balanced" }
    function lossName(v) { return v === "latency" ? tr("Быстрее") : v === "weak" ? tr("Плавнее") : v ? tr("Авто") : "—" }
    function ownSet() {
        ownCall({ op: "owner-set", height: ownHeight, fps: ownFps, rate: ownRate, source: ownSource, auto: ownAuto })
    }
    // 10.7.1: "Кадр Veyra" is the virtual camera of Veyra: turn it on, so the
    // picture does not depend on the window (no 10 FPS from a window in the background)
    function frameCam() {
        try {
            if (typeof veyra === "undefined" || !veyra || veyra.virtualCameraEnabled === true) return
            if (typeof veyra.setVirtualCameraEnabled === "function") veyra.setVirtualCameraEnabled(true)
            else veyra.virtualCameraEnabled = true
        } catch (e) {}
    }
    // 14.1: Veyra's own «60→30» (DedupModeRow.qml) drops every second frame. Right
    // for a console game of 30 frames, half the picture for the friend otherwise.
    readonly property bool halfRate: {
        try { return typeof veyra !== "undefined" && !!veyra && (Number(veyra.contentRate) === 5 || Number(veyra.contentRate) === 6) } catch (e) { return false }
    }
    property bool halfRateKeep: false // "the game has 30 frames": not again until Veyra restarts
    function fullRate() { try { veyra.contentRate = 0 } catch (e) {} }
    // 11.0 Zero Copy: a Veyra with the Together stream encodes the frame itself;
    // the camera is turned on only when the owner side asks for it (ow.camera).
    property int engineStream: -1
    function hasEngineStream() {
        if (engineStream < 0) {
            try { engineStream = JSON.parse(vyView.guest(JSON.stringify({ op: "engine-stream" }))).ready ? 1 : 0 } catch (e) { engineStream = 0 }
        }
        return engineStream === 1
    }
    function ownCall(cmd) {
        if (!nativeGuest) return
        if (["owner-start", "owner-set", "owner-friend"].indexOf(cmd.op) >= 0) {
            cmd.profile = lossMode()
            cmd.codec = ownCodec
            if (cmd.source === "frame" && !hasEngineStream()) frameCam()
        }
        try { const v = news("ow", vyView.guest(JSON.stringify(cmd))); if (v) ow = v } catch (e) {}
    }
    property bool camAsked: false
    onOwChanged: {
        // once per request: a camera the user turns off later stays off
        if (ow.camera === true && !camAsked) { camAsked = true; frameCam() }
        else if (ow.camera !== true) camAsked = false
        syncOwn()
    }
    function syncOwn() {
        if (ow.phase === "idle" && ow.height) { ownHeight = ow.height; ownRate = ow.bitrate || ownRate; ownFps = ow.fps || 60; ownSource = ow.source || ownSource; ownAuto = ow.auto !== false; ownProfile = ow.profile || ownProfile; ownCodec = ow.codec || ownCodec } else if (ow.profile) ownProfile = ow.profile
    }
    readonly property bool ownLive: ["opening", "waiting", "invite", "connecting", "check", "starting", "live", "resuming"].indexOf(ow.phase) >= 0
    Timer {
        interval: !hub.ownLive ? 1000 : hub.visible ? 300 : 500
        // 14.2: a game in Veyra's own full screen hides this page, but a friend may ask for the gamepad (HandToast.qml)
        running: hub.owning && (hub.visible || hub.ownLive)
        repeat: true
        triggeredOnStart: true
        onTriggered: hub.ownCall({ op: "owner-state" })
    }
    onGuestingChanged: { scroll.contentY = 0; enter(); if (guesting) { section = "play"; guestCall({ op: "pads" }) } }
    readonly property bool nativeGuest: !!vyView && typeof vyView.guest === "function"
    property var gs: ({ phase: "idle", pads: [], slot: -1, volume: 100 })
    property string guestRoute: "auto"
    // 10.4: the guest's video inside the Veyra window (embed.go): VTPlay is a
    // child window placed over stage.area; "Подробности" hides it.
    property bool details: false
    property bool barHidden: false // 11.0: the guest hid the bar under the video
    readonly property bool watchable: guesting && gs.embed !== false && !!gs.video && guestLive
    readonly property bool watching: watchable && !details
    onWatchingChanged: { if (watching && compact) barHidden = true; Qt.callLater(sendView) }
    Shortcut { sequence: "F3"; enabled: hub.visible && hub.watching; onActivated: hub.gameHud = !hub.gameHud }
    GameHud { }
    GameMenu { }
    HandToast { }
    function askPad(dir) { guestCall({ op: "ask", dir: dir }) } // 14.2: control, cancel or back (ask.go)
    onWatchableChanged: if (!watchable) details = false
    onVisibleChanged: Qt.callLater(sendView)
    function sendView() {
        if (!nativeGuest) return
        const show = watching && visible && stage.area.width > 16
        let r = { x: 0, y: 0, w: 0, h: 0, show: show }
        if (show) {
            const p = stage.area.mapToItem(null, 0, 0), d = Screen.devicePixelRatio
            r = { x: Math.round(p.x * d), y: Math.round(p.y * d), w: Math.round(stage.area.width * d), h: Math.round(stage.area.height * d), show: true }
        }
        guestCall({ op: "view", view: r })
    }
    Timer { interval: 600; repeat: true; running: hub.watchable; onTriggered: hub.sendView() }
    // 10.2: English for the Qt screens (the panel's language, view.json)
    readonly property bool en: !!vyView && vyView.lang === "en"
    function tr(s) { return !en ? s : Words.en[s] !== undefined ? Words.en[s] : s }
    // Messages from VeyraLink: whole texts, then the few with a room code or a number.
    function trGo(s) {
        if (!en || !s) return s
        if (Words.en[s] !== undefined) return Words.en[s]
        let m
        if ((m = /^Восстанавливаем сеанс (\d+)…$/.exec(s))) return "Restoring session " + m[1] + "…"
        if ((m = /^Ждём второй ПК в комнате (\d+)…$/.exec(s))) return "Waiting for the other PC in room " + m[1] + "…"
        if ((m = /^Связь восстановлена через ([\d.]+) с$/.exec(s))) return "Connection restored in " + m[1] + " s"
        // 10.7: friends (friends.go, owner.go, guest.go)
        if ((m = /^Позвали «(.*)»\./.exec(s))) return "You called " + m[1] + ". If Veyra Together is open on their PC, a “Connect” button is already there: no need to message them."
        if ((m = /^Идёт показ · друг «(.*)»\./.exec(s))) return "Sharing with " + m[1] + ". Hand over control when you are ready."
        if ((m = /^Друг «(.*)» так и не подключился\./.exec(s))) return m[1] + " did not connect. Press “Call” again when they are ready."
        if ((m = /^Это «(.*)»: ключ друга совпал\. (Начинаем|Ждём) показ\.$/.exec(s))) return "It is " + m[1] + ": the friend key matches. " + (m[2] === "Ждём" ? "Waiting for the picture." : "Starting the picture.")
        if ((m = /^Подключаемся к другу «(.*)»…$/.exec(s))) return "Connecting to " + m[1] + "…"
        if ((m = /^Ждём «(.*)»: у него в Veyra Together/.exec(s))) return "Waiting for " + m[1] + ": their Veyra Together shows that you want to play. As soon as they press “Call”, the picture opens…"
        if ((m = /^«(.*)» так и не открыл показ\./.exec(s))) return m[1] + " did not start sharing. Ask them to press “Call” and connect again."
        if ((m = /^«(.*)» теперь в друзьях\.$/.exec(s))) return m[1] + " is now your friend."
        if ((m = /^«(.*)» заблокирован\. Снимите блокировку в списке друзей\.$/.exec(s))) return m[1] + " is blocked. Unblock them in the friends list."
        if ((m = /^«(.*)» не принял дружбу\.$/.exec(s))) return m[1] + " declined the friend request."
        // 11.3: calls and friend codes (friendcall.go), the source size (video9.go)
        if ((m = /^«(.*)» не принял запрос в друзья\.$/.exec(s))) return m[1] + " declined the friend request."
        if ((m = /^Запрос отправлен на код (.*)\. Ждём/.exec(s))) return "Request sent to code " + m[1] + ". Waiting for your friend to press “Accept”."
        if ((m = /^Veyra отдаёт картинку (\d+×\d+) — меньше выбранных (\d+)p/.exec(s))) return "Veyra gives a " + m[1] + " picture, smaller than the chosen " + m[2] + "p, so your friend sees it stretched. Maximize the Veyra window and choose 1080p stream quality in Veyra."
        if ((m = /^Видеокарта NVIDIA пока не отвечает, видео сжимает (.*): картинка проще\./.exec(s))) return "The NVIDIA card does not answer yet, " + m[1].replace("процессор", "the processor") + " encodes the video: the picture is simpler. The program moves to the card as soon as it answers."
        if ((m = /^Не удалось сохранить отчёт: (.*)$/.exec(s))) return "Could not save the report: " + m[1]
        if ((m = /^Не удалось сохранить друга: (.*)$/.exec(s))) return "Could not save the friend: " + m[1]
        if ((m = /^(.*) Переподключаемся автоматически…$/.exec(s))) return trGo(m[1]) + " Reconnecting automatically…"
        if ((m = /^(.*) Ждём друга в той же комнате…$/.exec(s))) return trGo(m[1]) + " Waiting for your friend in the same room…"
        if ((m = /^Захват видео остановлен \((.*)\)\. Попробуйте другой источник или размер\.$/.exec(s))) return "Video capture stopped (" + m[1] + "). Try another source or size."
        if ((m = /^Ошибка запуска кодировщика (.*)$/.exec(s))) return "Could not start the encoder " + m[1]
        if ((m = /^Серверы встреч не ответили · попытка (\d) из 3…$/.exec(s))) return "The meeting servers did not answer · try " + m[1] + " of 3…"
        if ((m = /^Нет связи ни с одним сервером встреч: (.*)\. Проверьте интернет, VPN (?:и|или) прокси( и нажмите ещё раз)?\.$/.exec(s))) {
            const why = { "сервер отклонил регистрацию комнаты": "the server refused the room", "сервер не ответил за 10 секунд": "no answer in 10 seconds", "ошибка защищённого соединения (TLS): антивирус, прокси или провайдер подменяет сертификат": "secure connection (TLS) failed: an antivirus, proxy or provider replaces the certificate", "сервер отказал в подключении": "the server refused the connection", "соединение сброшено: сервер или провайдер блокирует его": "the connection was reset: the server or the provider blocks it", "прокси Windows не пропустил соединение": "the Windows proxy blocked the connection" }
            const h = /^сервер ответил ошибкой HTTP (\d+)(.*)$/.exec(m[1])
            const r = h ? "the server answered HTTP " + h[1] + h[2] : why[m[1]] || (/^не найден адрес (.*) \(DNS\)$/.test(m[1]) ? "address not found (DNS)" : m[1].replace(/^нет связи с сервером/, "no connection to the server"))
            return "No meeting server answers: " + r + ". Check the Internet, VPN and proxy" + (m[2] ? " and press again." : ".")
        }
        return s
    }
    property bool gpuPlayback: true
    property bool compact: false
    property bool gameHud: false
    // 16.3: the answers come several times a second, and most of them say what
    // the last one said. Every new object makes all the screens think again, so
    // the same words are passed over.
    property var said: ({})
    function news(what, text) {
        if (said[what] === text) return null
        const v = JSON.parse(text)
        said[what] = text
        return v
    }
    function studioAction(cmd) {
        if (!nativeGuest) return ({})
        try { return JSON.parse(vyView.guest(JSON.stringify(cmd))) || ({}) } catch(e) { return ({}) }
    }
    function guestCall(cmd) {
        if (cmd.op === "start" || cmd.op === "friend-join") cmd.gpu = gpuPlayback
        if (!nativeGuest) return
        try { const v = news("gs", vyView.guest(JSON.stringify(cmd))); if (v) gs = v } catch (e) {}
    }
    // 10.7: friends (friends.go): added once during a session, then one button, no code
    property var fr: ({ me: "", list: [], live: false })
    property bool frLoaded: false // 11.2: the list was read once (FriendsList animates later arrivals)
    function frCall(cmd) {
        if (!nativeGuest) return
        try { const v = news("fr", vyView.guest(JSON.stringify(cmd))); if (v) fr = v; frLoaded = true } catch (e) {}
    }
    // 11.3: copy a short text (the friend code)
    TextEdit { id: clipShell; visible: false }
    function copyText(t) { clipShell.text = t; clipShell.selectAll(); clipShell.copy(); clipShell.text = "" }
    // 11.3: a new call or friend request flashes the taskbar button
    property int frAlertSeen: -1
    Timer { id: pendingNotice; interval: 8000 }
    Rectangle {
        visible: pendingNotice.running && !hub.sessionUp && hub.section !== "friends"
        z: 15; width: Math.min(hub.width - 30, 365); height: 66; radius: 18
        anchors { right: parent.right; top: parent.top; margins: 18 }
        color: hub.sheet
        Btn { anchors.centerIn: parent; live: true; text: hub.en ? "New invitation · Open friends" : "Новое приглашение · К друзьям"; onClicked: { pendingNotice.stop(); hub.go("friends") } }
    }
    onFrChanged: {
        const a = fr.alert || 0
        if (frAlertSeen >= 0 && a > frAlertSeen && Window.window && !sessionUp) { Window.window.alert(0); pendingNotice.restart() }
        frAlertSeen = a
    }
    // 13.4: the live numbers of the session, the same four for both sides, and
    // their last minute for the graph (LiveChart.qml)
    readonly property var nowPing: !liveNow ? undefined : (owning ? ow.rtt : gs.rtt) || undefined
    readonly property var nowFps: !liveNow ? undefined : owning ? (ow.guestView ? ow.guestView.shown : ow.sentFps) : gs.view ? gs.view.shown : gs.frames ? gs.fps : undefined
    readonly property var nowRate: !liveNow ? undefined : owning ? ow.rate : gs.frames ? gs.rate : undefined
    readonly property var nowLoss: !liveNow ? undefined : owning ? (ow.guestNet ? ow.guestNet.loss : ow.loss) : gs.net ? gs.net.loss : undefined
    property var hist: ({ ping: [], fps: [], rate: [], loss: [] })
    function histAdd() {
        const add = (a, v) => typeof v === "number" ? a.concat([v]).slice(-60) : a
        hist = { ping: add(hist.ping, nowPing), fps: add(hist.fps, nowFps), rate: add(hist.rate, nowRate), loss: add(hist.loss, nowLoss) }
    }
    Timer { interval: 1000; repeat: true; triggeredOnStart: true; running: hub.liveNow && hub.visible; onTriggered: hub.histAdd() }
    // 13.4: the check before a game (precheck.go)
    property var chk: ({ running: false, role: "", items: [] })
    function chkCall(cmd) {
        if (!nativeGuest) return
        try { chk = JSON.parse(vyView.guest(JSON.stringify(cmd))) } catch (e) {}
    }
    function check(role) {
        let src = 0
        try { src = veyra.running ? 2 : veyra.hasSource ? 1 : 0 } catch (e) {}
        chkCall({ op: "check-start", role: role, route: role === "owner" ? ownRoute : guestRoute, source: src, gpu: gpuPlayback })
    }
    property bool checkAsked: false // 15.0: the start page shows the check once it was asked for (CheckPill.qml)
    Timer { interval: 250; repeat: true; running: hub.visible && hub.chk.running; onTriggered: hub.chkCall({ op: "check-state" }) }
    // 13.4: «Отчёт о проблеме» (report.go)
    property var rep: ({ busy: false, file: "", error: "" })
    function repCall(op) {
        if (!nativeGuest) return
        try { rep = JSON.parse(vyView.guest(JSON.stringify({ op: op }))) } catch (e) {}
    }
    Timer { interval: 300; repeat: true; running: hub.visible && hub.rep.busy; onTriggered: hub.repCall("report-state") }
    // 13.4: the summary after a game (summary.go), until it is closed or the next one starts
    property double summarySeen: 0
    readonly property var summary: {
        const a = owning && ow.phase === "ended" ? ow.summary : null, b = gs.phase === "ended" ? gs.summary : null
        const s = a && b ? (a.id > b.id ? a : b) : a || b || (ow.phase === "ended" ? ow.summary : null)
        return s && !sessionUp && s.id > summarySeen ? s : null
    }
    readonly property bool sessionUp: (guesting && guestLive) || (owning && ownLive)
    readonly property string partner: owning ? (ow.friend || "") : (gs.friend || "")
    Timer {
        interval: hub.sessionUp ? 700 : 3000; repeat: true; triggeredOnStart: true
        running: hub.visible && hub.nativeGuest
        onTriggered: {
            hub.frCall({ op: "friends", lang: hub.en ? "en" : "ru" }) // 11.7: lang for the Windows notifications
            hub.bellGo()
        }
    }
    // 14.2: calls while Veyra is closed: the icon near the clock (bell.go)
    property var bell: ({ can: false, mode: "", auto: false, up: false, error: "" })
    function bellCall(cmd) {
        if (!nativeGuest) return
        try { const v = news("bell", vyView.guest(JSON.stringify(cmd))); if (v) bell = v } catch (e) {}
    }
    Timer {
        interval: 1500; repeat: true; triggeredOnStart: true
        running: hub.visible && hub.nativeGuest && (hub.section === "settings" || hub.section === "friends")
        onTriggered: hub.bellCall({ op: "bell" })
    }
    // Veyra was opened by a click on its notification: go on from there
    function bellGo() {
        if (!nativeGuest || sessionUp || !frLoaded) return
        let e = null
        try { e = JSON.parse(vyView.guest(JSON.stringify({ op: "bell-go" }))) } catch (x) {}
        if (!e || !e.kind) return
        const f = (fr.list || []).find(x => x.id === e.id && !x.blocked)
        if (e.kind === "host" && f) friendJoin(f.id)
        else go("friends")
    }
    // 14.1: who has Together open now (pairs.go): "here", "play" or nothing;
    // 14.2: "bell": Veyra is closed there, but a call is heard
    function friendHere(f) { return f && !f.blocked && fr.here ? fr.here[f.id] || "" : "" }
    function friendDot(f) { const h = friendHere(f); return !h ? "transparent" : h === "play" ? "#ffb21a" : h === "bell" ? "#c9c5d2" : "#2fd57e" }
    // 11.0: "играли вчера · сеансов: 5" under a friend's name
    function friendSeen(f) {
        const h = friendHere(f)
        if (h) return h === "play" ? tr("сейчас играет") : h === "bell" ? tr("услышит звонок") : tr("в сети")
        if (!f.last) return tr("ещё не играли")
        const days = Math.floor((Date.now() / 1000 - f.last) / 86400)
        const when = days <= 0 ? tr("сегодня") : days === 1 ? tr("вчера") : days < 60 ? days + tr(" дн. назад") : tr("давно")
        return tr("играли ") + when + (f.count > 1 ? " · " + tr("сеансов: ") + f.count : "")
    }
    function friendShow(id) {
        startOwner()
        ownCall({ op: "owner-friend", code: id, route: ownRoute, height: ownHeight, fps: ownFps, rate: ownRate, source: ownSource, auto: ownAuto })
    }
    function friendJoin(id) {
        startGuest()
        guestCall({ op: "friend-join", code: id, route: guestRoute })
    }
    // [pad-art] 10.6: the gamepad check, generated by studio/pads/build_pads.js
    // 11.10: ps3 has no drawing of its own: the flat view (PadView) uses the DualShock 4 one
    readonly property var padArt: ({"series":{"name":"Xbox Series","icon":"cc-xbox-series-x","w":960,"h":597,"parts":{"a":[699,286,75,71],"b":[766,219,77,72],"x":[631,225,77,73],"y":[698,158,83,74],"lb":[118,35,361,81],"rb":[481,35,360,81],"lt":[136,0,111,84],"rt":[706,0,109,74],"view":[380,239,52,48],"menu":[527,239,52,48],"up":[274,349,149,51],"down":[274,426,149,51],"left":[274,349,60,128],"right":[363,349,60,128]},"caps":{"ls":[162,220,116,115],"rs":[552,364,118,112]},"iconRatio":1},"one":{"name":"Xbox One","icon":"cc-xbox-one","w":960,"h":595,"parts":{"a":[710,330,77,71],"b":[787,263,77,71],"x":[640,271,80,72],"y":[718,205,79,73],"lb":[98,73,382,92],"rb":[482,73,381,92],"lt":[114,0,134,121],"rt":[713,0,134,120],"view":[376,284,52,48],"menu":[530,284,52,48],"up":[267,386,152,50],"down":[267,460,152,50],"left":[267,386,61,124],"right":[358,386,61,124]},"caps":{"ls":[156,260,117,117],"rs":[552,407,121,115]},"iconRatio":1},"x360":{"name":"Xbox 360","icon":"cc-xbox-360","w":960,"h":594,"parts":{"a":[731,328,81,67],"b":[815,257,77,73],"x":[657,263,79,71],"y":[739,194,82,75],"lb":[85,81,195,89],"rb":[699,79,179,89],"lt":[171,0,90,93],"rt":[718,0,90,94],"view":[331,263,73,61],"menu":[558,264,75,60],"up":[243,372,181,59],"down":[243,461,181,59],"left":[243,372,72,148],"right":[352,372,72,148]},"caps":{"ls":[118,272,133,117],"rs":[553,419,133,114]},"iconRatio":1},"ps5":{"name":"DualSense","icon":"cc-ps5","w":960,"h":534,"parts":{"a":[751,310,72,60],"b":[826,246,71,66],"x":[681,250,72,63],"y":[755,186,72,68],"lb":[97,53,148,86],"rb":[715,53,148,87],"lt":[109,0,137,103],"rt":[715,0,136,100],"view":[229,148,36,64],"menu":[697,147,35,65],"up":[140,207,61,70],"down":[140,286,62,67],"left":[85,253,75,57],"right":[182,253,74,57]},"caps":{"ls":[263,364,120,102],"rs":[578,365,120,101]},"iconRatio":1},"ps4":{"name":"DualShock 4","icon":"cc-ps4","w":960,"h":513,"parts":{"a":[734,289,70,63],"b":[802,230,71,63],"x":[666,229,70,64],"y":[734,170,70,63],"lb":[127,46,131,66],"rb":[702,46,131,66],"lt":[140,0,112,64],"rt":[708,0,113,64],"view":[265,131,51,74],"menu":[636,131,68,74],"up":[160,174,61,80],"down":[160,266,61,85],"left":[92,233,91,58],"right":[199,233,92,58]},"caps":{"ls":[275,341,113,101],"rs":[572,341,112,101]},"iconRatio":1},"ps3":{"name":"DualShock 3","icon":"cc-ps3","w":960,"h":513,"parts":{"a":[734,289,70,63],"b":[802,230,71,63],"x":[666,229,70,64],"y":[734,170,70,63],"lb":[127,46,131,66],"rb":[702,46,131,66],"lt":[140,0,112,64],"rt":[708,0,113,64],"view":[265,131,51,74],"menu":[636,131,68,74],"up":[160,174,61,80],"down":[160,266,61,85],"left":[92,233,91,58],"right":[199,233,92,58]},"caps":{"ls":[275,341,113,101],"rs":[572,341,112,101]},"iconRatio":1},"switch":{"name":"Switch Pro","icon":"cc-switch-pro","w":960,"h":698,"parts":{"a":[695,251,73,74],"b":[771,186,73,74],"x":[621,186,73,74],"y":[695,120,73,74],"lb":[106,20,373,83],"rb":[481,20,372,83],"lt":[132,0,347,66],"rt":[481,0,346,66],"view":[338,126,49,49],"menu":[574,127,47,47],"up":[259,281,149,60],"down":[259,371,149,60],"left":[259,281,60,150],"right":[348,281,60,150]},"caps":{"ls":[158,164,116,117],"rs":[545,295,120,122]},"iconRatio":1}})
    // [/pad-art]
    // local gamepads (pad-view) and what reached the owner (owner-pad), ~30 times a second
    property var padLocal: ({ focus: true, pads: [] })
    property var padRemote: ({ ageMs: -1 })
    property string padModel: "auto"
    property bool checking: false // 11.0: kept for the harness: opens "pad"
    onCheckingChanged: if (checking) section = "pad"
    property bool ownPadShow: false
    readonly property var localPad: {
        const pads = padLocal.pads || []
        for (let i = 0; i < pads.length; i++) if (gs.slot < 0 || pads[i].slot === gs.slot) return pads[i]
        return null
    }
    // SDL_GamepadType (pads.go): 2 Xbox 360, 3 Xbox One/Series, 4 PS3, 5 PS4, 6 PS5, 7+ Switch
    function autoModel(p) {
        if (!p) return "series"
        if (p.kind === 2) return "x360"
        if (p.kind === 3) return p.vid === 0x045e && [0x02d1, 0x02dd, 0x02e3, 0x02ea, 0x0b00, 0x0b05, 0x0b20, 0x0b22].indexOf(p.pid) >= 0 ? "one" : "series"
        if (p.kind === 4) return "ps3" // 11.10: drawn as a DualShock 4 (PadView)
        if (p.kind === 5) return "ps4"
        if (p.kind === 6) return "ps5"
        if (p.kind >= 7 && p.kind <= 10) return "switch"
        return "series"
    }
    function padNames(model) {
        const tail = ["↑", "↓", "←", "→"]
        if (model === "ps5" || model === "ps4" || model === "ps3") return ["✕", "○", "□", "△", "L1", "R1", "L2", "R2", model === "ps5" ? "Create" : model === "ps3" ? "Select" : "Share", model === "ps3" ? "Start" : "Options", "L3", "R3"].concat(tail)
        if (model === "switch") return ["B", "A", "Y", "X", "L", "R", "ZL", "ZR", "−", "+", "LS", "RS"].concat(tail)
        return ["A", "B", "X", "Y", "LB", "RB", "LT", "RT", model === "x360" ? "Back" : "View", model === "x360" ? "Start" : "Menu", "LS", "RS"].concat(tail)
    }
    function padRead(op) {
        if (!nativeGuest) return null
        try { return JSON.parse(vyView.guest(JSON.stringify({ op: op }))) } catch (e) { return null }
    }
    // 16.3: a gamepad at rest is looked at just as often, but the screen hears of
    // it twice a second: enough for "held too long" and for the drift
    property var padSaid: ({})
    function padLook(what, op) {
        if (!nativeGuest) return
        try {
            const text = vyView.guest(JSON.stringify({ op: op })), was = padSaid[what], now = Date.now()
            if (was && was.text === text && now - was.at < 500) return
            const v = JSON.parse(text)
            padSaid[what] = { text: text, at: now }
            if (v) hub[what] = v
        } catch (e) {}
    }
    readonly property bool padLocalOn: visible && !watching && ((section === "play" && guesting) || section === "pad")
    readonly property bool padRemoteOn: visible && owning && ownPadShow && ["live", "starting", "resuming"].indexOf(ow.phase) >= 0
    Timer {
        interval: hub.liveNow ? 66 : 33; repeat: true; triggeredOnStart: true
        running: hub.padLocalOn
        onTriggered: hub.padLook("padLocal", "pad-view")
    }
    Timer {
        interval: 66; repeat: true; triggeredOnStart: true
        running: hub.padRemoteOn
        onTriggered: hub.padLook("padRemote", "owner-pad")
    }
    Timer { interval: 1500; repeat: true; running: hub.visible && hub.section === "devices" && !hub.guesting; onTriggered: hub.guestCall({ op: "pads" }) }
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
    // the text on the accent
    readonly property color onAccent: 0.3 * accent.r + 0.59 * accent.g + 0.11 * accent.b > 0.5 ? "#07130d" : "#ffffff"
    readonly property color violet: "#7a4bff"
    readonly property color violetInk: light ? "#5a33e0" : "#bda9ff"
    readonly property color warnInk: light ? "#985800" : "#ffc24d"
    readonly property color badInk: light ? "#c8261f" : "#ff8a7a"
    // 16.0: a sheet of paper and one ink; the colour belongs to the wire
    readonly property color bg: light ? "#f1efe8" : "#15141a"
    readonly property color ink: light ? "#14131a" : "#f6f3ea"
    readonly property color sub: light ? "#45424e" : "#d2cfc8"
    readonly property color dim: light ? "#6a6673" : "#a09da6"
    readonly property color line: light ? "#3314131a" : "#40f6f3ea"
    readonly property color mint: accent
    // the outline of what can be pressed or plugged, the outline of the wire
    readonly property color edge: ink
    readonly property color wireEdge: light ? "#14131a" : "#08070b"
    readonly property color well: light ? "#0f14131a" : "#3d000000"
    readonly property color paper: light ? "#fbfaf6" : "#1d1c24"
    readonly property color raised: light ? "#1214131a" : "#1af6f3ea"
    readonly property color lift: light ? "#2214131a" : "#2ef6f3ea"
    readonly property color hair: light ? "#2414131a" : "#29f6f3ea"
    readonly property color sheet: light ? "#fbfaf6" : "#24222c"
    // 15.0: two fonts of our own (fonts/, OFL), the same on every PC: Onest for
    // the text, Unbounded for names, titles and numbers. Segoe until they load.
    FontLoader { id: onest; source: "fonts/Onest-Regular.ttf" }
    FontLoader { source: "fonts/Onest-Medium.ttf" }
    FontLoader { source: "fonts/Onest-SemiBold.ttf" }
    FontLoader { source: "fonts/Onest-Bold.ttf" }
    FontLoader { id: unbounded; source: "fonts/Unbounded-SemiBold.ttf" }
    readonly property string face: onest.status === FontLoader.Ready ? "Onest" : "Segoe UI"
    readonly property string display: unbounded.status === FontLoader.Ready ? unbounded.name : "Segoe UI"
    // a person (Socket.qml): a colour and a kind of connector from the name
    readonly property var kins: [["#ffd9cc", "#ff5a36"], ["#fff0bf", "#ffb21a"], ["#efffc4", "#8fcf1f"], ["#d2ffe3", "#1fc07a"], ["#d0fff9", "#12b5bd"], ["#d8efff", "#2f8cff"], ["#dfe3ff", "#5a5cff"], ["#ecdcff", "#9a4dff"], ["#ffdcf1", "#f23fa5"], ["#ffdce0", "#f0385c"]]
    function kinOf(name) {
        if (!name) return { a: Qt.color("#e6deff"), b: violet, kind: 0 }
        let h = 7
        for (let i = 0; i < name.length; i++) h = (h * 33 + name.charCodeAt(i)) % 1000003
        const c = kins[h % kins.length]
        return { a: Qt.color(c[0]), b: Qt.color(c[1]), kind: Math.floor(h / 10) % 7 }
    }
    // the wire from you to the friend you look at or play with; amber and red say that something is wrong
    property bool visiting: false // the last time you were at that friend's console
    property string lookingAt: "" // the chosen friend of the start page (FriendStage.qml)
    readonly property bool wrong: sessionUp && !!(owning ? ow.error : gs.error)
    readonly property color wireA: wrong ? "#d8323c" : trouble ? "#ffd24a" : kinOf(fr.me || "").b
    readonly property color wireB: wrong ? "#ff5a4a" : trouble ? "#f08a12" : kinOf(sessionUp ? partner : lookingAt).b
    // accent as text: darker on the light theme to stay readable
    readonly property color mintInk: light ? Qt.hsla(Math.max(0, accent.hslHue), 0.72, accent.hslHue > 0.5 && accent.hslHue < 0.95 ? 0.42 : 0.27, 1) : accent
    function tone(c) { return light ? Qt.darker(c, 1.9) : c }
    readonly property bool slim: width < 860
    readonly property bool narrow: width < 640
    Paper { anchors.fill: parent }
    Flickable {
        id: scroll
        visible: !hub.watching // 16.3: the video covers all of it
        anchors.fill: parent
        contentWidth: width
        contentHeight: Math.max(height, body.y + body.implicitHeight + hub.dockH + 12)
        clip: true
        boundsBehavior: Flickable.StopAtBounds
        ScrollBar.vertical: ScrollBar {}
        TopLine { id: topLine; width: parent.width }
        ColumnLayout {
            id: body
            transform: Translate { id: bodyShift }
            ParallelAnimation {
                id: pageIn
                NumberAnimation { target: body; property: "opacity"; from: 0; to: 1; duration: 220; easing.type: Easing.OutCubic }
                NumberAnimation { target: bodyShift; property: "y"; from: 18; to: 0; duration: 340; easing.type: Easing.OutCubic }
            }
            readonly property bool scene: hub.section === "home" && grid.known || hub.section === "play" && hub.sessionUp
            // settings are read line by line: a narrower column
            width: Math.min(scroll.width - (hub.slim ? 36 : 80), scene ? (hub.sessionUp ? 1240 : 1480) : hub.menuAt === "settings" || hub.menuAt === "pad" ? 820 : 1040)
            x: Math.round((scroll.width - width) / 2)
            y: topLine.height + (scene ? 0 : hub.slim ? 6 : 18)
            spacing: 18
            LabelText {
                objectName: "sectionTitle"
                visible: !body.scene
                Layout.fillWidth: true; Layout.bottomMargin: 6
                wrapMode: Text.Wrap; maximumLineCount: 2
                text: hub.sectionTitle(); font.pixelSize: hub.narrow ? 28 : 40; font.family: hub.display; font.weight: Font.DemiBold; font.letterSpacing: -1.2; lineHeight: 1.05
            }
            SubTabs { visible: pages.length > 0; pages: hub.subPages; Layout.fillWidth: true; Layout.bottomMargin: 8 }
            // 11.3: a friend calls, or asks to be added by code
            CallBanner { Layout.fillWidth: true }
            UpdateBar { }
            SummaryCard { visible: !!hub.summary && (hub.section === "home" || hub.section === "play") }
            // what went wrong the last time, until the next try
            Note {
                objectName: "idleNote"
                readonly property var st: hub.owning ? hub.ow : hub.gs
                visible: hub.section === "play" && (hub.guesting || hub.owning) && !hub.sessionUp && !hub.summary && !!st.error
                Layout.fillWidth: true; Layout.preferredHeight: visible ? implicitHeight : 0
                kind: "bad"; title: hub.trGo(st.error || "")
            }
            Hero { id: hero; visible: hub.section === "play" && hub.sessionUp; tall: scroll.height - topLine.height - hub.dockH - 6 }
            LiveChart { objectName: "liveTiles"; visible: hub.section === "play" && hub.liveNow }
            // 15.0: the start is one scene: the friend and the wire to them; the
            // other ways in stand quietly under it, or large while there are no friends
            GridLayout {
                id: grid
                objectName: "chooseGrid"
                readonly property bool known: hub.nativeGuest && (hub.fr.list || []).some(f => !f.blocked)
                readonly property bool calm: known && hub.section === "home"
                visible: hub.section === "home" || (hub.section === "play" && !hub.guesting && !hub.owning)
                Layout.fillWidth: true
                columns: calm ? 1 : body.width < 760 ? 1 : 2
                columnSpacing: 36; rowSpacing: calm ? 16 : 14
                FriendStage { id: friendStage; objectName: "friendStage"; visible: parent.calm; tall: scroll.height - topLine.height - hub.dockH - 76 - (hub.summary || hub.up.latest ? 90 : 0) }
                Flow {
                    id: ways
                    visible: parent.calm
                    Layout.alignment: Qt.AlignHCenter
                    readonly property real natural: { let n = -8; for (let i = 0; i < children.length; i++) if (children[i].visible) n += children[i].width + 8; return n }
                    Layout.preferredWidth: Math.min(body.width, Math.ceil(natural) + 1)
                    spacing: 8
                    Btn { objectName: visible ? "chooseHost" : ""; glyph: "cast"; text: hub.tr("Позвать по коду"); onClicked: hub.startOwner() }
                    Btn { objectName: visible ? "chooseGuest" : ""; glyph: "keys"; text: hub.tr("У меня есть код"); onClicked: hub.startGuest() }
                    CheckPill { }
                }
                LooseWire { visible: !parent.calm; Layout.columnSpan: parent.columns; Layout.fillWidth: true; Layout.preferredHeight: hub.narrow ? 110 : 150; Layout.topMargin: hub.narrow ? 0 : -6; lively: hostWay.hovered || guestWay.hovered; z: -1 }
                RoleTile { id: hostWay; Layout.columnSpan: parent.columns; objectName: visible ? "chooseHost" : ""; visible: !parent.calm; host: true; text: hub.tr("Позвать по коду"); hint: hub.tr("Консоль у вас: друг увидит игру и сможет взять геймпад."); enabled: hub.nativeGuest; onClicked: hub.startOwner() }
                RoleTile { id: guestWay; Layout.columnSpan: parent.columns; objectName: visible ? "chooseGuest" : ""; visible: !parent.calm; host: false; text: hub.tr("У меня есть код"); hint: hub.tr("Консоль у друга: играйте на ней со своего ПК."); enabled: hub.nativeGuest; onClicked: hub.startGuest() }
                AddFriend { visible: hub.nativeGuest && !parent.known; Layout.preferredWidth: 1; Layout.alignment: Qt.AlignTop }
                CheckCard { brief: true; Layout.columnSpan: parent.known ? parent.columns : 1; visible: !parent.calm || hub.chk.running || hub.checkAsked; Layout.preferredWidth: 1; Layout.alignment: Qt.AlignTop; Layout.maximumWidth: parent.calm ? 620 : 10000 }
            }
            Later { on: hub.nativeGuest && hub.section === "friends"; sourceComponent: Component { FriendsPage { } } }
            Later { on: hub.section === "play" && hub.guesting; sourceComponent: Component { GuestPanel { } } }
            Later { on: hub.section === "play" && hub.owning; sourceComponent: Component { OwnerPanel { } } }
            Later { on: hub.section === "pad"; sourceComponent: Component { PadPage { } } }
            Later { on: hub.section === "devices"; sourceComponent: Component { DevicesPage { } } }
            Later { on: hub.section === "video"; sourceComponent: Component { VideoPage { } } }
            Later { on: hub.section === "net"; sourceComponent: Component { NetPage { } } }
            Later { on: hub.section === "diag"; sourceComponent: Component { DiagPage { } } }
            Later { on: hub.section === "settings"; sourceComponent: Component { TogetherScreens.SettingsPage { } } }
            Later { on: hub.section === "updates"; sourceComponent: Component { UpdatesPage { } } }
        }
    }
    MenuDock { id: side; visible: hub.dockH > 0; anchors { left: parent.left; right: parent.right; bottom: parent.bottom } }
    Stage { id: stage }
}
