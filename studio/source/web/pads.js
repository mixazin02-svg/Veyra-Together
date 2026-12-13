'use strict'
// VID:PID names are hints. A translation layer can present a different model.
// No identity or device list is sent to the other PC.
const artNames = {
  classic: 'Асимметричный',
  sym: 'Симметричный',
  series: 'Xbox Series',
  one: 'Xbox One',
  x360: 'Xbox 360',
  ps5: 'DualSense',
  ps3: 'DualShock 3',
  switch: 'Switch Pro',
  snes: 'SNES',
  f710: 'Logitech F710',
  g7: 'GameSir G7 Pro',
  tegenaria: 'GameSir Tegenaria Lite',
}
const specific = {
  '054c:0268': 'Sony DualShock 3',
  '054c:05c4': 'Sony DualShock 4',
  '054c:09cc': 'Sony DualShock 4',
  '054c:0ba0': 'Sony DualShock 4 · адаптер',
  '054c:0ce6': 'Sony DualSense',
  '054c:0df2': 'Sony DualSense Edge',
  '045e:0b12': 'Xbox Series X|S',
  '045e:0b13': 'Xbox Series X|S',
  '045e:0b00': 'Xbox Elite Series 2',
  '045e:0b05': 'Xbox Elite Series 2',
  '045e:0b22': 'Xbox Elite Series 2',
}
const kinds = [
  '',
  '',
  'Xbox 360',
  'Xbox One',
  'DualShock 3',
  'DualShock 4',
  'DualSense',
  'Nintendo Switch Pro',
  'Joy-Con (L)',
  'Joy-Con (R)',
  'Joy-Con (L + R)',
  'GameCube',
  'Steam Controller',
]
function padModel(id, vid = 0, pid = 0, kind = 0, raw = '') {
  const match =
    id.match(
      /vendor[:_ ]+(?:0x)?([a-f0-9]{4}).*?product[:_ ]+(?:0x)?([a-f0-9]{4})/i,
    ) ||
    id.match(/VID_([a-f0-9]{4}).*?PID_([a-f0-9]{4})/i) ||
    id.match(/^([a-f0-9]{4})[-:]([a-f0-9]{4})[-:]/i)
  const key =
    vid && pid
      ? [vid, pid].map((x) => x.toString(16).padStart(4, '0')).join(':')
      : match
        ? match.slice(1).join(':').toLowerCase()
        : ''
  const clean = id
    .replace(/\s*\([^)]*Vendor[: ].*?\)\s*$/i, '')
    .replace(/\s*\(STANDARD GAMEPAD\)$/i, '')
    .trim()
  // Prefer a product string to a generic XInput identity advertised by a compatible adapter.
  const brand = [raw, clean].find((n) =>
    /8bitdo|game[ -]?sir|flydigi|gulikit|stadia|amazon luna|logitech f[357]10|razer|thrustmaster|nacon/i.test(
      n,
    ),
  )
  const name =
    (brand && (!key || key.startsWith('045e:')) ? brand : '') ||
    specific[key] ||
    padDatabase[key] ||
    clean ||
    raw ||
    kinds[kind] ||
    'Геймпад'
  const generic = /^xinput|xinput standard gamepad/i.test(name)
  const text = name + ' ' + (raw || clean)
  let art = 'classic',
    layout = 'xbox'
  if (/Tegenaria Lite/i.test(name)) art = 'tegenaria'
  else if (/G7[ -]?Pro/i.test(name)) art = 'g7'
  else if (/F[ -]?710\b/i.test(name)) art = 'f710'
  else if (/dual\s?sense|\bps5\b/i.test(name) || kind === 6) {
    art = 'ps5'
    layout = 'ps'
  } else if (/dual\s?shock\s?3|\bps3\b|sixaxis/i.test(name) || kind === 4) {
    art = 'ps3'
    layout = 'ps'
  } else if (/dual\s?shock|\bps4\b|playstation 4/i.test(name) || kind === 5) {
    art = 'sym'
    layout = 'ps'
  } else if (/\bsnes\b|super nintendo/i.test(name)) {
    art = 'snes'
    layout = 'nintendo'
  } else if (
    /switch (?:2 )?pro|nintendo.*pro controller/i.test(name) ||
    kind === 7
  ) {
    art = 'switch'
    layout = 'nintendo'
  } else if (/joy[- ]?con|nintendo/i.test(name) || [8, 9, 10].includes(kind)) {
    layout = 'nintendo'
  } else if (/8bitdo.*(sn30|sf30|pro [23])/i.test(name)) {
    art = 'sym'
    layout = 'nintendo'
  } else if (/8bitdo/i.test(name) && !/xbox/i.test(name)) {
    layout = 'nintendo'
  } else if (/stadia|logitech f[35]10|dual action/i.test(text)) {
    art = 'sym'
  } else if (/xbox.*elite/i.test(name)) art = 'one'
  else if (/xbox.*series/i.test(name)) art = 'series'
  else if (!generic && /xbox.*360/i.test(name)) art = 'x360'
  else if (!generic && /xbox.*one/i.test(name)) art = 'one'
  return { key, art, layout, name: generic ? 'XInput · модель скрыта' : name }
}
const labelSets = {
  xbox: [
    'A',
    'B',
    'X',
    'Y',
    'LB',
    'RB',
    'LT',
    'RT',
    'View',
    'Menu',
    'LS',
    'RS',
  ],
  ps: [
    '✕',
    '○',
    '□',
    '△',
    'L1',
    'R1',
    'L2',
    'R2',
    'Share',
    'Options',
    'L3',
    'R3',
  ],
  nintendo: ['B', 'A', 'Y', 'X', 'L', 'R', 'ZL', 'ZR', '−', '+', 'LS', 'RS'],
}
for (const arr of Object.values(labelSets)) arr.push('↑', '↓', '←', '→')
let localPads = [],
  lastPacket = 0,
  nativeLink,
  nativeOff = false
function nativeSample(p) {
  const model = padModel(p.name, p.vid, p.pid, p.kind, p.raw)
  return {
    index: 's' + p.slot,
    connected: true,
    mapping: 'standard',
    id: model.name,
    model,
    origin: 'SDL',
    axes: p.axes.slice(0, 4).map((n) => (n < 0 ? n / 32768 : n / 32767)),
    buttons: Array.from({ length: 16 }, (_, i) => {
      const value =
        i === 6 || i === 7
          ? Math.max(0, p.axes[i - 2] / 32767)
          : Number(!!(p.buttons & (1 << i)))
      return { value, pressed: value >= 0.5 }
    }),
  }
}
function connectNative() {
  if (nativeLink || ending || nativeOff) return
  const ws = (nativeLink = new WebSocket(
    'ws://' + location.host + '/controllers',
  ))
  ws.onopen = () => ws.send(key)
  let received = false
  ws.onmessage = (e) => {
    if (nativeLink !== ws) return
    const data = JSON.parse(e.data)
    received = true
    if (!Array.isArray(data)) {
      if (motor?.index === 's' + data.effect)
        motorResult(data.ok === true, motor)
      return
    }
    const previous = localPads
    localPads = data.map(nativeSample)
    if (
      previous.length !== localPads.length ||
      previous.some((g, i) => g.index !== localPads[i]?.index)
    )
      lastDeviceRefresh = -Infinity
    lastPacket = performance.now()
    if (!host && armed) transmit()
  }
  ws.onclose = () => {
    if (nativeLink !== ws) return
    nativeLink = null
    localPads = []
    if (!received) nativeOff = true
    else setTimeout(connectNative, 1500)
  }
}
function stopNative() {
  const old = nativeLink
  nativeLink = null
  localPads = []
  nativeOff = true
  old?.close()
}
window.addEventListener('pagehide', stopNative)
if (!browserGuest) connectNative()
let pinned = '',
  rosterKey = '',
  activePad = null,
  standardWeb = [],
  rawPad = null,
  lastDeviceRefresh = -Infinity
function refreshControllers(force = false) {
  const now = performance.now()
  if (!force && now - lastDeviceRefresh < 25) return
  lastDeviceRefresh = now
  const native = now - lastPacket < 360 ? localPads : []
  const list = Array.from(navigator.getGamepads()).filter((p) => p?.connected)
  rawPad = list.find((g) => g.mapping !== 'standard')
  standardWeb = list
    .filter((g) => g.mapping === 'standard')
    .map((g) => {
      const model = padModel(g.id)
      return { index: 'w' + g.index, id: model.name, model, origin: 'Web', g }
    })
  const all = [...native, ...standardWeb]
  const fingerprint = JSON.stringify([
    pinned,
    ...all.map((g) => [g.index, g.id, g.model.key]),
  ])
  if (fingerprint !== rosterKey) {
    rosterKey = fingerprint
    for (const box of [$('device'), $('playingPad')]) {
      box.replaceChildren(new Option('Автовыбор', ''))
      for (const item of all)
        box.add(
          new Option(
            item.id + ' · ' + item.origin + ' ' + item.index.slice(1),
            item.index,
          ),
        )
      if (pinned && !all.find((g) => g.index === pinned))
        box.add(new Option('Отключён · выбери другой', pinned))
      box.value = pinned
    }
    show('playingPad', !!pinned || all.length > 1)
  }
  const next = pinned ? all.find((p) => p.index === pinned) : all[0]
  if (motor && next?.index !== motor.index) stopMotor()
  activePad = (pinned ? all.find((p) => p.index === pinned) : all[0]) || null
}
for (const select of [$('device'), $('playingPad')])
  select.onchange = () => {
    if (!host && armed) transmit(true)
    stopMotor()
    pinned = select.value
    refreshControllers(true)
    if (!host && armed) select.blur()
  }
function controller() {
  refreshControllers()
  if (!activePad) return
  if (activePad.origin === 'SDL')
    return performance.now() - lastPacket < 360
      ? localPads.find((p) => p.index === activePad.index)
      : undefined
  const p = navigator.getGamepads()[activePad.g.index]
  if (!p?.connected || p.id !== activePad.g.id || p.mapping !== 'standard')
    return
  return { ...activePad, buttons: p.buttons, axes: p.axes }
}

const skin = $('skin')
for (const [id, title] of Object.entries(artNames))
  skin.add(new Option(title, id))
const canvas = $('padImage'),
  ctx = canvas.getContext('2d')
const sheets = new Map()
let lastPaint = '',
  rendered = ''
function sheet(id) {
  if (!sheets.has(id)) {
    const pic = new Image()
    pic.src = 'pads/' + id + '.png'
    sheets.set(id, null)
    Promise.all([
      pic.decode(),
      fetch('pads/' + id + '.json').then((r) => r.json()),
    ])
      .then(([, data]) => {
        sheets.set(id, { pic, data })
        lastPaint = ''
      })
      .catch(() => {
        sheets.set(id, false)
        lastPaint = ''
      })
  }
  return sheets.get(id)
}
function drawController(pad) {
  const model = pad?.model || { layout: 'xbox', art: 'classic' }
  const id = skin.value || model.art,
    axes = pad?.axes || [0, 0, 0, 0]
  const amount = (i) =>
    pad?.buttons[i]?.value || Number(!!pad?.buttons[i]?.pressed)
  const on = (i) => amount(i) > 0.1
  const stamp = [
    id,
    model.layout,
    ...axes.map((x) => Math.round(x * 80)),
    ...Array.from({ length: 16 }, (_, i) => Math.round(amount(i) * 30)),
  ].join(':')
  if (stamp === lastPaint) return
  lastPaint = stamp
  const builtin = id === 'classic' || id === 'sym'
  const image = builtin ? null : sheet(id)
  if (rendered !== id) {
    rendered = id
    skin.options[0].text = 'Авто · ' + artNames[model.art]
  }
  canvas.dataset.skin = image ? id : builtin ? id : 'loading'
  canvas.setAttribute('aria-label', artNames[id])
  ctx.resetTransform()
  ctx.clearRect(0, 0, canvas.width, canvas.height)
  function place(w, h) {
    const zoom = Math.min(canvas.width / w, canvas.height / h)
    ctx.translate((canvas.width - w * zoom) / 2, (canvas.height - h * zoom) / 2)
    ctx.scale(zoom, zoom)
  }
  function disc(x, y, r, fill, line = '#888892', size = 2) {
    ctx.beginPath()
    ctx.arc(x, y, r, 0, Math.PI * 2)
    ctx.fillStyle = fill
    ctx.fill()
    if (line) {
      ctx.strokeStyle = line
      ctx.lineWidth = size
      ctx.stroke()
    }
  }
  if (!image) {
    const sym = id === 'sym'
    place(560, 320)
    const path = new Path2D(consolePaths[Number(sym)])
    ctx.fillStyle = '#24242a'
    ctx.strokeStyle = '#888891'
    ctx.lineWidth = 3
    ctx.fill(path)
    ctx.stroke(path)
    const symbol = (x, y, n, s, r = 17) => {
      disc(x, y, r, on(n) ? '#73e2ad' : '#121215')
      ctx.fillStyle = on(n) ? '#141417' : '#f3f3f5'
      ctx.textAlign = 'center'
      ctx.textBaseline = 'middle'
      ctx.font = 'bold 17px Segoe UI,sans-serif'
      ctx.fillText(s, x, y)
    }
    const names = labelSets[model.layout]
    ;[
      [455, 224],
      [500, 176],
      [410, 176],
      [455, 128],
    ].forEach(([x, y], i) => symbol(x, y, i, names[i], 20))
    for (let i = 0; i < 2; i++) {
      const x = i ? 355 : sym ? 205 : 117,
        y = i || sym ? 242 : 166
      disc(x, y, 39, '#111115')
      disc(
        x + axes[i * 2] * 13,
        y + axes[i * 2 + 1] * 13,
        28,
        on(10 + i) ? '#73e2ad' : '#424249',
      )
      symbol(i ? 448 : 112, 73, 4 + i, names[4 + i], 21)
      symbol(i ? 448 : 112, 24, 6 + i, names[6 + i], 20)
      symbol(
        i ? (sym ? 370 : 333) : sym ? 190 : 228,
        sym ? 90 : 113,
        8 + i,
        i ? '≡' : '−',
        15,
      )
    }
    if (sym) {
      ctx.strokeStyle = '#73737d'
      ctx.lineWidth = 2
      ctx.strokeRect(220, 75, 120, 67)
    }
    const dx = sym ? 108 : 212,
      dy = sym ? 176 : 232
    ;[
      [0, -35],
      [0, 35],
      [-35, 0],
      [35, 0],
    ].forEach(([x, y], i) => symbol(x + dx, y + dy, 12 + i, names[12 + i]))
    return
  }
  const { pic, data } = image
  const crop = { g7: [220, 15, 840, 910], tegenaria: [30, 0, 1220, 915] }[
    id
  ] || [0, 0, data.overlay_width, data.overlay_height]
  place(crop[2], crop[3])
  ctx.translate(-crop[0], -crop[1])
  for (const e of data.elements) {
    const [sx, sy, w, h] = e.mapping
    let [x, y] = e.pos,
      pressed = false,
      index
    if (e.type === 0) {
    } else if (e.type === 2) {
      index = {
        0: 0,
        1: 1,
        2: 2,
        3: 3,
        4: 8,
        6: 9,
        9: 4,
        10: 5,
        11: 12,
        12: 13,
        13: 14,
        14: 15,
      }[e.code]
      if (id === 'switch' && index < 4) index = [1, 0, 3, 2][index]
      pressed = index !== undefined && on(index)
    } else if (e.type === 5) {
      x += axes[e.side * 2] * e.stick_radius
      y += axes[e.side * 2 + 1] * e.stick_radius
      pressed = on(10 + e.side)
    } else if (e.type === 6) {
      pressed = on(6 + e.side)
    } else if (e.type === 8) {
      ctx.drawImage(pic, sx, sy, w, h, x, y, w, h)
      ;[
        [0.5, 0.18],
        [0.5, 0.82],
        [0.18, 0.5],
        [0.82, 0.5],
      ].forEach(([a, b], n) => {
        if (on(12 + n)) disc(x + w * a, y + h * b, w * 0.115, '#74edb5', null)
      })
      continue
    } else continue
    ctx.drawImage(pic, sx, sy + (pressed ? h + 3 : 0), w, h, x, y, w, h)
    if (pressed)
      disc(
        x + w / 2,
        y + h / 2,
        Math.min(w, h) * 0.47,
        '#7bf9c344',
        '#8affc6',
        Math.max(2, w / 24),
      )
  }
}

// Both transports target exactly the selected local controller. Motor power
// and pulse duration are bounded even if an incompatible peer sends bad data.
let motor = null,
  effectEnds = 0,
  lastGamePulse = 0
function nativeEffect(pad, low, high, ms) {
  if (nativeLink?.readyState !== 1) return false
  const bytes = new DataView(new ArrayBuffer(8))
  bytes.setUint32(0, Number(pad.index.slice(1)), true)
  bytes.setUint8(4, low)
  bytes.setUint8(5, high)
  bytes.setUint16(6, ms, true)
  nativeLink.send(bytes.buffer)
  return true
}
function stopMotor() {
  const old = motor
  motor = null
  clearTimeout(effectEnds)
  if (!old) return
  if (old.origin === 'SDL') nativeEffect(old, 0, 0, 0)
  else {
    try {
      old.g.vibrationActuator?.reset()?.catch(() => {})
    } catch {}
  }
}
function motorResult(ok, pad) {
  if (motor !== pad) return
  if (pad.testing) {
    $('motorStatus').textContent = ok
      ? 'Импульс отправлен. Проверь отклик геймпада.'
      : 'Моторы недоступны. Попробуй USB или другой вариант в «Устройство».'
    show('motorStatus')
  } else {
    $('liveMotor').textContent = ok
      ? ''
      : 'Вибрация недоступна на этом устройстве'
    show('liveMotor', !ok)
  }
}
function driveMotor(pad, low, high, ms, testing = false) {
  if (
    !pad ||
    !ms ||
    !(low || high) ||
    ((!document.hasFocus() || document.hidden) && !nativeVideo.viewer()) ||
    ending
  ) {
    stopMotor()
    return
  }
  if (motor && motor.index !== pad.index) stopMotor()
  const current = (motor = { ...pad, testing })
  clearTimeout(effectEnds)
  effectEnds = setTimeout(() => {
    if (motor === current) motor = null
  }, ms + 180)
  if (current.origin === 'SDL') {
    if (!nativeEffect(current, low, high, ms)) motorResult(false, current)
    return
  }
  const actuator = pad.g?.vibrationActuator
  if (!actuator?.playEffect) {
    motorResult(false, current)
    return
  }
  try {
    actuator
      .playEffect('dual-rumble', {
        duration: ms,
        startDelay: 0,
        strongMagnitude: low / 255,
        weakMagnitude: high / 255,
      })
      .then(
        (result) => motorResult(result === 'complete', current),
        () => motorResult(false, current),
      )
  } catch {
    motorResult(false, current)
  }
}
function gameMotor(low, high, ms) {
  if (host || !ready || !armed || ending || !$('useVibration').checked) return
  if (!ms || (!low && !high)) {
    stopMotor()
    return
  }
  const now = performance.now()
  if (now - lastGamePulse < 12) return
  lastGamePulse = now
  driveMotor(controller(), low, high, ms)
}
$('useVibration').onchange = () => {
  if (!$('useVibration').checked) stopMotor()
  show('liveMotor', false)
}
$('testVibration').onclick = () => {
  if (ready || ending) return
  const pad = controller()
  if (!pad) return
  $('motorStatus').textContent = 'Проверяю моторы…'
  show('motorStatus')
  driveMotor(pad, 145, 98, 320, true)
}
window.addEventListener('blur', stopMotor)
window.addEventListener('pagehide', stopMotor)
document.addEventListener('visibilitychange', () => {
  if (document.hidden) stopMotor()
})
