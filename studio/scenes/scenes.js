// Drawn places for a friend whose games have left no frame yet. All of it is
// ours: a few numbers and a random generator that always starts the same.
// The words of the home page lie on the left and along the bottom, so what is
// worth looking at stands on the right, above the middle.
function rnd(s) { return () => { s = s * 16807 % 2147483647; return s / 2147483647 } }

function tools(g, w, h) {
  const t = {
    line(x0, y0, x1, y1, stops) { const l = g.createLinearGradient(x0, y0, x1, y1); for (const [a, c] of stops) l.addColorStop(a, c); return l },
    down(y0, y1, stops) { return t.line(0, y0, 0, y1, stops) },
    glow(x, y, r, rgb, a) {
      const l = g.createRadialGradient(x, y, 0, x, y, r)
      for (let i = 0; i <= 10; i++) { const k = i / 10; l.addColorStop(k, `rgba(${rgb},${a * Math.pow(1 - k, 2.2)})`) }
      g.fillStyle = l; g.fillRect(x - r, y - r, 2 * r, 2 * r)
    },
    ridge(seed, rough, n = 1400) {
      const r = rnd(seed); let p = [r() * .6, r() * .6], d = 1
      while (p.length < n) { const q = []; for (let i = 0; i < p.length - 1; i++) q.push(p[i], (p[i] + p[i + 1]) / 2 + (r() - .5) * d); q.push(p[p.length - 1]); p = q; d *= rough }
      return x => { const f = Math.min(p.length - 1.001, Math.max(0, x * (p.length - 1))), i = f | 0; return p[i] + (p[i + 1] - p[i]) * (f - i) }
    },
    // a range of hills down to the bottom; at(x) is its edge
    hill(seed, y, amp, rough, fill, shape = () => 1) {
      const f = t.ridge(seed, rough), at = x => y - f(x / w) * amp * shape(x / w)
      g.beginPath(); g.moveTo(0, h)
      for (let x = 0; x <= w; x += 2) g.lineTo(x, at(x))
      g.lineTo(w, h); g.closePath(); g.fillStyle = fill; g.fill()
      return at
    },
    pine(x, y, s, col, r) {
      g.fillStyle = col; g.fillRect(x - s * .018, y - s * .16, s * .036, s * .2)
      const n = 9
      for (let i = 0; i < n; i++) {
        const k = i / n, half = s * (.215 * (1 - k * .9)) * (.9 + r() * .2), yy = y - s * .1 - k * s * .86, lean = (r() - .5) * s * .02
        g.beginPath(); g.moveTo(x + lean * .3, yy - s * .17)
        g.quadraticCurveTo(x + half * .28, yy - s * .05, x + half, yy + s * .025 + lean)
        g.quadraticCurveTo(x + half * .5, yy + s * .005, x + half * .35, yy + s * .03)
        g.quadraticCurveTo(x, yy + s * .015, x - half * .35, yy + s * .03)
        g.quadraticCurveTo(x - half * .5, yy + s * .005, x - half, yy + s * .025 - lean)
        g.quadraticCurveTo(x - half * .28, yy - s * .05, x + lean * .3, yy - s * .17); g.fill()
      }
    },
    // long thin clouds, thicker in the middle
    streaks(seed, n, x0, x1, y0, y1, rgb, a) {
      const r = rnd(seed)
      for (let i = 0; i < n; i++) {
        const x = w * (x0 + (x1 - x0) * r()), y = h * (y0 + (y1 - y0) * r()), rx = w * (.05 + r() * .16), ry = h * (.003 + r() * .009)
        const l = g.createRadialGradient(0, 0, 0, 0, 0, 1); l.addColorStop(0, `rgba(${rgb},${a * (.5 + r() * .5)})`); l.addColorStop(.6, `rgba(${rgb},${a * .3})`); l.addColorStop(1, `rgba(${rgb},0)`)
        g.save(); g.translate(x, y); g.scale(rx, ry); g.fillStyle = l; g.beginPath(); g.arc(0, 0, 1, 0, 7); g.fill(); g.restore()
      }
    },
    // a heap of cloud with light from one side
    cloud(seed, x, y, s, lit, shade) {
      const r = rnd(seed), balls = []
      for (let i = 0; i < 22; i++) { const u = r() * 2 - 1, k = 1 - u * u; balls.push([x + u * s * 1.5, y - r() * k * s * .62, s * (.13 + k * .26 * (.6 + r() * .5))]) }
      g.save(); g.beginPath(); g.rect(x - s * 3, y - s * 3, s * 6, s * 3); g.clip()
      for (const [a, b, c] of balls) { g.fillStyle = shade; g.beginPath(); g.arc(a, b, c, 0, 7); g.fill() }
      for (const [a, b, c] of balls) { const l = g.createRadialGradient(a + c * .3, b - c * .4, 0, a, b, c); l.addColorStop(0, lit); l.addColorStop(1, lit.replace(/[\d.]+\)$/, '0)')); g.fillStyle = l; g.beginPath(); g.arc(a, b, c, 0, 7); g.fill() }
      g.restore()
    },
    stars(seed, n, y1) {
      const r = rnd(seed)
      for (let i = 0; i < n; i++) { const m = Math.pow(r(), 6); g.fillStyle = `rgba(${220 + r() * 35 | 0},${225 + r() * 20 | 0},255,${.25 + .7 * m})`; g.beginPath(); g.arc(r() * w, r() * h * y1, .7 + 1.5 * m, 0, 7); g.fill() }
    },
    glitter(seed, n, y0, y1, x, spread, rgb, a) {
      const r = rnd(seed)
      for (let i = 0; i < n; i++) {
        const k = Math.pow(r(), 1.3), y = h * (y0 + (y1 - y0) * k), u = (r() + r() + r()) / 1.5 - 1
        g.fillStyle = `rgba(${rgb},${a * (1 - Math.abs(u)) * (1 - k * .55)})`
        const len = w * (.004 + r() * .022 * (.4 + k)); g.fillRect(w * (x + u * spread * (.35 + k)) - len / 2, y, len, 1 + 2.4 * k)
      }
    },
    poly(fill, ...p) { g.fillStyle = fill; g.beginPath(); p.forEach(([x, y], i) => i ? g.lineTo(x, y) : g.moveTo(x, y)); g.closePath(); g.fill() }
  }
  return t
}

const scenes = {
  // a lake at sunset, a traveller on the shore
  lake(g, w, h, t) {
    g.fillStyle = t.down(0, h * .64, [[0, '#1b2a50'], [.3, '#454f80'], [.56, '#a56d7e'], [.76, '#ee9f70'], [.92, '#ffd9a0'], [1, '#ffebc6']]); g.fillRect(0, 0, w, h)
    t.glow(w * .70, h * .45, h * .75, '255,214,150', .85)
    t.streaks(9, 34, .1, 1.15, .05, .36, '255,196,168', .30); t.streaks(4, 16, .3, 1.1, .28, .5, '255,226,180', .38)
    t.glow(w * .70, h * .45, h * .16, '255,232,178', .95); g.fillStyle = '#fff0cc'; g.beginPath(); g.arc(w * .70, h * .45, h * .042, 0, 7); g.fill()
    t.hill(31, h * .565, h * .33, .55, '#b98a96'); t.hill(77, h * .585, h * .27, .55, t.down(h * .4, h * .62, [[0, '#7c6488'], [1, '#a88093']])); t.hill(52, h * .615, h * .19, .54, t.down(h * .5, h * .63, [[0, '#4b4470'], [1, '#77608a']]))
    g.fillStyle = t.down(h * .62, h, [[0, '#eab185'], [.12, '#c08f8c'], [.4, '#6b5f86'], [.75, '#2f3560'], [1, '#141b3a']]); g.fillRect(0, h * .62, w, h * .38)
    const r = rnd(21)
    for (let i = 0; i < 60; i++) { g.fillStyle = `rgba(40,38,80,${.05 + r() * .07})`; g.fillRect(w * (r() * 1.1 - .1), h * (.63 + r() * .36), w * (.06 + r() * .2), 1.5 + r() * 2) }
    t.glitter(5, 900, .622, .97, .70, .17, '255,238,200', .75)
    for (let i = 0; i < 80; i++) t.pine(w * (r() * .43 - .02), h * (.635 + r() * .025), h * (.05 + r() * .055), i % 2 ? '#2e2b52' : '#37335c', r)
    g.fillStyle = '#2b2850'; g.beginPath(); g.moveTo(0, h * .628); g.quadraticCurveTo(w * .25, h * .622, w * .45, h * .65); g.quadraticCurveTo(w * .22, h * .685, 0, h * .69); g.fill()
    g.fillStyle = '#0d1128'; g.beginPath(); g.moveTo(w, h * .78); g.quadraticCurveTo(w * .88, h * .79, w * .78, h * .87); g.quadraticCurveTo(w * .7, h * .93, w * .58, h); g.lineTo(w, h); g.fill()
    for (let i = 0; i < 13; i++) t.pine(w * (.835 + i * .0165 + r() * .008), h * (.885 - r() * .03), h * (.24 + r() * .30), i % 3 ? '#0a0e23' : '#121833', r)
    // the traveller, with a staff and a bag, looks at the sun
    const X = w * .752, Y = h * .897, s = h * .105; g.fillStyle = '#080b1c'
    g.beginPath(); g.ellipse(X, Y - s * .93, s * .075, s * .09, 0, 0, 7); g.fill()
    g.beginPath(); g.moveTo(X - s * .09, Y - s * .84); g.quadraticCurveTo(X, Y - s * .89, X + s * .1, Y - s * .83); g.quadraticCurveTo(X + s * .17, Y - s * .5, X + s * .19, Y - s * .2); g.lineTo(X - s * .17, Y - s * .2); g.quadraticCurveTo(X - s * .15, Y - s * .55, X - s * .09, Y - s * .84); g.fill()
    g.beginPath(); g.ellipse(X + s * .12, Y - s * .62, s * .09, s * .15, .1, 0, 7); g.fill()
    g.fillRect(X - s * .09, Y - s * .25, s * .07, s * .27); g.fillRect(X + s * .03, Y - s * .25, s * .07, s * .27)
    g.save(); g.translate(X - s * .22, Y); g.rotate(-.05); g.fillRect(0, -s * 1.12, s * .025, s * 1.14); g.restore()
    g.strokeStyle = '#080b1c'; g.lineWidth = s * .05; g.beginPath(); g.moveTo(X - s * .08, Y - s * .74); g.lineTo(X - s * .24, Y - s * .62); g.stroke()
  },

  // the night road into a city
  road(g, w, h, t) {
    const H = h * .53, cx = w * .62
    g.fillStyle = t.down(0, H, [[0, '#080c26'], [.45, '#221d58'], [.8, '#6d2f7c'], [1, '#d8537f']]); g.fillRect(0, 0, w, h)
    t.stars(3, 260, .3); t.glow(cx, H, h * .85, '255,96,140', .62); t.glow(cx, H, h * .34, '255,190,150', .6)
    t.streaks(8, 18, .1, 1.1, .16, .4, '255,130,170', .16)
    const r = rnd(12)
    for (let k = 0; k < 3; k++) for (let i = 0; i < 46; i++) {
      const x = w * r() * 1.06 - w * .03, d = Math.min(1, Math.abs(x / w - .62) * 2.2), bw = w * (.014 + r() * .026), bh = h * (.05 + r() * r() * .32) * (1.25 - d * .6) * (1 - k * .16)
      g.fillStyle = t.down(H - bh, H, [[0, ['#43306e', '#2a2257', '#15153a'][k]], [1, ['#8b4078', '#4d2b63', '#241c46'][k]]]); g.fillRect(x, H - bh, bw, bh)
      if (r() > .7) g.fillRect(x + bw * .48, H - bh - h * .03, bw * .05, h * .03)
      if (k) for (let a = 1; a < bh / (h * .0135) - 1; a++) for (let b = 0; b < 5; b++) if (r() > .66) { g.globalAlpha = .35 + r() * .55; g.fillStyle = ['#ffd98a', '#9be5ff', '#ffb0cf', '#fff3d6'][r() * 4 | 0]; g.fillRect(x + bw * (.1 + b * .17), H - bh + a * h * .0135, bw * .09, h * .0055); g.globalAlpha = 1 }
    }
    g.fillStyle = t.down(H, h, [[0, '#4a2a5c'], [.12, '#231f48'], [.45, '#12132d'], [1, '#090a1a']]); g.fillRect(0, H, w, h - H)
    // the road, its lines and the wet shine
    const at = (u, k) => cx + (u * w * .92 - (cx - w * .5) * .9 * 1) * k, yy = k => H + (h - H) * k
    const band = (u0, u1, k0, k1, fill) => t.poly(fill, [cx + u0 * w * k0, yy(k0)], [cx + u1 * w * k0, yy(k0)], [cx + u1 * w * k1, yy(k1)], [cx + u0 * w * k1, yy(k1)])
    band(-.95, .72, .004, 1, t.down(H, h, [[0, '#6b3a68'], [.1, '#332a52'], [.5, '#1b1b38'], [1, '#101125']]))
    for (let i = 0; i < 240; i++) { const k = Math.pow(r(), 1.7), u = -.9 + r() * 1.6; g.fillStyle = `rgba(${r() > .5 ? '255,120,160' : '120,190,255'},${.05 * (1 - k)})`; g.fillRect(cx + u * w * k, yy(k), 2 + 30 * k * r(), h * .05 * (.3 + k)) }
    for (const [u, c] of [[-.93, '255,72,138'], [.70, '70,214,255']]) for (const [wd, a] of [[.05, .10], [.026, .22], [.008, 1]]) band(u - wd / 2, u + wd / 2, .006, 1, `rgba(${c},${a})`)
    for (let i = 0; i < 9; i++) { const k0 = Math.pow(i / 9 + .02, 2.3), k1 = Math.pow(i / 9 + .075, 2.3); band(-.127, -.113, k0, k1, 'rgba(255,255,255,.75)') }
    // lamps along the road
    for (let i = 7; i > 0; i--) { const k = Math.pow(i / 7.5, 2.1); for (const [u, d] of [[-1.03, 1], [.80, -1]]) { const x = cx + u * w * k, y = yy(k), s = h * .46 * k; if (x < -60 || x > w + 60) continue; g.strokeStyle = '#0b0c20'; g.lineWidth = 1 + 9 * k; g.beginPath(); g.moveTo(x, y); g.lineTo(x, y - s); g.quadraticCurveTo(x, y - s * 1.12, x + d * s * .2, y - s * 1.12); g.stroke(); t.glow(x + d * s * .22, y - s * 1.1, 14 + 130 * k, '255,214,160', .8); g.fillStyle = '#fff2d8'; g.fillRect(x + d * s * .22 - 2 - 11 * k, y - s * 1.115, 4 + 22 * k, 1 + 4 * k) } }
    // the car
    const X = cx + w * .085, Y = h * .80, s = h * .25
    g.fillStyle = 'rgba(0,0,0,.55)'; g.beginPath(); g.ellipse(X, Y + s * .03, s * .80, s * .08, 0, 0, 7); g.fill()
    t.glow(X - s * .5, Y + s * .1, s * .8, '255,50,80', .5); t.glow(X + s * .5, Y + s * .1, s * .8, '255,50,80', .5)
    g.fillStyle = '#07070f'; for (const k of [-1, 1]) { g.beginPath(); g.roundRect(X + k * s * .53 - s * .12, Y - s * .2, s * .24, s * .24, s * .05); g.fill() }
    g.fillStyle = t.down(Y - s * .6, Y, [[0, '#ffc24a'], [.35, '#f48a2e'], [.7, '#c4481f'], [1, '#5c1d18']])
    g.beginPath(); g.moveTo(X - s * .70, Y - s * .08); g.bezierCurveTo(X - s * .76, Y - s * .25, X - s * .70, Y - s * .36, X - s * .52, Y - s * .385); g.lineTo(X - s * .39, Y - s * .56); g.bezierCurveTo(X - s * .2, Y - s * .62, X + s * .2, Y - s * .62, X + s * .39, Y - s * .56); g.lineTo(X + s * .52, Y - s * .385); g.bezierCurveTo(X + s * .70, Y - s * .36, X + s * .76, Y - s * .25, X + s * .70, Y - s * .08); g.closePath(); g.fill()
    g.fillStyle = t.down(Y - s * .56, Y - s * .38, [[0, '#2a2350'], [1, '#7a3a6c']]); g.beginPath(); g.moveTo(X - s * .43, Y - s * .395); g.lineTo(X - s * .345, Y - s * .525); g.bezierCurveTo(X - s * .16, Y - s * .565, X + s * .16, Y - s * .565, X + s * .345, Y - s * .525); g.lineTo(X + s * .43, Y - s * .395); g.closePath(); g.fill()
    g.fillStyle = '#1c0d18'; g.beginPath(); g.roundRect(X - s * .66, Y - s * .155, s * 1.32, s * .12, s * .03); g.fill()
    g.fillStyle = 'rgba(255,220,160,.55)'; g.fillRect(X - s * .5, Y - s * .38, s, s * .012)
    g.fillStyle = '#16121f'; g.beginPath(); g.roundRect(X - s * .62, Y - s * .45, s * 1.24, s * .035, s * .015); g.fill(); g.fillRect(X - s * .46, Y - s * .43, s * .03, s * .06); g.fillRect(X + s * .43, Y - s * .43, s * .03, s * .06)
    for (const k of [-1, 1]) { t.glow(X + k * s * .46, Y - s * .26, s * .34, '255,40,70', .75); g.fillStyle = '#ff3a55'; g.beginPath(); g.roundRect(X + k * s * .46 - s * .165, Y - s * .29, s * .33, s * .055, s * .027); g.fill(); g.fillStyle = '#ffd0d4'; g.beginPath(); g.roundRect(X + k * s * .46 - s * .12, Y - s * .272, s * .24, s * .018, s * .009); g.fill() }
    g.fillStyle = '#e9e4da'; g.fillRect(X - s * .12, Y - s * .27, s * .24, s * .06)
  },

  // a sailing ship on a green sea
  sea(g, w, h, t) {
    const H = h * .60
    g.fillStyle = t.down(0, H, [[0, '#0b3448'], [.4, '#1f6f7d'], [.75, '#8cc3ac'], [1, '#f7e7b8']]); g.fillRect(0, 0, w, h)
    t.glow(w * .82, H, h * .9, '255,240,190', .75)
    t.cloud(17, w * .30, h * .50, h * .16, 'rgba(255,246,222,.55)', 'rgba(150,196,186,.20)'); t.cloud(5, w * .96, h * .44, h * .24, 'rgba(255,250,232,.75)', 'rgba(170,205,190,.32)'); t.cloud(29, w * .52, h * .36, h * .13, 'rgba(255,246,222,.42)', 'rgba(120,180,176,.16)')
    t.streaks(6, 18, .2, 1.1, .08, .3, '220,245,230', .20)
    t.hill(8, H + 2, h * .13, .5, '#6fae9d', x => .3 + 1.6 * Math.exp(-Math.pow((x - .3) * 5, 2))); t.hill(14, H + 2, h * .06, .5, '#4d9488', x => 2 * Math.exp(-Math.pow((x - .36) * 7, 2)))
    g.fillStyle = t.down(H, h, [[0, '#a9d9bd'], [.07, '#57b3a6'], [.35, '#1c7a86'], [.7, '#0c4a5c'], [1, '#062b3c']]); g.fillRect(0, H, w, h - H)
    const r = rnd(44)
    for (let i = 0; i < 900; i++) { const k = Math.pow(r(), 1.6), x = w * r(), y = H + (h - H) * k, len = w * (.006 + .04 * k * r()); g.strokeStyle = r() > .45 ? `rgba(4,44,62,${.10 + .12 * r()})` : `rgba(236,255,240,${(.22 - .14 * k) * (.4 + r() * .6)})`; g.lineWidth = 1 + 3 * k; g.beginPath(); g.moveTo(x - len, y); g.quadraticCurveTo(x, y - 7 * k - 1, x + len, y); g.stroke() }
    t.glitter(3, 420, .603, .95, .82, .16, '255,250,222', .6)
    // the ship
    const X = w * .665, Y = h * .705, s = h * .30, hull = t.down(Y - s * .3, Y + s * .15, [[0, '#6b3d28'], [.5, '#4a281c'], [1, '#22130f']])
    g.fillStyle = 'rgba(5,40,54,.45)'; g.beginPath(); g.ellipse(X, Y + s * .15, s * .85, s * .06, 0, 0, 7); g.fill()
    const mast = [[-.40, 1.08, .86], [.07, 1.38, 1], [.46, 1.02, .8]]
    g.strokeStyle = 'rgba(40,24,18,.8)'; g.lineWidth = 1.6; for (const [m, k] of mast) { for (const d of [-.26, .26]) { g.beginPath(); g.moveTo(X + m * s, Y - k * s); g.lineTo(X + (m + d) * s, Y - s * .12); g.stroke() } }
    g.beginPath(); g.moveTo(X + .46 * s, Y - 1.0 * s); g.lineTo(X + 1.24 * s, Y - s * .40); g.stroke()
    g.fillStyle = '#3a2318'; for (const [m, k] of mast) g.fillRect(X + m * s - s * .013, Y - k * s, s * .026, k * s)
    g.save(); g.translate(X + s * .78, Y - s * .24); g.rotate(-.33); g.fillRect(0, 0, s * .52, s * .022); g.restore()
    for (const [m, k, z] of mast) for (const [a, b, u] of [[.05, .27, .15], [.29, .56, .205], [.58, .88, .26]]) {
      const l = X + (m - u * z) * s, q = X + (m + u * z) * s, y0 = Y - k * s + a * k * s, y1 = Y - k * s + b * k * s * .98
      g.fillStyle = t.line(l, 0, q + s * .08, 0, [[0, '#cfc3a4'], [.45, '#fff8e4'], [.8, '#fff3d6'], [1, '#d9c9a4']])
      g.beginPath(); g.moveTo(l, y0); g.lineTo(q, y0); g.quadraticCurveTo(q + s * .10 * z, (y0 + y1) / 2, q + s * .015, y1); g.quadraticCurveTo((l + q) / 2 + s * .03, y1 - s * .045, l - s * .015, y1); g.quadraticCurveTo(l + s * .075 * z, (y0 + y1) / 2, l, y0); g.fill()
      g.fillStyle = '#3a2318'; g.fillRect(l - s * .02, y0 - s * .012, q - l + s * .04, s * .014)
    }
    t.poly('#fff3d6', [X + s * .50, Y - s * .92], [X + s * 1.2, Y - s * .41], [X + s * .72, Y - s * .30])
    t.poly('#d8483c', [X + s * .07, Y - s * 1.46], [X - s * .13, Y - s * 1.425], [X + s * .07, Y - s * 1.385])
    g.fillStyle = hull; g.beginPath(); g.moveTo(X - s * .80, Y - s * .33); g.lineTo(X - s * .55, Y - s * .30); g.lineTo(X - s * .50, Y - s * .17); g.quadraticCurveTo(X + s * .1, Y - s * .08, X + s * .56, Y - s * .20); g.lineTo(X + s * .86, Y - s * .27); g.quadraticCurveTo(X + s * .76, Y + s * .07, X + s * .5, Y + s * .15); g.lineTo(X - s * .5, Y + s * .15); g.quadraticCurveTo(X - s * .74, Y + s * .08, X - s * .80, Y - s * .33); g.fill()
    g.strokeStyle = '#d9a552'; g.lineWidth = s * .012; g.beginPath(); g.moveTo(X - s * .77, Y - s * .16); g.quadraticCurveTo(X + s * .1, Y + s * .01, X + s * .80, Y - s * .13); g.stroke()
    g.fillStyle = '#ffd88a'; for (let i = 0; i < 3; i++) g.fillRect(X - s * (.72 - i * .07), Y - s * .255, s * .04, s * .05)
    g.fillStyle = '#170d0a'; for (let i = 0; i < 9; i++) g.fillRect(X - s * (.48 - i * .115), Y - s * (.055 - Math.abs(i - 4.5) * .004), s * .04, s * .036)
    for (let i = 0; i < 46; i++) { const u = r() * 2 - 1; g.fillStyle = `rgba(240,255,246,${.25 + r() * .5})`; g.beginPath(); g.ellipse(X + u * s * .85, Y + s * (.13 + r() * .035), s * (.02 + r() * .05), s * .008 + 1, 0, 0, 7); g.fill() }
    g.strokeStyle = '#17404c'; g.lineWidth = 3; for (const [x, y, z] of [[.50, .22, 14], [.545, .185, 10], [.47, .27, 9], [.88, .20, 11]]) { g.beginPath(); g.moveTo(w * x - z, h * y - z * .35); g.quadraticCurveTo(w * x - z * .4, h * y - z * .6, w * x, h * y); g.quadraticCurveTo(w * x + z * .4, h * y - z * .6, w * x + z, h * y - z * .35); g.stroke() }
  },

  // northern lights over a hut in the snow
  north(g, w, h, t) {
    g.fillStyle = t.down(0, h * .7, [[0, '#050a1f'], [.5, '#0d2340'], [1, '#2b5a6e']]); g.fillRect(0, 0, w, h)
    t.stars(19, 700, .6)
    for (const [seed, y, a, c0, c1] of [[4, .40, .15, '70,255,180', '110,120,255'], [11, .30, .11, '90,240,210', '190,90,240']]) {
      const f = t.ridge(seed, .42, 260), r = rnd(seed)
      for (let x = 0; x < w; x += 3) { const u = x / w, y1 = h * (y + .16 * Math.sin(u * 5 + seed) * .5 + f(u) * .10), len = h * (.20 + .16 * f((u * 3.1) % 1) + .03 * r()), k = a * (.35 + .65 * Math.exp(-Math.pow((u - .68) * 2.4, 2))) * (.75 + .25 * Math.sin(u * 160 + 9 * f(u))); g.fillStyle = t.down(y1 - len, y1, [[0, `rgba(${c1},0)`], [.45, `rgba(${c1},${k * .8})`], [.86, `rgba(${c0},${k * 2.6})`], [1, `rgba(${c0},0)`]]); g.fillRect(x, y1 - len, 7, len) }
    }
    const peak = x => .30 + 1.0 * Math.exp(-Math.pow((x - .84) * 4.6, 2)) + .42 * Math.exp(-Math.pow((x - .54) * 6, 2)) + .2 * Math.exp(-Math.pow((x - .2) * 6, 2))
    t.hill(63, h * .74, h * .46, .57, t.down(h * .3, h * .72, [[0, '#a9cfd8'], [.35, '#5d8ba2'], [1, '#2a4a63']]), peak)
    const r = rnd(7)
    t.hill(57, h * .75, h * .24, .55, t.down(h * .5, h * .75, [[0, '#6f9fb2'], [1, '#234259']]), x => .5 + .5 * Math.exp(-Math.pow((x - .68) * 5, 2)))
    t.hill(29, h * .76, h * .10, .5, '#1c3a50')
    for (let i = 0; i < 170; i++) t.pine(w * r() * 1.02, h * (.755 + r() * .02), h * (.05 + r() * .05), i % 2 ? '#10283b' : '#16324a', r)
    g.fillStyle = t.down(h * .74, h, [[0, '#7fb2bf'], [.3, '#44758c'], [1, '#16304a']]); g.beginPath(); g.moveTo(0, h * .80); g.bezierCurveTo(w * .25, h * .74, w * .45, h * .80, w * .62, h * .765); g.bezierCurveTo(w * .78, h * .735, w * .9, h * .775, w, h * .755); g.lineTo(w, h); g.lineTo(0, h); g.fill()
    for (let i = 0; i < 120; i++) { g.strokeStyle = `rgba(${r() > .5 ? '190,232,232' : '18,48,72'},.10)`; g.lineWidth = 2; const x = r() * w, y = h * (.80 + r() * .2), l = w * (.03 + r() * .1); g.beginPath(); g.moveTo(x, y); g.quadraticCurveTo(x + l / 2, y - 7, x + l, y + 2); g.stroke() }
    // the hut
    const X = w * .70, Y = h * .775, s = h * .085
    t.glow(X, Y - s * .1, s * 3.6, '255,190,110', .55)
    t.poly('#23170f', [X - s * .78, Y], [X - s * .78, Y - s * .62], [X + s * .78, Y - s * .62], [X + s * .78, Y]); for (let i = 1; i < 6; i++) { g.fillStyle = 'rgba(0,0,0,.35)'; g.fillRect(X - s * .78, Y - s * .1 * i, s * 1.56, 2) }
    t.poly('#d4edf0', [X - s * 1.0, Y - s * .56], [X - s * .62, Y - s * 1.2], [X + s * .62, Y - s * 1.2], [X + s * 1.0, Y - s * .56]); t.poly('#9cc6d2', [X - s * 1.0, Y - s * .56], [X - s * .96, Y - s * .64], [X + s * .96, Y - s * .64], [X + s * 1.0, Y - s * .56])
    g.fillStyle = '#2b1c14'; g.fillRect(X + s * .3, Y - s * 1.5, s * .17, s * .42); g.fillStyle = '#e6f6f6'; g.fillRect(X + s * .27, Y - s * 1.54, s * .23, s * .07)
    for (let i = 0; i < 9; i++) t.glow(X + s * (.4 + i * .10 + i * i * .012), Y - s * (1.65 + i * .23), s * (.14 + i * .05), '205,225,232', .20)
    g.fillStyle = '#ffcf7a'; for (const x of [-.52, .24]) g.fillRect(X + s * x, Y - s * .45, s * .27, s * .24); g.fillStyle = '#4a2c18'; for (const x of [-.52, .24]) { g.fillRect(X + s * (x + .125), Y - s * .45, s * .02, s * .24); g.fillRect(X + s * x, Y - s * .34, s * .27, s * .018) }
    g.fillStyle = '#5a3218'; g.fillRect(X - s * .13, Y - s * .46, s * .25, s * .46)
    g.fillStyle = 'rgba(255,200,120,.30)'; t.poly('rgba(255,204,130,.28)', [X + s * .22, Y + 2], [X + s * .54, Y + 2], [X + s * .9, Y + s * .5], [X + s * .1, Y + s * .5]); t.poly('rgba(255,204,130,.28)', [X - s * .54, Y + 2], [X - s * .24, Y + 2], [X - s * .1, Y + s * .5], [X - s * .9, Y + s * .5])
    for (let i = 0; i < 9; i++) { const x = w * (.80 + i * .026 + r() * .01), y = h * (.90 - r() * .05), z = h * (.22 + r() * .26); t.pine(x, y, z, i % 2 ? '#081626' : '#0c1f33', r) }
    g.fillStyle = t.down(h * .85, h, [[0, '#2f5a72'], [1, '#0e2238']]); g.beginPath(); g.moveTo(w, h * .855); g.quadraticCurveTo(w * .84, h * .87, w * .72, h * .95); g.lineTo(w * .60, h); g.lineTo(w, h); g.fill()
  },

  // dunes, a caravan and what is left of a tower
  sands(g, w, h, t) {
    g.fillStyle = t.down(0, h * .66, [[0, '#3f2b57'], [.35, '#a1506a'], [.68, '#f08a5a'], [1, '#ffd58c']]); g.fillRect(0, 0, w, h)
    t.glow(w * .655, h * .50, h * .9, '255,214,140', .6); g.fillStyle = '#ffdf9e'; g.beginPath(); g.arc(w * .655, h * .44, h * .115, 0, 7); g.fill(); t.glow(w * .655, h * .44, h * .3, '255,222,160', .5)
    t.streaks(23, 26, .1, 1.1, .08, .42, '255,190,150', .28)
    t.hill(41, h * .64, h * .12, .5, '#c9705c', x => .5 + 1.6 * Math.exp(-Math.pow((x - .22) * 4, 2)))
    // the tower of the old city
    const X = w * .845, Y = h * .66, s = h * .40, stone = t.line(X - s * .25, 0, X + s * .25, 0, [[0, '#d97f58'], [.4, '#8d4350'], [1, '#4c2544']])
    const r = rnd(33), wall = (x, y, ww, hh) => { g.fillStyle = stone; g.beginPath(); g.moveTo(x, y); g.lineTo(x, y - hh); const n = 8; for (let i = 0; i <= n; i++) { g.lineTo(x + ww * i / n, y - hh + (r() - .35) * hh * .12); g.lineTo(x + ww * (i + .6) / n, y - hh + (r() - .2) * hh * .12) } g.lineTo(x + ww, y); g.closePath(); g.fill() }
    wall(X - s * .62, Y, s * .36, s * .30); wall(X + s * .20, Y, s * .5, s * .40); wall(X - s * .16, Y, s * .34, s * 1.02); t.poly(stone, [X - s * .20, Y], [X - s * .16, Y - s * .5], [X + s * .18, Y - s * .5], [X + s * .23, Y])
    g.fillStyle = 'rgba(45,18,42,.75)'; for (const [x, y, a, b] of [[-.03, .80, .055, .11], [.07, .62, .05, .10], [-.09, .48, .05, .10], [.34, .27, .05, .09], [.50, .24, .05, .09], [-.5, .19, .05, .09]]) { g.beginPath(); g.moveTo(X + x * s, Y - y * s); g.lineTo(X + x * s, Y - y * s - b * s * .6); g.arc(X + (x + a / 2) * s, Y - y * s - b * s * .6, a * s / 2, Math.PI, 0); g.lineTo(X + (x + a) * s, Y - y * s); g.fill() }
    for (let i = 0; i < 130; i++) { const x = X + (r() * 1.3 - .6) * s, y = Y - r() * s * .34; g.fillStyle = `rgba(60,24,46,${.10 + r() * .14})`; g.fillRect(x, y, s * .05, 1.6) }
    // dunes: a lit side and a shaded one
    const dune = (p, lit, dark) => { g.fillStyle = lit; g.beginPath(); g.moveTo(...p[0]); for (let i = 1; i < p.length; i += 2) g.quadraticCurveTo(...p[i], ...p[i + 1]); g.lineTo(w, h); g.lineTo(0, h); g.fill(); if (dark) { g.fillStyle = dark[0]; g.beginPath(); g.moveTo(...dark[1]); for (let i = 2; i < dark.length; i += 2) g.quadraticCurveTo(...dark[i], ...dark[i + 1]); g.closePath(); g.fill() } }
    dune([[0, h * .66], [w * .2, h * .59], [w * .42, h * .655], [w * .66, h * .72], [w, h * .635]], t.down(h * .6, h * .8, [[0, '#f2a267'], [1, '#c96a50']]))
    dune([[0, h * .76], [w * .16, h * .74], [w * .34, h * .685], [w * .60, h * .78], [w, h * .70]], t.down(h * .68, h * .9, [[0, '#e88a56'], [1, '#9c4a4a']]), [t.down(h * .68, h, [[0, '#8f4350'], [1, '#4a2440']]), [w * .34, h * .685], [w * .325, h * .80], [w * .41, h * .88], [w * .49, h * .95], [w * .47, h * 1.02], [w * .2, h * 1.02], [0, h * 1.02], [0, h * .9], [0, h * .76], [w * .18, h * .75], [w * .34, h * .685]])
    // the caravan on the edge of the dune
    const edge = u => { const k = (u - .34) / .66, a = [.34, .685], b = [.60, .78], c = [1, .70]; let q = k; for (let i = 0; i < 6; i++) { const x = (1 - q) * (1 - q) * a[0] + 2 * q * (1 - q) * b[0] + q * q * c[0]; q -= (x - u) / Math.max(.1, 2 * (1 - q) * (b[0] - a[0]) + 2 * q * (c[0] - b[0])) } return (1 - q) * (1 - q) * a[1] + 2 * q * (1 - q) * b[1] + q * q * c[1] }
    for (let i = 0; i < 5; i++) {
      const u = .555 + i * .038, x = w * u, y = h * edge(u) + 2, z = h * .058; g.fillStyle = g.strokeStyle = '#3a1a36'; g.lineCap = 'round'
      g.beginPath(); g.ellipse(x, y - z * .62, z * .34, z * .17, 0, 0, 7); g.fill(); g.beginPath(); g.ellipse(x - z * .06, y - z * .80, z * .15, z * .14, 0, 0, 7); g.fill()
      g.lineWidth = z * .07; for (const [a, b] of [[-.24, -.28], [-.14, -.10], [.16, .10], [.25, .31]]) { g.beginPath(); g.moveTo(x + a * z, y - z * .55); g.lineTo(x + b * z, y); g.stroke() }
      g.lineWidth = z * .11; g.beginPath(); g.moveTo(x - z * .28, y - z * .60); g.quadraticCurveTo(x - z * .52, y - z * .55, x - z * .52, y - z * .92); g.stroke(); g.beginPath(); g.ellipse(x - z * .59, y - z * .95, z * .12, z * .06, .1, 0, 7); g.fill()
      if (i % 2 === 0) { g.beginPath(); g.ellipse(x - z * .02, y - z * 1.18, z * .07, z * .08, 0, 0, 7); g.fill(); t.poly('#3a1a36', [x - z * .11, y - z * .84], [x - z * .06, y - z * 1.10], [x + z * .06, y - z * 1.10], [x + z * .15, y - z * .84]) }
      g.fillStyle = 'rgba(70,24,50,.35)'; g.beginPath(); g.ellipse(x + z * .3, y + z * .07, z * .6, z * .05, .05, 0, 7); g.fill()
    }
    dune([[0, h * .93], [w * .3, h * .94], [w * .56, h * .84], [w * .80, h * .78], [w, h * .86]], t.down(h * .8, h, [[0, '#a34d4c'], [1, '#4c2443']]), [t.down(h * .84, h, [[0, '#5c2b47'], [1, '#2c1636']]), [w * .56, h * .84], [w * .56, h * .92], [w * .67, h * 1.02], [w * .3, h * 1.02], [0, h * 1.02], [0, h * .96], [0, h * .93], [w * .3, h * .94], [w * .56, h * .84]])
    for (let i = 0; i < 260; i++) { const x = w * r(), y = h * (.70 + r() * .3), l = w * (.01 + r() * .03); g.strokeStyle = `rgba(${r() > .5 ? '255,190,130' : '70,26,54'},.09)`; g.lineWidth = 1.5; g.beginPath(); g.moveTo(x, y); g.quadraticCurveTo(x + l / 2, y - 4, x + l, y); g.stroke() }
  }
}

function draw(c, name, w, h) { c.width = w; c.height = h; const g = c.getContext('2d'); scenes[name](g, w, h, tools(g, w, h)) }
