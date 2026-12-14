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
let lastPaint = '',
  rendered = ''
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
    document.documentElement.dataset.accent,
    document.documentElement.dataset.theme,
    ...axes.map((x) => Math.round(x * 80)),
    ...Array.from({ length: 16 }, (_, i) => Math.round(amount(i) * 30)),
  ].join(':')
  if (stamp === lastPaint) return
  lastPaint = stamp
  if (rendered !== id) {
    rendered = id
    skin.options[0].text = 'Авто · ' + artNames[model.art]
  }
  canvas.dataset.skin = id
  canvas.setAttribute('aria-label', artNames[id])
  padArt.draw(ctx, canvas, id, model.layout, labelSets[model.layout], axes, amount)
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
