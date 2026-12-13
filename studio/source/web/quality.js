'use strict'
// An ordered, bounded probe, separate from both input and signalling.
const qualityLab = (() => {
  const names = ['h264', 'av1', 'h265', 'vp9'],
    label = (k) =>
      k === 'h265' ? 'HEVC' : k === 'h264' ? 'H.264' : k.toUpperCase()
  let info,
    remote,
    channel,
    measured,
    testing = false,
    startAt,
    sent,
    timeoutID,
    pingMs,
    rx = {},
    rxTime = 0,
    used,
    faults = [],
    scale = 1,
    good = 0,
    bad = 0,
    lastProbe = 0
  const bounded = (n, max) =>
    Number.isFinite(n) && n >= 0 && n <= max ? n : null
  const fmt = (n, s) => (n == null ? '—' : Number(n.toFixed(1)) + ' ' + s)
  const sendLab = (obj) => {
    if (channel?.readyState === 'open' && !ending)
      channel.send(JSON.stringify(obj))
  }
  function gpu() {
    try {
      const gl = document.createElement('canvas').getContext('webgl'),
        ext = gl?.getExtension('WEBGL_debug_renderer_info')
      if (!ext) return ''
      const s = gl.getParameter(ext.UNMASKED_RENDERER_WEBGL)
      gl.getExtension('WEBGL_lose_context')?.loseContext()
      return (
        s.match(/^ANGLE \([^,]+, (.*?)(?: Direct3D| \(0x|, |$)/)?.[1] || s
      ).slice(0, 90)
    } catch {
      return ''
    }
  }
  async function capabilities(sender) {
    const codecs =
      (sender ? RTCRtpSender : RTCRtpReceiver).getCapabilities('video')
        ?.codecs || []
    const out = {}
    await Promise.all(
      names.map(async (k) => {
        const codec = codecs.find(
          (x) => x.mimeType.toLowerCase() === 'video/' + k,
        )
        if (!codec) return
        out[k] = 'unknown'
        try {
          const method = sender ? 'encodingInfo' : 'decodingInfo'
          const result = await navigator.mediaCapabilities[method]({
            type: 'webrtc',
            video: {
              contentType: codec.mimeType,
              width: 1920,
              height: 1080,
              bitrate: 25000000,
              framerate: 60,
            },
          })
          if (result.supported)
            out[k] =
              result.smooth && result.powerEfficient
                ? 'efficient'
                : result.smooth
                  ? 'smooth'
                  : 'slow'
          else out[k] = 'slow'
        } catch {}
      }),
    )
    return out
  }
  function recommendation() {
    const both = names.filter((k) => info?.[k] && remote?.[k])
    const efficient = (k) =>
      both.includes(k) && info[k] === 'efficient' && remote[k] === 'efficient'
    const mode = $('priority').value
    const order =
      mode === 'response'
        ? ['h264', 'av1', 'h265', 'vp9']
        : ['av1', 'h265', 'h264', 'vp9']
    const codec =
      order.find(efficient) ||
      order.find(
        (k) =>
          both.includes(k) &&
          info[k] !== 'slow' &&
          remote[k] !== 'slow' &&
          k === 'h264',
      ) ||
      order.find(
        (k) => both.includes(k) && info[k] !== 'slow' && remote[k] !== 'slow',
      ) ||
      both[0] ||
      'h264'
    const budget = Math.floor(
      (measured ?? 23) * (mode === 'response' ? 0.55 : 0.72),
    )
    const limit = mode === 'response' ? 18 : mode === 'detail' ? 60 : 32
    const rate = Math.max(2, Math.min(limit, budget))
    const profile =
      both.length && remote[codec] === 'slow'
        ? [1280, 720, 30, Math.min(rate, 8)]
        : rate < 5
          ? [1280, 720, 30, rate]
          : rate < 11
            ? [1280, 720, 60, rate]
            : [1920, 1080, 60, rate]
    return { codec, profile }
  }
  function draw() {
    if (!host) return
    const {
      codec,
      profile: [w, h, f, r],
    } = recommendation()
    const supported = names.filter((k) => remote?.[k])
    $('guestCodecs').textContent = remote
      ? supported
          .map((k) => label(k) + (remote[k] === 'efficient' ? ' ✓' : ''))
          .join(' · ') || 'Нет данных'
      : 'Ожидание гостя'
    $('pathRate').textContent = testing ? 'Измеряем…' : fmt(measured, 'Мбит/с')
    $('pathRTT').textContent = fmt(pingMs, 'мс')
    $('advice').textContent = remote
      ? label(codec) + ' · ' + h + 'p' + f + ' · до ' + r + ' Мбит/с'
      : 'Базовый профиль · 1080p60'
    $('guestDecode').textContent = [
      rx.decoder ||
        (rx.hw === true
          ? 'Энергоэффективный'
          : rx.hw === false
            ? 'Обычный'
            : 'Тип неизвестен'),
      fmt(rx.ms, 'мс'),
    ].join(' · ')
    $('guestLost').textContent =
      fmt(rx.loss, '%') + ' / ' + fmt(rx.buffer, 'мс')
    const problems = [...faults]
    if (scale > 1) problems.push('Автоматически снижено разрешение до 720p.')
    if (rx.ms > (1000 / (used?.[2] || 60)) * 0.8)
      problems.push(
        'Декодирование занимает почти весь кадр. Попробуйте 720p или H.264.',
      )
    if (rx.loss > 1)
      problems.push('Потери пакетов. Снизьте лимит или подключите Ethernet.')
    if (rx.buffer > 60)
      problems.push('Очередь видео растёт. Проверьте стабильность сети.')
    if (rx.drop > 5)
      problems.push('Гость пропускает кадры. Снизьте частоту или разрешение.')
    if (pingMs > 100)
      problems.push('Высокий RTT. Проверьте загрузку канала и маршрут.')
    $('warnings').textContent = problems.join(' ')
    $('warnings').hidden = !problems.length
  }
  function complete(rate) {
    clearTimeout(timeoutID)
    testing = false
    if (rate > 0) measured = rate
    $('runPath').disabled = false
    $('probeNote').textContent =
      rate > 0
        ? 'Оценка передачи до гостя. ✓ — прогноз энергоэффективного декодирования 1080p60.'
        : 'Нет результата теста. Используется последний доступный профиль.'
    draw()
  }
  function probe() {
    if (
      !host ||
      testing ||
      approved ||
      ending ||
      channel?.readyState !== 'open'
    )
      return
    if (stream) {
      $('probeNote').textContent =
        'Для повторного теста завершите предпросмотр.'
      return
    }
    if (lastProbe && performance.now() - lastProbe < 4000) {
      $('probeNote').textContent = 'Повторите тест через несколько секунд.'
      return
    }
    testing = true
    lastProbe = performance.now()
    $('runPath').disabled = true
    draw()
    const payload = new Uint8Array(16384)
    sent = 0
    startAt = performance.now()
    timeoutID = setTimeout(() => complete(null), 4500)
    function pump() {
      if (!testing) return
      if (ending || stream || channel.readyState !== 'open') {
        complete(null)
        return
      }
      if (sent >= 2097152 || performance.now() - startAt >= 1000) {
        sendLab({ done: sent, nonce: startAt })
        return
      }
      for (
        let i = 0;
        i < 8 && channel.bufferedAmount < 131072 && sent < 2097152;
        i++
      ) {
        channel.send(payload)
        sent += payload.byteLength
      }
      setTimeout(pump, 5)
    }
    pump()
  }
  function sample(incoming) {
    rx = {
      decoder:
        typeof incoming.decoder === 'string'
          ? incoming.decoder.slice(0, 40)
          : '',
      ms: bounded(incoming.ms, 60000),
      loss: bounded(incoming.loss, 100),
      buffer: bounded(incoming.buffer, 60000),
      drop: bounded(incoming.drop, 100),
      hw: typeof incoming.hw === 'boolean' ? incoming.hw : null,
    }
    rxTime = performance.now()
  }
  function packet(data) {
    if (typeof data !== 'string' || data.length > 2048) return
    let m
    try {
      m = JSON.parse(data)
    } catch {
      return
    }
    if (!m || typeof m !== 'object') return
    if (!host) {
      if (m.done > 0 && m.done <= 2097152 && Number.isFinite(m.nonce))
        sendLab({ ack: m.nonce })
      return
    }
    if (m.caps && !remote) {
      remote = {}
      for (const k of names)
        if (['efficient', 'unknown', 'smooth', 'slow'].includes(m.caps[k]))
          remote[k] = m.caps[k]
      for (const o of $('codec').options)
        if (o.value !== 'auto') o.disabled = !remote[o.value]
      if ($('codec').selectedOptions[0]?.disabled) $('codec').value = 'auto'
      if (!stream) probe()
    }
    if (typeof m.gpu === 'string')
      $('guestGpu').textContent = m.gpu.slice(0, 90) || 'Не указана'
    if (testing && m.ack === startAt)
      complete(
        Math.min(
          1000,
          (sent * 0.008) / Math.max(1, performance.now() - startAt),
        ),
      )
    if (m.sample) sample(m.sample)
    draw()
  }
  function connect() {
    show('qualityLab', host)
    const caps = capabilities(host).catch(() => ({}))
    channel = pc.createDataChannel('diagnostics', {
      negotiated: true,
      id: 44,
      ordered: true,
    })
    channel.binaryType = 'arraybuffer'
    channel.onmessage = (e) => packet(e.data)
    channel.onopen = async () => {
      info = await caps
      if (host) {
        $('runPath').disabled = false
        draw()
      } else sendLab({ caps: info, gpu: $('gpuShare').checked ? gpu() : '' })
    }
    channel.onclose = () => {
      clearTimeout(timeoutID)
      $('runPath').disabled = true
    }
  }
  function stats(v, prev, pair) {
    const avg = (time, count) => {
      const n = v[count] - prev?.[count]
      return n > 0 ? bounded((1000 * (v[time] - prev[time])) / n, 60000) : null
    }
    if (!host) {
      const lost = Math.max(0, v.packetsLost - prev?.packetsLost),
        total = lost + v.packetsReceived - prev?.packetsReceived
      const drop = v.framesDropped - prev?.framesDropped,
        frames = drop + v.framesDecoded - prev?.framesDecoded
      const decoder = String(v.decoderImplementation || '')
      const engine = /D3D11|DXVA|NVDEC|VideoToolbox|Vaapi/i.test(decoder)
        ? 'Аппаратный'
        : /ffmpeg|libvpx|dav1d|openh264|libaom/i.test(decoder)
          ? 'Программный'
          : ''
      sendLab({
        sample: {
          decoder: engine,
          hw: v.powerEfficientDecoder,
          ms: avg('totalDecodeTime', 'framesDecoded'),
          buffer: avg('jitterBufferDelay', 'jitterBufferEmittedCount'),
          loss: total > 0 ? (100 * lost) / total : null,
          drop: frames > 0 ? (100 * drop) / frames : null,
        },
      })
      return
    }
    if (performance.now() - rxTime > 6000) rx = {}
    faults = []
    if (v.qualityLimitationReason === 'cpu')
      faults.push('Кодер не успевает. Снизьте FPS или отключите обработку.')
    if (v.qualityLimitationReason === 'bandwidth')
      faults.push('WebRTC ограничивает поток из-за сети.')
    const enc = avg('totalEncodeTime', 'framesEncoded')
    if (enc > 1000 / (used?.[2] || 60))
      faults.push('Время кодирования превышает длительность кадра.')
    if (v.frameHeight && used && v.frameHeight < used[1] && scale === 1)
      faults.push(
        'Видео ниже выбранного разрешения. Проверьте размер окна Veyra и сеть.',
      )
    $('livePath').textContent = fmt(
      pair?.availableOutgoingBitrate / 1e6,
      'Мбит/с',
    )
    draw()
  }
  function adjust(rate) {
    if (
      !used ||
      $('quality').value !== 'auto' ||
      !$('adaptive').checked ||
      !ready
    )
      return false
    const target = used[1],
      settings = stream?.getVideoTracks()[0]?.getSettings()
    const height = Math.min(target, settings?.height || target)
    const slow = rx.ms > (1000 / used[2]) * 0.9 || rx.drop > 7
    bad = slow || rate < 6500000 || rx.loss > 3 ? bad + 1 : 0
    good =
      !bad && rate > 10500000 && rx.ms != null && rx.ms < 12 && rx.drop < 1
        ? good + 1
        : 0
    const next = bad >= 3 && height > 720 ? height / 720 : good >= 7 ? 1 : scale
    if (next === scale) return false
    scale = next
    good = bad = 0
    return true
  }
  $('runPath').onclick = probe
  $('priority').onchange = draw
  $('gpuShare').onchange = () => {
    const model = $('gpuShare').checked ? gpu() : ''
    $('localGPU').textContent = $('gpuShare').checked
      ? model || 'Адаптер недоступен'
      : ''
    sendLab({ gpu: model })
  }
  $('sharpen').oninput = () => {
    const s = Number($('sharpen').value) / 100
    $('sharpMatrix').setAttribute(
      'kernelMatrix',
      [0, -s, 0, -s, 1 + 4 * s, -s, 0, -s, 0].join(' '),
    )
    $('video').style.filter = s ? 'url(#edgeDetail)' : 'none'
  }
  return {
    connect,
    stats,
    adjust,
    recommendation,
    capabilities,
    probe,
    capture(key) {
      used = key === 'auto' ? recommendation().profile : profiles[key]
      return used
    },
    codec: () => recommendation().codec,
    nativeCodec: () => remote?.av1 === 'efficient' ? 'av1' : 'h264',
    ping(ms) {
      pingMs = ms
      draw()
    },
    get scale() {
      return scale
    },
    get loss() {
      return rx.loss == null ? undefined : rx.loss / 100
    },
  }
})()
