// SPDX-License-Identifier: GPL-3.0-only
// 9.3.2 assistance layer: first-run wizard, quality presets, an "Advanced"
// fold, update check, problem report, recent sessions, a session menu on the
// gamepad and a help sheet. It only reads and clicks the panel's own
// controls, so app.js keeps all session logic.
window.assist = (() => {
  const $ = (id) => document.getElementById(id)
  const el = (tag, cls, text) => {
    const n = document.createElement(tag)
    if (cls) n.className = cls
    if (text != null) n.textContent = text
    return n
  }
  const button = (text, cls, fn) => {
    const b = el('button', cls, text)
    b.type = 'button'
    if (fn) b.onclick = fn
    return b
  }
  const store = {
    get(k, d) {
      try {
        const v = JSON.parse(localStorage.getItem(k))
        return v ?? d
      } catch {
        return d
      }
    },
    set: (k, v) => localStorage.setItem(k, JSON.stringify(v)),
  }
  const toast = (...a) => window.ui93?.toast(...a)
  const owner = () => typeof host !== 'undefined' && host
  const guestOnly = typeof browserGuest !== 'undefined' && browserGuest
  const VERSION = '11.10.1-alpha.1'
  const icon = (d) => `<svg viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${d}</svg>`
  const icons = {
    help: icon('<circle cx="12" cy="12" r="10"/><path d="M9.1 9a3 3 0 0 1 5.8 1c0 2-3 3-3 3M12 17h.01"/>'),
    update: icon('<path d="M12 3v12M7 10l5 5 5-5"/><path d="M5 21h14"/>'),
    owner: icon('<rect x="3" y="4" width="18" height="12" rx="2"/><path d="M8 20h8M12 16v4"/>'),
    guest: icon('<path d="M6 11h4M8 9v4M15 12h.01M18 10h.01"/><path d="M17.3 5H6.7a4 4 0 0 0-4 3.6l-.7 6A3 3 0 0 0 5 18c1 0 1.9-.5 2.5-1.3L9 15h6l1.5 1.7A3 3 0 0 0 19 18a3 3 0 0 0 3-3.4l-.7-6A4 4 0 0 0 17.3 5Z"/>'),
    check: icon('<path d="M20 6 9 17l-5-5"/>'),
    xbox: icon('<circle cx="12" cy="12" r="9"/><path d="M8 7c3 2 5 5 8 10M16 7c-3 2-5 5-8 10"/>'),
    pad: icon('<path d="M6 11h4M8 9v4M15 12h.01M18 10h.01"/><rect x="2" y="6" width="20" height="12" rx="6"/>'),
    link: icon('<path d="M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7"/><path d="M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7"/>'),
  }

  // ---- shared modal sheet -------------------------------------------------
  let openSheet = null
  function sheet(title, cls = '') {
    closeSheet()
    const back = el('div', 'modal ' + cls)
    const card = el('div', 'sheet')
    card.setAttribute('role', 'dialog')
    card.setAttribute('aria-modal', 'true')
    card.setAttribute('aria-label', title)
    const head = el('div', 'sheetHead')
    head.append(el('h2', '', title))
    const x = button('', 'iconButton sheetClose', () => closeSheet())
    x.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M18 6 6 18M6 6l12 12"/></svg>'
    x.setAttribute('aria-label', 'Закрыть')
    head.append(x)
    const body = el('div', 'sheetBody')
    card.append(head, body)
    back.append(card)
    back.onclick = (e) => {
      if (e.target === back) closeSheet()
    }
    document.body.append(back)
    openSheet = { back, card, body, head, onclose: null }
    setTimeout(() => card.querySelector('.primary, button:not(.sheetClose)')?.focus(), 30)
    return openSheet
  }
  function closeSheet() {
    if (!openSheet) return
    const s = openSheet
    openSheet = null
    s.onclose?.()
    s.back.classList.add('leaving')
    setTimeout(() => s.back.remove(), 180)
  }
  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && openSheet) {
      e.preventDefault()
      closeSheet()
    }
  })

  // ---- 1. first-run wizard --------------------------------------------------
  const welcomeKey = 'vt932Welcome'
  function wizard(force = false) {
    if (!force && store.get(welcomeKey, false)) return
    const pickRole = !guestOnly
    let step = 0,
      who = owner() ? 'owner' : 'guest'
    const s = sheet('Добро пожаловать в Veyra Together', 'wizard')
    const dots = el('ol', 'wizDots')
    const page = el('div', 'wizPage')
    const nav = el('div', 'wizNav')
    s.body.append(dots, page, nav)
    let timer = 0
    s.onclose = () => {
      clearInterval(timer)
      store.set(welcomeKey, true)
    }
    const steps = () => (pickRole ? ['role', 'prepare', 'pad', 'go'] : ['prepare', 'pad', 'go'])
    function render() {
      clearInterval(timer)
      const list = steps()
      const id = list[step]
      dots.replaceChildren(
        ...list.map((_, i) => {
          const d = el('li', i < step ? 'done' : i === step ? 'now' : '')
          d.setAttribute('aria-label', 'Шаг ' + (i + 1) + ' из ' + list.length)
          return d
        }),
      )
      page.replaceChildren()
      nav.replaceChildren()
      const next = button(step === list.length - 1 ? 'Готово' : 'Далее', 'primary', () => {
        if (step === list.length - 1) return finishWizard()
        step++
        render()
      })
      if (step > 0) nav.append(button('Назад', 'ghost', () => (step--, render())))
      nav.append(button('Пропустить', 'ghost skip', () => closeSheet()), next)
      if (id === 'role') {
        page.append(
          el('h3', '', 'Кто вы в этой игре?'),
          el('p', 'note', 'Владелец показывает свой Xbox и передаёт управление. Гость смотрит и играет со своего ПК.'),
        )
        const cards = el('div', 'wizRoles')
        for (const [value, title, hint] of [
          ['owner', 'Я владелец', 'Xbox подключён к этому ПК, приглашаю друга'],
          ['guest', 'Я гость', 'У меня есть код или приглашение от друга'],
        ]) {
          const c = button('', 'wizRole' + (who === value ? ' selected' : ''), () => {
            who = value
            $(value === 'owner' ? 'owner' : 'friend')?.click()
            render()
          })
          c.setAttribute('aria-pressed', String(who === value))
          c.innerHTML = icons[value]
          c.append(el('b', '', title), el('small', '', hint))
          cards.append(c)
        }
        page.append(cards)
      } else if (id === 'prepare') {
        if (who === 'owner') {
          page.append(el('h3', '', 'Подготовьте Xbox'))
          const list = el('ul', 'wizList')
          const item = (text, ok) => {
            const li = el('li', ok ? 'ok' : '')
            li.innerHTML = ok ? icons.check : icons.xbox
            li.append(el('span', '', text))
            return li
          }
          const live = el('p', 'wizLive')
          const refresh = () => {
            const state = $('v2State')?.textContent.trim() || 'Проверка'
            const ready = $('v2State')?.classList.contains('ok')
            list.replaceChildren(
              item('Xbox включён, в настройках Xbox разрешена удалённая игра (Remote Play)', false),
              item('В Veyra выбрана карта захвата или окно с игрой', false),
              item('Xbox V2 на связи: ' + state, ready),
            )
            live.textContent = ready ? 'Готово: управление можно будет передать другу.' : 'Для одного просмотра Xbox V2 не нужен — его можно включить позже.'
          }
          refresh()
          timer = setInterval(refresh, 800)
          page.append(list, live)
        } else {
          page.append(
            el('h3', '', 'Что понадобится'),
            el('p', 'note', 'Шесть цифр или приглашение VC3 от владельца, стабильная сеть (лучше кабель) и геймпад. Клавиатура тоже подойдёт.'),
          )
        }
      } else if (id === 'pad') {
        page.append(el('h3', '', 'Проверьте геймпад'))
        const status = el('div', 'wizPad')
        status.innerHTML = icons.pad
        const text = el('span', '', 'Нажмите любую кнопку на геймпаде…')
        status.append(text)
        page.append(status, el('p', 'note', who === 'owner' ? 'Владельцу геймпад нужен только для проверки — играть будет друг.' : 'Подойдут Xbox, PlayStation, Switch Pro и большинство других. Можно играть и с клавиатуры.'))
        const poll = () => {
          const pads = [...(navigator.getGamepads?.() || [])].filter(Boolean)
          const pressed = pads.find((p) => p.buttons.some((b) => b.pressed))
          const pad = pressed || (typeof controller === 'function' ? controller() : null)
          if (pad) {
            status.classList.add('ok')
            status.innerHTML = icons.check
            status.append(el('span', '', 'Геймпад найден: ' + (pad.id || pad.name || 'контроллер')))
            clearInterval(timer)
          }
        }
        timer = setInterval(poll, 150)
      } else if (id === 'go') {
        if (who === 'owner') {
          page.append(
            el('h3', '', 'Пригласите друга'),
            el('p', 'note', 'Панель создаст комнату и покажет шесть цифр. Отправьте их другу в любом мессенджере. Показ и передачу управления вы подтверждаете сами.'),
          )
          next.textContent = 'Пригласить друга'
          next.onclick = () => {
            finishWizard()
            $('create')?.click()
          }
        } else {
          page.append(el('h3', '', 'Подключитесь к другу'), el('p', 'note', 'Вставьте шесть цифр или приглашение VC3.'))
          const input = el('input')
          input.placeholder = 'Код или приглашение'
          input.autocomplete = 'off'
          input.spellcheck = false
          input.className = 'wizCode'
          input.setAttribute('aria-label', 'Код или приглашение')
          page.append(input)
          setTimeout(() => input.focus(), 40)
          next.textContent = 'Подключиться'
          const go = () => {
            const code = input.value.trim()
            if (!code) return input.focus()
            finishWizard()
            $('code').value = code
            $('join')?.click()
          }
          next.onclick = go
          input.onkeydown = (e) => e.key === 'Enter' && go()
        }
      }
    }
    function finishWizard() {
      store.set(welcomeKey, true)
      closeSheet()
    }
    render()
  }

  // ---- 2. quality presets and the "Advanced" fold ----------------------------
  const presets = {
    normal: { title: 'Обычно', hint: 'Авто по тесту сети · баланс', set: { quality: 'auto', priority: 'balanced', codec: 'auto', adaptive: true, nativeSize: '1080', nativeRate: '16', nativeAdaptive: true } },
    fast: { title: 'Минимальная задержка', hint: '720p60 · приоритет отклика', set: { quality: '720', priority: 'response', codec: 'auto', adaptive: true, nativeSize: '720', nativeRate: '12', nativeAdaptive: true } },
    weak: { title: 'Слабый интернет', hint: '720p30 · 3 Мбит/с', set: { quality: 'low', priority: 'response', codec: 'auto', adaptive: true, nativeSize: '720', nativeRate: '5', nativeAdaptive: true } },
  }
  const presetKey = 'vt932Preset'
  let applying = false
  function applyPreset(name) {
    const p = presets[name]
    if (!p) return
    applying = true
    for (const [id, value] of Object.entries(p.set)) {
      const node = $(id)
      if (!node || node.disabled) continue
      if (node.type === 'checkbox') {
        if (node.checked === value) continue
        node.checked = value
      } else {
        if (node.tagName === 'SELECT' && ![...node.options].some((o) => o.value === value && !o.disabled)) continue
        if (node.value === value) continue
        node.value = value
      }
      node.dispatchEvent(new Event('change', { bubbles: true }))
      node.dispatchEvent(new Event('input', { bubbles: true }))
    }
    applying = false
    store.set(presetKey, name)
    markPreset()
  }
  function currentPreset() {
    return Object.entries(presets).find(([, p]) =>
      Object.entries(p.set).every(([id, value]) => {
        const node = $(id)
        if (!node) return true
        return node.type === 'checkbox' ? node.checked === value : node.value === value || (node.tagName === 'SELECT' && ![...node.options].some((o) => o.value === value))
      }),
    )?.[0]
  }
  let presetBox
  function markPreset() {
    if (!presetBox) return
    const now = currentPreset() || 'custom'
    for (const b of presetBox.querySelectorAll('.presetItem')) b.setAttribute('aria-checked', String(b.dataset.preset === now))
    const disabled = $('preview')?.disabled && !$('session')?.hidden
    for (const b of presetBox.querySelectorAll('.presetItem')) b.disabled = !!(disabled || $('quality')?.disabled)
  }
  function presetsAndFold() {
    const media = $('media')
    if (!media || $('presets')) return
    presetBox = el('div', 'presets')
    presetBox.id = 'presets'
    presetBox.setAttribute('role', 'radiogroup')
    presetBox.setAttribute('aria-label', 'Пресет качества')
    for (const [name, p] of Object.entries(presets)) {
      const b = button('', 'presetItem', () => applyPreset(name))
      b.dataset.preset = name
      b.setAttribute('role', 'radio')
      b.append(el('b', '', p.title), el('small', '', p.hint))
      presetBox.append(b)
    }
    const custom = button('', 'presetItem custom', () => (fold.open = true))
    custom.dataset.preset = 'custom'
    custom.setAttribute('role', 'radio')
    custom.append(el('b', '', 'Свои'), el('small', '', 'Ручные настройки ниже'))
    presetBox.append(custom)
    media.querySelector('h2').after(presetBox)
    // rare settings go into "Дополнительно"; the source, sound and preview stay
    const fold = el('details', 'advanced')
    fold.id = 'advanced'
    fold.append(el('summary', '', 'Дополнительно: движок, кодек, качество'))
    const rows = [$('engine'), $('nativeOptions'), $('codec')?.closest('.row'), $('priority')?.closest('.row'), $('quality')?.closest('.row')].filter(Boolean)
    const preview = $('preview')
    const previewRow = el('div', 'row previewRow')
    $('quality').closest('.row').after(previewRow)
    previewRow.append(preview)
    rows[0].before(fold)
    for (const r of rows) fold.append(r)
    fold.after(previewRow)
    if ($('engine').value !== 'web') fold.open = true
    const saved = store.get(presetKey, null)
    if (saved && saved !== 'custom' && !sessionStorage.getItem('vt932Resume')) applyPreset(saved)
    media.addEventListener('change', () => {
      if (applying) return
      store.set(presetKey, currentPreset() || 'custom')
      markPreset()
    })
    setInterval(markPreset, 1000)
    markPreset()
  }

  // ---- 4. update check --------------------------------------------------------
  const parseVersion = (tag) => {
    const m = /^v?(\d+)\.(\d+)\.(\d+)(?:-[a-z]+\.?(\d+))?/i.exec(tag || '')
    if (!m) return null
    return [+m[1], +m[2], +m[3], m[4] == null ? Infinity : +m[4]]
  }
  const newer = (a, b) => {
    for (let i = 0; i < 4; i++) if (a[i] !== b[i]) return a[i] > b[i]
    return false
  }
  let latest = null
  async function bridge(path, body = '', ms = 10000) {
    const r = await fetch('/' + path, { method: 'POST', headers: { 'X-VC': key }, body, signal: AbortSignal.timeout(ms) })
    const text = await r.text()
    if (!r.ok) throw Error(text.trim())
    return text
  }
  async function checkUpdates(manual = false) {
    if (guestOnly) return
    try {
      const data = JSON.parse(await bridge('releases'))
      const mine = parseVersion(data.current || VERSION)
      const found = (data.releases || []).filter((r) => parseVersion(r.tag) && newer(parseVersion(r.tag), mine))
      found.sort((a, b) => (newer(parseVersion(a.tag), parseVersion(b.tag)) ? -1 : 1))
      latest = found[0] || null
      updateChip()
      if (manual) {
        if (latest) showUpdate()
        else toast('ok', 'У вас последняя версия', 'Veyra Together ' + VERSION)
      } else if (latest && store.get('vt932SkipTag', '') !== latest.tag) {
        toast('info', 'Вышла версия ' + latest.tag.replace(/^v/, ''), 'Узнать, что нового, и скачать', { actions: [['Подробнее', showUpdate]], ms: 12000 })
      }
    } catch (e) {
      if (manual) toast('error', 'Не удалось проверить обновления', e.message, { actions: [] })
    }
  }
  function updateChip() {
    let chip = $('updateChip')
    if (!latest) return chip?.remove()
    if (!chip) {
      chip = button('', 'updateChip', showUpdate)
      chip.id = 'updateChip'
      $('viewOpen')?.before(chip)
    }
    chip.innerHTML = icons.update
    chip.append(el('span', '', 'Обновление ' + latest.tag.replace(/^v/, '')))
  }
  const size = (n) => (n >= 1 << 30 ? (n / (1 << 30)).toFixed(2) + ' ГБ' : Math.max(1, Math.round(n / (1 << 20))) + ' МБ')
  function notes(text) {
    // a safe subset of Markdown: headings, bullets, bold
    const box = el('div', 'notes')
    let list = null
    for (const raw of String(text || '').split(/\r?\n/)) {
      const line = raw.trimEnd()
      if (!line.trim()) {
        list = null
        continue
      }
      const bullet = /^\s*[-*]\s+(.*)/.exec(line)
      const head = /^#{1,4}\s+(.*)/.exec(line)
      let target
      if (bullet) {
        if (!list) box.append((list = el('ul')))
        target = el('li')
        list.append(target)
      } else {
        list = null
        target = el(head ? 'h4' : 'p')
        box.append(target)
      }
      const content = (bullet || head)?.[1] ?? line
      for (const [i, part] of content.split(/\*\*(.+?)\*\*/).entries()) target.append(i % 2 ? el('b', '', part) : document.createTextNode(part.replace(/`/g, '')))
    }
    return box
  }
  function showUpdate() {
    if (!latest) return
    const s = sheet('Вышла версия ' + latest.tag.replace(/^v/, ''), 'update')
    s.body.append(el('p', 'note', (latest.name || '') + (latest.published ? ' · ' + new Date(latest.published).toLocaleDateString('ru-RU') : '')))
    s.body.append(notes(latest.body))
    if (latest.assets?.length) {
      const files = el('ul', 'assets')
      for (const a of latest.assets) {
        const li = el('li')
        const update = /update|обновл/i.test(a.name)
        li.append(el('b', '', a.name), el('small', '', size(a.size) + (update ? ' · только файлы Together, если 9.3.x уже установлена' : ' · полная сборка')))
        files.append(li)
      }
      s.body.append(el('h4', '', 'Файлы'), files)
    }
    // 10.2: one-click update (updater.go). The pack is checked against the
    // SHA-256 in the release notes and swapped in; Veyra restarts afterwards.
    const hasPack = (latest.assets || []).some((x) => /-update\.zip$/.test(x.name))
    const progress = el('p', 'note updateProgress')
    const bar = el('div', 'updateBar')
    const fill = el('i')
    bar.append(fill)
    bar.hidden = true
    s.body.append(progress, bar)
    let polling = 0
    async function poll() {
      clearTimeout(polling)
      try {
        const st = JSON.parse(await bridge('update', ''))
        bar.hidden = st.phase !== 'downloading'
        if (st.total) fill.style.width = Math.floor((100 * st.got) / st.total) + '%'
        if (st.phase === 'downloading') progress.textContent = 'Загрузка ' + (st.total ? Math.floor((100 * st.got) / st.total) + '% из ' + size(st.total) : '…')
        else if (st.phase === 'installing') progress.textContent = 'Установка…'
        else if (st.phase === 'ready') {
          progress.textContent = 'Готово: заменено файлов ' + st.files + '. Перезапустите Veyra — на главном экране Together есть кнопка «Перезапустить».'
          toast('ok', 'Обновление установлено', 'Перезапустите Veyra, чтобы открыть версию ' + st.tag.replace(/^v/, ''), { ms: 15000 })
          return
        } else if (st.phase === 'error') {
          progress.textContent = st.error
          auto.disabled = false
          return
        }
        if (document.body.contains(progress)) polling = setTimeout(poll, 500)
      } catch (e) {
        progress.textContent = e.message
        auto.disabled = false
      }
    }
    const auto = button('Обновить сейчас', 'primary', async () => {
      auto.disabled = true
      progress.textContent = 'Запрос к GitHub…'
      try {
        await bridge('update', latest.tag, 15000)
        poll()
      } catch (e) {
        progress.textContent = e.message
        auto.disabled = false
      }
    })
    const row = el('div', 'row sheetActions')
    if (hasPack) row.append(auto)
    row.append(
      button('Не напоминать об этой версии', 'ghost', () => {
        store.set('vt932SkipTag', latest.tag)
        closeSheet()
      }),
      button('Открыть страницу релиза', hasPack ? 'ghost' : 'primary', async () => {
        try {
          await bridge('open-release', latest.url)
          closeSheet()
        } catch (e) {
          toast('error', 'Не удалось открыть браузер', 'Адрес: ' + latest.url, { actions: [] })
        }
      }),
    )
    s.body.append(row)
  }

  // ---- 5. problem report -------------------------------------------------------
  const jsErrors = []
  const toasts = []
  const remember = (list, item, max = 30) => {
    list.push(item)
    if (list.length > max) list.shift()
  }
  let logBudget = 20
  function log(text) {
    if (guestOnly || logBudget <= 0) return
    logBudget--
    fetch('/log', { method: 'POST', headers: { 'X-VC': key }, body: String(text).slice(0, 2000) }).catch(() => {})
  }
  setInterval(() => (logBudget = 20), 60000)
  window.addEventListener('error', (e) => {
    const text = (e.message || 'error') + ' @ ' + (e.filename || '').split('/').pop() + ':' + e.lineno
    remember(jsErrors, new Date().toISOString() + ' ' + text)
    log('js ' + text)
  })
  window.addEventListener('unhandledrejection', (e) => {
    const text = 'unhandled: ' + (e.reason?.message || e.reason)
    remember(jsErrors, new Date().toISOString() + ' ' + text)
    log('js ' + text)
  })
  new MutationObserver(() => {
    const last = document.querySelector('.toasts .toast:last-child b')?.textContent
    if (last && toasts[toasts.length - 1]?.text !== last) remember(toasts, { at: new Date().toISOString(), text: last })
  }).observe(document.body, { childList: true, subtree: false })
  function panelData(note) {
    const text = (id) => $(id)?.textContent.trim() || ''
    const settings = {}
    if (typeof settingsSnapshot === 'function') Object.assign(settings, settingsSnapshot())
    return {
      version: VERSION,
      at: new Date().toISOString(),
      note,
      role: owner() ? 'owner' : 'guest',
      browserGuest: guestOnly,
      state: {
        ready: typeof ready !== 'undefined' && ready,
        approved: typeof approved !== 'undefined' && approved,
        armed: typeof armed !== 'undefined' && armed,
        resumed: typeof resumed !== 'undefined' && resumed,
        ending: typeof ending !== 'undefined' && ending,
        link: typeof link !== 'undefined' && !!link?.open,
        connection: typeof pc !== 'undefined' ? pc?.connectionState || '' : '',
      },
      route: { mode: $('mode')?.value, provider: $('provider')?.value },
      settings,
      preset: currentPreset() || 'custom',
      texts: { info: text('info'), error: text('error'), padState: text('padState'), ping: text('ping'), v2: text('v2State'), native: text('nativeStatus'), input: text('input') },
      diag: text('diagText').slice(0, 20000),
      metrics: [...($('metrics')?.children || [])].map((n) => n.textContent),
      health: window.ui93?.health?.(),
      series: window.ui93?.series?.(),
      toasts,
      jsErrors,
      recent: store.get(recentKey, []).slice(0, 5).map(({ fid, ...r }) => r),
      view: store.get('vt932View', {}),
      lang: localStorage.getItem('vt932Lang') || 'ru',
      pads: [...(navigator.getGamepads?.() || [])].filter(Boolean).map((p) => p.id + ' · ' + p.mapping),
      screen: { w: screen.width, h: screen.height, dpr: devicePixelRatio },
      ua: navigator.userAgent,
    }
  }
  function report(context = '') {
    if (guestOnly) {
      toast('info', 'Отчёт доступен в приложении Veyra', 'В браузере отчёт не сохраняется.', { actions: [] })
      return
    }
    const s = sheet('Отчёт о проблеме', 'report')
    s.body.append(el('p', 'note', 'Соберём в один ZIP версии, журнал событий, статистику сеанса, ошибки панели и логи Veyra. Ключи TURN, приглашения и коды в отчёт не попадают. Файл сохранится в «Загрузки» — отправьте его разработчику.'))
    const note = el('textarea', 'reportNote')
    note.placeholder = 'Что случилось? Например: «через 5 минут пропало видео у друга»'
    note.rows = 3
    note.value = context ? 'Ошибка: ' + context + '\n' : ''
    s.body.append(note)
    const row = el('div', 'row sheetActions')
    const save = button('Сохранить отчёт', 'primary', async () => {
      save.disabled = true
      save.textContent = 'Собираем…'
      try {
        const path = await bridge('report', JSON.stringify(panelData(note.value.trim())), 20000)
        closeSheet()
        toast('ok', 'Отчёт сохранён', path, {
          actions: [['Показать в папке', () => bridge('report-reveal').catch((e) => toast('error', e.message, '', { actions: [] }))]],
          ms: 15000,
        })
      } catch (e) {
        save.disabled = false
        save.textContent = 'Сохранить отчёт'
        toast('error', 'Не удалось сохранить отчёт', e.message, { actions: [] })
      }
    })
    row.append(button('Отмена', 'ghost', closeSheet), save)
    s.body.append(row)
    setTimeout(() => note.focus(), 40)
  }

  // ---- 7. recent sessions --------------------------------------------------------
  const recentKey = 'vt932Recent'
  let session = null
  function started() {
    if (session) return
    session = { at: Date.now(), role: owner() ? 'owner' : 'guest', route: $('provider')?.value || '', fid: '', name: '' }
    const fid = window.vtFriends?.id?.() || ''
    if (typeof send === 'function') send({ vx: { hello: { fid } } })
  }
  function message(m) {
    if (m.hello && typeof m.hello === 'object' && session) {
      const fid = String(m.hello.fid || '')
      if (/^[a-f0-9]{20}$/.test(fid)) {
        session.fid = fid
        session.name = window.vtFriends?.name?.(fid) || ''
      }
    }
  }
  function ended(reason, resume) {
    if (!session || resume) return
    const list = store.get(recentKey, [])
    const health = window.ui93?.health?.()
    list.unshift({ at: session.at, dur: Math.round((Date.now() - session.at) / 1000), role: session.role, fid: session.fid, name: session.name, end: String(reason || '').slice(0, 80), health: health?.kind || '' })
    store.set(recentKey, list.slice(0, 8))
    if (session.fid && window.vtFriends && !window.vtFriends.known(session.fid))
      setTimeout(() => toast('info', 'Сохранить друга?', 'Добавьте его в «Друзья», чтобы в следующий раз подключаться без кода.', { actions: [['Добавить', () => addFriend(session.fid)]], ms: 15000 }), 400)
    session = { ...session, done: true }
  }
  const ago = (t) => {
    const d = new Date(t),
      now = new Date()
    const day = 86400000
    const time = d.toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' })
    const days = Math.floor((now.setHours(0, 0, 0, 0) - new Date(t).setHours(0, 0, 0, 0)) / day)
    return days === 0 ? 'сегодня ' + time : days === 1 ? 'вчера ' + time : d.toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' }) + ' ' + time
  }
  const length = (s) => (s < 60 ? s + ' с' : s < 3600 ? Math.round(s / 60) + ' мин' : Math.floor(s / 3600) + ' ч ' + Math.round((s % 3600) / 60) + ' мин')
  async function addFriend(fid) {
    const name = prompt('Как подписать друга?', '')
    if (name === null) return
    try {
      if (await window.vtFriends?.add(fid, name)) {
        toast('ok', 'Друг добавлен', 'Он появится в списке «Друзья», когда будет в сети.')
        for (const r of store.get(recentKey, [])) if (r.fid === fid) r.name = name
        const list = store.get(recentKey, []).map((r) => (r.fid === fid ? { ...r, name: name || r.name } : r))
        store.set(recentKey, list)
        recentCard()
      } else toast('info', 'Не удалось добавить', 'Создайте свой ID в блоке «Друзья» или освободите место в списке (до 16).', { actions: [] })
    } catch (e) {
      toast('error', 'Не удалось добавить друга', e.message, { actions: [] })
    }
  }
  function recentCard() {
    const list = store.get(recentKey, [])
    let card = $('recent')
    if (!list.length) return card?.remove()
    if (!card) {
      card = el('article', 'recent')
      card.id = 'recent'
      ;($('flow') || $('social'))?.before(card)
    }
    const head = el('div', 'row')
    head.append(el('h2', '', 'Недавние сеансы'), button('Очистить', 'ghost small', () => (store.set(recentKey, []), recentCard())))
    const rows = list.slice(0, 4).map((r) => {
      const row = el('div', 'recentRow')
      const known = r.fid && window.vtFriends?.known(r.fid)
      const name = (known && window.vtFriends.name(r.fid)) || r.name || (r.role === 'owner' ? 'Гость' : 'Владелец')
      const avatar = el('span', 'avatar', name.slice(0, 2).toUpperCase())
      let hue = 0
      for (const ch of r.fid || name) hue = (hue * 31 + ch.charCodeAt(0)) % 360
      avatar.style.setProperty('--hue', hue)
      if (known && window.vtFriends.online(r.fid)) avatar.classList.add('online')
      const text = el('div', 'recentText')
      text.append(el('b', '', name), el('small', '', [r.role === 'owner' ? 'вы показывали' : 'вы играли', ago(r.at), length(r.dur)].join(' · ')))
      row.append(avatar, text)
      if (known && owner()) {
        const b = button('Пригласить', 'primary small', () => {
          if (!window.vtFriends.invite(r.fid)) toast('info', 'Друг не в сети', 'Приглашение можно отправить, когда у него открыт Veyra Together.', { actions: [] })
        })
        b.disabled = !window.vtFriends.online(r.fid)
        row.append(b)
      } else if (r.fid && !known) row.append(button('Добавить в друзья', 'small', () => addFriend(r.fid)))
      return row
    })
    card.replaceChildren(head, ...rows)
  }

  // ---- 8. session menu on the gamepad (guest) ----------------------------------
  let menu = null,
    holdAt = 0,
    lastButtons = [],
    lastNav = 0
  const padBlockedState = { on: false }
  function menuItems() {
    const items = [
      ['Продолжить игру', () => closeMenu()],
      [$('video')?.muted ? 'Включить звук' : 'Выключить звук', () => $('mute')?.click()],
      ['Статистика сети', () => $('hudButton')?.click()],
    ]
    items.push(['Весь экран', () => $('full')?.onclick?.()], ['Настройки игрока', () => window.ui93?.drawer(true)], ['Справка', () => help()], ['Завершить сеанс', () => $('end')?.click(), 'danger'])
    return items
  }
  function openMenu() {
    if (menu) return
    padBlockedState.on = true
    if (typeof transmit === 'function') {
      try {
        transmit(true)
      } catch {}
    }
    const s = sheet('Меню сеанса', 'padMenu')
    s.body.append(el('p', 'note', 'Ввод на Xbox приостановлен. Крестовина — выбор, A — выполнить, B — назад.'))
    const list = el('div', 'padMenuList')
    const items = menuItems()
    items.forEach(([label, fn, cls], i) => {
      const b = button(label, 'padMenuItem ' + (cls || ''), () => {
        closeMenu()
        if (i) fn()
      })
      list.append(b)
    })
    s.body.append(list)
    menu = { list, index: 0 }
    s.onclose = () => {
      menu = null
      padBlockedState.on = false
    }
    focusItem(0)
  }
  function closeMenu() {
    if (menu) closeSheet()
  }
  function focusItem(i) {
    const items = [...menu.list.children]
    menu.index = (i + items.length) % items.length
    items[menu.index].focus()
  }
  function padLoop() {
    const visible = !$('session')?.hidden
    const pad = visible && typeof controller === 'function' ? controller() : null
    if (!pad) {
      holdAt = 0
      return
    }
    const down = (i) => !!pad.buttons?.[i]?.pressed
    const edge = (i) => down(i) && !lastButtons[i]
    if (!menu && !owner() && down(8) && down(9)) {
      if (!holdAt) holdAt = performance.now()
      else if (performance.now() - holdAt > 700) {
        holdAt = 0
        openMenu()
      }
    } else holdAt = 0
    if (menu) {
      const y = pad.axes?.[1] || 0
      const now = performance.now()
      if (edge(12) || (y < -0.6 && now - lastNav > 220)) (focusItem(menu.index - 1), (lastNav = now))
      else if (edge(13) || (y > 0.6 && now - lastNav > 220)) (focusItem(menu.index + 1), (lastNav = now))
      else if (edge(0)) menu.list.children[menu.index]?.click()
      else if (edge(1) || edge(9)) closeMenu()
    }
    lastButtons = Array.from({ length: 17 }, (_, i) => down(i))
  }
  setInterval(padLoop, 33)

  // ---- 9. help sheet with hotkeys ------------------------------------------------
  function help() {
    const s = sheet('Справка', 'help')
    const keys = [
      ['F3 или Shift+Tab', 'Статистика сети и графики RTT/битрейта'],
      ['Esc', 'Закрыть меню, панель или выйти из полноэкранного режима'],
      ['Ctrl+Alt+F12 (удерживать)', 'Аварийно остановить управление Xbox (владелец)'],
      ['?  или  F1', 'Эта справка'],
    ]
    const pad = [
      ['View + Menu (удерживать)', 'Меню сеанса на геймпаде у гостя: звук, статистика, завершение'],
      ['Крестовина / A / B', 'Выбор, выполнить, назад в меню сеанса'],
    ]
    const table = (rows) => {
      const t = el('dl', 'keys')
      for (const [k, v] of rows) t.append(el('dt', '', k), el('dd', '', v))
      return t
    }
    s.body.append(el('h4', '', 'Клавиши'), table(keys), el('h4', '', 'Геймпад'), table(pad))
    s.body.append(el('p', 'note', 'Игра с клавиатуры: раскладка — в блоке «Как играть с клавиатуры» внизу панели. Окно VTPlay: F — весь экран, Q — закрыть.'))
    const row = el('div', 'row sheetActions wrap')
    row.append(
      button('Мастер настройки', '', () => (closeSheet(), wizard(true))),
      button('Проверить обновления', '', () => (closeSheet(), checkUpdates(true))),
      button('Сохранить отчёт о проблеме', 'primary', () => (closeSheet(), report())),
    )
    s.body.append(row, el('p', 'note version', 'Veyra Together ' + VERSION))
  }
  function helpButton() {
    if ($('helpOpen')) return
    const b = button('', 'iconButton', () => help())
    b.id = 'helpOpen'
    b.title = 'Справка, обновления и отчёт о проблеме (F1)'
    b.setAttribute('aria-label', b.title)
    b.innerHTML = icons.help
    ;($('viewOpen') || $('ping'))?.before(b)
  }
  window.addEventListener('keydown', (e) => {
    const typing = e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement || e.target instanceof HTMLSelectElement
    if (e.key === 'F1' || (e.key === '?' && !typing && !(typeof armed !== 'undefined' && armed && !owner()))) {
      e.preventDefault()
      if (openSheet?.card.getAttribute('aria-label') === 'Справка') closeSheet()
      else help()
    }
  })

  // ---- start --------------------------------------------------------------------
  helpButton()
  presetsAndFold()
  recentCard()
  setTimeout(() => recentCard(), 2500) // friends load asynchronously
  if (!sessionStorage.getItem('vt932Resume')) setTimeout(() => wizard(false), 600)
  if (!guestOnly) setTimeout(() => checkUpdates(false), 6000)
  return {
    started,
    ended,
    message,
    report,
    help,
    wizard: () => wizard(true),
    checkUpdates: () => checkUpdates(true),
    preset: applyPreset,
    get padBlocked() {
      return padBlockedState.on
    },
    _test: { parseVersion, newer, panelData, notes, openMenu, closeMenu },
  }
})()
