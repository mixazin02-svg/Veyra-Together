'use strict'
// 9.3.2 design layer. It only reads the panel's state and drives existing
// controls by their ids: session overlay, connection steps, check digits,
// toasts, the friend's controller for the owner, network graphs, the
// player settings drawer, theme, accent and accessibility options.
window.ui93 = (() => {
  const el = (tag, cls, text) => {
    const e = document.createElement(tag)
    if (cls) e.className = cls
    if (text != null) e.textContent = text
    return e
  }
  const svg = (body) =>
    '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">' + body + '</svg>'
  const icons = {
    sound: svg('<path d="M11 5 6 9H2v6h4l5 4z"/><path d="M15.5 8.5a5 5 0 0 1 0 7M19 5a10 10 0 0 1 0 14"/>'),
    muted: svg('<path d="M11 5 6 9H2v6h4l5 4z"/><path d="m22 9-6 6M16 9l6 6"/>'),
    stats: svg('<path d="M3 3v18h18"/><path d="m7 15 4-5 3 3 5-7"/>'),
    gear: svg('<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>'),
    full: svg('<path d="M8 3H5a2 2 0 0 0-2 2v3M21 8V5a2 2 0 0 0-2-2h-3M3 16v3a2 2 0 0 0 2 2h3M16 21h3a2 2 0 0 0 2-2v-3"/>'),
    end: svg('<path d="M18.4 5.6a9 9 0 1 1-12.8 0"/><path d="M12 2v10"/>'),
    palette: svg('<circle cx="13.5" cy="6.5" r="1.2"/><circle cx="17.5" cy="10.5" r="1.2"/><circle cx="8.5" cy="7.5" r="1.2"/><circle cx="6.5" cy="12.5" r="1.2"/><path d="M12 2C6.5 2 2 6.5 2 12s4.5 10 10 10c.9 0 1.7-.8 1.7-1.7 0-.4-.2-.8-.4-1.1-.3-.3-.4-.7-.4-1.1 0-.9.8-1.7 1.7-1.7h2c3.1 0 5.6-2.5 5.6-5.6C22 6 17.5 2 12 2z"/>'),
    ok: svg('<path d="M20 6 9 17l-5-5"/>'),
    warn: svg('<path d="m21.7 18-8-14a2 2 0 0 0-3.4 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.7-3z"/><path d="M12 9v4M12 17h.01"/>'),
    info: svg('<circle cx="12" cy="12" r="10"/><path d="M12 16v-4M12 8h.01"/>'),
    close: svg('<path d="M18 6 6 18M6 6l12 12"/>'),
  }

  // ---- preferences: theme, accent, size, contrast, motion -------------
  const prefKey = 'vt932View'
  const prefs = Object.assign({ theme: 'dark', accent: 'mint', large: false, contrast: false, calm: false }, (() => {
    try { return JSON.parse(localStorage.getItem(prefKey) || '{}') } catch { return {} }
  })())
  const accents = { mint: 'Мятный', blue: 'Синий', violet: 'Фиолетовый', amber: 'Янтарный' }
  function apply() {
    const root = document.documentElement
    root.dataset.theme = prefs.theme === 'light' ? 'light' : 'dark'
    root.dataset.accent = accents[prefs.accent] ? prefs.accent : 'mint'
    root.classList.toggle('large', !!prefs.large)
    root.classList.toggle('contrast', !!prefs.contrast)
    root.classList.toggle('calm', !!prefs.calm)
    localStorage.setItem(prefKey, JSON.stringify(prefs))
    lastPad = ''
    pushView()
    syncMenu()
  }
  let syncMenu = () => {}
  // The Qt screen and VTPlay follow the panel's look through the bridge.
  const accentHex = { mint: '9af4c0', blue: '9cc3ff', violet: 'c4b2ff', amber: 'ffcf86' }
  let viewTimer = 0
  function pushView() {
    clearTimeout(viewTimer)
    viewTimer = setTimeout(() => {
      if (typeof browserGuest === 'undefined' || browserGuest || typeof key === 'undefined') return
      fetch('/view', {
        method: 'POST',
        headers: { 'X-VC': key },
        body: JSON.stringify({
          theme: prefs.theme === 'light' ? 'light' : 'dark',
          accent: accentHex[prefs.accent] ? prefs.accent : 'mint',
          color: accentHex[prefs.accent] || accentHex.mint,
          lang: localStorage.getItem('vt932Lang') === 'en' ? 'en' : 'ru',
        }),
      }).catch(() => {})
    }, 300)
  }
  function view(patch) {
    Object.assign(prefs, patch || {})
    apply()
    return { ...prefs }
  }
  function viewMenu() {
    const open = el('button', 'iconButton', '')
    open.id = 'viewOpen'
    open.type = 'button'
    open.title = 'Вид: тема, цвет, размер текста'
    open.setAttribute('aria-label', open.title)
    open.setAttribute('aria-expanded', 'false')
    open.innerHTML = icons.palette
    const menu = el('div', 'popover')
    menu.id = 'viewMenu'
    menu.hidden = true
    menu.setAttribute('role', 'dialog')
    menu.setAttribute('aria-label', 'Вид')
    menu.append(el('h3', '', 'Вид'))
    const seg = (label, options, key) => {
      const row = el('div', 'seg')
      row.append(el('small', '', label))
      const group = el('div', 'segGroup')
      group.setAttribute('role', 'radiogroup')
      group.setAttribute('aria-label', label)
      group.dataset.key = key
      if (key === 'lang') group.dataset.i18nSkip = ''
      for (const [value, title] of Object.entries(options)) {
        const b = el('button', 'segItem', title)
        b.type = 'button'
        b.dataset.value = value
        if (key === 'accent') b.dataset.swatch = value
        b.setAttribute('role', 'radio')
        b.onclick = () => {
          if (key === 'lang') {
            window.vtI18n?.set(value)
            pushView()
          } else {
            prefs[key] = value
            apply()
          }
          sync()
        }
        group.append(b)
      }
      row.append(group)
      menu.append(row)
    }
    const flag = (label, key, hint) => {
      const l = el('label', 'allow')
      const box = el('input')
      box.type = 'checkbox'
      box.dataset.key = key
      box.onchange = () => {
        prefs[key] = box.checked
        apply()
      }
      l.append(box, label)
      if (hint) l.title = hint
      menu.append(l)
    }
    seg('Тема', { dark: 'Тёмная', light: 'Светлая' }, 'theme')
    seg('Цвет акцента', accents, 'accent')
    seg('Язык · Language', { ru: 'Русский', en: 'English' }, 'lang')
    flag('Крупный текст', 'large', 'Увеличивает всю панель на 15 %')
    flag('Высокий контраст', 'contrast', 'Яркие границы и текст, заметная рамка фокуса')
    flag('Без анимаций', 'calm', 'Останавливает движение на схемах и переходы')
    function sync() {
      for (const b of menu.querySelectorAll('.segItem')) {
        const key = b.parentElement.dataset.key
        const now = key === 'lang' ? (localStorage.getItem('vt932Lang') === 'en' ? 'en' : 'ru') : prefs[key]
        b.setAttribute('aria-checked', String(now === b.dataset.value))
      }
      for (const box of menu.querySelectorAll('input[data-key]')) box.checked = !!prefs[box.dataset.key]
    }
    syncMenu = sync
    sync()
    open.onclick = (e) => {
      e.stopPropagation()
      menu.hidden = !menu.hidden
      open.setAttribute('aria-expanded', String(!menu.hidden))
    }
    menu.onclick = (e) => e.stopPropagation()
    document.addEventListener('click', () => {
      if (!menu.hidden) {
        menu.hidden = true
        open.setAttribute('aria-expanded', 'false')
      }
    })
    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape' && !menu.hidden) {
        menu.hidden = true
        open.focus()
      }
    })
    $('ping').before(open)
    open.after(menu)
  }

  // ---- toasts ---------------------------------------------------------
  const tray = el('div', 'toasts')
  tray.setAttribute('aria-live', 'polite')
  document.body.append(tray)
  const helps = [
    [/PeerJS|Сервер недоступен|сигнал/i, 'Нет связи с сервером встреч. Владелец может нажать «Если код не работает» и отправить приглашение VC3 без сервера.'],
    [/занят|NotReadable|Видеовход/i, 'Карту захвата держит другая программа. Закрой её (OBS, камера Windows) и нажми «Предпросмотр» ещё раз.'],
    [/разрешени|NotAllowed|доступа к (камере|аудио)/i, 'Открой «Параметры Windows → Конфиденциальность» и разреши доступ к камере и микрофону для приложений.'],
    [/WebView2/i, 'Установи Microsoft WebView2 Runtime и перезапусти Veyra.'],
    [/NAT|связать два ПК|TURN/i, 'Прямой путь не найден. В «Настройках сети» выбери TURN или попробуй другую сеть.'],
    [/Xbox V2|Xbox/i, 'Проверь, что в Veyra открыт плеер Xbox V2 и консоль в сети.'],
  ]
  let lastToast = ''
  function toast(kind, text, help, opts = {}) {
    if (!text || text === lastToast) return
    lastToast = text
    setTimeout(() => {
      if (lastToast === text) lastToast = ''
    }, 4000)
    const card = el('div', 'toast ' + kind)
    card.setAttribute('role', kind === 'error' ? 'alert' : 'status')
    const icon = el('span', 'toastIcon')
    icon.innerHTML = kind === 'error' ? icons.warn : kind === 'ok' ? icons.ok : icons.info
    const body = el('div', 'toastBody')
    body.append(el('b', '', text))
    if (help) body.append(el('small', '', help))
    const actions = opts.actions || (kind === 'error' && window.assist ? [['Сохранить отчёт', () => window.assist.report(text)]] : [])
    if (actions.length) {
      const row = el('div', 'toastActions')
      for (const [label, fn] of actions) {
        const b = el('button', 'toastAction', label)
        b.type = 'button'
        b.onclick = () => {
          fn()
          close()
        }
        row.append(b)
      }
      body.append(row)
    }
    const x = el('button', 'toastClose')
    x.type = 'button'
    x.setAttribute('aria-label', 'Закрыть')
    x.innerHTML = icons.close
    const close = () => {
      card.classList.add('leaving')
      setTimeout(() => card.remove(), 220)
    }
    x.onclick = close
    card.append(icon, body, x)
    tray.append(card)
    while (tray.children.length > 3) tray.firstElementChild.remove()
    if (!opts.sticky) setTimeout(close, opts.ms || (kind === 'error' ? 12000 : 5000))
    return card
  }
  const watch = (id, fn) => {
    const node = $(id)
    if (node) new MutationObserver(() => fn(node.textContent.trim())).observe(node, { childList: true, characterData: true, subtree: true })
  }
  const helpFor = (text) => helps.find(([re]) => re.test(text))?.[1]
  watch('error', (text) => {
    $('error').classList.toggle('shown', !!text)
    if (text && text !== 'Сеанс завершён.') toast('error', text, helpFor(text))
  })
  watch('info', (text) => {
    if (/восстановлен|Управление передано|Ты управляешь|Идёт показ|Показ начался|Связь восстановлена/i.test(text)) toast('ok', text.split('. ')[0])
  })
  watch('padState', (text) => {
    if (/Связь прервалась/.test(text)) toast('info', text)
  })

  // ---- check digits ---------------------------------------------------
  function checkDigits() {
    const box = $('checkBox'),
      src = $('check')
    if (!box || !src) return
    const cells = el('span', 'digits')
    cells.setAttribute('aria-hidden', 'true')
    src.after(cells)
    src.classList.add('srOnly')
    const paint = () => {
      const t = src.textContent.replace(/\s/g, '')
      cells.replaceChildren(...[...t].map((c) => el('i', '', c)))
    }
    new MutationObserver(paint).observe(src, { childList: true, characterData: true, subtree: true })
    paint()
    const badge = el('span', 'keyBadge', 'ключ ✓')
    badge.title = 'Сверка подтверждена ключом прошлого сеанса'
    box.append(badge)
  }

  // ---- connection steps -------------------------------------------------
  const stepNames = ['Друг на связи', 'Защищённый канал', 'Сверка', 'Видео', 'Управление']
  let stepList
  function steps() {
    stepList = el('ol', 'steps')
    stepList.id = 'steps'
    stepList.setAttribute('aria-label', 'Ход подключения')
    stepNames.forEach((name, i) => {
      const li = el('li')
      li.append(el('span', 'dot', String(i + 1)), el('span', 'stepName', name))
      stepList.append(li)
    })
    $('checkBox').after(stepList)
  }
  function stepState() {
    if (!stepList || $('session').hidden) return
    let reached = 0
    try {
      const linkOpen = !!link?.open
      const secured = linkOpen && pc?.connectionState === 'connected'
      const checked = secured && (ready || approved || resumed)
      reached = ready && armed ? 5 : ready ? 4 : checked ? 3 : secured ? 2 : linkOpen ? 1 : 0
      if (ending) reached = -1
    } catch {}
    const items = stepList.children
    for (let i = 0; i < items.length; i++) {
      items[i].className = reached < 0 ? 'off' : i < reached ? 'done' : i === reached ? 'now' : ''
      items[i].firstElementChild.innerHTML = i < reached ? icons.ok : String(i + 1)
    }
    stepList.dataset.stage = String(reached)
    document.body.classList.toggle('playing', ready && !ending)
  }

  // ---- overlay on the video: chips and an auto-hiding toolbar -----------
  let chips, bar
  function overlay() {
    const screen = $('screen')
    const layer = el('div', 'overlay')
    chips = el('div', 'chips')
    bar = el('div', 'ovBar')
    bar.setAttribute('role', 'toolbar')
    bar.setAttribute('aria-label', 'Управление показом')
    const tool = (name, label, run, cls = '') => {
      const b = el('button', 'ovButton ' + cls)
      b.type = 'button'
      b.dataset.tool = name
      b.title = label
      b.setAttribute('aria-label', label)
      b.innerHTML = icons[name] + '<span>' + label + '</span>'
      b.onclick = (e) => {
        e.stopPropagation()
        run()
      }
      bar.append(b)
      return b
    }
    tool('sound', 'Звук', () => $('mute').click(), 'guestOnly')
    tool('stats', 'Статистика', () => $('hudButton').click())
    tool('gear', 'Настройки игрока', () => drawer(true), 'guestOnly')
    tool('full', 'Весь экран', () => $('full').onclick?.())
    tool('end', 'Завершить', () => $('end').click(), 'danger')
    layer.append(chips, bar)
    screen.append(layer)
    graph = el('canvas', 'netGraph')
    graph.width = 720
    graph.height = 300
    graph.hidden = true
    graph.setAttribute('aria-label', 'Графики RTT и битрейта за минуту')
    screen.append(graph)
    let timer
    const wake = () => {
      screen.classList.remove('idle')
      clearTimeout(timer)
      timer = setTimeout(() => screen.classList.add('idle'), 2600)
    }
    screen.addEventListener('mousemove', wake)
    screen.addEventListener('pointerdown', wake)
    screen.addEventListener('focusin', wake)
    wake()
    const muteSync = () => {
      const muted = $('video').muted
      const b = bar.querySelector('[data-tool=sound]')
      b.innerHTML = (muted ? icons.muted : icons.sound) + '<span>' + (muted ? 'Включить звук' : 'Выключить звук') + '</span>'
      b.setAttribute('aria-label', muted ? 'Включить звук' : 'Выключить звук')
    }
    $('video').addEventListener('volumechange', muteSync)
    muteSync()
    new MutationObserver(() => {
      graph.hidden = $('hud').hidden
      drawGraph()
    }).observe($('hud'), { attributes: true, attributeFilter: ['hidden'] })
  }
  function chip(text, cls = '') {
    const c = el('span', 'chip ' + cls, text)
    return c
  }

  // ---- telemetry: chips and a one-minute graph ---------------------------
  const series = { rtt: [], rate: [] }
  let graph
  function telemetry(lines) {
    const rtt = parseInt(($('ping').textContent.match(/(\d+)\s*(?:мс|ms)/) || [])[1])
    const find = (re) => lines.find((l) => re.test(l))
    const fps = find(/ FPS$/),
      rate = find(/Мбит\/с$/),
      loss = find(/^Потери /),
      route = find(/^(Напрямую|Через TURN)$/)
    if (Number.isFinite(rtt)) series.rtt.push(rtt)
    const mbps = rate && parseFloat(rate.replace(',', '.').match(/[\d.]+/)?.[0])
    if (Number.isFinite(mbps)) series.rate.push(mbps)
    for (const k in series) while (series[k].length > 38) series[k].shift()
    const level = health(rtt, fps && parseFloat(fps), loss && parseFloat(loss.slice(7)), route)
    if (chips) {
      const list = [chip(level.title, 'health ' + level.kind)]
      list[0].title = level.why
      if (Number.isFinite(rtt)) list.push(chip(rtt + ' мс', rtt > 80 ? 'warn' : 'good'))
      if (fps) list.push(chip(fps))
      if (rate) list.push(chip(rate))
      if (loss && parseFloat(loss.slice(7)) > 1) list.push(chip(loss, 'warn'))
      if (route) list.push(chip(route, route === 'Через TURN' ? 'muted' : ''))
      chips.replaceChildren(...list)
    }
    drawGraph()
  }
  // ---- one word about the connection, with the reason and advice ------------
  const healthWords = { good: 'Связь: отлично', fair: 'Связь: терпимо', bad: 'Связь: плохо' }
  let badRun = 0,
    adviceAt = 0,
    lastHealth = { kind: 'good', title: healthWords.good, why: '' }
  function health(rtt, fps, loss, route) {
    const bad = [],
      fair = []
    if (Number.isFinite(rtt)) (rtt > 120 ? bad : rtt > 60 ? fair : []).push('задержка ' + rtt + ' мс')
    if (Number.isFinite(loss)) (loss > 3 ? bad : loss > 1 ? fair : []).push('потери ' + loss + ' %')
    if (Number.isFinite(fps) && fps > 0) (fps < 25 ? bad : fps < 50 ? fair : []).push(fps + ' кадров/с')
    if (route === 'Через TURN') fair.push('идёт через TURN-сервер')
    const kind = bad.length ? 'bad' : fair.length ? 'fair' : 'good'
    const why = [...bad, ...fair].join(', ')
    lastHealth = { kind, title: healthWords[kind], why: why ? 'Причина: ' + why : 'Задержка и потери в норме' }
    const pill = $('health')
    if (pill) {
      pill.className = 'health ' + kind
      pill.textContent = healthWords[kind]
      pill.title = lastHealth.why
      pill.hidden = false
    }
    badRun = kind === 'bad' ? badRun + 1 : 0
    if (badRun >= 3 && Date.now() - adviceAt > 90000) {
      adviceAt = Date.now()
      const fix = typeof host !== 'undefined' && host
        ? 'Выберите пресет «Слабый интернет» перед следующим показом или подключите ПК кабелем.'
        : 'Попросите владельца выбрать пресет «Слабый интернет». Помогает и кабель вместо Wi-Fi.'
      toast('info', 'Связь плохая: ' + why, fix, { ms: 10000 })
    }
    return lastHealth
  }
  function drawGraph() {
    if (!graph || graph.hidden) return
    const g = graph.getContext('2d')
    const w = 360,
      h = 150
    g.setTransform(2, 0, 0, 2, 0, 0)
    g.clearRect(0, 0, w, h)
    const css = getComputedStyle(document.documentElement)
    const accent = css.getPropertyValue('--accent').trim() || '#9af4c0'
    const plot = (data, y0, hgt, color, label, unit) => {
      g.fillStyle = 'rgba(255,255,255,.55)'
      g.font = '600 12px "Segoe UI",system-ui,sans-serif'
      g.textBaseline = 'top'
      const last = data[data.length - 1]
      const line = label + (last != null ? ' · ' + (Math.round(last * 10) / 10) + ' ' + unit : '')
      g.fillText(window.vtI18n ? window.vtI18n.tr(line) : line, 10, y0)
      if (data.length < 2) return
      const max = Math.max(...data) * 1.15 || 1
      const top = y0 + 18,
        span = hgt - 24
      g.beginPath()
      data.forEach((v, i) => {
        const x = 10 + (i * (w - 20)) / 37,
          y = top + span - (v / max) * span
        i ? g.lineTo(x, y) : g.moveTo(x, y)
      })
      g.strokeStyle = color
      g.lineWidth = 2
      g.stroke()
      g.lineTo(10 + ((data.length - 1) * (w - 20)) / 37, top + span)
      g.lineTo(10, top + span)
      g.closePath()
      const fill = g.createLinearGradient(0, top, 0, top + span)
      fill.addColorStop(0, color + '55')
      fill.addColorStop(1, color + '00')
      g.fillStyle = fill
      g.fill()
    }
    plot(series.rtt, 6, 70, '#9cb4ff', 'RTT', 'мс')
    plot(series.rate, 78, 70, accent.length === 7 ? accent : '#9af4c0', 'Битрейт', 'Мбит/с')
  }

  function healthPill() {
    const end = $('end')
    if (!end || $('health')) return
    const pill = el('span', 'health good', healthWords.good)
    pill.id = 'health'
    pill.hidden = true
    pill.setAttribute('role', 'status')
    end.before(pill)
  }
  // ---- player settings drawer for the guest -------------------------------
  let backdrop
  function drawer(open) {
    document.body.classList.toggle('drawerOpen', open)
    if (open) $('guestTools').querySelector('.drawerHead button')?.focus()
  }
  function makeDrawer() {
    const tools = $('guestTools')
    tools.classList.add('drawer')
    // fixed panels escape any animated ancestor
    document.body.append(tools)
    tools.setAttribute('aria-label', 'Настройки игрока')
    const head = el('div', 'drawerHead')
    head.append(el('h2', '', 'Настройки игрока'))
    const x = el('button', 'iconButton')
    x.type = 'button'
    x.setAttribute('aria-label', 'Закрыть настройки')
    x.innerHTML = icons.close
    x.onclick = () => drawer(false)
    head.append(x)
    tools.prepend(head)
    backdrop = el('div', 'backdrop')
    backdrop.onclick = () => drawer(false)
    document.body.append(backdrop)
    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape' && document.body.classList.contains('drawerOpen')) drawer(false)
    })
    // A line under the video keeps the controller name and the button visible.
    const under = el('div', 'underScreen')
    under.id = 'underScreen'
    const open = el('button', 'ghost')
    open.type = 'button'
    open.innerHTML = icons.gear + 'Настройки игрока'
    open.onclick = () => drawer(true)
    under.append($('input'), open)
    $('screen').after(under)
  }

  // ---- the friend's controller on the owner's side -------------------------
  let friendCanvas,
    friendState = null,
    lastPad = '',
    padFrame = 0
  function friendPad() {
    const panel = $('inputPanel')
    if (!panel) return
    const wrap = el('div', 'friendPad')
    friendCanvas = el('canvas')
    friendCanvas.width = 640
    friendCanvas.height = 420
    friendCanvas.setAttribute('aria-label', 'Нажатия друга')
    wrap.append(friendCanvas, el('small', '', 'Так друг держит геймпад сейчас'))
    panel.prepend(wrap)
    paintFriend()
  }
  // Packet: buttons u16 (Xbox report bit order), LT u8, RT u8, LX LY RX RY i16 (Y up).
  const bitToPad = { 0: 12, 1: 13, 2: 14, 3: 15, 4: 9, 5: 8, 6: 10, 7: 11, 8: 4, 9: 5, 12: 0, 13: 1, 14: 2, 15: 3 }
  function friendInput(buffer) {
    if (!friendCanvas || buffer.byteLength < 12) return
    const v = new DataView(ArrayBuffer.isView(buffer) ? buffer.buffer : buffer),
      bits = v.getUint16(0, true)
    const values = new Array(16).fill(0)
    for (const [bit, i] of Object.entries(bitToPad)) if (bits & (1 << bit)) values[i] = 1
    values[6] = v.getUint8(2) / 255
    values[7] = v.getUint8(3) / 255
    const axes = [4, 6, 8, 10].map((o, i) => (v.getInt16(o, true) / 32767) * (i % 2 ? -1 : 1))
    friendState = { values, axes, at: performance.now() }
    if (!padFrame) padFrame = requestAnimationFrame(paintFriend)
  }
  function paintFriend() {
    padFrame = 0
    if (!friendCanvas || typeof padArt === 'undefined') return
    const s = friendState && performance.now() - friendState.at < 1500 ? friendState : null
    const key = s ? s.values.map((x) => Math.round(x * 20)).join() + s.axes.map((x) => Math.round(x * 40)).join() : 'idle'
    if (key === lastPad) return
    lastPad = key
    padArt.draw(friendCanvas.getContext('2d'), friendCanvas, 'classic', 'xbox', labelSets.xbox, s ? s.axes : [0, 0, 0, 0], (i) => (s ? s.values[i] : 0))
    friendCanvas.parentElement.classList.toggle('live', !!s)
  }

  // ---- start --------------------------------------------------------------
  apply()
  viewMenu()
  checkDigits()
  steps()
  overlay()
  healthPill()
  makeDrawer()
  friendPad()
  setInterval(() => {
    stepState()
    if (friendState && performance.now() - friendState.at > 1500) paintFriend()
  }, 400)
  stepState()
  return { telemetry, friendInput, toast, drawer, view, health: () => ({ ...lastHealth }), series: () => ({ rtt: [...series.rtt], rate: [...series.rate] }) }
})()
