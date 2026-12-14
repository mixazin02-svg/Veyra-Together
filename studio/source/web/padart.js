'use strict'
// 9.3.2: every controller silhouette is drawn here as vectors in one style.
// It replaces the per-model sprite sheets: the same palette, strokes and
// fonts for all models, labels fitted inside their buttons, and everything
// kept inside a fixed 640×420 frame with a margin.
const padArt = (() => {
  const W = 640,
    H = 420,
    C = 320
  const ink = {
    bodyTop: '#30323a',
    bodyBottom: '#1c1d22',
    edge: '#6a6d78',
    shine: 'rgba(255,255,255,.07)',
    well: '#111216',
    wellEdge: '#3b3e47',
    key: '#1a1b20',
    keyEdge: '#555966',
    glyph: '#e8e8ee',
    dim: '#9c9ea8',
    on: '#73e2ad',
    onGlow: 'rgba(115,226,173,.35)',
    onGlyph: '#0f1512',
  }
  // Half outline of the body (right side, x relative to the centre). The
  // left side is its mirror, so every model has the same drawing rules.
  const shells = {
    xbox: { top: 92, sw: 168, bw: 232, gx: 226, gy: 368, tr: 48, cw: 96, cy: 320 },
    x360: { top: 94, sw: 176, bw: 240, gx: 236, gy: 372, tr: 52, cw: 100, cy: 314 },
    ps: { top: 90, sw: 192, bw: 240, gx: 234, gy: 376, tr: 44, cw: 122, cy: 304 },
    ps3: { top: 96, sw: 184, bw: 230, gx: 228, gy: 368, tr: 42, cw: 118, cy: 300 },
    switch: { top: 92, sw: 176, bw: 230, gx: 222, gy: 362, tr: 50, cw: 100, cy: 316 },
    logi: { top: 96, sw: 176, bw: 234, gx: 230, gy: 372, tr: 50, cw: 106, cy: 312 },
    gamesir: { top: 92, sw: 172, bw: 236, gx: 230, gy: 370, tr: 50, cw: 98, cy: 318 },
  }
  function shellPath(s) {
    const { top, sw, bw, gx, gy, tr, cw, cy } = s
    const segs = [
      [[0, top], [sw * 0.55, top - 3], [sw - 22, top - 4], [sw, top + 6]],
      [[sw, top + 6], [bw - 8, top + 18], [bw, top + 42], [bw, top + 74]],
      [[bw, top + 74], [bw, top + 128], [gx + tr, gy - 74], [gx + tr, gy - 8]],
      [[gx + tr, gy - 8], [gx + tr, gy + tr * 0.95], [gx - tr, gy + tr * 0.95], [gx - tr, gy - 14]],
      [[gx - tr, gy - 14], [gx - tr - 4, gy - 62], [cw + 42, cy], [cw, cy]],
      [[cw, cy], [cw * 0.5, cy + 3], [cw * 0.2, cy + 3], [0, cy + 3]],
    ]
    const pt = ([x, y], m) => (C + m * x).toFixed(1) + ' ' + y.toFixed(1)
    let d = 'M' + pt(segs[0][0], 1)
    for (const [, a, b, e] of segs) d += 'C' + pt(a, 1) + ' ' + pt(b, 1) + ' ' + pt(e, 1)
    for (const [s0, a, b] of [...segs].reverse()) d += 'C' + pt(b, -1) + ' ' + pt(a, -1) + ' ' + pt(s0, -1)
    return new Path2D(d + 'Z')
  }
  const cache = new Map()
  const body = (id) => {
    if (!cache.has(id)) {
      if (id === 'snes') {
        const p = new Path2D()
        p.roundRect(C - 262, 124, 524, 220, 110)
        cache.set(id, p)
      } else cache.set(id, shellPath(shells[id]))
    }
    return cache.get(id)
  }
  // Positions in the 640×420 frame.
  const asym = {
    sticks: [[196, 190], [384, 272]],
    dpad: [256, 272],
    face: [446, 190, 38],
    mid: [[280, 182], [360, 182]],
    guide: [320, 136],
  }
  const sym = {
    sticks: [[252, 290], [388, 290]],
    dpad: [180, 196],
    face: [460, 196, 38],
    mid: [[248, 150], [392, 150]],
    guide: [320, 250],
  }
  const models = {
    classic: { shell: 'xbox', ...asym },
    series: { shell: 'xbox', ...asym, share: [320, 214] },
    one: { shell: 'xbox', ...asym },
    x360: { shell: 'x360', ...asym, guide: [320, 190], mid: [[262, 190], [378, 190]] },
    g7: { shell: 'gamesir', ...asym, share: [320, 214], extra: [[288, 136], [352, 136]] },
    tegenaria: { shell: 'gamesir', ...asym },
    ps5: { shell: 'ps', ...sym, touch: [234, 116, 172, 82], mid: [[218, 136], [422, 136]] },
    sym: { shell: 'ps', ...sym, touch: [238, 120, 164, 74], mid: [[220, 138], [420, 138]] },
    ps3: { shell: 'ps3', ...sym, mid: [[282, 196], [358, 196]], pill: true },
    switch: { shell: 'switch', ...asym, mid: [[262, 140], [378, 140]], guide: null, home: [354, 176], capture: [286, 176] },
    f710: { shell: 'logi', ...sym, sticks: [[254, 286], [386, 286]], mid: [[282, 178], [358, 178]], guide: [320, 220] },
    snes: { shell: 'snes', dpad: [184, 234], face: [456, 234, 40], mid: [[294, 262], [346, 262]], pill: true, flat: true },
  }
  let ctx
  function circle(x, y, r) {
    ctx.beginPath()
    ctx.arc(x, y, r, 0, Math.PI * 2)
  }
  // Text never leaves its button: the font shrinks until it fits.
  function label(text, x, y, maxW, size, color) {
    let px = size
    ctx.font = '600 ' + px + 'px "Segoe UI",system-ui,sans-serif'
    while (px > 7 && ctx.measureText(text).width > maxW) {
      px -= 1
      ctx.font = '600 ' + px + 'px "Segoe UI",system-ui,sans-serif'
    }
    ctx.fillStyle = color
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(text, x, y + px * 0.05)
  }
  function key(x, y, r, pressed) {
    if (pressed) {
      circle(x, y, r + 5)
      ctx.fillStyle = ink.onGlow
      ctx.fill()
    }
    circle(x, y, r)
    ctx.fillStyle = pressed ? ink.on : ink.key
    ctx.fill()
    ctx.lineWidth = 2
    ctx.strokeStyle = pressed ? ink.on : ink.keyEdge
    ctx.stroke()
  }
  // PlayStation symbols drawn as shapes, so no font is needed.
  function psGlyph(i, x, y, r, color) {
    ctx.strokeStyle = color
    ctx.lineWidth = Math.max(2, r * 0.16)
    ctx.lineCap = 'round'
    ctx.lineJoin = 'round'
    const s = r * 0.46
    ctx.beginPath()
    if (i === 0) {
      ctx.moveTo(x - s, y - s)
      ctx.lineTo(x + s, y + s)
      ctx.moveTo(x + s, y - s)
      ctx.lineTo(x - s, y + s)
    } else if (i === 1) ctx.arc(x, y, s, 0, Math.PI * 2)
    else if (i === 2) ctx.rect(x - s * 0.9, y - s * 0.9, s * 1.8, s * 1.8)
    else {
      ctx.moveTo(x, y - s)
      ctx.lineTo(x + s * 1.05, y + s * 0.75)
      ctx.lineTo(x - s * 1.05, y + s * 0.75)
      ctx.closePath()
    }
    ctx.stroke()
  }
  function face(m, layout, names, on) {
    const [fx, fy, d] = m.face
    const r = m.flat ? 21 : 18
    // Positions follow the standard mapping (bottom, right, left, top);
    // the label set already names them per family (A/B/X/Y, ✕○□△, B/A/Y/X).
    const spots = m.flat
      ? [[fx, fy + d * 0.9], [fx + d * 1.05, fy], [fx - d * 1.05, fy], [fx, fy - d * 0.9]]
      : [[fx, fy + d], [fx + d, fy], [fx - d, fy], [fx, fy - d]]
    spots.forEach(([x, y], i) => {
      key(x, y, r, on(i))
      const color = on(i) ? ink.onGlyph : ink.glyph
      if (layout === 'ps') psGlyph(i, x, y, r, color)
      else label(names[i], x, y, r * 1.35, 17, color)
    })
  }
  function stick(x, y, ax, ay, pressed, name) {
    circle(x, y, 38)
    ctx.fillStyle = ink.well
    ctx.fill()
    ctx.lineWidth = 2
    ctx.strokeStyle = ink.wellEdge
    ctx.stroke()
    const cx = x + ax * 13,
      cy = y + ay * 13
    if (pressed) {
      circle(cx, cy, 32)
      ctx.fillStyle = ink.onGlow
      ctx.fill()
    }
    const g = ctx.createRadialGradient(cx - 8, cy - 10, 4, cx, cy, 28)
    g.addColorStop(0, pressed ? onHi : '#575a64')
    g.addColorStop(1, pressed ? ink.on : '#2b2d34')
    circle(cx, cy, 27)
    ctx.fillStyle = g
    ctx.fill()
    ctx.lineWidth = 2
    ctx.strokeStyle = pressed ? ink.on : '#6b6f7a'
    ctx.stroke()
    circle(cx, cy, 17)
    ctx.strokeStyle = pressed ? 'rgba(15,21,18,.35)' : 'rgba(255,255,255,.08)'
    ctx.stroke()
    label(name, cx, cy, 24, 11, pressed ? ink.onGlyph : ink.dim)
  }
  function dpad(x, y, on, size = 26) {
    const a = size,
      t = size * 0.92
    const p = new Path2D()
    p.roundRect(x - t / 2, y - a - t / 2, t, 2 * a + t, 6)
    p.roundRect(x - a - t / 2, y - t / 2, 2 * a + t, t, 6)
    ctx.fillStyle = ink.key
    ctx.fill(p, 'nonzero')
    ctx.lineWidth = 2
    ctx.strokeStyle = ink.keyEdge
    ctx.stroke(p)
    ctx.fillStyle = ink.key
    ctx.fillRect(x - t / 2 + 1.5, y - t / 2 + 1.5, t - 3, t - 3)
    const arms = [[0, -1], [0, 1], [-1, 0], [1, 0]]
    arms.forEach(([dx, dy], i) => {
      const cx = x + dx * a * 0.95,
        cy = y + dy * a * 0.95
      if (on(12 + i)) {
        const r = new Path2D()
        r.roundRect(cx - t / 2 + 3, cy - t / 2 + 3, t - 6, t - 6, 4)
        ctx.fillStyle = ink.on
        ctx.fill(r)
      }
      // A small arrow on every arm.
      ctx.beginPath()
      const s = t * 0.18
      ctx.moveTo(cx + dx * s * 1.2, cy + dy * s * 1.2)
      ctx.lineTo(cx - dx * s * 0.6 + dy * s, cy - dy * s * 0.6 + dx * s)
      ctx.lineTo(cx - dx * s * 0.6 - dy * s, cy - dy * s * 0.6 - dx * s)
      ctx.closePath()
      ctx.fillStyle = on(12 + i) ? ink.onGlyph : ink.dim
      ctx.fill()
    })
  }
  function small(x, y, pressed, glyph, pill) {
    const p = new Path2D()
    if (pill) p.roundRect(x - 17, y - 8, 34, 16, 8)
    else p.arc(x, y, 12, 0, Math.PI * 2)
    if (pressed) {
      ctx.fillStyle = ink.onGlow
      ctx.fill(p)
    }
    ctx.fillStyle = pressed ? ink.on : ink.key
    ctx.fill(p)
    ctx.lineWidth = 2
    ctx.strokeStyle = pressed ? ink.on : ink.keyEdge
    ctx.stroke(p)
    if (glyph) label(glyph, x, y, pill ? 26 : 16, 13, pressed ? ink.onGlyph : ink.glyph)
  }
  // Bumpers and triggers sit on the body's top edge; triggers fill with
  // their analog value.
  function shoulders(m, names, amount, on) {
    const s = shells[m.shell] || { top: 124, sw: 200 }
    const top = m.flat ? 124 : s.top
    for (const side of [0, 1]) {
      const dir = side ? 1 : -1
      const bx = C + dir * (m.flat ? 170 : s.sw - 14)
      if (!m.flat) {
        // trigger
        const tx = bx + dir * 6,
          ty = top - 78
        const tw = 66,
          th = 44
        const t = new Path2D()
        t.roundRect(tx - tw / 2, ty, tw, th, [16, 16, 8, 8])
        ctx.fillStyle = ink.key
        ctx.fill(t)
        const v = Math.max(0, Math.min(1, amount(6 + side)))
        if (v > 0.02) {
          ctx.save()
          ctx.clip(t)
          ctx.fillStyle = ink.on
          ctx.fillRect(tx - tw / 2, ty + th * (1 - v), tw, th * v)
          ctx.restore()
        }
        ctx.lineWidth = 2
        ctx.strokeStyle = v > 0.1 ? ink.on : ink.keyEdge
        ctx.stroke(t)
        label(names[6 + side], tx, ty + th * 0.45, tw - 16, 15, v > 0.5 ? ink.onGlyph : ink.glyph)
      }
      // bumper
      const bw = m.flat ? 120 : 108,
        bh = 24,
        by = top - 26
      const b = new Path2D()
      b.roundRect(bx - bw / 2, by, bw, bh, 11)
      const pressed = on(4 + side)
      if (pressed) {
        ctx.save()
        ctx.shadowColor = ink.onGlow
        ctx.shadowBlur = 14
      }
      ctx.fillStyle = pressed ? ink.on : ink.key
      ctx.fill(b)
      if (pressed) ctx.restore()
      ctx.lineWidth = 2
      ctx.strokeStyle = pressed ? ink.on : ink.keyEdge
      ctx.stroke(b)
      label(names[4 + side], bx, by + bh / 2, bw - 20, 13, pressed ? ink.onGlyph : ink.glyph)
    }
  }
  // 9.3.2: pressed parts follow the panel's accent colour
  let accentKey = '',
    onHi = '#9af4c0'
  function followAccent() {
    const root = document.documentElement
    const key = (root.dataset.accent || '') + (root.dataset.theme || '')
    if (key === accentKey) return
    accentKey = key
    const hex = getComputedStyle(root).getPropertyValue('--accent').trim()
    if (!/^#[0-9a-f]{6}$/i.test(hex)) return
    const n = parseInt(hex.slice(1), 16)
    const r = n >> 16, g = (n >> 8) & 255, b = n & 255
    const dark = (v) => Math.round(v * 0.84).toString(16).padStart(2, '0')
    onHi = hex
    ink.on = '#' + dark(r) + dark(g) + dark(b)
    ink.onGlow = `rgba(${r},${g},${b},.35)`
  }
  function draw(context, canvas, id, layout, names, axes, amount) {
    followAccent()
    ctx = context
    const m = models[id] || models.classic
    const on = (i) => amount(i) > 0.1
    ctx.resetTransform()
    ctx.clearRect(0, 0, canvas.width, canvas.height)
    const zoom = Math.min(canvas.width / W, canvas.height / H) * 0.96
    ctx.translate((canvas.width - W * zoom) / 2, (canvas.height - H * zoom) / 2)
    ctx.scale(zoom, zoom)
    shoulders(m, names, amount, on)
    const shape = body(m.shell)
    // soft shadow under the body
    ctx.save()
    ctx.shadowColor = 'rgba(0,0,0,.55)'
    ctx.shadowBlur = 30
    ctx.shadowOffsetY = 12
    const g = ctx.createLinearGradient(0, 80, 0, 400)
    g.addColorStop(0, ink.bodyTop)
    g.addColorStop(1, ink.bodyBottom)
    ctx.fillStyle = g
    ctx.fill(shape)
    ctx.restore()
    ctx.lineWidth = 2.5
    ctx.strokeStyle = ink.edge
    ctx.stroke(shape)
    // a thin highlight along the top
    ctx.save()
    ctx.clip(shape)
    ctx.lineWidth = 10
    ctx.strokeStyle = ink.shine
    ctx.translate(0, 6)
    ctx.stroke(shape)
    ctx.restore()
    if (m.touch) {
      const [x, y, w, h] = m.touch
      const p = new Path2D()
      p.roundRect(x, y, w, h, 14)
      ctx.fillStyle = ink.well
      ctx.fill(p)
      ctx.lineWidth = 2
      ctx.strokeStyle = ink.wellEdge
      ctx.stroke(p)
    }
    const midGlyph = layout === 'ps' ? ['', ''] : layout === 'nintendo' ? ['−', '+'] : ['⧉', '≡']
    m.mid.forEach(([x, y], i) => small(x, y, on(8 + i), m.pill ? '' : midGlyph[i], m.pill))
    if (m.extra) m.extra.forEach(([x, y]) => small(x, y, false, '', false))
    if (m.share) small(m.share[0], m.share[1], false, '', true)
    if (m.capture) {
      const p = new Path2D()
      p.roundRect(m.capture[0] - 10, m.capture[1] - 10, 20, 20, 5)
      ctx.fillStyle = ink.key
      ctx.fill(p)
      ctx.lineWidth = 2
      ctx.strokeStyle = ink.keyEdge
      ctx.stroke(p)
    }
    if (m.home) small(m.home[0], m.home[1], false, '⌂', false)
    if (m.guide) {
      const [x, y] = m.guide
      circle(x, y, 19)
      ctx.fillStyle = ink.well
      ctx.fill()
      ctx.lineWidth = 2
      ctx.strokeStyle = ink.edge
      ctx.stroke()
      circle(x, y, 9)
      ctx.strokeStyle = ink.dim
      ctx.lineWidth = 2
      ctx.stroke()
    }
    if (m.sticks)
      m.sticks.forEach(([x, y], i) => stick(x, y, axes[i * 2] || 0, axes[i * 2 + 1] || 0, on(10 + i), names[10 + i]))
    dpad(m.dpad[0], m.dpad[1], on, m.flat ? 30 : 26)
    face(m, layout, names, on)
  }
  return { draw }
})()
