'use strict'
const nativeVideo = (() => {
  let socket = null,
    phase = 'idle',
    snapshot = '',
    params,
    viewerFocus = false,
    stamp = 0,
    epoch = 0
  let receiver = null,
    integrated = false,
    retries = 0,
    stalled = false,
    monitor,
    remoteCodec,
    nativeRTP = false
  const selected = () => host && ['native', 'rtp'].includes($('engine').value)
  function closeReceiver() {
    clearInterval(monitor)
    const old = receiver
    receiver = null
    if (old) {
      for (const rx of old.getReceivers())
        if (rx.track) stream?.removeTrack(rx.track)
      old.close()
    }
  }
  async function answerRTP(sdp) {
    if (
      !/^m=video /m.test(sdp) ||
      (sdp.match(/^m=/gm) || []).length !== 1 ||
      !sdp.toLowerCase().includes(' ' + remoteCodec + '/90000')
    )
      throw Error('Неверное предложение RTP')
    const rx = (receiver = new RTCPeerConnection({
      iceServers: [
        {
          urls: [
            'stun:stun.cloudflare.com:3478',
            'stun:stun.l.google.com:19302',
          ],
        },
      ],
    }))
    rx.ontrack = ({ track }) => {
      if (rx !== receiver || track.kind !== 'video') return
      stream.addTrack(track)
      const v = $('video')
      v.srcObject = stream
      v.play().catch(() => {})
      tunePlayout()
    }
    await rx.setRemoteDescription({ type: 'offer', sdp })
    await rx.setLocalDescription(await rx.createAnswer())
    if (!/^m=video [1-9]/m.test(rx.localDescription.sdp))
      throw Error('Кодек RTP недоступен. Выбери H.264.')
    if (rx.iceGatheringState !== 'complete')
      await new Promise((resolve) => {
        const t = setTimeout(resolve, 4500)
        rx.onicegatheringstatechange = () => {
          if (rx.iceGatheringState === 'complete') {
            clearTimeout(t)
            resolve()
          }
        }
      })
    if (receiver !== rx || ending) return
    phase = 'waiting'
    send({ vt6: 'answer', sdp: rx.localDescription.sdp })
    let lastFrames = 0,
      lastAt = performance.now()
    monitor = setInterval(async () => {
      if (rx !== receiver || ending) return
      const all = await rx.getStats().catch(() => null)
      if (!all || rx !== receiver) return
      const v = [...all.values()].find(
        (x) => x.type === 'inbound-rtp' && x.kind === 'video',
      )
      if (v?.framesDecoded > lastFrames) {
        lastFrames = v.framesDecoded
        lastAt = performance.now()
        stalled = false
        if (phase === 'waiting') {
          phase = 'playing'
          if (ready) clearTimeout(timeout)
          status(
            'RTP · ' + remoteCodec.toUpperCase() + ' · F3 открывает статистику',
          )
          send({ vt6: 'received' })
        }
      } else if (phase === 'playing' && performance.now() - lastAt > 2500) {
        stalled = true
        status('Нет новых кадров · ввод приостановлен')
        if (
          ready &&
          performance.now() - lastAt > 6000 &&
          retries < 2 &&
          link?.open
        ) {
          retries++
          closeReceiver()
          phase = 'accepted'
          status('Восстанавливаем RTP…')
          send({ vt6: 'retry' })
          deadline(35000, 'Не удалось восстановить видео.')
        } else if (performance.now() - lastAt > 20000)
          failed('Нет новых кадров RTP.')
      }
    }, 500)
  }
  const active = () => phase !== 'idle'
  function clear() {
    epoch++
    if (snapshot) URL.revokeObjectURL(snapshot)
    snapshot = ''
    params = null
    $('still').removeAttribute('src')
    show('still', false)
    $('video').hidden = false
  }
  function stop() {
    closeReceiver()
    integrated = false
    nativeRTP = false
    stalled = false
    retries = 0
    const old = socket
    socket = null
    viewerFocus = false
    phase = 'idle'
    old?.close()
    clear()
    show('nativeAsk', false)
    show('nativeStatus', false)
  }
  function status(msg) {
    show('nativeStatus')
    $('nativeStatus').textContent = msg
  }
  function failed(reason) {
    if (ending) return
    send({ vt6: 'failed' })
    finish(
      reason +
        ' Для обычного режима откройте сеанс заново и оставьте WebView2.',
    )
  }
  async function refresh() {
    const list = $('nativeWindow')
    list.replaceChildren()
    try {
      const rows = JSON.parse(await api('native-windows'))
      for (const r of rows)
        list.add(new Option(r.Title + ' · ' + r.Width + '×' + r.Height, r.HWND))
      if (!rows.length) throw Error('Разверни окно игры Veyra и обнови список.')
    } catch (e) {
      error(e.message)
    }
  }
  function invalidate() {
    if (active()) return
    resetPreview()
    clear()
    show('runPath')
  }
  $('engine').onchange = () => {
    invalidate()
    const on = selected()
    const rtp = $('engine').value === 'rtp'
    show('rtpAuto', rtp)
    show('rtpSource', rtp)
    const codecs = $('nativeCodec')
    for (const o of codecs.options)
      o.hidden = (o.value === 'auto' && !rtp) || (o.value === 'hevc' && rtp)
    codecs.value = rtp ? 'auto' : 'h264'
    show('nativeOptions', on)
    for (const id of ['source', 'codec', 'priority'])
      $(id).parentElement.hidden = on
    show('quality', !on)
    show('sourceNote', !on)
    if (on) {
      $('nativeRate').value = String(
        Math.max(
          3,
          Math.min(rtp ? 18 : 40, qualityLab.recommendation().profile[3]),
        ),
      )
      if (rtp) {
        $('nativeSize').value = String(qualityLab.recommendation().profile[1])
        $('nativeFPS').value = '60'
      }
      refresh()
    }
  }
  $('nativeRefresh').onclick = () => {
    invalidate()
    refresh()
  }
  for (const id of [
    'nativeCodec',
    'nativeRate',
    'nativeWindow',
    'nativeSize',
    'renderFeed',
    'live8',
    'nativeFPS',
    'nativeAdaptive',
  ])
    $(id).onchange = invalidate
  $('renderFeed').onchange = () => {
    invalidate()
    $('liveHint').textContent = $('renderFeed').checked
      ? 'Live читает кадр движка Veyra напрямую, без захвата окна. При потере камеры видео остановится. Для показа окна выбери его и подтверди предпросмотр. Без Live камера идёт через обычный кодировщик.'
      : 'Live · D3D11 и адаптивное квантование. При проблемах отключи Live.'
  }
  async function preview() {
    clear()
    const generation = epoch
    if (!['auto', 'lan'].includes(route()))
      throw Error(
        'Native использует прямое соединение. Для TURN выбери WebView2.',
      )
    const request = {
      HWND: Number($('nativeWindow').value),
      Rate: Number($('nativeRate').value),
      Height: Number($('nativeSize').value),
      Codec:
        $('nativeCodec').value === 'auto'
          ? qualityLab.nativeCodec()
          : $('nativeCodec').value,
      RTP: $('engine').value === 'rtp',
      Render: $('engine').value === 'rtp' && $('renderFeed').checked,
      Live: $('engine').value === 'rtp' && $('live8').checked,
      Adaptive: $('nativeAdaptive').checked,
      FPS: Number($('nativeFPS').value),
    }
    if (
      !request.HWND ||
      !Number.isInteger(request.Rate) ||
      request.Rate < 3 ||
      request.Rate > 150
    )
      throw Error('Выбери окно и целый битрейт от 3 до 150 Мбит/с.')
    const response = await fetch('/native-preview', {
      method: 'POST',
      headers: { 'X-VC': key },
      body: JSON.stringify(request),
      signal: AbortSignal.timeout(10500),
    })
    if (!response.ok) throw Error(await response.text())
    const image = await response.blob()
    if (ending || epoch !== generation || !selected())
      throw Error('Повтори предпросмотр.')
    snapshot = URL.createObjectURL(image)
    $('still').src = snapshot
    await $('still').decode()
    if (epoch !== generation || ending) throw Error('Повтори предпросмотр.')
    params = request
    show('video', false)
    show('still')
    show('placeholder', false)
    return new MediaStream()
  }
  function invite() {
    if (!params || active() || !selected()) return
    integrated = params.RTP
    phase = 'invited'
    show('approve', false)
    show('media', false)
    status('Ожидаем согласия гостя на прямой видеоканал Native…')
    send({
      vt6: 'invite',
      codec: params.Codec,
      rate: params.Rate,
      height: params.Height,
      rtp: integrated,
      fps: params.FPS,
    })
    deadline(60000, 'Гость не подтвердил открытие Native.')
  }
  function start(request) {
    if (socket || ending) return
    const ws = (socket = new WebSocket('ws://' + location.host + '/native6'))
    ws.onopen = () => {
      if (socket === ws) {
        ws.send(key)
        ws.send(JSON.stringify(request))
      }
    }
    ws.onclose = () => {
      if (socket === ws && !ending) failed('Связь с нативным модулем прервана.')
    }
    ws.onmessage = (e) => {
      if (ws !== socket || ending) return
      const m = JSON.parse(e.data)
      if (m.error) {
        // 9.3.1 Native RTP: a lost stream restarts the owner's RTP once or
        // twice, as the browser receiver does.
        if (nativeRTP && m.retry === true && ready && retries < 2 && link?.open) {
          retries++
          socket = null
          ws.close()
          phase = 'accepted'
          stalled = false
          status('Восстанавливаем RTP…')
          send({ vt6: 'retry' })
          deadline(35000, 'Не удалось восстановить видео.')
          return
        }
        return failed(m.error)
      }
      if (m.sdp) {
        phase = host ? 'offered' : 'waiting'
        send({ vt6: host ? 'offer' : 'answer', sdp: m.sdp })
      }
      if (typeof m.rate === 'number') {
        viewerFocus = m.focus === true
        stamp = performance.now()
        if (integrated && !nativeRTP) {
          status('RTP · ' + m.details + ' · ' + m.rate.toFixed(1) + ' Мбит/с')
          return
        }
        if (nativeRTP) {
          stalled = m.stalled === true
          status(
            stalled
              ? 'Нет новых кадров · ввод приостановлен'
              : 'RTP · плеер Together · ' +
                  m.rate.toFixed(1) +
                  ' Мбит/с · ' +
                  String(m.details || '').slice(0, 160) +
                  (typeof m.player === 'string' && m.player
                    ? ' · ' + m.player.slice(0, 120)
                    : '') +
                  ' · F — полный экран, Q — выход',
          )
          if (m.frames && phase === 'waiting') {
            phase = 'playing'
            send({ vt6: 'received' })
          }
          return
        }
        status(
          'Native · ' +
            (m.bytes ? m.rate.toFixed(1) + ' Мбит/с' : 'Ожидание кадров') +
            (host
              ? ' · очередь ' +
                Math.round(m.queue / 1024) +
                ' КиБ' +
                (m.rate > 0
                  ? ' ≈ ' + Math.round((m.queue * 0.008) / m.rate) + ' мс'
                  : '')
              : (typeof m.player === 'string' && m.player
                  ? ' · ' + m.player.slice(0, 120)
                  : '') + ' · F в плеере — полный экран, Q — выход'),
        )
        if (m.bytes && phase === 'waiting') {
          phase = 'playing'
          if (!host) send({ vt6: 'received' })
        }
      }
    }
  }
  function receive(m) {
    if (browserGuest || !link?.open || ending) return
    if (m.vt6 === 'failed' && active())
      return finish('Второй ПК закрыл Native. Повторите сеанс через WebView2.')
    if (
      !host &&
      !active() &&
      !approved &&
      m.vt6 === 'invite' &&
      ['h264', 'hevc', 'av1'].includes(m.codec) &&
      [720, 1080].includes(m.height) &&
      Number.isInteger(m.rate) &&
      m.rate >= 3 &&
      m.rate <= 150
    ) {
      if (!['auto', 'lan'].includes(route())) {
        send({ vt6: 'failed' })
        return
      }
      integrated = m.rtp === true
      remoteCodec = m.codec
      // Native RTP feeds VTPlay with raw H.264, so only H.264 qualifies.
      const rtpPlayer = integrated && m.codec === 'h264'
      $('nativeHw').parentElement.hidden = integrated
      $('player8').parentElement.hidden = integrated
      $('rtpWindow').parentElement.hidden = !rtpPlayer
      $('rtpWindow').checked =
        rtpPlayer && localStorage.getItem('vt931RtpWindow') === '1'
      $('gpu9').parentElement.hidden = integrated && !$('rtpWindow').checked
      phase = 'asked'
      $('askText').textContent =
        'Открыть прямой поток ' +
        m.codec.toUpperCase() +
        ' · ' +
        m.height +
        'p' +
        (m.fps === 120 ? '120' : '60') +
        ' · до ' +
        m.rate +
        ' Мбит/с ' +
        (integrated ? 'по RTP' : 'в отдельном окне') +
        '? Сверьте число по голосу.'
      show('nativeAsk')
      $('nativeAsk').scrollIntoView({ block: 'center' })
      // 9.3.2: a resumed session keeps the guest's earlier consent.
      if (resumed) $('nativeYes').click()
      return
    }
    if (
      host &&
      integrated &&
      phase === 'confirmed' &&
      ready &&
      m.vt6 === 'retry' &&
      retries < 2
    ) {
      retries++
      phase = 'connecting'
      const old = socket
      socket = null
      old?.close()
      status('Восстанавливаем RTP…')
      deadline(35000, 'Не удалось восстановить видео.')
      setTimeout(() => {
        if (!ending && phase === 'connecting') start({ Op: 'host', ...params })
      }, 900)
      return
    }
    if (host && phase === 'invited' && m.vt6 === 'accept') {
      // 10.2: a 10.2 guest with the Together player takes FEC parity (fec.go)
      params = { ...params, FEC: params.RTP && m.fec === true }
      phase = 'connecting'
      status('Согласование зашифрованного видеоканала…')
      deadline(55000, 'Native не подключился. Выберите WebView2.')
      start({ Op: 'host', ...params })
      return
    }
    if (
      host &&
      ['waiting', 'playing'].includes(phase) &&
      m.vt6 === 'received'
    ) {
      phase = 'confirmed'
      if (ready) clearTimeout(timeout)
      else sendApprovedStream()
      return
    }
    if (typeof m.sdp !== 'string' || m.sdp.length > 32768) return
    if (!host && m.vt6 === 'offer' && phase === 'accepted') {
      phase = 'connecting'
      if (integrated && remoteCodec === 'h264' && $('rtpWindow').checked) {
        nativeRTP = true
        start({ Op: 'guest', RTP: true, SDP: m.sdp, GPU9: $('gpu9').checked })
        return
      }
      if (integrated) {
        answerRTP(m.sdp).catch((e) => {
          if (!ending) failed(e.message)
        })
        return
      }
      start({
        Op: 'guest',
        SDP: m.sdp,
        Hardware: $('nativeHw').checked,
        Player8: $('player8').checked,
        GPU9: $('gpu9').checked && $('player8').checked,
      })
    } else if (
      host &&
      m.vt6 === 'answer' &&
      phase === 'offered' &&
      socket?.readyState === 1
    ) {
      phase = 'waiting'
      socket.send(JSON.stringify({ Op: 'answer', SDP: m.sdp }))
    }
  }
  $('nativeYes').onclick = () => {
    if (phase !== 'asked' || ending) return
    phase = 'accepted'
    if (!$('rtpWindow').parentElement.hidden)
      localStorage.setItem('vt931RtpWindow', $('rtpWindow').checked ? '1' : '0')
    show('nativeAsk', false)
    status('Подключение Native…')
    send({
      vt6: 'accept',
      fec: integrated && remoteCodec === 'h264' && $('rtpWindow').checked,
    })
    deadline(55000, 'Видеоканал Native недоступен. Выбери WebView2.')
  }
  $('rtpWindow').onchange = () => {
    if (integrated) $('gpu9').parentElement.hidden = !$('rtpWindow').checked
  }
  $('nativeNo').onclick = () => {
    if (phase === 'asked') {
      send({ vt6: 'decline' })
      phase = 'idle'
      show('nativeAsk', false)
    }
  }
  function handle(m) {
    if (m.vt6 === 'decline' && host && phase === 'invited') {
      phase = 'idle'
      show('nativeStatus', false)
      show('media')
      $('engine').value = 'web'
      $('engine').onchange()
      deadline(600000, 'Сеанс завершён.')
      say('Гость выбрал WebView2. Подтверди новое окно через предпросмотр.')
    } else receive(m)
  }
  window.addEventListener('pagehide', stop)
  return {
    selected,
    preview,
    invite,
    active,
    stop,
    clear,
    handle,
    receiver: () => receiver,
    suspended: () => stalled,
    viewer: () => !host && viewerFocus && performance.now() - stamp < 1600,
  }
})()
