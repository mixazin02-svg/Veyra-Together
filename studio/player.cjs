// SPDX-License-Identifier: GPL-3.0-only
// Adapter for Veyra 2.2.5 in-process Xbox V2 transport.
// This function runs inside Veyra's V2 player. The guest drives gamepad 0 by
// default; 10.1 lets the bridge pick 1–3 (experimental), and then the owner's
// own pad keeps gamepad 0 at the same time.
function controller(port, token, queue, control = () => {}) {
  let slot = 0
  function frame(buffer) {
    const view = new DataView(buffer)
    const bits = view.getUint16(0, true)
    const key = (n) => Number(Boolean(bits & n))
    const axis = (i) => Math.max(-1, view.getInt16(i, true) / 32767)
    return {
      GamepadIndex: slot,
      A: key(4096),
      B: key(8192),
      X: key(16384),
      Y: key(32768),
      DPadUp: key(1),
      DPadDown: key(2),
      DPadLeft: key(4),
      DPadRight: key(8),
      LeftShoulder: key(256),
      RightShoulder: key(512),
      Menu: key(16),
      View: key(32),
      LeftThumb: key(64),
      RightThumb: key(128),
      Nexus: 0,
      LeftTrigger: view.getUint8(2) / 255,
      RightTrigger: view.getUint8(3) / 255,
      LeftThumbXAxis: axis(4),
      LeftThumbYAxis: -axis(6),
      RightThumbXAxis: axis(8),
      RightThumbYAxis: -axis(10),
    }
  }
  let ws,
    controlOnly = false,
    ready = false,
    last = 0,
    timer,
    retries = 0,
    retryTimer
  const idle = () => frame(new ArrayBuffer(12))
  function release() {
    if (last) queue(idle())
    last = 0
  }
  function check() {
    if (last && performance.now() - last >= 300) release()
  }
  function pulse() {
    if (ws?.readyState === 1) ws.send(ready ? 'ready' : 'wait')
  }
  function retry() {
    clearTimeout(retryTimer)
    if (controlOnly) retryTimer = setTimeout(connect, Math.min(5000, 300 * 2 ** Math.min(retries++, 5)))
  }
  function connect() {
    if (!controlOnly) return
    let sock
    try {
      sock = new WebSocket('ws://127.0.0.1:' + port + '/v2')
    } catch {
      retry()
      return
    }
    ws = sock
    sock.binaryType = 'arraybuffer'
    sock.onopen = () => {
      if (sock !== ws) return
      sock.send(token)
      pulse()
    }
    sock.onmessage = ({ data }) => {
      if (sock !== ws) return
      if (typeof data === 'string') {
        const m = /^slot ([0-3])$/.exec(data)
        if (m && +m[1] !== slot) {
          release()
          if (slot) control(slot, false)
          slot = +m[1]
          if (slot) control(slot, true)
        }
        return
      }
      if (!ready || !controlOnly) return
      if (!(data instanceof ArrayBuffer) || data.byteLength !== 12)
        return release()
      retries = 0
      last = performance.now() || 0.01
      queue(frame(data), true)
    }
    sock.onclose = () => {
      if (sock !== ws) return
      release()
      ws = null
      retry()
    }
  }
  function stop() {
    controlOnly = ready = false
    release()
    if (slot) control(slot, false)
    slot = 0
    clearTimeout(retryTimer)
    clearInterval(timer)
    const sock = ws
    ws = null
    sock?.close()
  }
  return {
    start(enabled) {
      stop()
      if (!enabled) return
      controlOnly = true
      retries = 0
      connect()
      let next = 0
      timer = setInterval(() => {
        check()
        if (performance.now() > next) {
          pulse()
          next = performance.now() + 400
        }
      }, 60)
    },
    feedback(data) {
      // Mirror the same two motor strengths and duration used by Veyra's XboxWebSource.
      if (Number.isInteger(data?.gamepadIndex) && data.gamepadIndex !== slot) return
      if (
        !ready ||
        !controlOnly ||
        !last ||
        performance.now() - last >= 300 ||
        ws?.readyState !== 1 ||
        ws.bufferedAmount > 1024
      )
        return
      const level = (n) =>
        Number.isFinite(n) ? Math.round(255 * Math.max(0, Math.min(1, n))) : 0
      const packet = new Uint8Array(4)
      packet[0] = level(data.strongMagnitude)
      packet[1] = level(data.weakMagnitude)
      if (!packet[0] && !packet[1]) {
        packet[0] = level(data.leftTrigger * 0.4)
        packet[1] = level(data.rightTrigger * 0.4)
      }
      const ms = Math.round(10 * data.duration)
      const length =
        packet[0] || packet[1] ? Math.min(1000, ms > 0 ? ms : 1000) : 0
      new DataView(packet.buffer).setUint16(2, length, true)
      ws.send(packet)
    },
    inputReady() {
      if (controlOnly) {
        ready = true
        pulse()
      }
    },
    local(state) {
      check()
      if ((slot || !last) && state && typeof state === 'object') queue(state)
    },
    stop,
  }
}
function buildPlayer(port, token) {
  const fs = require('node:fs'),
    path = require('node:path')
  if (
    !/^[a-f0-9]{64}$/.test(token) ||
    !Number.isInteger(port) ||
    port < 1 ||
    port > 65535
  )
    throw Error('player parameters')
  let code = fs.readFileSync(
    path.join(__dirname, '../resources/xbox-player/veyra-xbox-player.js'),
    'utf8',
  )
  if (
    require('node:crypto').createHash('sha256').update(code).digest('hex') !==
    '6477c8913848ccc38664c6b4738ce7824e1abb9d471e721af80a5933b1edd436'
  )
    throw Error('player hash')
  function edit(match, replace) {
    if (code.split(match).length !== 2) throw Error('incompatible player')
    code = code.replace(match, () => replace)
  }
  const init = 'window.veyraHost=c;let h=null,u=[],g=0;'
  edit(
    init,
    init +
      'const vcPad=(' +
      controller.toString() +
      ')(' +
      port +
      ',"' +
      token +
      '",state=>h?.getChannelProcessor("input")?.queueGamepadState(state),' +
      '(i,on)=>{const c=h?.getChannelProcessor("control");on?c?.sendGamepadAdded?.(i):c?.sendGamepadRemoved?.(i)});',
  )
  edit(
    'e=t.config||{},p(),h=new o.default',
    'e=t.config||{},vcPad.start(e.controlOnly===true),p(),h=new o.default',
  )
  edit(
    'c.send({type:"inputReady"})',
    'vcPad.inputReady(),c.send({type:"inputReady"})',
  )
  edit(
    'c.on("gamepad",(t=>{var e;h&&t.state&&"object"==typeof t.state&&(null===(e=h.getChannelProcessor("input"))||void 0===e||e.queueGamepadState(t.state))}))',
    'c.on("gamepad",t=>vcPad.local(t.state))',
  )
  edit('c.on("stop",(()=>{p(),', 'c.on("stop",(()=>{vcPad.stop(),p(),')
  // 10.1: keep the console's gamepad index with the rumble, so rumble for the
  // owner's own pad does not reach a guest on another gamepad.
  edit('const p={startDelay:0,duration:h/10,', 'const p={gamepadIndex:t,startDelay:0,duration:h/10,')
  edit(
    'const i=e.message.rumbleData;c.send({type:"rumble",',
    'const i=e.message.rumbleData;vcPad.feedback(i);c.send({type:"rumble",',
  )
  return code
}
module.exports = { buildPlayer, controller }
