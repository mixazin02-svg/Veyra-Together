'use strict'
const nativeVideo = (() => {
  let socket = null,
    phase = 'idle',
    snapshot = '',
    params,
    viewerFocus = false,
    stamp = 0,
    epoch = 0
  const selected = () => host && $('engine').value === 'native'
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
    show('nativeOptions', on)
    for (const id of ['source', 'codec', 'priority'])
      $(id).parentElement.hidden = on
    show('quality', !on)
    show('sourceNote', !on)
    if (on) {
      $('nativeRate').value = String(
        Math.max(3, Math.min(40, qualityLab.recommendation().profile[3])),
      )
      refresh()
    }
  }
  $('nativeRefresh').onclick = () => {
    invalidate()
    refresh()
  }
  for (const id of ['nativeCodec', 'nativeRate', 'nativeWindow', 'nativeSize'])
    $(id).onchange = invalidate
  async function preview() {
    clear()
    const generation = epoch
    if (route() !== 'auto')
      throw Error(
        'Native использует прямое соединение. Для TURN выбери WebView2.',
      )
    const request = {
      HWND: Number($('nativeWindow').value),
      Rate: Number($('nativeRate').value),
      Height: Number($('nativeSize').value),
      Codec: $('nativeCodec').value,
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
    phase = 'invited'
    show('approve', false)
    show('media', false)
    status('Ожидаем согласия гостя на прямой видеоканал Native…')
    send({
      vt6: 'invite',
      codec: params.Codec,
      rate: params.Rate,
      height: params.Height,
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
      if (m.error) return failed(m.error)
      if (m.sdp) {
        phase = host ? 'offered' : 'waiting'
        send({ vt6: host ? 'offer' : 'answer', sdp: m.sdp })
      }
      if (typeof m.rate === 'number') {
        viewerFocus = m.focus === true
        stamp = performance.now()
        status(
          'Native · ' +
            (m.bytes ? m.rate.toFixed(1) + ' Мбит/с' : 'Ожидание кадров') +
            (host
              ? ' · очередь ' + Math.round(m.queue / 1024) + ' КиБ'
              : ' · F в плеере — полный экран, Q — выход'),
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
      if (route() !== 'auto') {
        send({ vt6: 'failed' })
        return
      }
      phase = 'asked'
      $('askText').textContent =
        'Открыть прямой поток ' +
        m.codec.toUpperCase() +
        ' · ' +
        m.height +
        'p · до ' +
        m.rate +
        ' Мбит/с в отдельном окне? Сверьте число по голосу.'
      show('nativeAsk')
      $('nativeAsk').scrollIntoView({ block: 'center' })
      return
    }
    if (host && phase === 'invited' && m.vt6 === 'accept') {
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
      sendApprovedStream()
      return
    }
    if (typeof m.sdp !== 'string' || m.sdp.length > 32768) return
    if (!host && m.vt6 === 'offer' && phase === 'accepted') {
      phase = 'connecting'
      start({ Op: 'guest', SDP: m.sdp, Hardware: $('nativeHw').checked })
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
    show('nativeAsk', false)
    status('Подключение Native…')
    send({ vt6: 'accept' })
    deadline(55000, 'Видеоканал Native недоступен. Выбери WebView2.')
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
    viewer: () => !host && viewerFocus && performance.now() - stamp < 1600,
  }
})()
