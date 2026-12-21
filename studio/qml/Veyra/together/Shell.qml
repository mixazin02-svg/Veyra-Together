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

Rectangle {
    property var vyTogether: null
    property var vyView: null
    id: hub
    objectName: "togetherShell"
    property bool choosing: true
    onChoosingChanged: { scroll.contentY = 0; enter() }
    // 11.0: the side menu. "play" holds the role choice and the guest/owner
    // screens (choosing, guesting, owning); the others are pages of their own.
    property string section: "home"
    onSectionChanged: { scroll.contentY = 0; enter(); if (section === "devices") guestCall({ op: "pads" }) }
    readonly property var sections: [
        { k: "home", t: "Главная" }, { k: "play", t: "Совместная игра" }, { k: "friends", t: "Друзья" },
        { k: "devices", t: "Устройства" }, { k: "pad", t: "Проверка геймпада" }, { k: "video", t: "Видео и звук" },
        { k: "net", t: "Сеть" }, { k: "diag", t: "Диагностика" }, { k: "settings", t: "Настройки" }, { k: "updates", t: "Обновления" }
    ]
    function go(k) { section = k }
    function sectionTitle() { for (const x of sections) if (x.k === section) return tr(x.t); return "" }
    function sectionMark(k) {
        if (k === "play") return sessionUp
        if (k === "friends") return !!fr.incoming
        if (k === "updates") return !!up.latest || up.state.phase === "ready"
        return false
    }
    function startOwner() { choosing = false; guesting = false; owning = true; section = "play" }
    function startGuest() { choosing = false; owning = false; guesting = true; section = "play" }
    readonly property string versionText: "13.3.0 α"
    // 11.2: motion. Transitions stay short (0.1-0.3 s). Loops (pulses, the
    // radar, spinners, the swaying gamepad) run only while this screen is shown
    // and no video plays: VTPlay renders then, and its frames come first.
    // "Меньше анимаций" (view.json, assist.go viewMotion) turns all of it off.
    property bool lessMotion: false
    readonly property bool motion: !lessMotion
    readonly property bool ambient: motion && visible && !watching
    function loadMotion(code) {
        if (!nativeGuest) return
        try { lessMotion = JSON.parse(vyView.guest(JSON.stringify({ op: "motion", code: code || "" }))).less === true } catch (e) {}
    }
    onVyViewChanged: loadMotion("")
    // a page or a role appears: fade in and rise a little
    function enter() { if (motion) pageIn.restart() }
    // the session went live, or control changed hands: a short glow on the hero
    function flash() { if (motion) heroFlash.restart() }
    readonly property bool busy: owning ? ["connecting", "starting", "resuming"].indexOf(ow.phase) >= 0
        : guesting && ["connecting", "waiting", "resuming"].indexOf(gs.phase) >= 0
    readonly property bool calling: owning ? ["opening", "waiting", "invite"].indexOf(ow.phase) >= 0 : guesting && gs.phase === "reply"
    readonly property bool liveNow: (owning && ow.phase === "live") || (guesting && gs.phase === "playing")
    readonly property bool armedNow: liveNow && (owning ? !!ow.armed : !!gs.armed)
    onLiveNowChanged: if (liveNow) flash()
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
        return light && !dark ? "#9a6a00" : "#e8b64c"
    }
    // a number for the screens: "—" when it is not known, never 0
    function num(x, unit, digits) {
        if (typeof x !== "number" || !isFinite(x)) return "—"
        return (digits ? x.toFixed(digits) : Math.round(x)) + (unit ? tr(unit) : "")
    }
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
    // which hero card the page starts with
    readonly property string hero: section === "home" ? "home" : section === "devices" ? "devices"
        : section === "play" ? (guesting ? "guest" : owning ? "own" : "choose") : ""
    readonly property int sideW: watching ? 0 : width < 900 ? 64 : 236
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
        try { ow = JSON.parse(vyView.guest(JSON.stringify(cmd))) } catch (e) {}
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
        interval: hub.ownLive ? 300 : 1000
        running: hub.owning && hub.visible
        repeat: true
        triggeredOnStart: true
        onTriggered: hub.ownCall({ op: "owner-state" })
    }
    onGuestingChanged: { scroll.contentY = 0; enter(); if (guesting) { section = "play"; guestCall({ op: "pads" }) } }
    readonly property bool nativeGuest: !!vyView && typeof vyView.guest === "function"
    property var gs: ({ phase: "idle", pads: [], slot: -1, volume: 100 })
    property string guestRoute: "auto"
    // 10.4: the guest's video inside the Veyra window (embed.go): VTPlay is a
    // child window placed over videoArea; "Подробности" hides it.
    property bool details: false
    property bool barHidden: false // 11.0: the guest hid the bar under the video
    readonly property bool watchable: guesting && gs.embed !== false && !!gs.video && guestLive
    readonly property bool watching: watchable && !details
    onWatchingChanged: { if (watching && compact) barHidden = true; Qt.callLater(sendView) }
    Shortcut { sequence: "F3"; enabled: hub.visible && hub.watching; onActivated: hub.gameHud = !hub.gameHud }
    Window {
        id: overlay
        transientParent: hub.Window.window
        flags: Qt.Tool | Qt.FramelessWindowHint | Qt.WindowTransparentForInput | Qt.WindowDoesNotAcceptFocus
        color: "transparent"
        visible: hub.gameHud && hub.watching && hub.visible && !!transientParent && transientParent.active
        width: hudCol.implicitWidth + 26; height: hudCol.implicitHeight + 20
        x: transientParent ? transientParent.x + 22 : 0
        y: transientParent ? transientParent.y + 44 : 0
        Rectangle {
            anchors.fill: parent; radius: 11; color: "#d0111719"
            Column {
                id: hudCol; anchors.centerIn: parent; spacing: 4
                Text {
                    id: hudText; font.pixelSize: 13; color: "#a6f6cf"
                    lineHeight: 1.25
                    text: Math.round(hub.gs.fps || 0) + " FPS    " + (hub.gs.rate || 0).toFixed(1) + " Mbps    RTT " + (hub.gs.rtt || "–") + " ms    " + (hub.en ? "Input RTT " : "RTT ввода ") + (hub.gs.inputRtt || "–") + " ms"
                    // 13.0: what is really on screen: shown/replaced frames, decode, frame gap median / P95
                    + (hub.gs.view ? "\n" + (hub.en ? "Shown " : "Показано ") + Math.round(hub.gs.view.shown) + (hub.en ? "   replaced " : "   вытеснено ") + Math.round(hub.gs.view.dropped)
                        + (hub.en ? "   decode " : "   декод. ") + (hub.gs.view.decodeMs || 0).toFixed(1) + " ms"
                        + (hub.en ? "   frame gap " : "   интервал ") + (hub.gs.view.gap50 || 0).toFixed(1) + "/" + (hub.gs.view.gap95 || 0).toFixed(1) + " ms" : "")
                    // 13.3: packets lost, resent / rebuilt a second, frames lost (nethealth.go)
                    + (hub.gs.net ? "\n" + (hub.en ? "Packets lost " : "Потеряно ") + hub.gs.net.loss.toFixed(1) + (hub.en ? "%   resent " : "%   повтором ") + Math.round(hub.gs.net.resent)
                        + (hub.en ? "/s   FEC " : "/с   FEC ") + Math.round(hub.gs.net.rebuilt) + (hub.en ? "/s   frames lost " : "/с   кадров потеряно ") + hub.gs.net.broken : "")
                }
                Text {
                    objectName: "hudVerdict"; visible: !!hub.gs.verdict
                    width: Math.max(hudText.implicitWidth, 420); wrapMode: Text.Wrap
                    font.pixelSize: 13; color: hub.verdictColor(hub.gs.verdict, true); text: hub.trGo(hub.gs.verdict || "")
                }
            }
        }
    }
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
    readonly property var enWords: ({"Кодек": "Codec", "H.265 даёт картинку чётче при том же битрейте и убирает «квадраты» на 1080p. Нужны NVIDIA GTX 950 или новее у вас и Together 11.9 у друга, иначе идёт H.264. Кодек меняется со следующего запуска видео.": "H.265 gives a sharper picture at the same bitrate and removes the “squares” at 1080p. It needs an NVIDIA GTX 950 or newer here and Together 11.9 on the friend’s PC, otherwise H.264 is sent. The codec changes from the next start of the video.", " %. Это дрейф: увеличьте мёртвую зону или почистите стик.": " %. That is drift: raise the dead zone or clean the stick.", " · кадр ": " · frame ", " · обновление в один клик": " · one-click update", " Гц": " Hz", " Мбит/с": " Mbit/s", " зажата дольше 6 с. Если вы её не держите, она залипла.": " has been held for over 6 s. If you are not holding it, it is stuck.", " или ": " or ", " к/с · ": " fps · ", " мс": " ms", " с": " s", " стик в покое смещён на ": " stick rests off-centre by ", " установлена — перезапустите Veyra": " installed — restart Veyra", ", порт ": ", port ", ". Настройки и друзья сохранятся.": ". Settings and friends are kept.", "50 Мбит/с": "50 Mbit/s", "Metered не вернул адреса TURN. Проверьте ключ TURN в кабинете.": "Metered returned no TURN addresses. Check the TURN key in your dashboard.", "Metered не выдал настройки TURN. Проверьте имя приложения, ключ и доступ к сервису.": "Metered gave no TURN settings. Check the app name, the key and access to the service.", "Native RTP недоступен на этом ПК.": "Native RTP is not available on this PC.", "Native уже запущен в панели Together.": "Native is already running in the Together panel.", "Oberon": "Oberon", "Oberon на Xbox подключён и принимает ввод.": "Oberon on the Xbox is connected and takes input.", "TURN не выдал адрес ретранслятора. Проверьте настройки TURN.": "TURN gave no relay address. Check the TURN settings.", "USB или Bluetooth: Xbox, DualSense, Switch Pro и другие": "USB or Bluetooth: Xbox, DualSense, Switch Pro and others", "VeyraLink не запущен.": "VeyraLink is not running.", "Xbox готов к вводу": "Xbox ready for input", "Xbox не подключён: включите Oberon или нажмите «Xbox V2»": "Xbox not connected: turn on Oberon or press “Xbox V2”", "Xbox не подключён: нажмите «Xbox V2» или включите Oberon в панели": "Xbox not connected: press “Xbox V2” or turn on Oberon in the panel", "Авто": "Auto", "Авто при плохой связи": "Auto on a bad connection", "Без браузера": "No browser", "Битрейт": "Bitrate", "Битрейт меняется сразу, картинка и источник — с паузой около секунды.": "The bitrate changes at once; the picture and source after a pause of about a second.", "В описании релиза нет контрольной суммы пакета. Скачайте его вручную.": "The release notes have no pack checksum. Download it manually.", "В приложении Oberon Remote Input на Xbox введите адрес этого ПК: ": "In the Oberon Remote Input app on the Xbox, enter this PC's address: ", "В релизе нет пакета обновления.": "The release has no update pack.", "ВЛАДЕЛЕЦ · БЕЗ БРАУЗЕРА": "OWNER · NO BROWSER", "Введите шесть цифр кода комнаты.": "Enter the six digits of the room code.", "Введите шесть цифр от владельца или вставьте приглашение VC3. Видео откроется в окне плеера, звук игры — без браузера и WebView2.": "Enter the six digits from the owner or paste a VC3 invitation. Video opens in the player window, game sound plays without a browser or WebView2.", "Ввести код и проверить геймпад": "Enter the code and test the gamepad", "Ввод": "Input", "Ввод обнаружен": "Input detected", "Ввод от друга не приходит ": "No input from your friend for ", "Вернуть управление": "Take control back", "Вернуться к видео": "Back to video", "Версия ": "Version ", "Видео": "Video", "Видео откроется прямо в этом окне.": "Video opens right in this window.", "Видео с карты захвата и управление через Xbox V2": "Video from the capture card and control through Xbox V2", "Видео уже идёт в другом сеансе Together.": "Video is already running in another Together session.", "Видео: в окне Veyra": "Video: in the Veyra window", "Видео: отдельное окно": "Video: separate window", "Видно каждую кнопку, стики и курки": "See every button, the sticks and triggers", "Включить звук": "Unmute", "Войти по коду": "Join with a code", "Войти по коду друга": "Join with a friend's code", "Войти по приглашению": "Join by invitation", "Восстанавливаем RTP…": "Restoring RTP…", "Время ожидания истекло. Создайте новое приглашение.": "Time is up. Create a new invitation.", "Все источники": "All sources", "Вставить приглашение и проверить геймпад": "Paste the invitation and test the gamepad", "Вставьте приглашение": "Paste the invitation", "Вставьте приглашение VC3 целиком, от VC3. до последнего символа.": "Paste the whole VC3 invitation, from VC3. to the last character.", "Вставьте приглашение от владельца. Видео и звук игры — прямо в окне Veyra, без браузера.": "Paste the owner's invitation. Video and game sound play right in the Veyra window, without a browser.", "Вставьте приглашение целиком: от первой буквы до последнего символа.": "Paste the whole invitation: from the first letter to the last character.", "Второй ПК закрыл Native. Повторите сеанс.": "The other PC closed Native. Start the session again.", "Второй ПК не вернулся. Начните новый сеанс.": "The other PC did not come back. Start a new session.", "Вы получите одно приглашение: отправьте его другу в чат. Он вставит его в Veyra Together как гость.": "You get one invitation: send it to your friend in a chat. They paste it in Veyra Together as a guest.", "Вы управляете": "You are in control", "Вы управляете Xbox.": "You are controlling the Xbox.", "Выбери роль": "Choose a role", "Выберите Metered или свой TURN.": "Choose Metered or your own TURN.", "Выключить Oberon": "Turn off Oberon", "Выключить звук": "Mute", "Выше": "Higher", "Вышла версия ": "Version available: ", "ГОСТЬ · БЕЗ БРАУЗЕРА": "GUEST · NO BROWSER", "Геймпад найден": "Gamepad found", "Геймпады": "Gamepads", "Гость не поддерживает кодек. Попробуй H.264.": "The guest does not support the codec. Try H.264.", "Готовим ответ на приглашение…": "Preparing the answer to the invitation…", "Готовим приглашение, до 12 секунд…": "Preparing the invitation, up to 12 seconds…", "Готовим приглашение…": "Preparing the invitation…", "Данные для замера": "Measurement data", "Друг входит как гость: Veyra Together 10.3 без браузера или панель Together с плеером Together. Для TURN, WebView2-видео и лаборатории качества откройте панель.": "Your friend joins as a guest: Veyra Together 10.3 without a browser, or the Together panel with the Together player. For TURN, WebView2 video and the quality lab, open the panel.", "Друг завершил сеанс.": "Your friend ended the session.", "Друг на связи, кнопки отпущены": "Friend connected, buttons released", "Друг не вернулся. Создайте комнату заново.": "Your friend did not come back. Open the room again.", "Друг не принял трансляцию.": "Your friend did not accept the stream.", "Друг отказался от Native RTP. Этот режим показывает видео только через Native RTP: используйте панель Together с WebView2.": "Your friend declined Native RTP. This mode streams only over Native RTP: use the Together panel with WebView2.", "Друг отказался от видео Native RTP. Попросите его обновить Veyra Together до этой версии.": "Your friend declined Native RTP video. Ask them to update Veyra Together to this version.", "Друг подключается…": "Your friend is connecting…", "Друг попросил повысить качество — повышаем, если позволяет ваш лимит.": "Your friend asked for better quality — raising it within your limit.", "Друг попросил снизить качество — снижаем.": "Your friend asked for lower quality — lowering it.", "Другой геймпад": "Next gamepad", "Если Xbox подключён к этому ПК, выбери владельца. Есть код от друга? Заходи как гость.": "If the Xbox is connected to this PC, choose owner. Got a code from a friend? Join as a guest.", "Если друг прислал ответ — вставьте его сюда": "If your friend sent an answer, paste it here", "Ждём друга в той же комнате…": "Waiting for your friend in the same room…", "Ждём согласия друга на видеоканал Native RTP…": "Waiting for your friend to accept the Native RTP video channel…", "Ждём соединения со вторым ПК…": "Waiting for the connection to the other PC…", "Ждём, когда владелец вставит ответ VR3…": "Waiting for the owner to paste the VR3 answer…", "Забыть": "Forget", "Завершить": "End", "Загрузка обновления ": "Downloading update ", "Загрузка прервалась.": "The download stopped.", "Загрузка прервалась: нет связи.": "The download stopped: no connection.", "Задержка по участкам": "Latency by stage", "Закрыть": "Close", "Заменено файлов: ": "Files replaced: ", "Запасной вариант: панель Together": "Fallback: the Together panel", "Запрашиваем TURN…": "Requesting TURN…", "Запуск видео…": "Starting video…", "Захват экрана": "Screen capture", "Звук": "Sound", "Играть с консоли": "Play from the console", "Игрок": "Player", "Идёт воспроизведение": "Playing", "Идёт показ": "Streaming", "Идёт показ. Передавайте управление только тому, кому доверяете.": "Streaming. Hand over control only to someone you trust.", "Изменить": "Change", "Изображение": "Picture", "Имя приложения или имя.metered.live": "App name or name.metered.live", "Интернет": "Internet", "Источник": "Source", "Источник выбран": "Source selected", "Источник не выбран": "No source selected", "Кадр Veyra": "Veyra frame", "Как выбрано": "As chosen", "Карта захвата": "Capture card", "Картинка": "Picture", "Качество": "Quality", "Качество ниже": "Lower quality", "Качество показа": "Stream quality", "Клавиатура выключена": "Keyboard off", "Клавиатура как геймпад": "Keyboard as gamepad", "Кнопка ": "Button ", "Кнопки друга": "Friend's buttons", "Кнопки, стики и вибрация": "Buttons, sticks and rumble", "Код комнаты": "Room code", "Код комнаты или приглашение VC3": "Room code or VC3 invitation", "Кодировщик NVENC недоступен. Обновите драйвер NVIDIA или выберите другой источник.": "The NVENC encoder is unavailable. Update the NVIDIA driver or choose another source.", "Комната": "Room", "Комната открыта": "Room is open", "Комната прямо из Veyra": "A room right from Veyra", "Комната прямо из Veyra: видео Native RTP с кадра Veyra, звук игры и управление Xbox без панели в браузере.": "A room right from Veyra: Native RTP video of the Veyra frame, game sound and Xbox control without the browser panel.", "Контрольная сумма не совпала. Пакет не установлен.": "The checksum did not match. The pack was not installed.", "Левый": "Left", "Логин": "Username", "Локальная сеть": "Local network", "Масштаб, цвет и эффекты": "Scale, colour and effects", "Мбит/с": "Mbit/s", "Нажатия друга доходят": "Your friend's presses arrive", "Нажато: ": "Pressed: ", "Нажмите любую кнопку": "Press any button", "Назад": "Back", "Назовите владельцу число «Сверка» и дождитесь показа.": "Tell the owner the “Check” number and wait for the stream.", "Назовите другу код комнаты. Он вводит его в Veyra Together как гость.": "Tell your friend the room code. They enter it in Veyra Together as a guest.", "Настроить Xbox и пригласить друга": "Set up the Xbox and invite a friend", "Настройки": "Settings", "Настройте TURN: Metered или свой сервер.": "Set up TURN: Metered or your own server.", "Не удалось записать файл обновления.": "Could not write the update file.", "Не удалось начать показ.": "Could not start streaming.", "Не удалось открыть проигрыватель.": "Could not open the player.", "Не удалось распаковать пакет: нет места или доступа.": "Could not unpack: no space or no access.", "Не удалось связать два ПК. Проверьте сеть, доступность PeerJS и ограничения NAT.": "Could not connect the two PCs. Check the network, PeerJS access and NAT limits.", "Не удалось согласовать соединение.": "Could not negotiate the connection.", "Не удалось согласовать трансляцию. Попробуйте подключиться заново.": "Could not negotiate the stream. Try connecting again.", "Не удалось сохранить настройки TURN.": "Could not save the TURN settings.", "Не хватает места на диске.": "Not enough disk space.", "Неверный размер пакета.": "Wrong pack size.", "Нет доступа к папке настроек.": "No access to the settings folder.", "Нет доступа на запись в папку Veyra.": "No write access to the Veyra folder.", "Нет кадров RTP.": "No RTP frames.", "Нет кадров RTP. Проверь соединение и кодек.": "No RTP frames. Check the connection and the codec.", "Нет ни одного сетевого адреса. Проверьте подключение к сети.": "No network address at all. Check the network connection.", "Нет ответа RTP": "No RTP answer", "Нет ответа от второго ПК.": "No answer from the other PC.", "Нет прямого соединения для видео. Попробуйте сеть TURN.": "No direct connection for the video. Try the TURN network.", "Нет связи с GitHub.": "No connection to GitHub.", "Ничего не нажато": "Nothing pressed", "Нужен полный ответ VR3 именно на это приглашение.": "A complete VR3 answer to this very invitation is needed.", "Нужна панель в браузере? ": "Need the browser panel? ", "Обновить": "Update", "Обновление работает только в сборке Veyra Together.": "Updating works only in the Veyra Together build.", "Обновление уже идёт.": "An update is already running.", "Одно приглашение в чат": "One invitation in the chat", "Окно VTPlay закрыто. Завершите сеанс и подключитесь снова.": "The VTPlay window is closed. End the session and connect again.", "Окно Veyra": "Veyra window", "Окно Veyra не активно: кнопки не читаются": "The Veyra window is not active: buttons are not read", "Окно Veyra недоступно: откройте видео в Veyra и не сворачивайте окно.": "The Veyra window is unavailable: open the video in Veyra and do not minimize the window.", "От друга ещё не приходил ввод": "No input from your friend yet", "Ответ VR3 для владельца": "VR3 answer for the owner", "Ответ VR3 от друга": "VR3 answer from your friend", "Ответ готов": "Answer ready", "Ответ для владельца": "Answer for the owner", "Ответ от друга": "Answer from your friend", "Открываем комнату…": "Opening the room…", "Открыть видео": "Open video", "Открыть комнату": "Open the room", "Открыть панель Together": "Open the Together panel", "Отправьте ответ VR3 владельцу и оставьте окно открытым. Когда он вставит ответ, появится число для сверки.": "Send the VR3 answer to the owner and keep this window open. When they paste it, the check number appears.", "Отправьте приглашение другу в чат. Обычно больше ничего не нужно: друг вставит его и подключится.": "Send the invitation to your friend in a chat. Usually nothing else is needed: they paste it and connect.", "Отправьте приглашение другу. Когда он пришлёт ответ VR3, вставьте его ниже.": "Send the invitation to your friend. When they send a VR3 answer, paste it below.", "Ошибка RTP": "RTP error", "Ошибка native WebRTC": "Native WebRTC error", "Ошибка видеодекодера.": "Video decoder error.", "Пакет больше заявленного размера.": "The pack is larger than stated.", "Пакет повреждён.": "The pack is damaged.", "Пакет скачан не полностью.": "The pack was not fully downloaded.", "Пароль": "Password", "Пауза. Попросите владельца проверить активное окно.": "Paused. Ask the owner to check the active window.", "Перед комнатой": "Before the room", "Передавайте управление только тому, кому доверяете. Ctrl+Alt+F12 сразу отключает ввод.": "Hand over control only to someone you trust. Ctrl+Alt+F12 cuts input at once.", "Передать управление": "Hand over control", "Перезапустить": "Restart", "Переподключение": "Reconnecting", "Повторить": "Retry", "Подключение Native RTP…": "Connecting Native RTP…", "Подключение к PeerJS…": "Connecting to PeerJS…", "Подключение…": "Connecting…", "Подключите геймпад": "Connect a gamepad", "Подключиться": "Connect", "Подробности": "Details", "Показ восстановлен. Управление у вас: передайте его снова, когда будете готовы.": "Streaming restored. Control is with you: hand it over again when ready.", "Показ начался. Дождитесь передачи управления.": "The stream has started. Wait for control to be handed over.", "Попросили владельца повысить качество.": "Asked the owner for better quality.", "Попросили владельца снизить качество.": "Asked the owner for lower quality.", "Попросить качество ниже": "Ask for lower quality", "Порт 26401 занят. Закрой другой пульт Oberon на этом ПК и попробуй снова.": "Port 26401 is busy. Close the other Oberon remote on this PC and try again.", "Поток RTP завершён.": "The RTP stream ended.", "Поток кадра Veyra остановлен. Проверьте камеру Veyra и драйвер NVIDIA или выберите источник «Окно Veyra».": "The Veyra frame stream stopped. Check the Veyra camera and the NVIDIA driver, or choose the “Veyra window” source.", "Правый": "Right", "Пригласить друга": "Invite a friend", "Приглашение": "Invitation", "Приглашение VC3": "VC3 invitation", "Приглашение готово": "Invitation ready", "Приглашение от друга": "Invitation from your friend", "Приглашение работает без сервера встреч: отправьте текст VC3 другу в чат, он пришлёт ответ VR3.": "An invitation works without the meeting server: send the VC3 text to your friend in a chat, they send back a VR3 answer.", "Применить ответ": "Apply the answer", "Пробел — A, C/X/V — B/X/Y, WASD и IJKL — стики, стрелки — крестовина, Q/E — бамперы, Shift/R — курки, Enter — Menu, Backspace — View.": "Space — A, C/X/V — B/X/Y, WASD and IJKL — sticks, arrows — D-pad, Q/E — bumpers, Shift/R — triggers, Enter — Menu, Backspace — View.", "Проверка геймпада": "Gamepad check", "Проверьте адрес TURN. Например, turns:relay.example.org:443?transport=tcp": "Check the TURN address. For example, turns:relay.example.org:443?transport=tcp", "Проверьте код. Если он верный, попросите владельца нажать «Если код не работает».": "Check the code. If it is right, ask the owner to press “If the code does not work”.", "Проверьте приглашение VC3.": "Check the VC3 invitation.", "Проверьте приглашение: комнаты с таким кодом нет. Попросите владельца пригласить вас заново.": "Check the invitation: there is no room with this code. Ask the owner to invite you again.", "Проверяем ключ прошлого сеанса…": "Checking the previous session key…", "Проигрыватель закрыт. При ошибке отключи GPU-вывод.": "The player closed. If it failed, turn off GPU output.", "Работает, когда активно окно Veyra или плеера.": "Works while the Veyra or player window is active.", "Размер": "Size", "Релиз не найден.": "Release not found.", "Роли": "Roles", "СОВМЕСТНАЯ ИГРА": "PLAY TOGETHER", "Сверка": "Check", "Сверка · ключ ✓": "Check · key ✓", "Сверьте число": "Compare the number", "Сверьте число с другом. Если совпало, начните показ.": "Compare the number with your friend. If it matches, start streaming.", "Свой TURN": "Own TURN", "Связь прервалась · кнопки отпущены · восстанавливаем…": "Connection lost · buttons released · restoring…", "Связь с другом потеряна.": "Lost the connection to your friend.", "Сеанс восстановлен: ключ прошлого сеанса совпал. Ждём показ, управление снова у владельца.": "Session restored: the previous session key matched. Waiting for the stream; control is back with the owner.", "Сеанс восстановлен: ключ совпал. Показ продолжается, управление у вас.": "Session restored: the key matched. Streaming continues; control is with you.", "Сеанс завершён.": "Session ended.", "Сеанс остановлен.": "Session stopped.", "Сеанс прерван или окно свёрнуто.": "The session was interrupted or the window is minimized.", "Сейчас: ": "Now: ", "Сервер PeerJS недоступен.": "The PeerJS server is unreachable.", "Сервер PeerJS недоступен. Проверьте интернет или попросите владельца создать приглашение без PeerJS.": "The PeerJS server is unreachable. Check the Internet or ask the owner for an invitation without PeerJS.", "Сервер PeerJS недоступен. Проверьте интернет или создайте приглашение в панели Together.": "The PeerJS server is unreachable. Check the Internet or create an invitation in the Together panel.", "Сервер встреч недоступен — подключаемся по приглашению напрямую…": "The meeting server is unreachable — connecting directly by the invitation…", "Сеть": "Network", "Скачаем только файлы Together и проверим контрольную сумму.": "Only the Together files are downloaded, and the checksum is verified.", "Скопировано": "Copied", "Скопировать ответ": "Copy the answer", "Скопировать приглашение": "Copy the invitation", "Скрыть кнопки друга": "Hide friend's buttons", "Сменить карту": "Change card", "Сменить роль": "Change role", "Собираем сетевые адреса, до 12 секунд…": "Gathering network addresses, up to 12 seconds…", "Согласуем зашифрованный видеоканал…": "Negotiating the encrypted video channel…", "Соединение RTP потеряно.": "The RTP connection was lost.", "Соединение не установлено. Проверьте сеть обоих ПК; если не помогает, гостю нужен TURN.": "No connection. Check the network of both PCs; if that does not help, the guest needs TURN.", "Соединение не установлено. Проверьте, что владелец вставил ответ VR3; если не помогает, нужен TURN.": "No connection. Check that the owner pasted the VR3 answer; if that does not help, TURN is needed.", "Создать комнату": "Create a room", "Создать приглашение": "Create an invitation", "Сохранить": "Save", "Способ": "Method", "Стать гостем": "Join as guest", "Тест вибрации": "Rumble test", "Только через TURN: адрес ПК не виден другу. Ключи хранятся на этом ПК и не попадают в приглашение.": "Relay only: your PC's address stays hidden. Keys stay on this PC and never go into an invitation.", "Укажите имя приложения Metered и TURN API Key.": "Enter the Metered app name and the TURN API Key.", "Управление в фоне: вкл": "Background control: on", "Управление в фоне: выкл": "Background control: off", "Управление передано вам.": "Control handed to you.", "Управление у вас.": "Control is with you.", "Управление у владельца.": "Control is with the owner.", "Управление у друга": "Your friend is in control", "Управление у друга. Держите окно Veyra активным или включите управление в фоне.": "Your friend is in control. Keep the Veyra window active or turn on background control.", "Устанавливаем защищённое соединение…": "Setting up a secure connection…", "Установка обновления…": "Installing update…", "Файл": "File", "Числа совпали — начать показ": "The numbers match — start streaming", "Число должно совпасть с числом «Сверка» у друга. Если нет — завершите сеанс: подключился кто-то другой.": "The number must match your friend's “Check” number. If not, end the session: someone else connected.", "Эта версия не новее установленной.": "This version is not newer than the installed one.", "Это не пакет обновления Veyra Together.": "This is not a Veyra Together update pack.", "Я владелец": "I'm the owner", "Я гость": "I'm a guest", "Язык": "Language", "без звука": "no sound", "владелец ": "owner ", "ещё не идёт": "not running yet", "ждём кадры": "waiting for frames", "звук Veyra": "Veyra sound", "идёт": "active", "напрямую": "direct", "сеть ≈ ": "network ≈ ", "у вас": "with you", "у владельца": "with the owner", "через TURN": "via TURN", "через канал сеанса": "through the session channel", "Вас добавляют в друзья: ": "Friend request from ", "Принять": "Accept", "Нет": "No", "Добавить в друзья": "Add as friend", "Друзья": "Friends", "Ваше имя": "Your name", "Пока никого. Во время сеанса нажмите «Добавить в друзья» — дальше подключайтесь одной кнопкой, без кода и сверки.": "No friends yet. During a session press “Add as friend”, and from then on connect with one button, with no code and no check number.", "Показать": "Share", "Удалить?": "Remove?", "«Показать» — вы делитесь своей Veyra. «Подключиться» — вы смотрите Veyra друга. Второй нажимает противоположную кнопку у себя; кто нажал первым, тот ждёт.": "“Share” shows your Veyra. “Connect” watches your friend's Veyra. The other one presses the opposite button; whoever presses first waits.", "Друг": "Friend", "Принять в друзья ": "Accept friend ", "Проверяем ключ друга…": "Checking your friend's key…", "Предложение отправлено. Ждём, когда друг примет.": "Request sent. Waiting for your friend to accept.", "Добавить в друзья можно во время сеанса.": "You can add a friend during a session.", "Такого друга нет в списке.": "This friend is not in the list.", "Камера Veyra не включилась, поэтому показываем окно Veyra. Включите виртуальную камеру в настройках записи Veyra и выберите «Кадр Veyra» снова.": "The Veyra camera did not start, so the Veyra window is shared instead. Turn on the virtual camera in Veyra's recording settings and pick “Veyra frame” again."})
    // 11.0: the side menu and its pages
    readonly property var enMore: ({"Включён плавный показ: кадры выходят по одному на обновление экрана.": "Smooth showing is on: frames leave one per screen refresh.", "Кадры приходят рывками и вытесняют друг друга. Попробуйте «Видео и звук» → «Кадры: Плавнее» и подключитесь снова.": "Frames arrive in bursts and replace each other. Try “Video and sound” → “Frames: Smooth” and connect again.", "У друга не успевает декодер — уменьшаем картинку.": "Your friend’s decoder can’t keep up — making the picture smaller.", " мс назад": " ms ago", "«Кадр Veyra» берёт картинку прямо из Veyra (виртуальная камера) и не зависит от окна. «Окно Veyra» — запасной вариант: в фоне Windows может отдавать его реже.": "“Veyra frame” takes the picture straight from Veyra (the virtual camera) and does not depend on the window. “Veyra window” is the fallback: in the background Windows may deliver it less often.", "Альфа (GitHub)": "Alpha (GitHub)", "Версии": "Versions", "Видео и звук": "Video and sound", "Владелец": "Owner", "Выбрать": "Choose", "Геймпад": "Gamepad", "Геймпад не найден. Подключите его по USB или Bluetooth.": "No gamepad found. Connect one over USB or Bluetooth.", "Геймпады, которые видит этот ПК. Гость отправляет владельцу выбранный.": "Gamepads this PC sees. A guest sends the chosen one to the owner.", "Главная": "Home", "Гость": "Guest", "Громкость": "Volume", "Гц": "Hz", "Действуют на экраны Together и на окно видео гостя.": "Applies to the Together screens and the guest video window.", "Диагностика": "Diagnostics", "Если ввод перестанет приходить, владелец сам отпустит все кнопки и стики через 0,3 секунды.": "If input stops arriving, the owner releases every button and stick by itself after 0.3 seconds.", "Закрепить": "Pin", "Закрепить панель": "Pin the bar", "Замеры": "Measurements", "Звук у гостя": "Guest sound", "Играйте вместе": "Play together", "Изображение Veyra": "Veyra picture", "Имя для друзей и список — в разделе «Друзья». Управление другу никогда не передаётся само: только вашей кнопкой.": "Your name for friends and the list are in “Friends”. Control is never handed to a friend by itself: only by your button.", "Интернет: прямое соединение (P2P), встреча через сервер PeerJS. Локальная сеть: оба ПК в одной сети. TURN: через ретранслятор, когда прямое соединение не проходит. Tailscale: только через вашу сеть Tailscale, когда он включён на обоих ПК; при «Интернете» Tailscale тоже выбирается сам, если доступен.": "Internet: a direct connection (P2P), meeting through the PeerJS server. Local network: both PCs on one network. TURN: through a relay when a direct connection fails. Tailscale: only through your Tailscale network, when it is on on both PCs; with “Internet” Tailscale is also picked by itself when available.", "Источник видео для владельца и подключение Xbox.": "The owner’s video source and the Xbox connection.", "Кадр у владельца": "Owner frame time", "Кадров получено": "Frames received", "Кадров пропущено": "Frames skipped", "Кадры в секунду": "Frames per second", "Как мерить задержку от нажатия до кадра и что записать — в методике MEASURE-RU.md проекта Veyra Together.": "How to measure the delay from a press to the frame and what to record: the MEASURE-RU.md method of the Veyra Together project.", "Как часто гость отправляет состояние геймпада. Авто: 500 Гц при пинге до 10 мс, иначе 250 Гц. Чем выше частота, тем свежее ввод, но больше пакетов.": "How often the guest sends the gamepad state. Auto: 500 Hz with a ping up to 10 ms, else 250 Hz. A higher rate means fresher input but more packets.", "Канал": "Channel", "Классический экран": "Classic screen", "Кодировщик": "Encoder", "Консоль и захват": "Console and capture", "Маршрут": "Route", "Масштаб, цвет и эффекты Veyra действуют и на то, что видит друг.": "Veyra’s scale, colour and effects also apply to what your friend sees.", "Настройки Veyra": "Veyra settings", "Настройки самой Veyra: устройства, звук, горячие клавиши.": "Settings of Veyra itself: devices, sound, hotkeys.", "Обновление скачивает только файлы Together, сверяет контрольную сумму SHA-256 и при ошибке возвращает прежние файлы. Настройки и друзья сохраняются.": "An update downloads only the Together files, checks the SHA-256 checksum and puts the old files back on an error. Settings and friends are kept.", "Обновления": "Updates", "Опрос геймпада": "Gamepad polling", "Отклик ввода": "Input round trip", "Отправляем": "Sending", "Пинг": "Ping", "Показ": "Sharing", "Последний ввод": "Last input", "Последняя": "Newest", "Проверить геймпад": "Check the gamepad", "Проверить сейчас": "Check now", "Разброс пакетов": "Packet spread", "Светлая": "Light", "Сеанса нет": "No session", "Сейчас": "Now", "Сервер встреч": "Meeting server", "Скрыть": "Hide", "Скрыть панель": "Hide the bar", "Совместная игра": "Play together", "Создайте сеанс со своей консоли или подключитесь к другу. Друзья из списка подключаются одной кнопкой, без кодов.": "Start a session from your console or connect to a friend. Friends on your list connect with one button, no codes.", "Создать сеанс": "Start a session", "Тема": "Theme", "Тёмная": "Dark", "Установлена": "Installed", "Устройства": "Devices", "Цель, Мбит/с": "Target, Mbit/s", "Цифры появятся, когда начнётся показ: маршрут, пинг, кадры, скорость и ввод.": "The numbers appear once a stream starts: route, ping, frames, speed and input.", "Частота ввода": "Input rate", "Язык и тема": "Language and theme", "авто": "auto", "выбран": "chosen", "не нужен (приглашение)": "not needed (invitation)", "панель": "panel", "прямой канал": "direct channel", "у друга": "with your friend", "эта же": "the same", "Джиттер": "Jitter", "Окно потерь": "Loss wait", "Разрывы (NACK)": "Gaps (NACK)", "FEC восстановил": "Rebuilt by FEC", "Запросы ключевого кадра": "Keyframe requests", "Разрывы: сколько раз ждали повтор потерянного пакета / сколько так и не дождались (тогда просим ключевой кадр).": "Gaps: how often we waited for a lost packet to be resent / how often it never came (then we ask for a keyframe).", "заблокирован": "blocked", "Убрать из избранного": "Remove from favourites", "В избранное": "Add to favourites", "Разблокировать": "Unblock", "Блок": "Block", "Заблокировать": "Block", "Заблокированный друг не сможет подключиться, и вы к нему тоже": "A blocked friend cannot connect to you, nor you to them", "ещё не играли": "no sessions yet", "сегодня": "today", "вчера": "yesterday", " дн. назад": " days ago", "сеансов: ": "sessions: ", "последний ": "last ", "Оси за 4 секунды": "Axes over 4 seconds", "Левый стик": "Left stick", "Правый стик": "Right stick", "Курки": "Triggers", "Диапазон стиков": "Stick range", "Сбросить": "Reset", "Медленно покрутите каждый стик по кругу до упора. Ровный круг — стик исправен; провалы — износ или грязь, тогда помогает внешняя мёртвая зона.": "Slowly turn each stick round against the edge. An even circle means the stick is fine; dents mean wear or dirt, and an outer dead zone helps.", "Пройдено секторов: ": "Sectors covered: ", "Средний охват: ": "Average reach: ", "Круг ровный": "The circle is even", "Стик не доходит до края: увеличьте внешнюю мёртвую зону": "The stick does not reach the edge: raise the outer dead zone", "Анимации": "Animations", "Обычные": "Normal", "Меньше": "Fewer", "«Позвать» — вы показываете свою Veyra, а у друга сразу появляется «зовёт играть» и кнопка «Подключиться». «Подключиться» — вы смотрите Veyra друга; если он ещё не показывает, у него появится «хочет поиграть». Писать друг другу не нужно, достаточно, чтобы Veyra Together была открыта.": "“Call” shares your Veyra, and your friend at once sees “calls you to play” with a “Connect” button. “Connect” watches your friend’s Veyra; if they are not sharing yet, they see “wants to play”. No messages needed: Veyra Together just has to be open.", "Ваш код": "Your code", "Добавить": "Add", "Друг ждёт, когда вы покажете свою Veyra.": "Your friend is waiting for you to share your Veyra.", "Друг уже показывает свою Veyra и ждёт вас.": "Your friend is already sharing their Veyra and waiting for you.", "Код друга": "Friend’s code", "Копировать": "Copy", "Позвать": "Call", "Позже": "Later", "Пока никого. Отправьте другу свой код (один раз) или введите его код — дальше «Позвать» и «Подключиться» работают одной кнопкой, без кода и сообщений.": "No one yet. Send a friend your code (once) or enter theirs; after that “Call” and “Connect” take one button, no codes or messages.", "Показать свою Veyra: у друга появится кнопка «Подключиться»": "Share your Veyra: your friend gets a “Connect” button", "Смотреть Veyra друга: если он ещё не показывает, у него появится «хочет поиграть»": "Watch your friend’s Veyra: if they are not sharing yet, they see “wants to play”", "зовёт играть": "calls you to play", "зовёт играть — нажмите «Подключиться»": "calls you to play: press “Connect”", "хочет добавить вас в друзья": "wants to add you as a friend", "хочет поиграть": "wants to play", "хочет поиграть — нажмите «Позвать»": "wants to play: press “Call”", "Друг не ответил на запрос. Попробуйте ещё раз, когда у него будет открыт Veyra Together.": "Your friend did not answer the request. Try again when Veyra Together is open on their PC.", "Друг с этим кодом сейчас не в сети. Попросите его открыть Veyra Together и отправьте запрос ещё раз.": "The friend with this code is not online. Ask them to open Veyra Together and send the request again.", "Код друга — 8 букв и цифр, например K7QM-4XHT.": "A friend code is 8 letters and digits, like K7QM-4XHT.", "Это ваш собственный код. Введите код друга.": "This is your own code. Enter your friend’s code.", "Нет связи с сервером встреч. Проверьте интернет и попробуйте через минуту.": "No connection to the meeting server. Check the internet and try again in a minute.", "«Потери»: «Быстрее» — меньше ждём потерянные пакеты, картинка может на миг рассыпаться; «Плавнее» — дольше ждём, меньше рывков на плохой сети. Все настройки можно менять во время показа.": "“Loss”: “Faster” waits less for lost packets, the picture may break up for a moment; “Smoother” waits longer, fewer stutters on a bad network. Every setting can be changed during the stream.", "Быстрее": "Faster", "Во время показа звук игры будет только у друга, у вас — тишина.": "During the stream only your friend hears the game; you get silence.", "Всё можно менять и во время показа: битрейт сразу, картинка и источник — с паузой около секунды.": "Everything can be changed during the stream too: the bitrate at once, the picture and source after a pause of about a second.", "Звук Veyra был открыт до запуска Together, поэтому выключить его только у вас не вышло — вы пока слышите игру. Переподключите Xbox в Veyra, и звук останется только у друга.": "Veyra's sound was opened before Together started, so it could not be muted for you only — you still hear the game. Reconnect the Xbox in Veyra and the sound will stay with your friend only.", "Звук игры слышит только друг.": "Only your friend hears the game.", "Звук у вас": "Your sound", "Кадров/с": "FPS", "Не слышать": "Don't hear", "Плавнее": "Smoother", "Потери": "Loss", "Разрешение": "Resolution", "Слышать игру": "Hear the game", "Снижать при потерях": "Lower on loss", "Не снижать": "Don't lower", "Белый": "White", "Колесо — ближе, двойной щелчок — сброс": "Wheel to zoom, double-click to reset", "Красный": "Red", "Крупно": "Enlarge", "Левый курок": "Left trigger", "Обычный размер": "Normal size", "Правый курок": "Right trigger", "Розовый": "Pink", "Салатовый": "Lime", "Серебристый": "Silver", "Сбоку": "Side", "Сбросить вид": "Reset view", "Сверху": "Top", "Свободный вид": "Free view", "Сзади": "Back", "Синий": "Blue", "Снизу": "Bottom", "Спереди": "Front", "Студия": "Studio", "Студия: медленное вращение": "Studio: slow spin", "Тяните, чтобы вращать": "Drag to rotate", "Модель: ": "Model: ", "С разрешения автора, только для некоммерческого использования": "Used with the author's permission, for non-commercial use only", "Фиолетовый": "Purple", "Чёрный": "Black", "Подсветка": "Light", "Акцент": "Accent", "Зелёный": "Green", "В сети: запросы в друзья по вашему коду доходят": "Online: friend requests to your code arrive", "Восстанавливаю код у сервера встреч: запросы по нему пока не доходят, обычно это до минуты. Если открыта вторая копия Together, закройте её": "Getting your code back from the meeting server: requests to it do not arrive yet, usually for up to a minute. If a second copy of Together is open, close it", "Не в сети: нет связи с сервером встреч, запросы в друзья не доходят": "Offline: no connection to the meeting server, friend requests do not arrive", "Показано, к/с": "Shown, fps", "Вытеснено, к/с": "Replaced, fps", "Декодирование": "Decoding", "До экрана P95": "To screen P95", "Интервал кадров": "Frame gap", "Интервал кадров: обычный / 95-й процентиль. При 60 к/с ровная картинка — около 16,7 / 17 мс; если второе число вдвое больше, кадры приходят рывками. «Вытеснено» — кадры, которые не успели показать, потому что пришёл более новый.": "Frame gap: median / 95th percentile. At 60 fps a smooth picture is about 16.7 / 17 ms; if the second number is twice as big, frames come in jerks. “Replaced”: frames not shown in time because a newer one arrived.", "У друга показано, к/с": "Friend shown, fps", "У друга вытеснено, к/с": "Friend replaced, fps", "У друга декодирование": "Friend decoding", "У друга интервал кадров": "Friend frame gap", "Друг видит окно Veyra, а не «Кадр Veyra»": "Your friend sees the Veyra window, not the “Veyra frame”", "Виртуальная камера Veyra не отдала кадры за 8 секунд, поэтому включён запасной захват окна. Так другу может приходить меньше кадров, когда окно в фоне. Кнопка ниже включит виртуальную камеру Veyra и попробует снова.": "Veyra’s virtual camera gave no frames for 8 seconds, so the window is captured instead. Your friend may get fewer frames while the window is in the background. The button below turns on Veyra’s virtual camera and tries again.", "Снова «Кадр Veyra»": "“Veyra frame” again", " (запасной)": " (fallback)", "120 · опыт": "120 · trial", "120 к/с — опыт: имеет смысл, если Veyra сама выдаёт 120 кадров (генерация кадров) и у друга монитор 120 Гц. Если Veyra даёт 60, уйдёт 60. Сколько кадров друг реально видит — в его F3 и в «Диагностике».": "120 fps is a trial: it helps when Veyra itself gives 120 frames (frame generation) and your friend has a 120 Hz monitor. If Veyra gives 60, 60 go out. How many frames your friend really sees is in their F3 and in “Diagnostics”.", "«Быстрее» сокращает ожидание пакетов. «Плавнее» даёт больше времени на их повторную доставку.": "“Faster” cuts the wait for packets. “Smoother” gives them more time to be resent.", "Оценка канала, Мбит/с": "Path estimate, Mbit/s", "нет данных": "no data", "Очередь отправки, мс": "Send queue, ms", "На этом ПК не найден Tailscale. Включите Tailscale или выберите другую сеть.": "Tailscale was not found on this PC. Turn Tailscale on or choose another network.", "Сеть и оба ПК справляются.": "The network and both PCs keep up.", "Сеть теряет пакеты, но кадры восстанавливаются.": "The network loses packets, but the frames are repaired.", "Мешает сеть: часть кадров не доходит. Помогут кабель или Wi-Fi 5 ГГц.": "The network is in the way: some frames never arrive. A cable or 5 GHz Wi-Fi helps.", "Мешает сеть: пакеты приходят неровно. Помогут кабель или Wi-Fi 5 ГГц.": "The network is in the way: packets arrive unevenly. A cable or 5 GHz Wi-Fi helps.", "Мешает расстояние: у сети большой пинг, отклик будет запаздывать.": "The distance is in the way: the ping is high, so the response will lag.", "Канал до друга уже выбранного битрейта — программа его снизила.": "The path to your friend is narrower than the chosen bitrate, so it was lowered.", "Мешает ваш исходящий канал: пакеты ждут отправки. Выберите битрейт ниже.": "Your upload is in the way: packets wait to be sent. Choose a lower bitrate.", "Мешает этот ПК: видеокарта не успевает раскодировать кадры. Попросите картинку поменьше.": "This PC is in the way: the graphics card can’t decode the frames in time. Ask for a smaller picture.", "Мешает ПК друга: он не успевает раскодировать кадры. Выберите картинку поменьше.": "Your friend’s PC is in the way: it can’t decode the frames in time. Choose a smaller picture.", "Сеть в порядке, но от владельца приходит мало кадров: занят его ПК или сама игра их не даёт.": "The network is fine, but few frames come from the owner: their PC is busy or the game itself gives few.", "Veyra на этом ПК отдаёт мало кадров: занята видеокарта или сама игра их не даёт.": "Veyra on this PC gives few frames: the graphics card is busy or the game itself gives few.", "Режим потерь": "Loss mode", "Потеряно пакетов": "Packets lost", "Вернулось повтором, в с": "Resent, per s", "Восстановлено FEC, в с": "Rebuilt by FEC, per s", "Кадров потеряно за 5 с": "Frames lost in 5 s", "Повтором / FEC, в с": "Resent / FEC, per s", "Версия друга": "Friend’s version", "до 13.3": "before 13.3", "У друга Together новее вашей": "Your friend’s Together is newer than yours", "У друга старая версия Together": "Your friend has an old Together", "Обновитесь после сеанса: защита от потерь работает в полную силу, только когда версии одинаковые.": "Update after the session: loss protection works at full strength only when the versions match.", "Играть можно, но на плохой сети картинка будет хуже. Попросите друга обновиться: «Обновления» → «Проверить сейчас».": "You can play, but on a bad network the picture will be worse. Ask your friend to update: “Updates” → “Check now”."})
    function tr(s) { return !en ? s : enWords[s] !== undefined ? enWords[s] : enMore[s] !== undefined ? enMore[s] : s }
    // Messages from VeyraLink: whole texts, then the few with a room code or a number.
    function trGo(s) {
        if (!en || !s) return s
        if (enWords[s] !== undefined) return enWords[s]
        if (enMore[s] !== undefined) return enMore[s]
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
        if ((m = /^Не удалось сохранить друга: (.*)$/.exec(s))) return "Could not save the friend: " + m[1]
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
    property bool gpuPlayback: true
    property bool compact: false
    property bool gameHud: false
    function studioAction(cmd) {
        if (!nativeGuest) return ({})
        try { return JSON.parse(vyView.guest(JSON.stringify(cmd))) || ({}) } catch(e) { return ({}) }
    }
    function guestCall(cmd) {
        if (cmd.op === "start" || cmd.op === "friend-join") cmd.gpu = gpuPlayback
        if (!nativeGuest) return
        try { gs = JSON.parse(vyView.guest(JSON.stringify(cmd))) } catch (e) {}
    }
    // 10.7: friends (friends.go): added once during a session, then one button, no code
    property var fr: ({ me: "", list: [], live: false })
    property bool frLoaded: false // 11.2: the list was read once (FriendsList animates later arrivals)
    function frCall(cmd) {
        if (!nativeGuest) return
        try { fr = JSON.parse(vyView.guest(JSON.stringify(cmd))); frLoaded = true } catch (e) {}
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
        anchors { right: parent.right; bottom: parent.bottom; margins: 15 }
        color: hub.paper; border.color: hub.mint
        Btn { anchors.centerIn: parent; text: hub.en ? "New invitation · Open friends" : "Новое приглашение · К друзьям"; onClicked: { pendingNotice.stop(); hub.go("friends") } }
    }
    onFrChanged: {
        const a = fr.alert || 0
        if (frAlertSeen >= 0 && a > frAlertSeen && Window.window && !sessionUp) { Window.window.alert(0); pendingNotice.restart() }
        frAlertSeen = a
    }
    readonly property bool sessionUp: (guesting && guestLive) || (owning && ownLive)
    readonly property string partner: owning ? (ow.friend || "") : (gs.friend || "")
    Timer {
        interval: hub.sessionUp ? 700 : 3000; repeat: true; triggeredOnStart: true
        running: hub.visible && hub.nativeGuest
        onTriggered: hub.frCall({ op: "friends", lang: hub.en ? "en" : "ru" }) // 11.7: lang for the Windows notifications
    }
    // 11.0: "5 сеансов · последний вчера" under a friend's name
    function friendSeen(f) {
        if (!f.last) return tr("ещё не играли")
        const days = Math.floor((Date.now() / 1000 - f.last) / 86400)
        const when = days <= 0 ? tr("сегодня") : days === 1 ? tr("вчера") : days + tr(" дн. назад")
        return (f.count ? tr("сеансов: ") + f.count + " · " : "") + tr("последний ") + when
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
    readonly property bool padLocalOn: visible && !watching && ((section === "play" && guesting) || section === "pad")
    readonly property bool padRemoteOn: visible && owning && ownPadShow && ["live", "starting", "resuming"].indexOf(ow.phase) >= 0
    Timer {
        interval: 33; repeat: true; triggeredOnStart: true
        running: hub.padLocalOn
        onTriggered: { const v = hub.padRead("pad-view"); if (v) hub.padLocal = v }
    }
    Timer {
        interval: 33; repeat: true; triggeredOnStart: true
        running: hub.padRemoteOn
        onTriggered: { const v = hub.padRead("owner-pad"); if (v) hub.padRemote = v }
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
    readonly property color bg: light ? "#eceef1" : "#0e0f11"
    readonly property color ink: light ? "#121417" : "#f4f5f7"
    readonly property color dim: light ? "#6a717b" : "#9aa1ab"
    readonly property color sub: light ? "#3f454d" : "#c9ced6"
    readonly property color line: light ? "#e1e4e9" : "#2a2d33"
    readonly property color mint: accent
    // 11.5: the studio look: white paper on a soft grey room, hairlines, frosted glass
    readonly property color paper: light ? "#ffffff" : "#17191d"
    readonly property color raised: light ? "#eef0f3" : "#262a30"
    readonly property color glass: light ? Qt.rgba(1, 1, 1, 0.78) : Qt.rgba(0.13, 0.14, 0.16, 0.78)
    readonly property color hair: light ? "#e2e5ea" : "#2c3036"
    // accent as text: darker on the light theme to stay readable
    readonly property color mintInk: light ? Qt.darker(accent, 2.1) : accent
    function tone(c) { return light ? Qt.darker(c, 1.9) : c }
    readonly property bool slim: width - sideW < 820
    readonly property bool narrow: width - sideW < 600
    // 11.5: a photo studio: a bright sweep in the middle of a soft grey room
    Canvas {
        anchors.fill: parent
        property color hi: hub.light ? "#fbfbfc" : "#202328"
        onHiChanged: requestPaint()
        onWidthChanged: requestPaint()
        onHeightChanged: requestPaint()
        onPaint: {
            const c = getContext("2d")
            c.reset()
            c.fillStyle = hub.bg; c.fillRect(0, 0, width, height)
            const cx = hub.sideW + (width - hub.sideW) / 2, r = Math.max(width, height) * 0.75
            c.save(); c.translate(cx, height * 0.32); c.scale(1.35, 1)
            const g = c.createRadialGradient(0, 0, 0, 0, 0, r)
            g.addColorStop(0, hi); g.addColorStop(0.55, Qt.tint(hub.bg, Qt.rgba(hi.r, hi.g, hi.b, 0.5))); g.addColorStop(1, hub.bg)
            c.fillStyle = g; c.fillRect(-r * 2, -r * 2, r * 4, r * 4); c.restore()
        }
    }
    Sidebar {
        id: side
        visible: hub.sideW > 0
        anchors { left: parent.left; top: parent.top; bottom: parent.bottom }
        width: hub.sideW
    }
    Flickable {
        id: scroll
        anchors.fill: parent
        anchors.leftMargin: hub.sideW
        anchors.topMargin: 30
        contentWidth: width
        contentHeight: Math.max(height, body.implicitHeight + 42)
        clip: true
        boundsBehavior: Flickable.StopAtBounds
        ScrollBar.vertical: ScrollBar {}
        ColumnLayout {
            id: body
            transform: Translate { id: bodyShift }
            ParallelAnimation {
                id: pageIn
                NumberAnimation { target: body; property: "opacity"; from: 0; to: 1; duration: 200; easing.type: Easing.OutCubic }
                NumberAnimation { target: bodyShift; property: "y"; from: 14; to: 0; duration: 300; easing.type: Easing.OutCubic }
            }
            width: Math.min(scroll.width - (hub.slim ? 32 : 72), 1100)
            x: Math.round((scroll.width-width)/2)
            y: 10
            spacing: 18
            RowLayout {
                Layout.fillWidth: true
                spacing: 10
                LabelText { objectName: "sectionTitle"; text: hub.sectionTitle(); font.pixelSize: 30; font.weight: Font.Medium; font.letterSpacing: -0.9 }
                Item { Layout.fillWidth: true }
                // 10.2: a guest without the panel chooses the language here (view.json)
                Btn { visible: hub.section === "play" && !hub.choosing && !hub.guestLive && !hub.ownLive; objectName:"backRoles"; text: hub.narrow ? hub.tr("Роли") : hub.tr("Сменить роль"); glyph:"layers"; flat:true; onClicked: { hub.owning = false; hub.guesting = false; hub.choosing = true } }
            }
            // 11.3: a friend calls, or asks to be added by code
            CallBanner { Layout.fillWidth: true }
            Card {
                id: updateBar
                objectName: "updateBar"
                readonly property string phase: hub.up.state.phase
                visible: (hub.section === "home" || hub.section === "updates") && !hub.guestLive && (phase === "ready" || hub.upBusy || !!hub.up.latest)
                Layout.fillWidth: true
                Layout.preferredHeight: 62
                radius: 20
                RowLayout {
                    anchors.fill: parent; anchors.leftMargin: 16; anchors.rightMargin: 10; spacing: 12
                    Item {
                        implicitWidth: 22; implicitHeight: 22
                        VIcon { anchors.centerIn: parent; visible: updateBar.phase !== "ready"; name: "play"; size: 18; color: hub.mintInk }
                        // 11.2: installed: a tick draws itself in a ring
                        Canvas {
                            id: tick
                            anchors.fill: parent
                            visible: updateBar.phase === "ready"
                            property real p: 1
                            property color c: hub.mintInk
                            onPChanged: requestPaint()
                            onCChanged: requestPaint()
                            onVisibleChanged: if (visible && hub.motion) drawTick.restart()
                            NumberAnimation { id: drawTick; target: tick; property: "p"; from: 0; to: 1; duration: 650; easing.type: Easing.OutCubic }
                            onPaint: {
                                const g = getContext("2d")
                                g.reset()
                                g.strokeStyle = c; g.lineWidth = 2; g.lineCap = "round"; g.lineJoin = "round"
                                g.beginPath(); g.arc(11, 11, 9.5, -Math.PI / 2, -Math.PI / 2 + Math.PI * 2 * Math.min(1, p * 1.6)); g.stroke()
                                const q = Math.max(0, (p - 0.45) / 0.55)
                                if (q > 0) {
                                    g.beginPath(); g.moveTo(6.5, 11.5)
                                    if (q < 0.4) g.lineTo(6.5 + 3 * q / 0.4, 11.5 + 3 * q / 0.4)
                                    else { g.lineTo(9.5, 14.5); g.lineTo(9.5 + 6.5 * (q - 0.4) / 0.6, 14.5 - 7 * (q - 0.4) / 0.6) }
                                    g.stroke()
                                }
                            }
                        }
                    }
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
                            Rectangle {
                                id: fill
                                height: 4; radius: 2; color: hub.mint; clip: true
                                width: hub.up.state.total ? parent.width * hub.up.state.got / hub.up.state.total : 0
                                Behavior on width { enabled: hub.motion; NumberAnimation { duration: 450; easing.type: Easing.OutCubic } }
                                // 11.2: a glint runs along the filled part
                                Rectangle {
                                    id: glint
                                    width: 46; height: 4; x: -width
                                    gradient: Gradient {
                                        orientation: Gradient.Horizontal
                                        GradientStop { position: 0; color: "#00ffffff" }
                                        GradientStop { position: 0.5; color: "#aaffffff" }
                                        GradientStop { position: 1; color: "#00ffffff" }
                                    }
                                    NumberAnimation on x {
                                        running: fill.visible && fill.width > 20 && hub.ambient
                                        from: -46; to: fill.width; duration: 1300; loops: Animation.Infinite
                                    }
                                }
                            }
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
                objectName: "hero"
                visible: hub.hero !== ""
                Layout.fillWidth: true
                Layout.preferredHeight: Math.max(hub.slim ? 234 : 278, (chooseText.visible ? chooseText.implicitHeight : guestText.visible ? guestText.implicitHeight : ownText.visible ? ownText.implicitHeight : ownerText.implicitHeight) + 48)
                // 11.5: a studio card: white paper that greys softly to the right,
                // where the console and the gamepad are drawn
                radius: 26
                gradient: Gradient {
                    orientation: Gradient.Horizontal
                    GradientStop { position: 0; color: hub.paper }
                    GradientStop { position: 0.45; color: hub.paper }
                    GradientStop { position: 1; color: hub.light ? "#eef0f3" : "#1d2024" }
                }
                border.color: hub.light ? "#00ffffff" : hub.hair
                BorderImage {
                    z: -1; visible: hub.light
                    anchors.fill: parent; anchors.margins: -48
                    border { left: 48; top: 48; right: 48; bottom: 48 }
                    source: "shadow.png"
                }
                // 11.2: the art is two layers: the console, and the gamepad that
                // sways a little while the screen is idle. Rings spread from the
                // console like a radar while the room waits for the friend.
                Item {
                    id: heroArt
                    visible: !hub.narrow
                    width: Math.min(parent.width*0.43,448); height: parent.height
                    anchors.right: parent.right
                    readonly property real k: Math.min(width/436,height/303)
                    property real sway: 0
                    property real bob: 0
                    SequentialAnimation on sway {
                        running: heroArt.visible && hub.ambient
                        loops: Animation.Infinite
                        NumberAnimation { to: 1.6; duration: 2100; easing.type: Easing.InOutSine }
                        NumberAnimation { to: -1.6; duration: 4200; easing.type: Easing.InOutSine }
                        NumberAnimation { to: 0; duration: 2100; easing.type: Easing.InOutSine }
                    }
                    SequentialAnimation on bob {
                        running: heroArt.visible && hub.ambient
                        loops: Animation.Infinite
                        NumberAnimation { to: -3.5; duration: 1700; easing.type: Easing.InOutSine }
                        NumberAnimation { to: 0; duration: 1700; easing.type: Easing.InOutSine }
                    }
                    Canvas {
                        anchors.fill: parent
                        onWidthChanged: requestPaint()
                        onHeightChanged: requestPaint()
                        onPaint: {
                            const c=getContext("2d")
                            c.reset()
                            c.translate(width/2,height*0.47)
                            const k=heroArt.k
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
                        }
                    }
                    Repeater {
                        model: 3
                        Item {
                            id: ring
                            property real p: 0
                            visible: hub.calling && hub.motion
                            x: heroArt.width/2; y: heroArt.height*0.47 + 98*0.42*heroArt.k
                            SequentialAnimation on p {
                                running: ring.visible && hub.ambient
                                PauseAnimation { duration: index * 900 }
                                NumberAnimation { from: 0; to: 1; duration: 2700; loops: Animation.Infinite; easing.type: Easing.OutSine }
                            }
                            transform: Scale { yScale: 0.42 }
                            Rectangle {
                                readonly property real r: (97 + ring.p * 120) * heroArt.k
                                x: -r; y: -r; width: r*2; height: r*2; radius: r
                                color: "transparent"; border.width: 2.4; border.color: hub.mint
                                opacity: (1 - ring.p) * 0.6
                            }
                        }
                    }
                    Canvas {
                        id: heroPad
                        anchors.fill: parent
                        transform: [
                            Rotation { origin.x: heroArt.width/2 + 63*heroArt.k; origin.y: heroArt.height*0.47 + 57*heroArt.k; angle: heroArt.sway },
                            Translate { y: heroArt.bob }
                        ]
                        onWidthChanged: requestPaint()
                        onHeightChanged: requestPaint()
                        onPaint: {
                            const c=getContext("2d")
                            c.reset()
                            c.translate(width/2,height*0.47)
                            const k=heroArt.k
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
                // a short glow when the stream starts or control changes hands
                Rectangle {
                    id: heroGlow
                    anchors.fill: parent; radius: 21
                    color: "transparent"; border.width: 2; border.color: hub.mint
                    opacity: 0
                    Rectangle { anchors.fill: parent; radius: 21; color: hub.mint; opacity: 0.22 }
                    SequentialAnimation {
                        id: heroFlash
                        NumberAnimation { target: heroGlow; property: "opacity"; to: 1; duration: 110; easing.type: Easing.OutQuad }
                        NumberAnimation { target: heroGlow; property: "opacity"; to: 0; duration: 900; easing.type: Easing.OutCubic }
                    }
                }
                Column {
                    id: chooseText
                    visible: hub.hero === "home" || hub.hero === "choose"
                    x: hub.slim ? 21 : 34
                    anchors.verticalCenter: parent.verticalCenter
                    width: parent.width * (hub.narrow ? 1 : 0.61) - x*2
                    spacing: 15
                    LabelText { text: hub.tr("СОВМЕСТНАЯ ИГРА"); color: hub.mintInk; font.pixelSize: 12; font.letterSpacing: 1.8; font.weight: Font.DemiBold }
                    LabelText { width: parent.width; wrapMode: Text.Wrap; text: hub.hero === "home" ? hub.tr("Играйте вместе") : hub.tr("Выбери роль"); font.weight: Font.DemiBold; font.pixelSize: hub.slim ? 30 : 40; font.letterSpacing: -1 }
                    LabelText { width: parent.width; text: hub.hero === "home" ? hub.tr("Создайте сеанс со своей консоли или подключитесь к другу. Друзья из списка подключаются одной кнопкой, без кодов.") : hub.tr("Если Xbox подключён к этому ПК, выбери владельца. Есть код от друга? Заходи как гость."); color: hub.sub; wrapMode: Text.Wrap; font.pixelSize: 15; lineHeight: 1.25 }
                }
                Column {
                    id: guestText
                    visible: hub.hero === "guest"
                    x: hub.slim ? 21 : 34
                    anchors.verticalCenter: parent.verticalCenter
                    width: parent.width * (hub.narrow ? 1 : 0.61) - x*2
                    spacing: 13
                    Row {
                        spacing: 8
                        Spinner { on: hub.busy; anchors.verticalCenter: parent.verticalCenter }
                        LabelText { text: hub.tr("ГОСТЬ · БЕЗ БРАУЗЕРА"); color: hub.mintInk; font.pixelSize: 12; font.letterSpacing: 1.8; font.weight: Font.DemiBold }
                    }
                    HeroTitle {
                        width: parent.width
                        text: hub.gs.phase === "playing" ? (hub.gs.armed ? hub.tr("Вы управляете") : hub.tr("Идёт показ")) : hub.gs.phase === "check" ? hub.tr("Сверьте число") : hub.gs.phase === "resuming" ? hub.tr("Переподключение") : hub.gs.phase === "reply" ? hub.tr("Ответ готов") : hub.guestLive ? hub.tr("Подключение…") : hub.tr("Войти по приглашению")
                        font.pixelSize: hub.slim ? 27 : 36
                    }
                    LabelText {
                        width: parent.width; color: hub.gs.error ? "#ff9d94" : hub.sub; wrapMode: Text.Wrap; maximumLineCount: 4; font.pixelSize: 15; lineHeight: 1.2
                        text: hub.trGo(hub.gs.error || hub.gs.text) || hub.tr("Вставьте приглашение от владельца. Видео и звук игры — прямо в окне Veyra, без браузера.")
                    }
                }
                Column {
                    id: ownText
                    visible: hub.hero === "own"
                    x: hub.slim ? 21 : 34
                    anchors.verticalCenter: parent.verticalCenter
                    width: parent.width * (hub.narrow ? 1 : 0.61) - x*2
                    spacing: 13
                    Row {
                        spacing: 8
                        Spinner { on: hub.busy; anchors.verticalCenter: parent.verticalCenter }
                        LabelText { text: hub.tr("ВЛАДЕЛЕЦ · БЕЗ БРАУЗЕРА"); color: hub.mintInk; font.pixelSize: 12; font.letterSpacing: 1.8; font.weight: Font.DemiBold }
                    }
                    HeroTitle {
                        width: parent.width
                        text: hub.ow.phase === "live" ? (hub.ow.armed ? hub.tr("Управление у друга") : hub.tr("Идёт показ")) : hub.ow.phase === "check" ? hub.tr("Сверьте число") : hub.ow.phase === "starting" ? hub.tr("Запуск видео…") : hub.ow.phase === "resuming" ? hub.tr("Переподключение") : hub.ow.phase === "invite" ? hub.tr("Приглашение готово") : hub.ow.phase === "connecting" ? hub.tr("Подключение…") : hub.ow.phase === "waiting" || hub.ow.phase === "opening" ? hub.tr("Комната открыта") : hub.tr("Пригласить друга")
                        font.pixelSize: hub.slim ? 27 : 36
                    }
                    LabelText {
                        width: parent.width; color: hub.ow.error ? "#ff9d94" : hub.sub; wrapMode: Text.Wrap; maximumLineCount: 4; font.pixelSize: 15; lineHeight: 1.2
                        text: hub.trGo(hub.ow.error || hub.ow.text) || hub.tr("Комната прямо из Veyra: видео Native RTP с кадра Veyra, звук игры и управление Xbox без панели в браузере.")
                    }
                }
                Column {
                    id: ownerText
                    visible: hub.hero === "devices"
                    x: hub.slim ? 21 : 34
                    width: parent.width - x*2
                    anchors.verticalCenter: parent.verticalCenter
                    spacing: 13
                    Row {
                        spacing: 8
                        Rectangle { width:8; height:8; radius:4; anchors.verticalCenter: parent.verticalCenter; color: veyra.running ? hub.mint : hub.hair }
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
                                    color: modelData.done ? hub.ink : "transparent"
                                    border.color: modelData.done ? hub.ink : hub.dim
                                    anchors.verticalCenter: parent.verticalCenter
                                    LabelText { anchors.centerIn: parent; text: modelData.done ? "✓" : modelData.n; font.pixelSize: 11; font.weight: Font.DemiBold; color: modelData.done ? hub.paper : hub.sub }
                                }
                                LabelText { text: modelData.t; font.pixelSize: 13; color: modelData.done ? hub.ink : hub.sub; anchors.verticalCenter: parent.verticalCenter }
                                LabelText { visible: index < 2; text: "—"; color: hub.dim; font.pixelSize: 13; anchors.verticalCenter: parent.verticalCenter; leftPadding: 2; rightPadding: 2 }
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
                objectName: "chooseGrid"
                visible: hub.section === "home" || (hub.section === "play" && !hub.guesting && !hub.owning)
                Layout.fillWidth: true
                columns: hub.narrow ? 1 : hub.section !== "home" ? 2 : hub.slim ? 1 : 3
                columnSpacing: 14
                rowSpacing: 12
                Tile { objectName:"chooseHost"; glyph:"cast"; art:"owner"; text: hub.section === "home" ? hub.tr("Создать сеанс") : hub.tr("Я владелец"); hint:hub.tr("Настроить Xbox и пригласить друга"); enabled: hub.nativeGuest; onClicked: hub.startOwner() }
                Tile { objectName:"chooseGuest"; glyph:"gamepad"; art:"guest"; tint:"#b8b1ff"; text: hub.section === "home" ? hub.tr("Подключиться") : hub.tr("Я гость"); hint:hub.tr("Вставить приглашение и проверить геймпад"); enabled: hub.nativeGuest; onClicked: hub.startGuest() }
                Tile { objectName:"padCheck"; visible: hub.section === "home"; enabled: hub.nativeGuest; glyph:"gamepad"; art:"pad"; tint:"#f3ca93"; text:hub.tr("Проверка геймпада"); hint:hub.tr("Видно каждую кнопку, стики и курки"); onClicked: hub.go("pad") }
            }
            GuestPanel { visible: hub.section === "play" && hub.guesting; Layout.fillWidth: true }
            Card {
                objectName: "padCheckCard"
                visible: hub.section === "pad"
                Layout.fillWidth: true
                Layout.preferredHeight: checkCol.implicitHeight + 40
                Column {
                    id: checkCol
                    anchors.fill: parent; anchors.margins: 20; spacing: 10
                    PadCheck { id: padCheckLocal; width: parent.width }
                    Timer { id: rumbleCheck; interval: 450; onTriggered: hub.guestCall({op:"state"}) }
                    PadTuning { width: parent.width; visible: !!hub.localPad && hub.section === "pad" }
                    PadGraphs { width: parent.width; visible: !!hub.localPad }
                    Flow {
                        width: parent.width; spacing: 6
                        Btn { flat: true; glyph: "gamepad"; text: hub.tr("Тест вибрации"); enabled: !!hub.localPad; onClicked: { hub.guestCall({ op: "rumble" }); padCheckLocal.shake(); rumbleCheck.restart() } }
                        Btn {
                            visible: (hub.padLocal.pads || []).length > 1 || (!hub.localPad && (hub.padLocal.pads || []).length > 0); flat: true; glyph: "right"; text: hub.tr("Другой геймпад")
                            onClicked: {
                                const pads = hub.padLocal.pads, cur = hub.localPad ? pads.findIndex(x => x.slot === hub.localPad.slot) : -1
                                hub.guestCall({ op: "slot", slot: pads[(cur + 1) % pads.length].slot })
                            }
                        }
                        Btn { flat: true; glyph: "x"; text: hub.tr("Закрыть"); onClicked: { hub.checking = false; hub.go("home") } }
                    }
                }
            }
            Card {
                objectName: "friendsCard"
                visible: hub.nativeGuest && (hub.section === "home" || hub.section === "friends")
                Layout.fillWidth: true
                Layout.preferredHeight: friendsCol.implicitHeight + 36
                FriendsList { id: friendsCol; anchors.fill: parent; anchors.margins: 18 }
            }
            OwnerPanel { visible: hub.section === "play" && hub.owning; Layout.fillWidth: true }
            DevicesPage { visible: hub.section === "devices"; Layout.fillWidth: true }
            VideoPage { visible: hub.section === "video"; Layout.fillWidth: true }
            NetPage { visible: hub.section === "net"; Layout.fillWidth: true }
            DiagPage { visible: hub.section === "diag"; Layout.fillWidth: true }
            TogetherScreens.SettingsPage { visible: hub.section === "settings"; Layout.fillWidth: true }
            UpdatesPage { visible: hub.section === "updates"; Layout.fillWidth: true }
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
            // 11.2: the video takes its new size at once (VTPlay moves its window
            // once); only the bar below animates into the space
            anchors { left: parent.left; right: parent.right; top: parent.top; bottom: parent.bottom; bottomMargin: bar.shown ? 58 : 8 }
            onWidthChanged: Qt.callLater(hub.sendView)
            onHeightChanged: Qt.callLater(hub.sendView)
            LabelText { anchors.centerIn: parent; text: hub.tr("ждём кадры"); color: "#6b737c"; font.pixelSize: 14 }
        }
        // 11.0: the bar can hide to a thin strip; pointing at the strip brings it
        // back (the video is a window of its own, so the bar cannot float over it)
        Rectangle {
            id: bar
            objectName: "stageBar"
            readonly property bool shown: !hub.barHidden || peek
            property bool peek: false
            anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
            height: shown ? 58 : 8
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
                anchors { left: parent.left; right: parent.right; top: parent.top; leftMargin: 18; rightMargin: 12 }
                height: 58
                spacing: 14
                Rectangle { width: 8; height: 8; radius: 4; color: hub.gs.armed ? hub.mint : hub.hair }
                LabelText {
                    Layout.fillWidth: true; elide: Text.ElideRight; font.pixelSize: 13; color: hub.sub
                    text: (hub.gs.armed ? hub.tr("Вы управляете") : hub.tr("Управление у владельца.")) + "  ·  " + (hub.gs.frames ? Math.round(hub.gs.fps) + hub.tr(" к/с · ") + (hub.gs.rate || 0).toFixed(1) + hub.tr(" Мбит/с") : hub.tr("ждём кадры")) + (hub.gs.rtt ? "  ·  RTT " + hub.gs.rtt + hub.tr(" мс") : "")
                }
                Btn { visible: !!hub.gs.audio; flat: true; implicitHeight: 36; glyph: "music"; text: hub.width < 950 ? (hub.gs.muted ? "+" : "−") : hub.gs.muted ? hub.tr("Включить звук") : hub.tr("Выключить звук"); onClicked: hub.guestCall({ op: "audio", mute: !hub.gs.muted }) }
                Btn { text: "F3"; implicitHeight: 36; highlight: hub.gameHud; Accessible.name: hub.en ? "Statistics" : "Статистика"; onClicked: hub.gameHud = !hub.gameHud }
                Btn { objectName: "stageDown"; visible: hub.width >= 1100 && !hub.compact; flat: true; implicitHeight: 36; glyph: "sliders"; text: hub.tr("Качество ниже"); onClicked: hub.guestCall({ op: "quality", dir: "down" }) }
                Btn { objectName: "stageUp"; visible: hub.width >= 1100 && !hub.compact; flat: true; implicitHeight: 36; text: hub.tr("Выше"); onClicked: hub.guestCall({ op: "quality", dir: "up" }) }
                Btn { objectName: "stageFriend"; visible: !!hub.fr.incoming; highlight: true; implicitHeight: 36; glyph: "right"; text: hub.tr("Принять в друзья ") + "«" + (hub.fr.incoming || "") + "»"; onClicked: hub.frCall({ op: "friend-accept", on: true }) }
                Btn { objectName: "stageHide"; flat: true; implicitHeight: 36; text: hub.barHidden ? hub.tr("Закрепить") : hub.tr("Скрыть"); Accessible.name: hub.barHidden ? hub.tr("Закрепить панель") : hub.tr("Скрыть панель"); onClicked: { hub.barHidden = !hub.barHidden; bar.peek = false } }
                Btn { flat: true; implicitHeight: 36; glyph: "settings"; text: hub.tr("Подробности"); onClicked: hub.details = true }
                Btn { objectName: "stageEnd"; implicitHeight: 36; glyph: "x"; text: hub.tr("Завершить"); onClicked: hub.guestCall({ op: "stop" }) }
            }
        }
    }
}
