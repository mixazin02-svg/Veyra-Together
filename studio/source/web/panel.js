'use strict'
const padNames = [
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
  '↑',
  '↓',
  '←',
  '→',
]
const caps = padNames.map((name) => {
  const el = document.createElement('span')
  el.textContent = name
  $('buttons').append(el)
  return el
})
const seen = new Set()
let currentPad = '',
  testing = false,
  reported = false
function resetTest() {
  seen.clear()
  testing = true
  reported = false
  $('padStart').lastChild.textContent = 'Повторить проверку'
}
$('padStart').onclick = () => {
  resetTest()
  readController()
}
$('padOpen').onclick = () => {
  if (ready || ending) return
  $('localNote').textContent =
    !host && link?.open
      ? 'Владелец увидит только факт проверки. Xbox не получит нажатия.'
      : 'Проверка на этом ПК не отправляет команды на Xbox.'
  $('padDialog').append($('tester'))
  $('padDialog').showModal()
  resetTest()
}
$('padClose').onclick = () => $('padDialog').close()
$('padDialog').onclose = () => $('bench').append($('tester'))
function closeTest() {
  stopMotor()
  if (host || ending) stopNative()
  if ($('padDialog').open) $('padDialog').close()
  show('padOpen', false)
}
function readController() {
  if (ready || ending) return
  const setup = !$('setup').hidden
  show('padOpen', !setup || matchMedia('(max-width:900px)').matches)
  if (!setup && !$('padDialog').open) return
  const pad = controller()
  $('testVibration').disabled = !pad
  const id = pad ? pad.index + '-' + pad.id : ''
  drawController(
    pad || (!pinned && rawPad ? { model: padModel(rawPad.id) } : null),
  )
  if (id !== currentPad) {
    stopMotor()
    show('motorStatus', false)
    currentPad = id
    seen.clear()
    reported = false
  }
  const incompatible = !pad && !pinned && !!rawPad
  const detected = pad?.model || (incompatible ? padModel(rawPad.id) : null)
  const layout = detected?.layout || 'xbox'
  const legends = labelSets[layout]
  caps.forEach((el, i) => put(el, legends[i]))
  put($('ltName'), legends[6])
  put($('rtName'), legends[7])
  const autoName = 'Авто · ' + artNames[detected?.art || 'classic']
  if (skin.options[0].text !== autoName) skin.options[0].text = autoName
  function put(el, v) {
    if (el.textContent !== v) el.textContent = v
  }
  put(
    $('padBadge'),
    pad ? 'Подключён' : incompatible ? 'Нет раскладки' : 'Нет подключения',
  )
  $('padBadge').classList.toggle('ok', !!pad)
  const caption = pad
    ? [pad.id, pad.origin, pad.model.key].filter(Boolean).join(' · ')
    : pinned
      ? 'Выбери доступное устройство'
      : incompatible
        ? padModel(rawPad.id).name + ' · нет раскладки для игры'
        : 'Подключи геймпад и нажми любую кнопку'
  put($('padTest'), caption)
  if ($('padTest').title !== caption) $('padTest').title = caption
  if (incompatible) {
    const details = rawPad.buttons
      .map((b, i) => (b.pressed ? '№' + (i + 1) : null))
      .filter(Boolean)
    const rawAxes = rawPad.axes
      .map((a, i) =>
        Math.abs(a) > 0.28 ? 'Ось ' + (i + 1) + ' · ' + a.toFixed(2) : null,
      )
      .filter(Boolean)
    put($('padFeedback'), 'Только диагностика')
    $('padFeedback').classList.remove('ok')
    put(
      $('padHelp'),
      [...details, ...rawAxes].join('　') ||
        'Нет игровой раскладки. Попробуй режим XInput или клавиатуру.',
    )
    for (const key of caps) key.classList.remove('down', 'seen')
    for (let i = 0; i < 2; i++) {
      $('trigger' + i).value = 0
      put($('level' + i), '0%')
      put($('axis' + i), '—')
    }
    return
  }
  const lit = []
  caps.forEach((el, i) => {
    const down =
      !!pad?.buttons[i]?.pressed ||
      ((i === 6 || i === 7) && (pad?.buttons[i]?.value || 0) > 0.05)
    if (down) {
      lit.push(legends[i])
      if (testing) seen.add(i)
    }
    el.classList.toggle('seen', seen.has(i))
    el.classList.toggle('down', down)
  })
  for (let i = 0; i < 2; i++) {
    const val = pad?.buttons[i + 6]?.value || 0
    $('trigger' + i).value = val
    put($('level' + i), Math.round(100 * val) + '%')
    const x = pad?.axes[i * 2] || 0,
      y = pad?.axes[i * 2 + 1] || 0
    put($('axis' + i), x.toFixed(2) + '　' + y.toFixed(2))
    if (Math.max(Math.abs(x), Math.abs(y)) > 0.22) {
      if (testing) seen.add(16 + i)
      lit.push(i ? 'Правый стик' : 'Левый стик')
    }
  }
  const ok = testing && !!seen.size
  $('padFeedback').classList.toggle('ok', ok)
  put(
    $('padFeedback'),
    !testing
      ? 'Проверка без трансляции'
      : !pad
        ? 'Нажми кнопку на геймпаде'
        : !ok
          ? 'Нажми кнопку или отклони стик'
          : 'Ввод есть · ' + seen.size + ' из 18',
  )
  const hint =
    layout === 'ps'
      ? 'На Xbox　✕ → A　○ → B　□ → X　△ → Y'
      : layout === 'nintendo'
        ? 'По позиции на Xbox　B → A　A → B　Y → X　X → Y'
        : 'Нажатия подсвечиваются здесь. Команды на Xbox не отправляются.'
  put($('padHelp'), lit.length ? 'Сейчас нажато · ' + lit.join(' + ') : hint)
  if (ok && !setup && !host && !reported && link?.open && $('padDialog').open) {
    // The host gets one success flag only, never raw pre-session controller input.
    reported = true
    send({ padTest: true })
  }
}
setInterval(readController, 40)
readController()

let soundSession = null
function releaseSound() {
  const old = soundSession
  soundSession = null
  if (old) {
    clearInterval(old.timer)
    old.socket?.close()
    old.node?.port.close()
    old.destination?.stream.getTracks().forEach((t) => t.stop())
    old.ctx.close().catch(() => {})
  }
  show('audioCheck', false)
}
function resetPreview() {
  if (approved || ending) return
  if(typeof nativeVideo!=='undefined') nativeVideo.clear()
  error('')
  show('approve', false)
  if (stream && host) {
    stopTracks()
    stream = null
    $('video').srcObject = null
    show('screen', false)
  }
}
function audioFault(state, msg) {
  if (soundSession !== state) return
  if (approved || ready || $('media').hidden) {
    finish(msg)
    return
  }
  resetPreview()
  error(msg)
  $('media').scrollIntoView({ block: 'center' })
}
async function loadPrograms() {
  error('')
  const sel = $('program')
  sel.replaceChildren(new Option('Загрузка…', ''))
  try {
    const apps = JSON.parse(await api('apps'))
    sel.replaceChildren(
      new Option(
        apps.length ? 'Выбери программу' : 'Нет доступных программ',
        '',
      ),
    )
    for (const a of apps) sel.add(new Option(a.name, a.id))
    const v = apps.filter((a) => /^veyra(?:_qml_ui)?\.exe · /i.test(a.name))
    if (v.length === 1) sel.value = v[0].id
  } catch (e) {
    sel.replaceChildren(new Option('Список недоступен', ''))
    error(e.message)
  }
}
$('programRefresh').onclick = () => {
  resetPreview()
  loadPrograms()
}
for (const id of ['source', 'quality', 'program']) $(id).onchange = resetPreview
$('sound').onchange = () => {
  resetPreview()
  const mode = $('sound').value
  show('programRow', mode === 'app')
  $('audioHelp').textContent =
    mode === 'app'
      ? 'Только выбранный процесс и его дочерние процессы. Включи звук в программе и проверь индикатор перед показом.'
      : mode === 'system'
        ? 'Друг услышит все приложения и уведомления.'
        : mode === 'none'
          ? 'Друг получит только изображение.'
          : '«Найти входы» запрашивает доступ к микрофону. Для карты захвата выбери её аудиовход.'
  if (mode === 'app') loadPrograms()
}
async function addProgramAudio(state, id) {
  await state.ctx.audioWorklet.addModule('stereo.js')
  if (soundSession !== state) throw Error('Выбор звука изменился.')
  const node = (state.node = new AudioWorkletNode(state.ctx, 'stereo-input', {
    numberOfInputs: 0,
    numberOfOutputs: 1,
    outputChannelCount: [2],
  }))
  state.destination = state.ctx.createMediaStreamDestination()
  node.connect(state.destination)
  const ws = (state.socket = new WebSocket('ws://' + location.host + '/sound'))
  ws.binaryType = 'arraybuffer'
  await new Promise((resolve, reject) => {
    let online = false
    const stop = (msg) => {
      clearTimeout(timer)
      if (online) audioFault(state, msg)
      else reject(Error(msg))
    }
    const timer = setTimeout(
      () => stop('Windows не ответила на запрос звука приложения.'),
      7000,
    )
    ws.onopen = () => {
      ws.send(key)
      ws.send(id)
    }
    ws.onclose = () =>
      stop('Захват приложения прерван. Другие звуки не передаются.')
    ws.onmessage = ({ data }) => {
      if (soundSession !== state) return
      if (data === 'ready') {
        clearTimeout(timer)
        online = true
        resolve()
        return
      }
      if (typeof data === 'string') {
        stop(data)
        return
      }
      if (online) node.port.postMessage(data, [data])
    }
  })
  return state.destination.stream.getAudioTracks()[0]
}
async function addSound(mode) {
  if (mode === 'none') return
  const app = mode === 'app'
  const sel = app ? $('program') : $('sound')
  const item = sel.selectedOptions[0]
  if (!item?.value) throw Error('Выбери приложение для звука.')
  const ctx = new AudioContext({
    sampleRate: 48000,
    latencyHint: 'interactive',
  })
  const state = (soundSession = { ctx })
  await ctx.resume()
  if (soundSession !== state) throw Error('Источник изменился.')
  if (app) {
    const track = await addProgramAudio(state, item.value)
    if (soundSession !== state) throw Error('Источник изменился.')
    stream.addTrack(track)
  }
  const track = stream.getAudioTracks()[0]
  if (!track) throw Error('Windows не предоставила выбранный звук.')
  const analyser = ctx.createAnalyser()
  analyser.fftSize = 2048
  state.source = ctx.createMediaStreamSource(new MediaStream([track]))
  state.source.connect(analyser)
  const buf = new Float32Array(analyser.fftSize)
  let last = 0
  $('audioTitle').textContent = app
    ? item.text.split(' · ').slice(0, 2).join(' · ')
    : item.text
  function update() {
    analyser.getFloatTimeDomainData(buf)
    let peak = 0
    for (const v of buf) peak = Math.max(peak, Math.abs(v))
    if (peak > 0.0006) last = Date.now()
    $('volume').value = Math.sqrt(peak)
    const active = Date.now() - last < 850
    $('signal').textContent = active ? 'Есть звук' : 'Тишина · проверь источник'
    $('signal').classList.toggle('active', active)
  }
  update()
  state.timer = setInterval(update, 80)
  show('audioCheck')
}
