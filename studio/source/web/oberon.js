// SPDX-License-Identifier: GPL-3.0-only
// 10.1: owner input through Oberon Remote Input on the Xbox instead of the
// Xbox V2 channel. VeyraLink listens on the local network as an Oberon
// "remote" (oberon.go); this file only switches it and shows its state.
;(() => {
  if (typeof browserGuest !== 'undefined' && browserGuest) return
  const $ = (id) => document.getElementById(id)
  const box = $('oberon')
  if (!box) return
  const saved = 'vtOberon'
  let state = null
  window.xboxVia = () => (state?.on ? 'Oberon' : 'Xbox V2')
  async function call(body = '{}') {
    const r = await fetch('/oberon', { method: 'POST', headers: { 'X-VC': key }, body, signal: AbortSignal.timeout(3000) })
    if (!r.ok) throw Error((await r.text()).trim())
    return r.json()
  }
  function show() {
    const on = !!state?.on
    box.checked = on
    $('oberonInfo').hidden = !on
    if (!on) return
    const where = (state.addresses || []).join(' или ') || 'IP этого ПК'
    let text
    if (state.error) text = state.error
    else if (state.ready)
      text = 'Xbox подключён (' + state.peer + ')' + (state.hz ? ' · опрос ' + state.hz + ' Гц' : '') + '. Ввод друга идёт через Oberon, Xbox V2 для управления не нужен.'
    else if (state.connected) text = 'Xbox подключился (' + state.peer + '). Жду запросов от Oberon…'
    else
      text =
        'На Xbox установи Oberon Remote Input из Microsoft Store, открой его и добавь пульт: ' +
        where + '. Windows может спросить разрешение для Veyra в частной сети — разреши. Видео по-прежнему берётся из Veyra.'
    if ($('oberonNote').textContent !== text) $('oberonNote').textContent = text
    $('oberonNote').classList.toggle('ok', !!state.ready)
  }
  async function refresh(body) {
    try {
      state = await call(body)
    } catch (e) {
      state = { on: false }
    }
    show()
  }
  box.onchange = async () => {
    window.lastV2Reset?.()
    localStorage.setItem(saved, box.checked ? '1' : '0')
    await refresh(JSON.stringify({ on: box.checked }))
    if (state?.error) {
      localStorage.setItem(saved, '0')
      window.ui93?.toast?.('warn', 'Oberon', state.error)
    }
  }
  // console gamepad for the guest, for Oberon and (experimental) Xbox V2
  const slotKey = 'vtXboxSlot'
  async function setSlot(slot) {
    $('xboxSlot').value = String(slot)
    $('slotNote').hidden = !slot
    localStorage.setItem(slotKey, String(slot))
    try {
      await fetch('/xbox-slot', { method: 'POST', headers: { 'X-VC': key }, body: JSON.stringify({ slot }), signal: AbortSignal.timeout(3000) })
    } catch {}
  }
  $('xboxSlot').onchange = () => setSlot(+$('xboxSlot').value)
  setSlot(Math.min(3, Math.max(0, +localStorage.getItem(slotKey) || 0)))
  refresh(localStorage.getItem(saved) === '1' ? JSON.stringify({ on: true }) : '{}')
  setInterval(() => {
    if (box.checked) refresh()
  }, 1000)
})()
