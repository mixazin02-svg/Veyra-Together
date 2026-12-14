// SPDX-License-Identifier: GPL-3.0-only
// 9.3.2 voice chat between the two players. A separate RTCPeerConnection with
// one audio transceiver, signalled over the session's data link ({vx:{voice}}).
// The owner always makes the offer, so there is no glare. The microphone is
// opened only when the player turns voice on; push-to-talk keeps it muted
// until T is held.
window.vtVoice = (() => {
  const $ = (id) => document.getElementById(id)
  const el = (tag, cls, text) => {
    const n = document.createElement(tag)
    if (cls) n.className = cls
    if (text != null) n.textContent = text
    return n
  }
  const prefKey = 'vt932Voice'
  const prefs = Object.assign({ mode: 'ptt', volume: 0.9 }, (() => {
    try {
      return JSON.parse(localStorage.getItem(prefKey) || '{}')
    } catch {
      return {}
    }
  })())
  const save = () => localStorage.setItem(prefKey, JSON.stringify(prefs))
  const owner = () => typeof host !== 'undefined' && host
  const online = () => typeof link !== 'undefined' && !!link?.open && !(typeof ending !== 'undefined' && ending)
  const out = (voice) => typeof send === 'function' && send({ vx: { voice } })

  let rtc = null,
    sender = null,
    mic = null,
    wanted = false,
    talking = false,
    held = false,
    queued = [],
    remote = null,
    speaking = false,
    peerWants = false
  const audio = new Audio()
  audio.autoplay = true
  audio.volume = prefs.volume

  async function config() {
    try {
      if (typeof rtcOptions === 'function') return await rtcOptions()
    } catch {}
    return { iceServers: [] }
  }
  async function ensure(offerer) {
    if (rtc) return rtc
    rtc = new RTCPeerConnection(await config())
    rtc.onicecandidate = ({ candidate }) => candidate && out({ ice: candidate.toJSON() })
    rtc.ontrack = ({ streams, track }) => {
      remote = streams[0] || new MediaStream([track])
      audio.srcObject = remote
      audio.play().catch(() => window.ui93?.toast('info', 'Друг включил голос', 'Нажмите, чтобы его слышать.', { actions: [['Слушать', () => audio.play().catch(() => {})]], ms: 15000 }))
      watchSpeaking()
    }
    rtc.onconnectionstatechange = () => {
      if (rtc && ['failed', 'closed'].includes(rtc.connectionState)) reset()
      paint()
    }
    if (offerer) sender = rtc.addTransceiver('audio', { direction: 'sendrecv' }).sender
    return rtc
  }
  function reset() {
    try {
      rtc?.close()
    } catch {}
    clearInterval(meter)
    speaking = false
    rtc = sender = null
    queued = []
    paint()
  }
  async function offer() {
    const pc = await ensure(true)
    await pc.setLocalDescription(await pc.createOffer())
    out({ offer: pc.localDescription.sdp })
  }
  async function attachMic() {
    if (!sender) return
    await sender.replaceTrack(wanted ? mic?.getAudioTracks()[0] || null : null)
    applyTalk()
  }
  function applyTalk() {
    const track = mic?.getAudioTracks()[0]
    const live = wanted && (prefs.mode === 'open' || held)
    if (track) track.enabled = live
    talking = live
    paint()
  }
  async function message(m) {
    const v = m.voice
    if (!v || typeof v !== 'object') return
    try {
      if (v.want === true) {
        peerWants = true
        if (owner() && !rtc) await offer()
        paint()
      } else if (typeof v.offer === 'string' && !owner()) {
        const pc = await ensure(false)
        await pc.setRemoteDescription({ type: 'offer', sdp: v.offer })
        const t = pc.getTransceivers().find((x) => x.receiver.track?.kind === 'audio')
        if (t) {
          t.direction = 'sendrecv'
          sender = t.sender
        }
        await pc.setLocalDescription(await pc.createAnswer())
        out({ answer: pc.localDescription.sdp })
        for (const c of queued.splice(0)) await pc.addIceCandidate(c).catch(() => {})
        await attachMic()
      } else if (typeof v.answer === 'string' && owner() && rtc) {
        await rtc.setRemoteDescription({ type: 'answer', sdp: v.answer })
        for (const c of queued.splice(0)) await rtc.addIceCandidate(c).catch(() => {})
        await attachMic()
      } else if (v.ice && typeof v.ice === 'object') {
        if (rtc?.remoteDescription) await rtc.addIceCandidate(v.ice).catch(() => {})
        else if (queued.length < 64) queued.push(v.ice)
      } else if (v.bye === true) {
        peerWants = false
        paint()
      }
    } catch (e) {
      console.warn('voice', e)
    }
  }
  async function toggle(force) {
    const next = force ?? !wanted
    if (next === wanted) return
    if (next) {
      if (!online()) return window.ui93?.toast('info', 'Голос доступен во время сеанса', '', { actions: [] })
      try {
        mic = mic || (await navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true, deviceId: prefs.device ? { ideal: prefs.device } : undefined } }))
      } catch (e) {
        window.ui93?.toast('error', 'Нет доступа к микрофону', 'Разрешите микрофон для Veyra в «Параметры Windows → Конфиденциальность → Микрофон» и попробуйте снова.', { actions: [] })
        return
      }
      wanted = true
      out({ want: true })
      if (owner() && !rtc) await offer()
      await attachMic()
      if (prefs.mode === 'ptt') window.ui93?.toast('info', 'Голос включён', 'Удерживайте T, чтобы говорить. Режим можно сменить под видео.', { ms: 6000 })
    } else {
      wanted = false
      out({ bye: true })
      await attachMic()
      mic?.getTracks().forEach((t) => t.stop())
      mic = null
    }
    paint()
  }
  // a soft "friend is talking" light from the receiver's audio level
  let meter = null
  function watchSpeaking() {
    clearInterval(meter)
    meter = setInterval(async () => {
      if (!rtc) return
      let level = 0
      try {
        for (const r of (await rtc.getStats()).values()) if (r.type === 'inbound-rtp' && r.kind === 'audio') level = r.audioLevel || 0
      } catch {}
      const now = level > 0.03
      if (now !== speaking) {
        speaking = now
        paint()
      }
    }, 250)
  }

  // ---- controls under the video and in the overlay toolbar ----------------------
  const micIcon = (on) =>
    `<svg viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="2" width="6" height="12" rx="3"/><path d="M5 10a7 7 0 0 0 14 0M12 17v5"/>${on ? '' : '<path d="M3 3l18 18"/>'}</svg>`
  let bar, main, mode, vol, light, ovButton
  function controls() {
    const under = $('underScreen')
    if (!under || $('voiceBar')) return
    bar = el('div', 'voiceBar')
    bar.id = 'voiceBar'
    main = el('button', 'voiceMain')
    main.type = 'button'
    main.onclick = () => toggle()
    mode = el('select')
    mode.setAttribute('aria-label', 'Режим микрофона')
    mode.add(new Option('Нажми и говори (T)', 'ptt'))
    mode.add(new Option('Открытый микрофон', 'open'))
    mode.value = prefs.mode
    mode.onchange = () => {
      prefs.mode = mode.value
      save()
      applyTalk()
      mode.blur()
    }
    vol = el('input')
    vol.type = 'range'
    vol.min = '0'
    vol.max = '1'
    vol.step = '0.05'
    vol.value = String(prefs.volume)
    vol.title = 'Громкость друга'
    vol.setAttribute('aria-label', 'Громкость друга')
    vol.oninput = () => {
      prefs.volume = audio.volume = Number(vol.value)
      save()
    }
    light = el('span', 'voiceLight', 'Друг говорит')
    light.hidden = true
    bar.append(main, mode, vol, light)
    under.append(bar)
    const ovBar = document.querySelector('#screen .ovBar')
    if (ovBar) {
      ovButton = el('button', 'ovButton')
      ovButton.type = 'button'
      ovButton.dataset.tool = 'voice'
      ovButton.onclick = () => toggle()
      ovBar.insertBefore(ovButton, ovBar.querySelector('.danger'))
    }
    paint()
  }
  function paint() {
    if (!bar) return
    const label = !wanted ? 'Голос выкл.' : prefs.mode === 'ptt' && !held ? 'Голос · держите T' : 'Говорите'
    main.innerHTML = micIcon(wanted)
    main.append(el('span', '', label))
    main.classList.toggle('on', wanted)
    main.classList.toggle('talking', talking)
    main.setAttribute('aria-pressed', String(wanted))
    main.disabled = !online()
    bar.classList.toggle('peer', peerWants)
    light.hidden = !speaking
    if (ovButton) {
      ovButton.innerHTML = micIcon(wanted) + '<span>' + (wanted ? 'Микрофон вкл.' : 'Голос') + '</span>'
      ovButton.classList.toggle('talking', talking)
      ovButton.setAttribute('aria-label', wanted ? 'Выключить микрофон' : 'Включить голосовой чат')
    }
  }
  const typing = (e) => e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement || e.target instanceof HTMLSelectElement
  window.addEventListener('keydown', (e) => {
    if (e.code !== 'KeyT' || e.repeat || typing(e) || e.ctrlKey || e.altKey || e.metaKey) return
    if (!wanted || prefs.mode !== 'ptt') return
    held = true
    applyTalk()
  })
  window.addEventListener('keyup', (e) => {
    if (e.code !== 'KeyT' || !held) return
    held = false
    applyTalk()
  })
  window.addEventListener('blur', () => {
    if (!held) return
    held = false
    applyTalk()
  })
  setTimeout(controls, 0)
  setInterval(paint, 1000)
  return {
    message,
    toggle: () => toggle(),
    available: online,
    close() {
      wanted = false
      mic?.getTracks().forEach((t) => t.stop())
      reset()
    },
    state: () => ({ mic: wanted, talking, mode: prefs.mode, peer: peerWants, connection: rtc?.connectionState || 'none' }),
  }
})()
