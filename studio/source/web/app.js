'use strict'
const $ = (id) => document.getElementById(id)
const show = (id, on = true) => ($(id).hidden = !on)
const say = (s) => ($('info').textContent = s)
const error = (s) => ($('error').textContent = s)
const browserGuest = document.body.hasAttribute('data-guest')
const guestURL = 'https://veyra-together-play.neonosprey4.chatgpt.site/#'
const key = browserGuest ? '' : location.hash.slice(1)
function roomCode(value) {
  const clean = value.replace(/\s/g,'')
  // 10.4: the one invitation of the Qt screens, "VT4.<room>.VC3.…": the
  // panel answers its VC3 part, which works without the meeting server.
  if (/^VT4\.\d+\.VC3\./i.test(clean)) return clean.slice(clean.indexOf('.', 4) + 1)
  return clean.startsWith(guestURL) ? clean.slice(guestURL.length) : clean
}
let host = !browserGuest,
  peer,
  link,
  pc,
  fast,
  stream,
  approved = false,
  armed = false,
  ending = false,
  ready = false
let lastStatus = '',
  timeout,
  seq = 0,
  lastSeq = -1,
  busy = false,
  pending,
  epoch = 0
const keys = new Set()
function stopTracks() {
  releaseSound()
  stream?.getTracks().forEach((t) => t.stop())
}
async function api(path, body = null) {
  if (browserGuest) {
    if (path === 'stop') return
    throw Error('Эта функция доступна владельцу в Veyra.')
  }
  const r = await fetch('/' + path, {
    method: 'POST',
    headers: { 'X-VC': key },
    body,
    signal: AbortSignal.timeout(3500),
  })
  const s = await r.text()
  if (!r.ok) throw Error(s.trim())
  if (s === 'end') throw Error('Сеанс остановлен. Закрой окно.')
  return s
}
async function finish(reason = '', resume = false) {
  if (ending) return
  window.assist?.ended(reason, resume)
  ending = true
  clearTimeout(resumeTimer)
  nativeVideo.stop()
  input8.close()
  stopMotor()
  closeTest()
  closePipe()
  armed = false
  epoch++
  pending = null
  clearTimeout(timeout)
  stopTracks()
  $('video').srcObject = null
  peer?.destroy()
  show('session', false)
  show('setup', false)
  $('ping').textContent = 'Отключено'
  error(reason || 'Сеанс завершён.')
  try {
    await api('stop')
  } catch {}
  const back = document.createElement('button')
  back.textContent = resume ? 'Отменить переподключение' : 'К началу'
  back.onclick = () => {
    sessionStorage.removeItem(resumeKey)
    location.reload()
  }
  $('error').after(back)
  if (resume) setTimeout(() => {
    if (sessionStorage.getItem(resumeKey)) location.reload()
  }, 1500)
}
window.addEventListener('pagehide', () => {
  stopTracks()
  peer?.destroy()
  if (browserGuest) return
  fetch('/stop', {
    method: 'POST',
    headers: { 'X-VC': key },
    keepalive: true,
  }).catch(() => {})
})
async function beat() {
  try {
    await api('beat')
  } catch {
    finish('Связь с приложением прервана. Закрой панель и открой её снова.')
    return
  }
  setTimeout(beat, 900)
}
if (!browserGuest) {
  beat()
  const eco=$('xboxEco')
  api('xbox-eco').then(value=>{
    eco.checked=value==='true'
    eco.disabled=false
  }).catch(()=>{})
  eco.onchange=async()=>{
    eco.disabled=true
    try{
      eco.checked=(await api('xbox-eco',eco.checked?'on':'off'))==='true'
      $('ecoNote').textContent='Выбор сохранён. Полностью перезапусти Veyra. При сбоях подключения сними отметку и перезапусти ещё раз.'
    }catch(e){eco.checked=!eco.checked;error(e.message)}
    finally{eco.disabled=false}
  }
}
function role(value) {
  host = value && !browserGuest
  document.body.classList.toggle('guest', !value)
  error('')
  show('hostMode', host)
  show('routeHint', host)
  show('v2Setup', host)
  show('hostSetup', host)
  show('guestSetup', !host)
  $('owner').classList.toggle('selected', host)
  $('friend').classList.toggle('selected', !host)
}
$('owner').onclick = (event) => {
  if (browserGuest) return
  role(true)

}
$('friend').onclick = () => role(false)
$('devices').onclick = async () => {
  resetPreview()
  error('')
  try {
    const permission = await navigator.mediaDevices.getUserMedia({
      audio: true,
    })
    permission.getTracks().forEach((t) => t.stop())
    const select = $('sound')
    select.length = 4
    if (!select.value) $('sound').onchange()
    for (const d of await navigator.mediaDevices.enumerateDevices()) {
      if (
        d.kind === 'audioinput' &&
        !['default', 'communications', ''].includes(d.deviceId)
      )
        select.add(new Option(d.label, d.deviceId))
    }
    if (select.length === 4) error('Аудиовходы не найдены.')
    else select.focus()
  } catch {
    error(
      'Нет доступа к аудиовходам. Проверь разрешения Windows для микрофона.',
    )
  }
}
function deadline(ms, msg) {
  clearTimeout(timeout)
  timeout = setTimeout(() => finish(msg), ms)
}
function randomCode() {
  return String(
    100000 + (crypto.getRandomValues(new Uint32Array(1))[0] % 900000),
  )
}
$('create').onclick = async () => {
  error('')
  $('create').disabled = true
  $('friend').disabled = true
  try {
    checkSettings()
    if (direct()) await invite()
    else await start(randomCode())
  } catch (e) {
    if (!$('setup').hidden) error(e.message)
    else finish(e.message)
  } finally {
    $('create').disabled = false
    $('friend').disabled = false
  }
}
const profiles = {
  ultra:[1920,1080,60,45],max:[1920,1080,60,80],
  '720': [1280,720,60,8],
  '1080': [1920,1080,60,16],
  high: [1920,1080,60,28],
  fast: [1920,1080,120,40],
  low: [1280,720,30,3],
}
let maxBitrate = 16000000, adaptiveCap = maxBitrate, stable = 0, congested = 0
const codecsHere = RTCRtpSender.getCapabilities?.('video')?.codecs || []
for (const [mime, label] of [['h264','H.264'],['av1','AV1'],['h265','HEVC'],['vp9','VP9']])
  if (codecsHere.some(c => c.mimeType.toLowerCase() === 'video/'+mime))
    $('codec').add(new Option(label+' · приоритет', mime))
$('refresh').onclick = async () => {
  if (!host || approved || ending) return
  resetPreview()
  $('refresh').disabled = $('preview').disabled = true
  let probe
  try {
    let list = await navigator.mediaDevices.enumerateDevices()
    if (!list.some(d => d.kind === 'videoinput' && d.label)) {
      probe = await navigator.mediaDevices.getUserMedia({video:true,audio:false})
      list = await navigator.mediaDevices.enumerateDevices()
    }
    $('source').length = 1
    for (const d of list)
      if (d.kind === 'videoinput' && d.deviceId && d.label)
        $('source').add(new Option(d.label,d.deviceId))
    if ($('source').length === 1) throw Error()
    $('sourceNote').textContent = 'Выбери карту захвата или виртуальную камеру Veyra в списке. Проверь кадр перед показом. Если карта занята, выбери окно.'
  } catch {
    error('Проверь доступ к камере в Windows. Можно продолжить с окном Veyra.')
  } finally {
    probe?.getTracks().forEach(t => t.stop())
    $('refresh').disabled = $('preview').disabled = false
  }
}
function toggleHUD() {
  if (ending || $('screen').hidden) return
  $('hud').hidden = !$('hud').hidden
  $('hudButton').setAttribute('aria-pressed',String(!$('hud').hidden))
  if (!$('hud').hidden) stats().catch(()=>{})
}
$('hudButton').onclick = toggleHUD
window.addEventListener('keydown', e => {
  if ((e.key === 'F3' || (e.shiftKey && e.key==='Tab' && ready && !host && document.fullscreenElement)) && !$('screen').hidden) {
    e.preventDefault()
    if (!e.repeat) toggleHUD()
  }
})
$('preview').onclick = async () => {
  error('')
  const controls = [
    'preview',
    'source',
    'refresh',
    'program',
    'programRefresh',
    'devices',
    'sound',
    'quality', 'codec', 'adaptive', 'priority', 'engine', 'nativeWindow','nativeRate','nativeCodec','nativeSize','nativeFPS','live8','renderFeed','nativeAdaptive','nativeRefresh',
  ]
  controls.forEach((id) => ($(id).disabled = true))
  const mode = $('sound').value
  const device =
    mode === 'none' || mode === 'system' || mode === 'app' ? '' : mode
  const quality = $('quality').value
  const [width,height,fps,mbps] = qualityLab.capture(quality)
  maxBitrate = adaptiveCap = mbps * 1000000
  stable = congested = 0
  const native=nativeVideo.selected()
  const input = native?'':$('source').value
  try {
    if (mode === 'app' && !$('program').value)
      throw Error('Выбери приложение для звука.')
    if (!mode) throw Error('Выбери источник звука или «Без звука».')
    show('approve', false)
    stopTracks()
    stream = native ? await nativeVideo.preview() : input ? await navigator.mediaDevices.getUserMedia({
      audio:false,
      video:{deviceId:{exact:input},width:{ideal:width,max:width},
        height:{ideal:height,max:height},frameRate:{ideal:fps,max:fps}},
    }) : await navigator.mediaDevices.getDisplayMedia({
      video: {
        displaySurface: 'window',
        width: { ideal: width, max: width },
        height: { ideal: height, max: height },
        frameRate: { ideal: fps, max: fps },
      },
      audio: mode === 'system' && {
        suppressLocalAudioPlayback: false,
        echoCancellation: false,
        noiseSuppression: false,
        autoGainControl: false,
      },
      windowAudio: 'window',
      systemAudio: mode === 'system' ? 'include' : 'exclude',
      monitorTypeSurfaces: 'exclude',
      selfBrowserSurface: 'exclude',
      surfaceSwitching: 'exclude',
    })
    const v = stream.getVideoTracks()[0]
    if (input && v.getSettings().deviceId !== input)
      throw Error('Устройство изменилось. Обнови список видеовходов.')
    if (!native && !input && v.getSettings().displaySurface !== 'window')
      throw Error('Выбери отдельное окно Veyra.')
    if (mode !== 'system' && stream.getAudioTracks().length)
      throw Error('Windows добавила непредусмотренный звук. Захват остановлен.')
    if (device) {
      const audio = await navigator.mediaDevices.getUserMedia({
        audio: {
          deviceId: { exact: device },
          echoCancellation: false,
          noiseSuppression: false,
          autoGainControl: false,
          channelCount: 2,
        },
      })
      stream.addTrack(audio.getAudioTracks()[0])
    }
    await addSound(mode)
    if (mode !== 'none' && !stream.getAudioTracks().length)
      throw Error(
        'Окно передано без звука. Нажми «Найти входы», выбери аудиовход карты захвата и повтори попытку.',
      )
    for (const t of stream.getTracks()) {
      if (t.readyState !== 'live') throw Error('Захват прерван.')
      t.onended = () => finish('Захват окна или звука завершён.')
    }
    if(native){
      show('screen');show('approve');show('runPath',false)
      say('Локальный снимок. Проверь выбранное окно, звук и число сверки. После подтверждения гость сможет открыть плеер.')
      return
    }
    v.contentHint = $('priority').value==='detail'?'detail':'motion'
    $('video').srcObject = stream
    if (ending) {
      stopTracks()
      return
    }
    show('screen')
    show('approve')
    $('runPath').hidden=true
    $('video')
      .play()
      .catch(() => {})
    const actual = v.getSettings()
    const info = [input ? v.label : 'Окно', actual.width && actual.width+'×'+actual.height,
      actual.frameRate && Math.round(actual.frameRate)+' FPS'].filter(Boolean).join(' · ')
    say(info+'. Проверь изображение, звук и число сверки. '+(actual.frameRate && actual.frameRate < fps*0.9 ? 'Частота источника ниже выбранной.' : 'Показ ждёт подтверждения.'))
    $('screen').scrollIntoView({ block: 'center' })
  } catch (e) {
    stopTracks()
    nativeVideo.clear()
    $('runPath').hidden=false
    show('screen', false)
    error(
      e.name === 'NotAllowedError'
        ? 'Захват отменён или нет разрешения.'
        : input && ['NotReadableError','OverconstrainedError','NotFoundError','AbortError'].includes(e.name)
          ? 'Видеовход занят или режим недоступен. Выбери окно Veyra либо другой вход и проверь звук.'
          : e.message,
    )
  } finally {
    controls.forEach((id) => ($(id).disabled = false))
  }
}
$('code').onkeydown = (e) => {
  if (e.key === 'Enter') $('join').click()
}
$('copyRoom').onclick = async () => {
  try {
    await navigator.clipboard.writeText($('room').textContent)
    $('copyRoom').textContent = 'Код скопирован'
  } catch {
    say('Отправь другу шесть цифр вручную.')
  }
}
$('join').onclick = async () => {
  if (host || peer || ending || busy || $('join').disabled) return
  const code = roomCode($('code').value)
  const manual = code.startsWith('VC3.')
  if (!manual && !/^\d{6}$/.test(code))
    return error('Введи шесть цифр или вставь приглашение VC3.')
  $('join').disabled = true
  $('owner').disabled = true
  $('mode').value = manual ? 'direct' : 'short'
  try {
    if (manual) await respond(code)
    else await start(code)
  } catch (e) {
    error(e.message)
  } finally {
    $('join').disabled = false
    $('owner').disabled = false
  }
}
$('end').onclick = () => {
  if (ending) return
  send({ bye: true })
  sessionStorage.removeItem(resumeKey)
  // Let the goodbye leave before the connection closes.
  setTimeout(() => finish(), link?.open ? 150 : 0)
}
$('video').onplaying = () => show('placeholder', false)
$('mute').onclick = async () => {
  const v = $('video')
  v.muted = !v.muted
  try {
    await v.play()
    $('mute').textContent = v.muted ? 'Включить звук' : 'Выключить звук'
  } catch {
    error('Не удалось запустить звук.')
  }
}
$('full').onclick = () =>
  $('screen')
    .requestFullscreen()
    .catch(() => error('Полноэкранный режим недоступен.'))
async function start(code) {
  const config = await rtcOptions()
  window.lastRtcConfig = config
  error('')
  show('setup', false)
  show('session')
  show('hostTools', false)
  show('guestTools', false)
  $('room').textContent = '······'
  say(resuming ? 'Восстанавливаем сеанс ' + code + '…' : 'Подключение к PeerJS…')
  roomNow = code
  if (resuming) resumeDeadline()
  else if (host) {
    clearTimeout(timeout)
    timeout = setTimeout(fallbackDirect, 12000)
  } else
    deadline(
      30000,
      'Сервер недоступен. Попроси владельца создать приглашение без PeerJS.',
    )
  const roomID = 'vc10-' + code
  peer = new Peer(host ? roomID : 'vcg10-' + crypto.randomUUID(), { config })
  const originalPeer = peer
  let retries = 0
  originalPeer.on('disconnected', () => {
    if (ending || link || peer !== originalPeer || originalPeer.destroyed || retries >= 2) return
    setTimeout(() => {
      if (!ending && !link && peer === originalPeer && originalPeer.disconnected && !originalPeer.destroyed)
        originalPeer.reconnect()
    }, 750 * ++retries)
  })
  peer.on('call', (call) => call.close())
  peer.on('connection', (c) => {
    if (
      peer !== originalPeer ||
      !host ||
      link ||
      c.label !== 'vc10' ||
      c.serialization !== 'json'
    ) {
      c.close()
      return
    }
    attach(c)
  })
  peer.on('error', (e) => {
    if (peer !== originalPeer) return
    if (resuming && !link?.open && !ending && ['peer-unavailable', 'unavailable-id', 'network', 'socket-error', 'server-error', 'socket-closed', 'disconnected'].includes(e.type)) {
      retryResume()
      return
    }
    if (
      ending ||
      (link?.open &&
        [
          'network',
          'socket-error',
          'disconnected',
          'peer-unavailable',
        ].includes(e.type))
    )
      return
    if (
      host &&
      !link &&
      !ending &&
      [
        'network',
        'socket-error',
        'server-error',
        'socket-closed',
        'disconnected',
      ].includes(e.type)
    ) {
      fallbackDirect()
      return
    }
    finish(
      {
        'peer-unavailable':
          'Проверь код. Если он верный, попроси владельца нажать «Если код не работает».',
        'unavailable-id': 'Код занят. Создай комнату заново.',
      }[e.type] || 'Ошибка PeerJS (' + e.type + '). Проверь доступ к сети.',
    )
  })
  peer.on('open', () => {
    if (peer !== originalPeer || link || ending) return
    clearTimeout(timeout)
    if (resuming) resumeDeadline()
    $('room').textContent = code
    show('copyRoom', host)
    show('manualSwitch', host)
    if (host) {
      if (resuming) say('Комната ' + code + ' открыта снова. Ждём второй ПК…')
      else {
        say(
          'Отправь другу шесть цифр. Пусть он запустит Veyra, выберет «Я гость» и введёт код. До подтверждения показ выключен.',
        )
        deadline(600000, 'Время ожидания истекло.')
      }
    } else
      attach(
        peer.connect(roomID, {
          label: 'vc10',
          serialization: 'json',
          reliable: true,
        }),
      )
  })
}
function send(obj) {
  if (link?.open && !ending) link.send(obj)
}
function fail(e) {
  console.error(e)
  finish('Не удалось согласовать трансляцию. Попробуй подключиться заново.')
}
function attach(c) {
  show('manualSwitch', false)
  link = c
  say('Устанавливаем защищённое соединение…')
  if (resuming) resumeDeadline()
  else
    deadline(
      35000,
      'Не удалось связать два ПК. Проверь сеть, доступность PeerJS и ограничения NAT.',
    )
  c.on('error', (e) => {
    if (c === link) fail(e)
  })
  c.on('close', () => {
    if (c !== link) return // an attempt abandoned while resuming
    farewell ? finish('Друг завершил сеанс.') : lost('Связь с другом потеряна.')
  })
  c.on('data', (m) => receive(m).catch(fail))
  const connected = async () => {
    try {
      pc = c.peerConnection
      pc.ontrack = ({ track }) => {
        if (host) {
          track.stop()
          return
        }
        stream.addTrack(track)
        $('video').srcObject = stream
        $('video')
          .play()
          .catch(() => {})
      }
      if (!host) stream = new MediaStream()
      if (host)
        setInterval(() => {
          if (armed && performance.now() - lastInput > 1000) {
            $('padState').textContent = 'Нет данных от игрока. Кнопки отпущены.'
            lastStatus = ''
          }
        }, 500)
      // Isolate live input from reliable, ordered session messages.
      fast = pc.createDataChannel('pad', {
        negotiated: true,
        id: 42,
        ordered: false,
        maxRetransmits: 0,
      })
      fast.binaryType = 'arraybuffer'
      try {qualityLab.connect()} catch { /* Older guests still support manual settings. */ }
      if (host) fast.onmessage = ({ data }) => {
        readPad(data)
        if(armed && input8.validPacket(data) && performance.now()-echoAt>500 && fast.bufferedAmount===0){
          echoAt=performance.now()
          fast.send(data.slice(0,4))
        }
      }
      else fast.onmessage=({data})=>{
        if(!armed||!(data instanceof ArrayBuffer)||data.byteLength!==4)return
        const n=new DataView(data).getUint32(0), stamp=padTimes[n%256]
        if(stamp?.seq===n){padRTT=Math.round(performance.now()-stamp.at);echoAt=performance.now();input8.rttSample(padRTT)}
      }
      fast.onclose = () => lost('Канал управления закрыт.')
      // 9.2: a short network outage keeps the session. Browsers bring ICE back
      // by themselves while the route exists; input is released meanwhile (the
      // owner's module lets go after 300 ms without packets).
      let outage = 0
      pc.addEventListener('connectionstatechange', () => {
        if (ending) return
        if (pc.connectionState === 'disconnected') {
          if (!outage) outage = performance.now()
          $('padState').textContent = 'Связь прервалась · кнопки отпущены · восстанавливаем…'
          input8.outage?.(true)
        } else if (pc.connectionState === 'failed') {
          lost('Связь потеряна полностью.')
        } else if (pc.connectionState === 'connected' && outage) {
          const lost = Math.round((performance.now() - outage) / 100) / 10
          outage = 0
          $('padState').textContent = 'Связь восстановлена через ' + lost + ' с'
          input8.outage?.(false)
        }
      })
      const fingerprints = [pc.localDescription, pc.remoteDescription]
        .map((d) => d.sdp.match(/a=fingerprint:sha-256 ([0-9A-F:]+)/i)[1])
        .sort()
        .join('|')
      const hash = await crypto.subtle.digest(
        'SHA-256',
        new TextEncoder().encode(fingerprints),
      )
      $('check').textContent = String(
        new DataView(hash).getUint32(0) % 1000000,
      ).padStart(6, '0')
      sessionPrint = fingerprints
      show('checkBox')
      show('hostTools', host)
      show('guestTools', !host)
      show('media', host)
      show('screen', !host)
      show('roomBox', false)
      if (host) {
        $('sound').value = 'app'
        $('sound').onchange()
        if (lastV2 === 'ready' && !prepared) $('prepare').click()
      }
      stats().catch(() => {})
      send({ caps: { input: 2, native: !browserGuest } })
      say(
        host
          ? 'Сверь второе число с другом по голосу. Если оно отличается, заверши сеанс.'
          : 'Назови владельцу число «Сверка». Дождись подтверждения показа.',
      )
      deadline(600000, 'Время подтверждения истекло.')
      if (resuming) {
        send({ resumeProof: await resumeProof(resuming.secret, host ? 'owner' : 'guest', fingerprints) })
        resumeWait = setTimeout(() => {
          if (!resumed && !ending)
            say('Ключ прошлого сеанса не подтвердился. Сверьте число голосом, как при первом подключении.')
        }, 8000)
        if (proofWaiting) checkResume(proofWaiting)
      }
      let last = performance.now()
      c.on('data', (m) => {
        if (m?.pong) last = performance.now()
      })
      const timer = setInterval(() => {
        if (ending) return clearInterval(timer)
        if (performance.now() - last > 12000)
          return lost('Нет ответа от второго ПК.')
        send({ ping: performance.now() })
      }, 1500)
    } catch (e) {
      fail(e)
    }
  }
  if (c.open) connected()
  else c.on('open', connected)
}
$('approve').onclick = async () => {
  if (!host || approved || ending || !stream) return
  if(nativeVideo.selected())return nativeVideo.invite()
  if(stream.active) await sendApprovedStream()
}
async function sendApprovedStream(){
  if(!host||approved||ending||!stream)return
  show('media', false)
  $('runPath').hidden=true
  show('approve', false)
  $('session').classList.add('live')
  clearTimeout(timeout)
  try {
    for (const t of stream.getTracks()) {
      const tx = pc.addTransceiver(t, {
        direction: 'sendonly',
        streams: [stream],
        ...(t.kind === 'video' ? { sendEncodings: [{ maxBitrate }] } : {}),
      })
      if (t.kind === 'video' && tx.setCodecPreferences) {
        const codecs = RTCRtpSender.getCapabilities('video')?.codecs || []
        const preferred = $('codec').value === 'auto' ? qualityLab.codec() : $('codec').value
        const rank = c => c.mimeType.toLowerCase() === 'video/'+preferred ? 0 :
          c.mimeType.toLowerCase() === 'video/h264' ? 1 : 2
        try {
          tx.setCodecPreferences([...codecs].sort((a, b) => rank(a) - rank(b)))
        } catch {}
      }
    }
    await pc.setLocalDescription(await pc.createOffer())
    approved = true
    send({ offer: pc.localDescription.sdp })
    deadline(20000, 'Нет ответа на запрос трансляции.')
  } catch (e) {
    fail(e)
  }
}
async function receive(m) {
  if (!m || typeof m !== 'object' || ending) return
  if(m.vt6){nativeVideo.handle(m);return}
  // 9.3.2: session details (assist.js)
  if (m.vx && typeof m.vx === 'object') {
    window.assist?.message(m.vx)
    return
  }
  if (m.bye === true) {
    farewell = true
    return
  }
  if (!host && ready && typeof m.resume === 'string' && /^[0-9a-f]{64}$/.test(m.resume)) {
    resumeSecret = m.resume
    return
  }
  if (typeof m.resumeProof === 'string') {
    await checkResume(m.resumeProof)
    return
  }
  if (m.caps && typeof m.caps === 'object') {
    input8.caps(m.caps)
    return
  }
  if (m.ni && typeof m.ni === 'object') {
    input8.handle(m.ni)
    return
  }
  if (host && !ready && m.padTest === true) {
    show('remoteTest')
    $('remoteTest').textContent = 'Друг проверил геймпад · ввод обнаружен'
    return
  }
  if (!host && ready && armed && Array.isArray(m.buzz)) {
    if (
      m.buzz.length === 3 &&
      m.buzz.every((v) => Number.isSafeInteger(v) && v >= 0) &&
      m.buzz[0] <= 255 &&
      m.buzz[1] <= 255 &&
      m.buzz[2] <= 1000
    )
      gameMotor(...m.buzz)
    return
  }
  if (typeof m.ping === 'number') {
    send({ pong: m.ping })
    return
  }
  if (typeof m.pong === 'number') {
    if(host)qualityLab.ping(Math.max(0,performance.now()-m.pong))
    $('ping').classList.add('live')
    $('ping').textContent =
      'RTT · ' + Math.max(0, Math.round(performance.now() - m.pong)) + ' мс'
    return
  }
  if (!host && !approved && typeof m.offer === 'string') {
    approved = true
    clearTimeout(timeout)
    await pc.setRemoteDescription({ type: 'offer', sdp: m.offer })
    await pc.setLocalDescription(await pc.createAnswer())
    if(!nativeVideo.active()||nativeVideo.receiver())tunePlayout()
    else{show('screen',false);show('full',false);show('qualityLab',false);show('sharpen',false);show('quickPlay',false)}
    $('session').classList.add('live')
    send({ answer: pc.localDescription.sdp })
    ready = true
    window.assist?.started()
    resumeSettled()
    closeTest()
    show('hudButton')
    show(
      'mute',
      pc.getReceivers().some((r) => r.track?.kind === 'audio'),
    )
    say(
      pc.getReceivers().some((r) => r.track?.kind === 'audio')
        ? 'Показ начался. Включи звук и дождись передачи управления.'
        : 'Показ без звука. Дождись передачи управления.',
    )
  } else if (host && approved && !ready && typeof m.answer === 'string') {
    await pc.setRemoteDescription({ type: 'answer', sdp: m.answer })
    for (const o of $('cap').options) o.disabled = Number(o.value) > maxBitrate
    show('liveCap',!nativeVideo.active())
    show('hudButton')
    tuneVideo().catch(() => {})
    clearTimeout(timeout)
    ready = true
    window.assist?.started()
    closeTest()
    say(
      (stream.getAudioTracks().length
        ? 'Идёт передача видео и звука. '
        : 'Идёт показ без звука. ') +
        'Передавай управление только тому, кому доверяешь.',
    )
    if (resumed) say('Показ восстановлен автоматически. Управление у тебя: передай его снова, когда будете готовы.')
    $('control').disabled = !prepared
    resumeSecret = hex(crypto.getRandomValues(new Uint8Array(32)))
    send({ resume: resumeSecret })
    resumeSettled()
  } else if (!host && ready && armed && typeof m.focused === 'boolean') {
    if (!m.focused) stopMotor()
    say(
      m.focused
        ? 'Ты управляешь Xbox.'
        : 'Пауза. Попроси владельца проверить активное окно.',
    )
  } else if (!host && ready && typeof m.armed === 'boolean') {
    stopMotor()
    armed = m.armed
    keys.clear()
    input8.resetEdges()
    input8.gate(true)
    say(armed ? 'Управление передано тебе.' : 'Управление у владельца.')
  }
}
let xboxNotice = ''
let prepared = false,
  lastInput = 0
$('prepare').onclick = async () => {
  $('prepare').disabled = true
  try {
    await api('prepare')
    if ($('error').textContent === xboxNotice) error('')
    prepared = true
    $('prepare').disabled = true
    $('prepare').textContent = 'Связь есть'
    $('control').disabled = !ready
    $('padState').textContent = focusHint
  } catch (e) {
    $('prepare').disabled = false
    xboxNotice = e.message
    error(xboxNotice)
  }
}
$('control').onclick = async () => {
  if (!ready || !prepared || ending) return
  $('control').disabled = true
  try {
    const next = !armed
    armed = false
    epoch++
    pending = null
    await api(next ? 'arm' : 'pause')
    armed = next
    if (armed) openPipe()
    else closePipe()
    lastStatus = ''
    send({ armed })
    $('control').textContent = armed
      ? 'Вернуть управление'
      : 'Передать управление'
    lastInput = performance.now()
    resetMonitor(armed)
    $('padState').textContent = armed
      ? 'Жду данные от друга…'
      : 'Управление выключено'
  } catch (e) {
    finish(e.message)
  } finally {
    $('control').disabled = false
  }
}
// Owner: forward each guest packet to the bridge at once. Ordering, lost
// button edges and freshness are handled in Go; nothing waits for an ACK.
function readPad(data) {
  if (!armed || !ready || ending || !input8.validPacket(data)) return
  lastInput = performance.now()
  window.ui93?.friendInput(data.slice(4, 16))
  const ws = pipe
  if (ws?.confirmed && ws.readyState === 1) {
    if (ws.bufferedAmount < 4096) ws.send(data)
    return
  }
  // Cold fallback while the loopback socket (re)connects: newest packet over HTTP.
  pending = data
  displayInput(data.slice(4, 16))
  if (!busy) flush()
}
function showStatus(status) {
  if (lastStatus !== status) {
    send({ focused: status === 'ok' })
    lastStatus = status
  }
  const text =
    status === 'wait'
      ? 'Пауза. Открой Veyra либо разреши управление в фоне.'
      : $('allowBackground').checked
        ? 'Идёт передача команд · Фоновый режим'
        : 'Идёт передача команд'
  if ($('padState').classList.contains('wait') !== (status === 'wait'))
    $('padState').classList.toggle('wait', status === 'wait')
  if ($('padState').textContent !== text) $('padState').textContent = text
}
async function flush() {
  busy = true
  while (pending && armed && !ending) {
    const p = pending,
      version = epoch
    pending = null
    try {
      const status = await api('pad', p)
      if (version === epoch) showStatus(status)
    } catch (e) {
      finish(e.message)
    }
  }
  busy = false
}
const buttons = [
  'Space',
  'KeyC',
  'KeyX',
  'KeyV',
  'KeyQ',
  'KeyE',
  'ShiftLeft',
  'KeyR',
  'Backspace',
  'Enter',
  'KeyZ',
  'KeyF',
  'ArrowUp',
  'ArrowDown',
  'ArrowLeft',
  'ArrowRight',
]
const mask = [
  4096, 8192, 16384, 32768, 256, 512, 0, 0, 32, 16, 64, 128, 1, 2, 4, 8,
]
const axes = ['KeyA', 'KeyD', 'KeyS', 'KeyW', 'KeyJ', 'KeyL', 'KeyK', 'KeyI']
window.addEventListener('keydown', (e) => {
  if (
    host ||
    !armed ||
    e.target instanceof HTMLSelectElement ||
    e.altKey ||
    e.ctrlKey ||
    e.metaKey ||
    (!buttons.includes(e.code) && !axes.includes(e.code))
  )
    return
  e.preventDefault()
  if (!keys.has(e.code)) {
    keys.add(e.code)
    transmit()
  }
})
window.addEventListener('keyup', (e) => {
  if (keys.delete(e.code)) transmit()
})
window.addEventListener('blur', () => {
  keys.clear()
  transmit(true)
})
let echoAt=0,padRTT=null,repeatAt=0
const padTimes=new Array(256)
let sentAt = 0,
  lastReport
function transmit(reset = false) {
  if (host || !armed || ending) return
  const native = input8.native()
  if (!native && (fast?.readyState !== 'open' || fast.bufferedAmount > 256)) return
  const buffer = new ArrayBuffer(16),
    v = new DataView(buffer)
  if (!reset && !nativeVideo.suspended() && ((document.hasFocus() && !document.hidden)||nativeVideo.viewer())) {
    const currentPad = controller()
    let g = document.hasFocus()||currentPad?.origin==='SDL'?currentPad:null
    // 9.3.2: the pad drives the session menu while it is open, not the Xbox
    if (window.assist?.padBlocked) g = null
    // Native: Go reads the SDL pad itself on the SDL thread; only the keyboard or a browser pad come from here.
    const shown = g
    if (native && g?.origin === 'SDL') g = null
    let bits = 0
    buttons.forEach((code, i) => {
      if (keys.has(code) || g?.buttons[i]?.pressed) bits |= mask[i]
    })
    v.setUint16(4, bits, true)
    for (let i = 6; i <= 7; i++)
      v.setUint8(
        i,
        keys.has(buttons[i])
          ? 255
          : Math.round(255 * input8.trigger(g?.buttons[i]?.value || 0)),
      )
    // Dead zones apply to the gamepad only; keyboard keys are full deflection.
    const a = [0, 1, 2, 3].map((i) => (g?.axes[i] || 0) * (i % 2 ? -1 : 1))
    const z = [...input8.stick(a[0], a[1]), ...input8.stick(a[2], a[3])]
    for (let i = 0; i < 4; i++) {
      const k =
        Number(keys.has(axes[2 * i + 1])) - Number(keys.has(axes[2 * i]))
      v.setInt16(8 + 2 * i, Math.round(32767 * (k || z[i])), true)
    }
    const msg = shown
      ? 'Геймпад · ' + shown.id
      : 'Клавиатура · Нажми кнопку геймпада для подключения'
    if ($('input').textContent !== msg) $('input').textContent = msg
  }
  if (native) {
    input8.gate()
    input8.overlay(buffer)
    return
  }
  const current = new Uint8Array(buffer, 4)
  const now = performance.now()
  const unchanged=lastReport&&current.every((v,i)=>v===lastReport[i])
  if(!reset&&unchanged&&now-sentAt<22&&(!repeatAt||now<repeatAt))return
  // One fresh state shortly after a button edge; the edge history covers a lost packet.
  repeatAt=lastReport&&(current[0]!==lastReport[0]||current[1]!==lastReport[1])?now+6:0
  v.setUint32(0, ++seq)
  padTimes[seq%256]={seq,at:now}
  lastReport = current
  sentAt = now
  fast.send(input8.packet(buffer))
}
setInterval(() => { if (!host && armed) transmit() }, 4)

const focusHint =
  'Оставь активным окно Veyra. При смене приложения ввод приостановится.'
const bgHint =
  'Друг может управлять Xbox, даже когда ты в другом приложении. «Вернуть управление» отключает этот режим.'
$('focusHint').textContent = focusHint
const bg = $('allowBackground')
function resetMonitor(on) {
  show('inputPanel', on)
  bg.checked = false
  bg.disabled = false
  $('focusHint').textContent = focusHint
  $('received').textContent = 'Жду нажатия от друга'
  $('padState').classList.remove('wait')
}
bg.onchange = async () => {
  if (!armed || ending) {
    bg.checked = false
    return
  }
  const current = epoch,
    requested = bg.checked
  bg.disabled = true
  try {
    await api(requested ? 'background-on' : 'background-off')
    if (current === epoch)
      $('focusHint').textContent = requested ? bgHint : focusHint
  } catch (e) {
    if (current === epoch) finish(e.message)
  } finally {
    bg.disabled = false
  }
}
const padLabels = [
  '↑',
  '↓',
  '←',
  '→',
  'Menu',
  'View',
  'LS',
  'RS',
  'LB',
  'RB',
  '',
  '',
  'A',
  'B',
  'X',
  'Y',
]
function displayInput(buffer) {
  const v = new DataView(buffer),
    bits = v.getUint16(0, true)
  const names = []
  for (let i = 0; i < 16; i++)
    if (padLabels[i] && bits & (1 << i)) names.push(padLabels[i])
  if (v.getUint8(2) > 15) names.push('LT')
  if (v.getUint8(3) > 15) names.push('RT')
  for (const i of [4, 8]) {
    if (
      Math.abs(v.getInt16(i, true)) > 4500 ||
      Math.abs(v.getInt16(i + 2, true)) > 4500
    )
      names.push(i === 4 ? 'Левый стик' : 'Правый стик')
  }
  if (names.length) {
    const text = 'Последний ввод от друга · ' + names.join(' + ')
    if ($('received').textContent !== text) $('received').textContent = text
  }
}
const v2Labels = {
  idle: 'Не запущено',
  launched: 'Ожидание Xbox V2',
  loading: 'Подключение к консоли',
  ready: 'Канал управления готов',
}
const oberonLabels = {
  idle: 'Не запущено',
  launched: 'Ожидание Oberon на Xbox',
  loading: 'Oberon подключается',
  ready: 'Канал управления готов',
}
let lastV2 = 'idle'
window.lastV2Reset = () => {
  lastV2 = ''
}
async function checkVeyra() {
  if (ending || !host) return
  try {
    const state = await api('status')
    const ok = state === 'ready'
    $('v2State').textContent = (window.xboxVia?.() === 'Oberon' ? oberonLabels[state] : v2Labels[state]) || 'Проверка'
    $('v2State').classList.toggle('ok', ok)
    const via = window.xboxVia?.() || 'Xbox V2'
    $('v2Session').textContent = via + ' · ' + (via === 'Oberon' ? oberonLabels[state] : v2Labels[state])

    if (state === 'launched' && lastV2 !== state && window.xboxVia?.() !== 'Oberon')
      $('launchStatus').textContent =
        'На панели 🎮 карты захвата выбери Xbox и включи Remote Play. Канал проверяется автоматически.'
    if (state === 'loading' && lastV2 !== state && window.xboxVia?.() !== 'Oberon')
      $('launchStatus').textContent =
        'Модуль Connect загружен в Veyra. Жду готовности геймпада.'
    if (state === 'idle' && lastV2 !== 'idle')
      $('launchStatus').textContent = 'Перезапусти Veyra.'
    if (via === 'Oberon' && state !== lastV2)
      $('launchStatus').textContent =
        state === 'ready'
          ? 'Oberon на Xbox готов принимать ввод. Можешь создать приглашение.'
          : 'Ждём Oberon на Xbox. Подсказка — выше.'
    else if (state === 'ready' && lastV2 !== 'ready')
      $('launchStatus').textContent =
        'Veyra сообщила о готовности ввода. Можешь создать приглашение.'
    lastV2 = state
    if (
      ok &&
      link?.open &&
      !prepared &&
      !$('hostTools').hidden &&
      !$('prepare').disabled &&
      !ending
    )
      $('prepare').click()
    if (!ok && prepared) {
      prepared = armed = false
      closePipe()
      resetMonitor(false)
      pending = null
      epoch++
      $('prepare').disabled = false
      $('prepare').textContent = 'Проверить ' + (window.xboxVia?.() || 'Xbox V2')
      $('control').textContent = 'Передать управление'
      $('control').disabled = true
      $('padState').textContent =
        'Управление остановлено. Проверь подключение ' + (window.xboxVia?.() || 'Xbox V2') + '.'
      send({ armed: false })
      await api('stop')
    }
  } catch {}
}
checkVeyra()
setInterval(checkVeyra, 1000)

$('manualSwitch').onclick = () => {
  if (host && !link && !ending) fallbackDirect(true)
}
function fallbackDirect(byChoice = false) {
  if (ending || link || direct()) return
  clearTimeout(timeout)
  const old = peer
  peer = null
  $('mode').value = 'direct'
  old?.destroy()
  invite(!byChoice)
}
// Initial negotiation uses only an SCTP channel. Media is added over that
// channel after the owner has compared the DTLS fingerprints.
const direct = () => $('mode').value === 'direct'
function selectRoute() {
  const manual = direct()

  show('directSettings')
  $('hostNote').textContent = manual
    ? 'Отправь приглашение в личный чат и вставь ответ друга.'
    : 'Отправь другу шесть цифр. Ты решаешь, когда начать показ и передать управление.'
  $('create').textContent = manual ? 'Создать приглашение' : 'Пригласить друга'
  $('routeHint').textContent = manual
    ? 'Обменяйтесь кодами в личном чате. В них есть сетевые адреса.'
    : 'Для шести цифр нужен доступ к серверу PeerJS.'
}
$('mode').onchange = selectRoute
selectRoute()
const route = () => $('provider').value
const rtcUrl = /^turns?:[a-z0-9._-]+(:[0-9]{1,5})?(\?transport=(tcp|udp))?$/i
function diag(text, bad = false) {
  $('diag').textContent = text
  $('diag').classList.toggle('bad', bad)
}
$('provider').onchange = () => {
  show('meteredFields', route() === 'metered')
  show('customFields', route() === 'custom')
  diag(
    route() === 'auto'
      ? 'Проверка покажет, нашёл ли WebRTC внешний адрес.'
      : route() === 'lan'
        ? 'Только адреса этой сети, без внешних серверов. Оба ПК должны быть в одной локальной сети. Без Интернета выбери «Приглашение».'
        : 'Проверка запросит адрес на сервере TURN. Ключи не включаются в приглашение.',
  )
}
function checkSettings() {
  if (route() === 'metered') {
    const name = $('project')
      .value.trim()
      .toLowerCase()
      .replace(/^https:\/\//, '')
      .replace(/\/$/, '')
      .replace(/\.metered\.live$/, '')
    if (!/^[a-z0-9][a-z0-9-]{0,62}$/.test(name) || !$('apiKey').value.trim())
      throw Error('Укажи имя приложения Metered и TURN API Key.')
    return name
  }
  if (route() === 'custom' && !rtcUrl.test($('turn').value.trim()))
    throw Error(
      'Проверь адрес TURN. Например, turns:relay.example.org:443?transport=tcp',
    )
}
async function rtcOptions() {
  const name = checkSettings()
  // LAN mode: host candidates only, no STUN/TURN request leaves the local network.
  if (route() === 'lan') return { iceServers: [] }
  if (route() === 'auto')
    return {
      iceServers: [
        {
          urls: [
            'stun:stun.cloudflare.com:3478',
            'stun:stun.l.google.com:19302',
            'stun:stun1.l.google.com:19302',
          ],
        },
      ],
    }
  let iceServers = []
  if (route() === 'metered') {
    let data
    try {
      const res = await fetch(
        'https://' +
          name +
          '.metered.live/api/v1/turn/credentials?apiKey=' +
          encodeURIComponent($('apiKey').value.trim()),
        {
          credentials: 'omit',
          cache: 'no-store',
          redirect: 'error',
          signal: AbortSignal.timeout(10000),
        },
      )
      if (!res.ok) throw Error()
      data = await res.json()
    } catch {
      throw Error(
        'Metered не выдал настройки TURN. Проверь имя приложения, ключ и доступ к сервису.',
      )
    }
    if (Array.isArray(data))
      for (const item of data.slice(0, 20)) {
        if (
          !item ||
          typeof item.username !== 'string' ||
          typeof item.credential !== 'string'
        )
          continue
        for (const url of [item.urls].flat())
          if (typeof url === 'string' && rtcUrl.test(url))
            iceServers.push({
              urls: url,
              username: item.username,
              credential: item.credential,
            })
      }
    if (!iceServers.length)
      throw Error(
        'Metered не вернул адреса TURN. Проверь ключ TURN в кабинете.',
      )
  } else {
    iceServers.push({
      urls: $('turn').value.trim(),
      username: $('turnUser').value.trim(),
      credential: $('turnPass').value,
    })
  }
  return { iceServers, iceTransportPolicy: 'relay' }
}
const failures = new WeakMap()
function makeConnection(config) {
  const conn = new RTCPeerConnection(config)
  const errors = new Set()
  failures.set(conn, errors)
  conn.onicecandidateerror = (e) => errors.add(e.errorCode)
  return conn
}
function countTypes(sdp) {
  const lines = sdp.split(/\r?\n/).filter((s) => s.startsWith('a=candidate:'))
  const has = (type) => lines.some((line) => line.includes(' typ ' + type))
  return {
    local: has('host'),
    stun: has('srflx'),
    relay: has('relay'),
    any: lines.length > 0,
  }
}
function describe(sdp) {
  const t = countTypes(sdp)
  return t.relay
    ? 'TURN доступен'
    : t.stun
      ? 'STUN получил внешний адрес'
      : t.local
        ? 'только локальные адреса'
        : 'нет адресов'
}
function netError(conn) {
  const codes = Array.from(failures.get(conn) || []).join(', ')
  const details = codes ? ' Коды WebRTC: ' + codes + '.' : ''
  return (
    (conn.getConfiguration().iceTransportPolicy === 'relay'
      ? 'TURN не предоставил адрес. Проверь логин, пароль и лимит. При недоступном UDP попробуй TURN с TLS на порту 443.'
      : 'WebRTC не получил адрес. Проверь сеть и разрешения Windows.') + details
  )
}
async function gatherSDP(conn, initiator) {
  await conn.setLocalDescription(
    initiator ? await conn.createOffer() : await conn.createAnswer(),
  )
  if (conn.iceGatheringState !== 'complete') {
    await new Promise((resolve) => {
      const done = () => {
        clearTimeout(timer)
        conn.removeEventListener('icegatheringstatechange', changed)
        resolve()
      }
      const changed = () => {
        if (conn.iceGatheringState === 'complete') done()
      }
      const timer = setTimeout(done, 12000)
      conn.addEventListener('icegatheringstatechange', changed)
      changed()
    })
  }
  const sdp = conn.localDescription.sdp
  const types = countTypes(sdp)
  if (
    !types.any ||
    (conn.getConfiguration().iceTransportPolicy === 'relay' && !types.relay)
  )
    throw Error(netError(conn))
  return sdp
}
$('probe').onclick = async () => {
  const btn = $('probe')
  btn.disabled = true
  diag('Проверяем доступные адреса, обычно до 12 секунд…')
  let conn
  try {
    conn = makeConnection(await rtcOptions())
    conn.createDataChannel('probe')
    const sdp = await gatherSDP(conn, true)
    const t = countTypes(sdp)
    diag(
      'Этот ПК · ' +
        describe(sdp) +
        '. ' +
        (t.relay
          ? 'Можно создавать сеанс. Сетевой трафик учитывается провайдером TURN.'
          : route() === 'lan'
            ? t.local
              ? 'Можно создавать сеанс в локальной сети.'
              : 'Нет локальных адресов. Проверь подключение к сети.'
            : t.stun
            ? 'Прямая связь всё ещё зависит от обоих роутеров.'
            : 'Если друг в другой сети, выбери TURN.'),
      route() === 'lan' ? !t.local : !(t.relay || t.stun),
    )
  } catch (e) {
    diag(e.message, true)
  } finally {
    conn?.close()
    btn.disabled = false
  }
}
let lastVideo, previousLoss
let lastNet = '',
  phase = 'Ожидаем связи',
  lastSample
// WebRTC still controls the actual bitrate. Limit sustained congestion and
// restore headroom slowly, within the profile and the owner's manual ceiling.
function adapt(loss, available) {
  if (!host || !ready || !$('adaptive').checked || ending) return
  const limit = Math.min(Number($('cap').value)||maxBitrate,maxBitrate)
  const current = Math.min(limit,adaptiveCap)
  const bandwidth = Number.isFinite(available) && available > 0
  const hasLoss = Number.isFinite(loss) && loss >= 0
  if (!bandwidth && !hasLoss) {if(qualityLab.adjust(current))tuneVideo().catch(()=>{});return}
  const bad = (hasLoss && loss > .025) || (bandwidth && available < current*.8 && (!hasLoss || loss > .008))
  const good = hasLoss ? loss < .008 : bandwidth && available > current*1.12
  congested = bad ? congested+1 : 0
  stable = good ? stable+1 : 0
  let next = current
  if (congested >= 2) next = Math.max(1500000,Math.round(current*.8))
  else if (stable >= 4) next = Math.min(limit,Math.round(current*1.12))
  const rescaled=qualityLab.adjust(next)
  if (next === current && !rescaled) return
  stable = congested = 0
  adaptiveCap = next
  tuneVideo().catch(()=>{})
}
async function stats() {
  if (!pc || ending || pc.connectionState !== 'connected') return
  const all = await (nativeVideo.receiver() || pc).getStats()
  let video, transport, pair
  for (const s of all.values()) {
    if (s.type === 'transport' && s.selectedCandidatePairId) transport = s
    if (s.type === 'candidate-pair' && s.nominated && s.state === 'succeeded')
      pair = s
    if (
      s.type === (host ? 'outbound-rtp' : 'inbound-rtp') &&
      s.kind === 'video' &&
      !s.isRemote
    )
      video = s
  }
  pair = all.get(transport?.selectedCandidatePairId) || pair
  const a = all.get(pair?.localCandidateId),
    b = all.get(pair?.remoteCandidateId)
  const lines = []
  if(!host&&armed){const r=input8.hud();if(r)lines.push(r)}
  if (a && b)
    lines.push(
      [a, b].some((x) => x.candidateType === 'relay')
        ? 'Через TURN'
        : 'Напрямую',
    )
  if (video) {
    if (video.framesPerSecond != null)
      lines.push(video.framesPerSecond + ' FPS')
    if (video.frameWidth) lines.push(video.frameWidth + '×' + video.frameHeight)
    const bytes = host ? video.bytesSent : video.bytesReceived
    if (lastSample && video.timestamp > lastSample.t && bytes >= lastSample.b)
      lines.push(
        (
          ((bytes - lastSample.b) * 0.008) /
          (video.timestamp - lastSample.t)
        ).toFixed(1) + ' Мбит/с',
      )
    lastSample = { b: bytes, t: video.timestamp }
    const rx = host ? all.get(video.remoteId) : video
    qualityLab.stats(video,lastVideo,pair)
    if (host) {
      adapt(qualityLab.loss ?? rx?.fractionLost, pair?.availableOutgoingBitrate)
      if (video.qualityLimitationReason === 'cpu') lines.push('Ограничение ЦП')
      if (video.qualityLimitationReason === 'bandwidth') lines.push('Ограничение сети')
    } else {
      if (video.powerEfficientDecoder) lines.push('Энергоэффективный декодер')
      if (Number.isFinite(video.jitter)) lines.push('Джиттер '+Math.round(video.jitter*1000)+' мс')
      if (Number.isFinite(video.framesDropped)) lines.push('Пропуски '+video.framesDropped)
    }
    const codec = all.get(video.codecId)?.mimeType?.split('/')[1]
    if (codec) lines.push(codec)
    if (host && video.powerEfficientEncoder === true)
      lines.push('Энергоэффективный кодер')
    if (!host && rx?.packetsReceived != null && rx?.packetsLost != null) {
      if (previousLoss) {
        const lost = Math.max(0, rx.packetsLost - previousLoss.packetsLost),
          total = lost + rx.packetsReceived - previousLoss.packetsReceived
        if (total > 0)
          lines.push('Потери ' + ((100 * lost) / total).toFixed(1) + '%')
      }
      previousLoss = rx
    }
    const metric = (label, acc, count) => {
      const time = video[acc] - lastVideo?.[acc],
        frames = video[count] - lastVideo?.[count]
      if (Number.isFinite(time) && time >= 0 && frames > 0)
        lines.push(label + ' ' + ((time * 1000) / frames).toFixed(1) + ' мс')
    }
    if (host) metric('Кодирование', 'totalEncodeTime', 'framesEncoded')
    else {
      metric('Буфер', 'jitterBufferDelay', 'jitterBufferEmittedCount')
      metric('Декодирование', 'totalDecodeTime', 'framesDecoded')
    }
    lastVideo = video
  }
  $('hud').textContent = [$('ping').textContent,...lines,armed?'🎮 Управление передано':'Зритель',$('video').muted?'Звук выключен':'Звук включён'].join('  ·  ')
  window.ui93?.telemetry(lines)
  $('metrics').classList.add('telemetry')
  $('metrics').replaceChildren(
    ...lines.map((line) => {
      const span = document.createElement('span')
      span.textContent = line
      if (line.startsWith('Потери ') && parseFloat(line.slice(7)) > 1)
        span.className = 'loss'
      return span
    }),
  )
}
setInterval(() => stats().catch(() => {}), 1600)

async function connectDirect() {
  const conn = makeConnection(await rtcOptions())
  const ch = conn.createDataChannel('session', {
    negotiated: true,
    id: 0,
    ordered: true,
  })
  const listeners = {}
  function emit(name, value) {
    for (const callback of listeners[name] || []) callback(value)
  }
  const directLink = {
    peerConnection: conn,
    get open() {
      return ch.readyState === 'open'
    },
    send(value) {
      ch.send(JSON.stringify(value))
    },
    on(name, callback) {
      ;(listeners[name] ??= []).push(callback)
    },
  }
  peer = {
    destroy: () => {
      ch.close()
      conn.close()
    },
  }
  ch.onmessage = ({ data }) => {
    if (typeof data !== 'string' || data.length > 65536) return
    try {
      emit('data', JSON.parse(data))
    } catch {
      finish('Повреждённые данные сеанса.')
    }
  }
  ch.onopen = () => {
    if (ending) return
    show('exchange', false)
    show('screen')
    show('hostTools', host)
    show('guestTools', !host)
    error('')
    attach(directLink)
    emit('open')
  }
  ch.onclose = () => {
    if (!ending) finish('Канал связи закрыт.')
  }
  ch.onerror = () => {
    if (!ending) finish(noRoute())
  }
  conn.onconnectionstatechange = () => {
    if (conn.connectionState === 'failed' && !ending) finish(noRoute())
  }
  return conn
}
function noRoute() {
  return (
    'Соединение не установлено. ' +
    lastNet +
    ' Если TURN нет, проверьте сеть и повторите с ретранслятором. При отказе TURN проверьте доступ обоих ПК и попробуйте TLS на порту 443.'
  )
}
async function pack(text) {
  const bytes = new TextEncoder().encode(text)
  const buf = await new Response(
    new Blob([bytes]).stream().pipeThrough(new CompressionStream('deflate')),
  ).arrayBuffer()
  return btoa(String.fromCharCode(...new Uint8Array(buf)))
    .replaceAll('+', '-')
    .replaceAll('/', '_')
    .replace(/=+$/, '')
}
async function unpack(code, kind) {
  const clean = code.replace(/\s/g, '')
  const parts = clean.split('.')
  if (
    !clean ||
    clean.length > 24000 ||
    parts.length !== 3 ||
    parts[0] !== kind ||
    !/^\w{16}$/.test(parts[1]) ||
    !/^[a-zA-Z0-9_-]+$/.test(parts[2])
  )
    throw Error()
  const bytes = Uint8Array.from(
    atob(parts[2].replaceAll('-', '+').replaceAll('_', '/')),
    (c) => c.charCodeAt(0),
  )
  const reader = new Blob([bytes])
    .stream()
    .pipeThrough(new DecompressionStream('deflate'))
    .getReader()
  let text = ''
  for (;;) {
    const { done, value } = await reader.read()
    if (done) break
    if (text.length + value.length > 32000) {
      await reader.cancel()
      throw Error()
    }
    text += new TextDecoder().decode(value)
  }
  if (
    !text.startsWith('v=0') ||
    !/^m=application /m.test(text) ||
    /^m=(audio|video) /m.test(text) ||
    !/^a=candidate:/m.test(text)
  )
    throw Error()
  return { id: parts[1], sdp: text }
}
async function gather(conn, kind, id) {
  const sdp = await gatherSDP(conn, kind === 'VC3')
  lastNet = 'Этот ПК: ' + describe(sdp) + '. '
  $('metrics').textContent = lastNet
  $('outgoing').value = kind + '.' + id + '.' + (await pack(sdp))
  if (!link && !ending) show('exchange')
}
function waitDirect() {
  error('')
  show('setup', false)
  show('session')
  for (const id of ['screen', 'roomBox', 'guestTools', 'hostTools', 'exchange'])
    show(id, false)
  say('Подготовка соединения…')
  deadline(600000, 'Время ожидания истекло. Создайте новое приглашение.')
}
async function invite(fallback = false) {
  waitDirect()
  try {
    const conn = await connectDirect()
    const id = crypto.randomUUID().replaceAll('-', '').slice(0, 16)
    await gather(conn, 'VC3', id)
    $('copyCode').textContent = 'Скопировать приглашение'
    say(
      (fallback ? 'Сервер коротких кодов недоступен. ' : '') +
        'Отправь приглашение другу. Когда он пришлёт ответ, вставь его в нижнее поле.',
    )
    $('applyAnswer').onclick = async () => {
      error('')
      $('applyAnswer').disabled = true
      try {
        const reply = await unpack($('reply').value, 'VR3')
        if (reply.id !== id) throw Error()
        lastNet += 'Второй ПК: ' + describe(reply.sdp) + '.'
        $('metrics').textContent = lastNet
        await conn.setRemoteDescription({ type: 'answer', sdp: reply.sdp })
        show('exchange', false)
        if (!link) {
          say('Ждём соединения со вторым ПК…')
          deadline(50000, noRoute())
        }
      } catch {
        error('Нужен полный ответ VR3 именно на это приглашение.')
        $('applyAnswer').disabled = false
      }
    }
  } catch (e) {
    finish(e.message)
  }
}
async function respond(code) {
  let request
  try {
    request = await unpack(code, 'VC3')
    checkSettings()
  } catch {
    return error(
      'Проверь приглашение VC3 и настройки TURN. Нажми «Проверить сеть» перед повтором.',
    )
  }
  if (ending || peer) return
  waitDirect()
  show('answerForm', false)
  try {
    const conn = await connectDirect()
    // Avoid starting the guest's ICE timeout while the host is still
    // waiting for an answer in a separate chat. Trickle candidates later.
    const candidates = request.sdp.match(/^a=candidate:[^\r\n]+/gm) || []
    const delayed = request.sdp.replace(
      /^a=(?:candidate:[^\r\n]+|end-of-candidates)\r?\n/gm,
      '',
    )
    await conn.setRemoteDescription({ type: 'offer', sdp: delayed })
    await gather(conn, 'VR3', request.id)
    lastNet += 'Второй ПК: ' + describe(request.sdp) + '.'
    $('metrics').textContent = lastNet
    let sent = false
    const release = async () => {
      if (sent || ending || link) return
      sent = true
      try {
        for (const row of candidates)
          await conn.addIceCandidate({
            candidate: row.slice(2),
            sdpMLineIndex: 0,
          })
        await conn.addIceCandidate(null)
      } catch {
        if (!ending && !link) finish(noRoute())
      }
    }
    const copied = () => setTimeout(release, 5000)
    $('copyCode').addEventListener('click', copied, { once: true })
    $('outgoing').addEventListener('copy', copied, { once: true })
    setTimeout(release, 45000)
    $('copyCode').textContent = 'Скопировать ответ'
    say(
      'Отправь ответ владельцу и оставь окно открытым. Когда он вставит ответ, появится число для сверки.',
    )
  } catch (e) {
    finish('Не удалось создать ответ. ' + e.message)
  }
}
$('copyCode').onclick = async () => {
  try {
    await navigator.clipboard.writeText($('outgoing').value)
    $('copyCode').textContent = 'Скопировано · Скопировать ещё раз'
  } catch {
    $('outgoing').select()
    error('Нажми Ctrl+C, чтобы скопировать выделенный текст.')
  }
}

// One persistent, same-origin channel per grant. Packets are pipelined; the
// bridge answers on its own with status changes, rumble and UI samples.
let pipe
function closePipe() {
  const old = pipe
  pipe = null
  old?.close()
}
function openPipe() {
  closePipe()
  const ws = new WebSocket('ws://' + location.host + '/input')
  pipe = ws
  ws.binaryType = 'arraybuffer'
  ws.onopen = () => {
    if (ws === pipe) ws.send(key)
  }
  ws.onmessage = (e) => {
    if (ws !== pipe) return
    if (e.data instanceof ArrayBuffer) {
      if (host && ready && armed && !ending && e.data.byteLength === 4) {
        const data = new DataView(e.data)
        send({
          buzz: [data.getUint8(0), data.getUint8(1), data.getUint16(2, true)],
        })
      } else if (e.data.byteLength === 13 && new Uint8Array(e.data)[0] === 0x55) {
        lastInput = performance.now()
        displayInput(e.data.slice(1))
      }
      return
    }
    if (e.data === 'ready') {
      ws.confirmed = true
      return
    }
    if (e.data === 'lost') {
      closePipe()
      finish('Потеряна связь с ' + (window.xboxVia?.() || 'Xbox V2') + '.')
      return
    }
    if (e.data === 'ok' || e.data === 'wait') showStatus(e.data)
  }
  ws.onclose = () => {
    if (ws !== pipe) return
    closePipe()
    // Reconnect within the same grant; HTTP carries packets meanwhile.
    setTimeout(() => {
      if (armed && !ending && !pipe) openPipe()
    }, 300)
  }
}
function tunePlayout() {
  if (host || !pc) return
  let enabled = false
  for (const rx of (nativeVideo.receiver() || pc).getReceivers()) {
    if (!rx.track || rx.track.kind !== 'video') continue
    const low = $('quickPlay').checked
    try {
      if ('jitterBufferTarget' in rx) {
        rx.jitterBufferTarget = low ? 0 : null
        enabled = true
      } else if ('playoutDelayHint' in rx) {
        rx.playoutDelayHint = low ? 0 : null
        enabled = true
      }
    } catch {}
  }
  $('quickPlay').disabled = !enabled
  $('quickLabel').textContent = enabled
    ? 'Малый буфер видео'
    : 'Автобуфер видео'
}
$('quickPlay').onchange = tunePlayout
async function tuneVideo() {
  const tx = pc?.getSenders().find((s) => s.track?.kind === 'video')
  if (!tx) return
  const params = tx.getParameters()
  if (!params.encodings?.length) return
  const ceiling = Math.min(Number($('cap').value) || maxBitrate, maxBitrate, adaptiveCap)
  params.encodings[0].maxBitrate = ceiling
  if ($('quality').value==='auto') params.encodings[0].scaleResolutionDownBy=qualityLab.scale
  params.degradationPreference = $('priority').value==='detail'?'maintain-resolution':'maintain-framerate'
  try {
    await tx.setParameters(params)
  } catch {
    const fallback = tx.getParameters()
    fallback.encodings[0].maxBitrate = ceiling
    try {
      await tx.setParameters(fallback)
    } catch {
      error('Не удалось изменить лимит видео.')
      return
    }
  }
  $('capNote').textContent = 'Лимит видео до ' + (ceiling / 1000000).toFixed(1) + ' Мбит/с'
}
$('cap').onchange = () => {
  adaptiveCap = maxBitrate
  stable = congested = 0
  tuneVideo().catch(() => error('Не удалось изменить лимит.'))
}

if (browserGuest) {
  role(false)
  const code = location.hash.slice(1)
  if (/^\d{6}$/.test(code)) {
    $('code').value = code
    $('join').focus({preventScroll:true})
  }
  $('code').addEventListener('input', () => {
    const short = roomCode($('code').value)
    if (/^\d{6}$/.test(short)) $('code').value = short
  })
}

// 9.3.2: automatic resume after a full disconnect. Once a verified session
// shows video the owner sends a fresh random key over the encrypted channel.
// If the connection is lost without a goodbye, both panels reload and meet
// again in the same room (PeerJS code only, within 90 s). Each side proves
// the old key bound to the new DTLS fingerprints, so the voice check is not
// repeated; without a valid proof the usual check applies. Control always
// returns to the owner: it must be passed again by hand.
const resumeKey = 'vt932Resume'
const resumeWindow = 90000
const resumeFields = ['quality', 'codec', 'adaptive', 'priority', 'engine', 'nativeRate', 'nativeCodec', 'nativeSize', 'nativeFPS', 'live8', 'renderFeed', 'nativeAdaptive', 'sound', 'source', 'nativeWindow', 'cap']
let resuming = null,
  resumed = false,
  resumeSecret = '',
  resumeTimer,
  settleTimer,
  resumeWait,
  proofWaiting = '',
  sessionPrint = '',
  roomNow = '',
  farewell = false,
  resumeCount = 0
const hex = (bytes) => [...new Uint8Array(bytes)].map((b) => b.toString(16).padStart(2, '0')).join('')
async function resumeProof(secret, who, prints) {
  const raw = new Uint8Array(secret.match(/../g).map((h) => parseInt(h, 16)))
  const k = await crypto.subtle.importKey('raw', raw, { name: 'HMAC', hash: 'SHA-256' }, false, ['sign'])
  return hex(await crypto.subtle.sign('HMAC', k, new TextEncoder().encode('vt-resume|' + who + '|' + prints)))
}
function settingsSnapshot() {
  const out = {}
  for (const id of resumeFields) {
    const el = $(id)
    if (el) out[id] = el.type === 'checkbox' ? el.checked : el.value
  }
  // Device ids may change after a reload: the label finds the card again.
  out.sourceLabel = $('source').selectedOptions[0]?.text || ''
  return out
}
function restoreSettings(saved, ids) {
  for (const id of ids) {
    const el = $(id)
    if (!el || !(id in saved)) continue
    if (el.type === 'checkbox') el.checked = saved[id] === true
    else if (el.tagName !== 'SELECT' || [...el.options].some((o) => o.value === saved[id])) el.value = saved[id]
    else continue
    el.onchange?.()
  }
}
// lost ends the session; a verified session that showed video resumes.
function lost(reason) {
  if (ending) return
  if (farewell) return finish('Друг завершил сеанс.')
  const count = resuming ? resuming.count : resumeCount
  if (ready && resumeSecret && !farewell && /^\d{6}$/.test(roomNow) && count < 3) {
    sessionStorage.setItem(resumeKey, JSON.stringify({
      code: roomNow, host, secret: resumeSecret, at: Date.now(), count: count + 1,
      settings: host ? settingsSnapshot() : {},
    }))
    finish(reason + ' Переподключаемся автоматически…', true)
    return
  }
  finish(reason)
}
function resumeDeadline() {
  clearTimeout(timeout)
  const left = resuming.at + resumeWindow - Date.now()
  timeout = setTimeout(() => finish('Второй ПК не вернулся. Начни новый сеанс.'), Math.max(1000, left))
}
function retryResume() {
  const old = peer
  peer = null
  link = null
  old?.destroy()
  resumeDeadline()
  if (Date.now() > resuming.at + resumeWindow - 3000) return finish('Второй ПК не вернулся. Начни новый сеанс.')
  say('Ждём второй ПК в комнате ' + resuming.code + '…')
  clearTimeout(resumeTimer)
  resumeTimer = setTimeout(() => {
    if (!ending && !link) start(resuming.code).catch((e) => finish(e.message))
  }, host ? 2500 : 2000)
}
async function checkResume(proof) {
  if (!resuming || resumed || ending) return
  if (!sessionPrint) {
    proofWaiting = proof
    return
  }
  proofWaiting = ''
  const want = await resumeProof(resuming.secret, host ? 'guest' : 'owner', sessionPrint)
  let diff = want.length ^ proof.length
  for (let i = 0; i < want.length; i++) diff |= want.charCodeAt(i) ^ (proof.charCodeAt(i) || 0)
  if (diff) return
  resumed = true
  clearTimeout(resumeWait)
  $('checkBox').classList.add('resumed')
  if (!host) {
    say('Сеанс восстановлен: ключ прошлого сеанса совпал. Ждём показ, управление снова у владельца.')
    return
  }
  say('Сеанс восстановлен: ключ прошлого сеанса совпал. Возвращаем показ…')
  resumeShow().catch((e) => error(e.message))
}
// The owner brings the show back where no Windows picker is needed: a
// capture card or the Native window. A window picked in Windows needs a click.
async function resumeShow() {
  const saved = resuming.settings || {}
  restoreSettings(saved, ['engine', 'quality', 'codec', 'adaptive', 'priority', 'nativeRate', 'nativeCodec', 'nativeSize', 'nativeFPS', 'live8', 'renderFeed', 'nativeAdaptive', 'sound', 'cap'])
  const wait = async (ok, ms) => {
    for (const end = performance.now() + ms; !ok() && performance.now() < end; ) await new Promise((r) => setTimeout(r, 150))
    return ok()
  }
  const native = nativeVideo.selected()
  if (native) {
    if (!(await wait(() => [...$('nativeWindow').options].some((o) => o.value === saved.nativeWindow), 4000)))
      return say('Сеанс восстановлен. Выбери окно Veyra, нажми «Предпросмотр» и «Показать».')
    restoreSettings(saved, ['nativeWindow'])
  } else if (saved.source) {
    await $('refresh').onclick()
    restoreSettings(saved, ['source'])
    if ($('source').value !== saved.source && saved.sourceLabel) {
      const same = [...$('source').options].find((o) => o.value && o.text === saved.sourceLabel)
      if (same) $('source').value = same.value
    }
    if (!$('source').value)
      return say('Сеанс восстановлен. Карта захвата не найдена: выбери источник, нажми «Предпросмотр» и «Показать».')
  } else return say('Сеанс восстановлен. Windows просит выбрать окно заново: нажми «Предпросмотр» и «Показать».')
  if ($('sound').value === 'app') await wait(() => $('program').value !== '' || $('program').options.length > 1, 4000)
  if (ending) return
  error('')
  await $('preview').onclick()
  if (ending || $('approve').hidden) return
  $('approve').click()
}
function resumeSettled() {
  // A session that holds for two minutes earns three fresh resumes.
  clearTimeout(settleTimer)
  settleTimer = setTimeout(() => {
    resumeCount = 0
    if (resuming) resuming.count = 0
  }, 120000)
}
window.addEventListener('load', () => {
  let rec = null
  try {
    rec = JSON.parse(sessionStorage.getItem(resumeKey) || 'null')
  } catch {}
  sessionStorage.removeItem(resumeKey)
  if (
    !rec ||
    typeof rec.code !== 'string' ||
    !/^\d{6}$/.test(rec.code) ||
    typeof rec.secret !== 'string' ||
    !/^[0-9a-f]{64}$/.test(rec.secret) ||
    !Number.isFinite(rec.at) ||
    Date.now() - rec.at > resumeWindow ||
    Date.now() < rec.at ||
    (rec.host && browserGuest)
  )
    return
  resuming = { code: rec.code, host: rec.host === true, secret: rec.secret, at: rec.at, count: Math.min(3, rec.count | 0), settings: rec.settings || {} }
  resumeCount = resuming.count
  role(resuming.host)
  $('mode').value = 'short'
  start(resuming.code).catch((e) => finish(e.message))
})
