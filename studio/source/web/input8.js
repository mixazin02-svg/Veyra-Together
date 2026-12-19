'use strict'
// Together 8.x input: button-edge history for the panel path (8.1), the native
// Go channel (8.2) and input diagnostics. Packet format: see input.go.
const input8 = (() => {
  const MAX_EDGES = 4,
    EDGE_AGE = 150
  let edges = [],
    lastDigital = -1,
    ownerInput = 1
  const jsRTT = []
  let jsSent = 0
  // 9.3 dead zones, same rules as zone.go. Defaults are the fixed 8.x values.
  const zone = { stick: 0.1, trigger: 0, shape: 'axial' }
  function setZone(z) {
    const ok = (v) => typeof v === 'number' && v >= 0 && v <= 0.3
    zone.stick = ok(z.stick) ? z.stick : 0.1
    zone.trigger = ok(z.trigger) ? z.trigger : 0
    zone.shape = ['axial', 'radial', 'scaled'].includes(z.shape) ? z.shape : 'axial'
  }
  function stick(x, y) {
    const d = zone.stick
    if (zone.shape !== 'axial') {
      const m = Math.hypot(x, y)
      if (m < d || m === 0) return [0, 0]
      if (zone.shape === 'scaled' && d > 0) {
        const k = Math.min(1, (m - d) / (1 - d)) / m
        return [x * k, y * k]
      }
      return [x, y]
    }
    return [x > -d && x < d ? 0 : x, y > -d && y < d ? 0 : y]
  }
  const trigger = (v) => (v < zone.trigger ? 0 : v)
  function digitalOf(v, o) {
    return (
      v.getUint16(o, true) |
      (v.getUint8(o + 2) >= 64 ? 1 << 16 : 0) |
      (v.getUint8(o + 3) >= 64 ? 1 << 17 : 0)
    )
  }
  // Wrap a 16-byte v1 packet into v2 with the recent transitions, if the owner understands it.
  function packet(buffer) {
    jsSent++
    const v = new DataView(buffer),
      seq = v.getUint32(0),
      now = performance.now()
    const d = digitalOf(v, 4)
    edges = edges.filter((e) => now - e.at <= EDGE_AGE)
    const hist = edges.slice(-MAX_EDGES)
    if (d !== lastDigital) {
      edges.push({ seq, buttons: v.getUint16(4, true), lt: v.getUint8(6), rt: v.getUint8(7), at: now })
      if (edges.length > MAX_EDGES) edges.shift()
      lastDigital = d
    }
    if (ownerInput < 2 || !hist.length) return buffer
    const out = new ArrayBuffer(17 + 10 * hist.length),
      o = new DataView(out)
    new Uint8Array(out).set(new Uint8Array(buffer, 0, 16))
    o.setUint8(16, hist.length)
    hist.forEach((e, i) => {
      const at = 17 + 10 * i
      o.setUint32(at, e.seq)
      o.setUint16(at + 4, e.buttons, true)
      o.setUint8(at + 6, e.lt)
      o.setUint8(at + 7, e.rt)
      o.setUint16(at + 8, Math.min(65535, Math.round(now - e.at)), true)
    })
    return out
  }
  function validPacket(data) {
    if (!(data instanceof ArrayBuffer)) return false
    const n = data.byteLength
    return n === 16 || (n >= 27 && n <= 57 && (n - 17) % 10 === 0 && new DataView(data).getUint8(16) === (n - 17) / 10)
  }
  function resetEdges() {
    edges = []
    lastDigital = -1
  }
  function rttSample(ms) {
    jsRTT.push(ms)
    if (jsRTT.length > 512) jsRTT.shift()
  }
  function summary(list) {
    if (!list.length) return { n: 0 }
    const s = [...list].sort((a, b) => a - b),
      at = (p) => s[Math.min(s.length - 1, Math.ceil(p * s.length) - 1)]
    return { n: s.length, p50: at(0.5), p95: at(0.95), p99: at(0.99), max: s[s.length - 1] }
  }

  // ---- Native channel (8.2) ----
  let ws = null,
    role = '',
    state = 'off',
    goStats = null,
    gateKey = '',
    overlayKey = '',
    hostOffered = false
  const wantNative = () => !host && !browserGuest && $('nativeInput')?.checked
  function iceServers() {
    return (window.lastRtcConfig?.iceServers || []).map((s) => ({
      urls: [].concat(s.urls || []).filter((u) => typeof u === 'string'),
      username: typeof s.username === 'string' ? s.username : '',
      credential: typeof s.credential === 'string' ? s.credential : '',
    }))
  }
  function label() {
    const text =
      state === 'open'
        ? 'Канал ввода · нативный (Go → Go)'
        : state === 'connecting'
          ? 'Канал ввода · подключаю нативный…'
          : state === 'failed'
            ? 'Канал ввода · через панель (нативный недоступен)'
            : 'Канал ввода · через панель'
    for (const id of ['inputPath', 'ownerInputPath']) {
      const el = $(id)
      if (el && el.textContent !== text) el.textContent = text
    }
  }
  function setState(s) {
    state = s
    if (s !== 'open') {
      gateKey = overlayKey = ''
    }
    label()
  }
  function close(next = 'off') {
    const old = ws
    ws = null
    hostOffered = false
    old?.close()
    setState(next)
  }
  function connect(request, onSDP) {
    close('connecting')
    const sock = (ws = new WebSocket('ws://' + location.host + '/fastpad'))
    sock.onopen = () => {
      sock.send(key)
      sock.send(JSON.stringify({ ...request, ice: iceServers(), lan: route() === 'lan', relay: ['metered', 'custom'].includes(route()) }))
    }
    sock.onmessage = (e) => {
      if (sock !== ws || typeof e.data !== 'string') return
      let m
      try {
        m = JSON.parse(e.data)
      } catch {
        return
      }
      if (typeof m.sdp === 'string') onSDP(m.sdp)
      else if (m.stats) goStats = m.stats
      else if (m.state === 'open') {
        setState('open')
        if (!host) gate(true)
      } else if (m.state === 'closed' || m.state === 'failed') {
        close(m.state === 'failed' ? 'failed' : 'off')
        if (!host && armed) transmit(true)
      }
    }
    sock.onclose = () => {
      if (sock === ws) close(state === 'open' ? 'off' : 'failed')
    }
  }
  // Session messages {ni: …} over the authenticated panel link.
  function handle(m) {
    if (ending || browserGuest) return
    if (host && m.want === true && !hostOffered) {
      connect({ op: 'host' }, (sdp) => send({ ni: { offer: sdp } }))
      hostOffered = true
    } else if (host && typeof m.answer === 'string' && ws?.readyState === 1) {
      ws.send(JSON.stringify({ op: 'answer', sdp: m.answer }))
    } else if (host && m.stop === true) {
      close()
    } else if (!host && typeof m.offer === 'string' && wantNative()) {
      connect({ op: 'guest', sdp: m.offer }, (sdp) => send({ ni: { answer: sdp } }))
    }
  }
  function caps(c) {
    if (Number.isInteger(c?.input)) ownerInput = c.input
    if (!host && c?.native === true) request()
  }
  function request() {
    if (!wantNative() || ws || ending || !link?.open) return
    send({ ni: { want: true } })
  }
  // Guest: in native mode JavaScript only gates, chooses the SDL slot and adds the keyboard.
  function gate(force = false) {
    if (state !== 'open' || ws?.readyState !== 1) return
    const on =
      armed &&
      !ending &&
      !nativeVideo.suspended() &&
      ((document.hasFocus() && !document.hidden) || nativeVideo.viewer())
    const slot = activePad?.origin === 'SDL' ? Number(activePad.index.slice(1)) : -1
    const rate = Number($('padRate')?.value) || 250
    const k = [on, slot, rate, zone.stick, zone.trigger, zone.shape].join()
    if (!force && k === gateKey) return
    gateKey = k
    ws.send(JSON.stringify({ op: 'gate', on, slot, rate, zone: { ...zone } }))
  }
  function overlay(buffer) {
    if (state !== 'open' || ws?.readyState !== 1) return
    const bytes = new Uint8Array(buffer, 4, 12),
      k = bytes.join()
    if (k === overlayKey) return
    overlayKey = k
    ws.send(bytes.slice().buffer)
  }
  function stop() {
    if (!host && state !== 'off') send({ ni: { stop: true } })
    close()
  }
  // 9.2: short outages of the session connection (ICE disconnected -> connected).
  const outages = { count: 0, lastMs: 0, maxMs: 0, since: 0 }
  function outage(on) {
    if (on) {
      if (!outages.since) outages.since = performance.now()
      return
    }
    if (!outages.since) return
    const d = Math.round(performance.now() - outages.since)
    outages.since = 0
    outages.count++
    outages.lastMs = d
    outages.maxMs = Math.max(outages.maxMs, d)
    if (!host) resetEdges?.()
  }
  async function diagnostics() {
    const report = {
      at: new Date().toISOString(),
      role: host ? 'owner' : 'guest',
      path: state === 'open' ? 'native' : 'panel',
      outages: { count: outages.count, lastMs: outages.lastMs, maxMs: outages.maxMs, now: !!outages.since },
    }
    if (!host)
      Object.assign(report, {
        ownerAcceptsEdges: ownerInput >= 2,
        pollHz: Number($('padRate')?.value) || 250,
        deadZone: { ...zone },
        panel: { sentPackets: jsSent, rttMs: summary(jsRTT) },
      })
    if (!browserGuest) {
      try {
        report.go = JSON.parse(await api('input-stats'))
      } catch {}
    }
    return report
  }
  async function resetStats() {
    jsRTT.length = 0
    jsSent = 0
    if (!browserGuest)
      try {
        await api('input-stats', 'reset')
      } catch {}
  }
  function hud() {
    const r = state === 'open' && goStats?.rttMs?.n ? goStats.rttMs : summary(jsRTT)
    if (!r.n) return ''
    // 10.0: the real SDL poll rate on the native path, for latency measurements
    const poll = state === 'open' && goStats?.pollMs?.n > 20 && goStats.pollMs.p50 > 0 ? ' · опрос ' + Math.round(1000 / goStats.pollMs.p50) + ' Гц' : ''
    return 'Ввод RTT ' + Math.round(r.p50) + ' / ' + Math.round(r.p95) + ' / ' + Math.round(r.p99) + ' мс' + (state === 'open' ? ' · нативный' : '') + poll
  }
  return {
    packet,
    validPacket,
    resetEdges,
    rttSample,
    handle,
    caps,
    request,
    gate,
    overlay,
    stop,
    close,
    diagnostics,
    resetStats,
    hud,
    label,
    outage,
    setZone,
    stick,
    trigger,
    native: () => state === 'open',
  }
})()

$('nativeInput').checked = localStorage.getItem('vt8NativeInput') === '1'
$('padRate').value = localStorage.getItem('vt8PadRate') || '250'
$('nativeInput').onchange = () => {
  localStorage.setItem('vt8NativeInput', $('nativeInput').checked ? '1' : '0')
  if ($('nativeInput').checked) input8.request()
  else input8.stop()
}
$('padRate').onchange = () => {
  localStorage.setItem('vt8PadRate', $('padRate').value)
  input8.gate()
}
function loadZone() {
  const n = (id, d) => {
    const v = Number($(id)?.value)
    return Number.isFinite(v) ? v / 100 : d
  }
  input8.setZone({ stick: n('stickZone', 0.1), trigger: n('triggerZone', 0), shape: $('zoneShape')?.value })
  $('stickZoneValue').textContent = $('stickZone').value + ' %'
  $('triggerZoneValue').textContent = $('triggerZone').value + ' %'
}
{
  const saved = JSON.parse(localStorage.getItem('vt9DeadZone') || '{}')
  if (saved.stick >= 0 && saved.stick <= 30) $('stickZone').value = saved.stick
  if (saved.trigger >= 0 && saved.trigger <= 30) $('triggerZone').value = saved.trigger
  if (['axial', 'radial', 'scaled'].includes(saved.shape)) $('zoneShape').value = saved.shape
  loadZone()
  for (const id of ['stickZone', 'triggerZone', 'zoneShape'])
    $(id).oninput = $(id).onchange = () => {
      loadZone()
      localStorage.setItem(
        'vt9DeadZone',
        JSON.stringify({ stick: Number($('stickZone').value), trigger: Number($('triggerZone').value), shape: $('zoneShape').value }),
      )
      input8.gate()
    }
  $('zoneReset').onclick = () => {
    $('stickZone').value = 10
    $('triggerZone').value = 0
    $('zoneShape').value = 'axial'
    $('zoneShape').onchange()
  }
}
$('diagRefresh').onclick = async () => {
  $('diagText').textContent = JSON.stringify(await input8.diagnostics(), null, 1)
}
$('diagCopy').onclick = async () => {
  const text = JSON.stringify(await input8.diagnostics(), null, 1)
  $('diagText').textContent = text
  try {
    await navigator.clipboard.writeText(text)
    $('diagNote').textContent = 'Скопировано'
  } catch {
    $('diagNote').textContent = 'Выдели текст ниже и скопируй вручную'
  }
}
$('diagReset').onclick = async () => {
  await input8.resetStats()
  $('diagText').textContent = ''
  $('diagNote').textContent = 'Счётчики сброшены'
}
for (const ev of ['focus', 'blur', 'visibilitychange'])
  (ev === 'visibilitychange' ? document : window).addEventListener(ev, () => input8.gate())
window.addEventListener('pagehide', () => input8.close())
if (browserGuest)
  for (const id of ['nativeInput', 'padRate']) $(id).closest('label').hidden = true
input8.label()
