'use strict'
;(async function friends() {
  if (!document.getElementById('social') || browserGuest) return
  const subtle = crypto.subtle,
    enc = new TextEncoder(),
    prefix = 'vt4-'
  const alg = { name: 'ECDSA', namedCurve: 'P-256' },
    signAlg = { name: 'ECDSA', hash: 'SHA-256' }
  const bytes = (s) => Uint8Array.from(atob(s), (x) => x.charCodeAt(0))
  const b64 = (a) => btoa(String.fromCharCode(...new Uint8Array(a)))
  const idOf = async (pub) =>
    Array.from(
      new Uint8Array(await subtle.digest('SHA-256', bytes(pub))).slice(0, 10),
      (b) => b.toString(16).padStart(2, '0'),
    ).join('')
  const pretty = (id) => id.match(/.{4}/g).join('-').toUpperCase()
  const hint = (t) => ($('friendsHint').textContent = t)
  const status = (t) => ($('onlineState').textContent = t)
  const rows = new Map(),
    channels = new Map(),
    retry = new Map()
  let profile,
    my,
    priv,
    hub,
    starting = false,
    invitation = null,
    taken = false
  const free = () =>
    !taken && !peer && !ending && !link && !busy && !$('setup').hidden
  const known = (id) => profile.list.some((f) => f.id === id)
  const save = async (p) => {
    await api('friends-write', JSON.stringify(p))
    profile = p
  }
  const help = () =>
    hint(
      'Обменяйтесь ID и добавьте друг друга. Для приглашения оставьте Connect открытым на обоих ПК.',
    )
  function button(row, title, handler, primary = false) {
    const b = document.createElement('button')
    b.type = 'button'
    b.textContent = title
    if (primary) b.className = 'primary'
    b.onclick = handler
    row.append(b)
  }
  function clearInvite() {
    if (invitation) clearTimeout(invitation.timer)
    invitation = null
    paint()
  }
  function paint() {
    $('people').replaceChildren()
    rows.clear()
    for (const f of profile.list) {
      const row = document.createElement('div'),
        label = document.createElement('strong'),
        state = document.createElement('span')
      row.className = 'friendsLine person'
      label.textContent = f.name
      // 9.3.2: initials avatar with a stable colour per friend ID
      const avatar = document.createElement('span')
      avatar.className = 'avatar'
      avatar.setAttribute('aria-hidden', 'true')
      const words = f.name.trim().split(/\s+/).map((w) => w.match(/[\p{L}\p{N}]/gu) || []).filter((w) => w.length)
      avatar.textContent = (words.length > 1 ? [words[0][0], words[1][0]] : (words[0] || ['?']).slice(0, 2)).join('').toUpperCase()
      let hue = 0
      for (const ch of f.id) hue = (hue * 31 + ch.charCodeAt(0)) % 360
      avatar.style.setProperty('--hue', hue)
      label.title = pretty(f.id)
      const d = channels.get(f.id),
        active = d?.verified && d.c.open
      state.textContent = active ? 'В сети' : 'Нет связи'
      if (active) state.className = 'present'
      avatar.classList.toggle('online', !!active)
      row.append(avatar, label, state)
      if (invitation?.id === f.id) {
        const q = invitation
        state.textContent = q.incoming
          ? 'Приглашает в игру'
          : 'Приглашение отправлено'
        if (q.incoming)
          button(
            row,
            'Принять',
            () => {
              if (!free() || q !== invitation) return
              q.accepted = true
              d.c.send({ type: 'accept', nonce: q.nonce })
              state.textContent = 'Подключение…'
            },
            true,
          )
        button(row, q.incoming ? 'Отклонить' : 'Отменить', () => {
          d.c.send({ type: 'cancel', nonce: q.nonce })
          clearInvite()
        })
      } else if (!invitation) {
        if (active)
          button(
            row,
            'Пригласить',
            () => {
              if (!free() || invitation || !d.c.open) return
              const nonce = crypto.randomUUID()
              waitInvite(f.id, nonce, false)
              d.c.send({ type: 'invite', nonce })
            },
            true,
          )
        button(row, 'Убрать', async () => {
          try {
            await save({
              ...profile,
              list: profile.list.filter((x) => x.id !== f.id),
            })
            d?.c.close()
            channels.delete(f.id)
            paint()
          } catch (e) {
            hint(e.message)
          }
        })
      }
      $('people').append(row)
    }
  }
  function waitInvite(id, nonce, incoming) {
    invitation = {
      id,
      nonce,
      incoming,
      timer: setTimeout(() => {
        clearInvite()
        hint('Приглашение истекло. Можно пригласить ещё раз.')
      }, 60000),
    }
    paint()
  }
  function play(d, owner) {
    if (!free() || !d.c.open) return
    taken = true
    clearTimeout(invitation.timer)
    role(owner)
    peer = hub
    for (const other of channels.values()) if (other !== d) other.c.close()
    show('setup', false)
    show('session')
    show('hostTools', false)
    show('guestTools', false)
    attach(d.c)
  }
  function message(d, m) {
    if (!free()) return
    const id = d.id
    if (
      m.type === 'invite' &&
      typeof m.nonce === 'string' &&
      m.nonce.length === 36
    ) {
      if (invitation) {
        d.c.send({ type: 'cancel', nonce: m.nonce })
        return
      }
      waitInvite(id, m.nonce, true)
      return
    }
    const q = invitation
    if (!q || q.id !== id || q.nonce !== m.nonce) return
    if (m.type === 'cancel') {
      clearInvite()
      hint('Приглашение отменено или отклонено.')
    }
    if (m.type === 'accept' && !q.incoming) {
      d.c.send({ type: 'begin', nonce: q.nonce })
      play(d, true)
    }
    if (m.type === 'begin' && q.incoming && q.accepted) play(d, false)
  }
  // Bind proofs to this WebRTC transport, each peer's ID and a fresh challenge.
  function wire(c, outgoing) {
    const id = c.peer.slice(prefix.length)
    if (
      !free() ||
      !c.peer.startsWith(prefix) ||
      !known(id) ||
      channels.has(id) ||
      outgoing !== my < id ||
      c.label !== 'friends4' ||
      c.serialization !== 'json'
    ) {
      c.close()
      return
    }
    const d = {
      id,
      c,
      verified: false,
      challenge: crypto.randomUUID(),
      last: Date.now(),
    }
    channels.set(id, d)
    const valid = () => channels.get(id) === d && !taken && known(id)
    function drop() {
      if (channels.get(id) !== d || taken) return
      channels.delete(id)
      if (invitation?.id === id) clearInvite()
      paint()
    }
    c.on('close', drop)
    c.on('error', () => {
      drop()
      c.close()
    })
    c.on('open', () => {
      if (valid()) c.send({ type: 'challenge', value: d.challenge })
    })
    function proof(from, to, nonce) {
      const pc = c.peerConnection
      const fp = [pc.localDescription, pc.remoteDescription]
        .map((x) => x.sdp.match(/a=fingerprint:sha-256 ([0-9A-F:]+)/i)[1])
        .sort()
      return enc.encode(JSON.stringify(['Veyra4', from, to, nonce, ...fp]))
    }
    c.on('data', async (m) => {
      if (!valid() || !m || typeof m !== 'object') return
      try {
        if (
          m.type === 'challenge' &&
          !d.sent &&
          typeof m.value === 'string' &&
          m.value.length === 36
        ) {
          d.sent = true
          const sig = b64(
            await subtle.sign(signAlg, priv, proof(my, id, m.value)),
          )
          if (valid()) c.send({ type: 'proof', sig, pub: profile.pub })
        } else if (m.type === 'proof' && !d.checking) {
          d.checking = true
          if (
            typeof m.pub !== 'string' ||
            m.pub.length !== 88 ||
            typeof m.sig !== 'string' ||
            m.sig.length !== 88 ||
            (await idOf(m.pub)) !== id
          )
            throw Error()
          const pub = await subtle.importKey('raw', bytes(m.pub), alg, false, [
            'verify',
          ])
          if (
            !(await subtle.verify(
              signAlg,
              pub,
              bytes(m.sig),
              proof(id, my, d.challenge),
            ))
          )
            throw Error()
          if (valid()) {
            d.verified = true
            d.last = Date.now()
            paint()
            c.send({ type: 'available' })
          }
        } else if (d.verified) {
          d.last = Date.now()
          if (m.type === 'pulse') c.send({ type: 'alive' })
          else message(d, m)
        }
      } catch {
        drop()
        c.close()
        hint('Не удалось подтвердить ID друга. Проверьте ID на обоих ПК.')
      }
    })
  }
  function scan() {
    if (!free() || !hub?.open) return
    for (const f of profile.list) {
      const d = channels.get(f.id)
      if (d) {
        if (Date.now() - d.last > (d.verified ? 25000 : 11500)) {
          channels.delete(f.id)
          d.c.close()
          if (invitation?.id === f.id) clearInvite()
          paint()
        } else if (d.verified && d.c.open) d.c.send({ type: 'pulse' })
      } else if (my < f.id && Date.now() > (retry.get(f.id) || 0)) {
        retry.set(f.id, Date.now() + 10500)
        const c = hub.connect(prefix + f.id, {
          label: 'friends4',
          serialization: 'json',
          reliable: true,
        })
        if (c) wire(c, true)
      }
    }
  }
  function disconnect() {
    const old = hub
    hub = null
    old?.destroy()
    channels.clear()
    retry.clear()
    if (invitation) clearInvite()
    paint()
  }
  async function online() {
    if (starting || !profile?.enabled || !free() || (hub && !hub.destroyed))
      return
    starting = true
    status('Подключение…')
    try {
      const config = await rtcOptions()
      if (!free() || !profile.enabled) return
      const h = (hub = new Peer(prefix + my, { config }))
      h.on('connection', (c) => {
        if (h === hub) wire(c, false)
        else c.close()
      })
      h.on('call', (c) => c.close())
      h.on('open', () => {
        if (h === hub) {
          status('● В сети')
          scan()
        }
      })
      h.on('disconnected', () => {
        if (h === hub && !taken) status('Восстанавливаем связь…')
      })
      h.on('error', (e) => {
        if (h !== hub || taken) return
        if (e.type === 'peer-unavailable') {
          for (const [id, d] of channels)
            if (!d.c.open && e.message.includes(prefix + id)) {
              channels.delete(id)
              d.c.close()
            }
        } else
          status(
            e.type === 'unavailable-id'
              ? 'ID занят · закрой второе окно'
              : 'Нет связи с PeerJS',
          )
      })
    } catch (e) {
      status('Нет связи')
      hint(e.message)
    } finally {
      starting = false
    }
  }
  async function init() {
    my = await idOf(profile.pub)
    priv = await subtle.importKey('jwk', profile.secret, alg, false, ['sign'])
    show('enableID', false)
    show('myID')
    show('toggleAdd')
    show('goOffline')
    $('myID').textContent = 'Мой ID · ' + pretty(my)
    $('goOffline').textContent = profile.enabled
      ? 'Выйти из сети'
      : 'Войти в сеть'
    status('Не в сети')
    help()
    paint()
    if (profile.enabled) online()
  }
  $('enableID').onclick = async () => {
    $('enableID').disabled = true
    try {
      const pair = await subtle.generateKey(alg, true, ['sign', 'verify'])
      await save({
        pub: b64(await subtle.exportKey('raw', pair.publicKey)),
        secret: await subtle.exportKey('jwk', pair.privateKey),
        list: [],
        enabled: true,
      })
      await init()
    } catch (e) {
      hint(e.message)
    } finally {
      $('enableID').disabled = false
    }
  }
  $('myID').onclick = async () => {
    try {
      await navigator.clipboard.writeText(pretty(my))
      hint('ID скопирован. Отправь его другу и попроси его ID.')
    } catch {
      hint('Скопируй ID вручную · ' + pretty(my))
    }
  }
  $('toggleAdd').onclick = () => {
    show('addRow', $('addRow').hidden)
    $('friendID').focus()
  }
  $('goOffline').onclick = async () => {
    try {
      await save({ ...profile, enabled: !profile.enabled })
      disconnect()
      await init()
    } catch (e) {
      hint(e.message)
    }
  }
  // 9.3.2: recent sessions read and use the friend list through this.
  window.vtFriends = {
    id: () => (profile?.enabled !== false ? my || '' : ''),
    known: (id) => !!profile && known(id),
    name: (id) => profile?.list.find((f) => f.id === id)?.name || '',
    online: (id) => {
      const d = channels.get(id)
      return !!(d?.verified && d.c.open)
    },
    async add(id, name) {
      if (!profile || !/^[a-f0-9]{20}$/.test(id) || id === my || known(id) || profile.list.length >= 16) return false
      await save({ ...profile, list: [...profile.list, { id, name: (name || '').trim().slice(0, 40) || pretty(id) }] })
      paint()
      scan()
      return true
    },
    invite(id) {
      const d = channels.get(id)
      if (!free() || invitation || !d?.verified || !d.c.open) return false
      const nonce = crypto.randomUUID()
      waitInvite(id, nonce, false)
      d.c.send({ type: 'invite', nonce })
      return true
    },
  }
  $('saveFriend').onclick = async () => {
    const id = $('friendID').value.toLowerCase().replace(/[-\s]/g, '')
    if (!/^[a-f0-9]{20}$/.test(id) || id === my || known(id))
      return hint('Введи новый ID друга из 20 символов.')
    if (profile.list.length >= 16) return hint('В списке уже 16 друзей.')
    const name = $('alias').value.trim() || pretty(id)
    try {
      await save({ ...profile, list: [...profile.list, { id, name }] })
      $('friendID').value = $('alias').value = ''
      show('addRow', false)
      help()
      paint()
      scan()
    } catch (e) {
      hint(e.message)
    }
  }
  try {
    profile = JSON.parse(await api('friends-read'))
    if (profile) await init()
    else {
      status('Без регистрации')
      show('enableID')
    }
  } catch (e) {
    status('Профиль недоступен')
    hint(e.message)
  }
  const timer = setInterval(() => {
    if (taken || ending || peer) {
      clearInterval(timer)
      if (!taken && hub) disconnect()
      return
    }
    if (!profile?.enabled) return
    if (hub?.disconnected && !hub.destroyed) {
      try {
        hub.reconnect()
      } catch {}
    } else if (!hub || hub.destroyed) online()
    else scan()
  }, 5000)
  window.addEventListener('pagehide', () => {
    if (!taken) hub?.destroy()
  })
})()
