// SPDX-License-Identifier: GPL-3.0-only
// 10.6: pictures for the gamepad check on the Qt screen.
//
// Source: Gamepad Asset Pack by AL2009man (MIT, Controller Asset Pack/…/Theme SVG)
// and the ControllerCons font by Kieran McClung (SIL OFL 1.1) for the model icons.
// Every button of an overlay is its own Inkscape layer; Chromium cuts them out:
//   base.png        the controller without the two stick caps
//   <part>.png      a white silhouette of one button (Qt tints it with the accent)
//   ls/rs-cap.png   the stick caps in colour, moved by the axes
// and the positions go into together/Shell.qml between the [pad-art] marks.
//
//   node studio/pads/build_pads.js <Gamepad Asset Pack dir> <controllercons font dir>
'use strict'
const fs = require('fs')
const path = require('path')
const { chromium } = require('playwright')

const [packDir, fontDir] = process.argv.slice(2)
if (!packDir || !fontDir) throw new Error('usage: build_pads.js <pack dir> <font dir>')
const repo = path.resolve(__dirname, '../..')
const out = path.join(repo, 'studio/qml/Together/art/pads')
const qml = path.join(repo, 'studio/qml/Veyra/together/Shell.qml')
const W = 960 // base width in px; the screen shows it at 420…640

const X = 'Controller Asset Pack/Xbox Wireless Controller Images/Default Theme/Theme SVG/'
// role: label, or [label, crop, hide]; crops: L/R halves, U/D/W/E arms of a one-piece D-pad
const dpad = l => ({ up: [l, 'U'], down: [l, 'D'], left: [l, 'W'], right: [l, 'E'] })
const dpad4 = p => ({ up: p + 'Up', down: p + 'Down', left: p + 'Left', right: p + 'Right' })
const models = {
  series: {
    name: 'Xbox Series', icon: 'cc-xbox-series-x', file: X + 'Xbox Series X Color/Xbox Series X Controller VSCView Black.svg',
    parts: { a: 'A Button', b: 'B Button', x: 'X Button', y: 'Y Button', lb: ['Bumpers', 'L', ['Pair Button']], rb: ['Bumpers', 'R', ['Pair Button']], lt: 'Left Trigger', rt: 'Right Trigger', view: 'View Button', menu: 'Menu Button', ...dpad('Main D-PAD') },
    caps: { ls: 'Left Stick', rs: 'Right Stick' },
  },
  one: {
    name: 'Xbox One', icon: 'cc-xbox-one', file: X + 'Xbox One Color/Xbox One Controller VSCView Black.svg',
    parts: { a: 'A Button', b: 'B Button', x: 'X Button', y: 'Y Button', lb: ['Xbox One Bumpers', 'L', ['Pair Button']], rb: ['Xbox One Bumpers', 'R', ['Pair Button']], lt: 'Left Trigger', rt: 'Right Triggers', view: 'View Button', menu: 'Menu Button', ...dpad('D-PAD') },
    caps: { ls: 'Left Stick', rs: 'Right Stick' },
  },
  x360: {
    name: 'Xbox 360', icon: 'cc-xbox-360', file: 'Controller Asset Pack/Xbox 360 Controller Images/Default Theme/Theme SVG/Xbox 360 VSCView - Black.svg',
    parts: { a: 'A Button', b: 'B Button', x: 'X Button', y: 'Y Button', lb: 'Left Bumper', rb: 'Right Bumper', lt: 'Left Trigger', rt: 'Right Trigger', view: 'Back Button', menu: 'Start Button', ...dpad('Regular D-PAD') },
    caps: { ls: 'Left Stick', rs: 'Right Stick' },
  },
  ps5: {
    name: 'DualSense', icon: 'cc-ps5', file: 'Controller Asset Pack/DualSense Controller Image/Default/Theme SVG/DualSense VSCView SVG Midnight Black.svg',
    parts: { a: 'Crosss', b: 'Circle', x: 'Square', y: 'Triangle ', lb: 'L1', rb: 'R1', lt: 'L2 Triggers', rt: 'R2 Trigger', view: 'Create Button', menu: 'Option Button', ...dpad4('D-PAD ') },
    caps: { ls: 'Left Stick', rs: 'Right Stick' },
  },
  ps4: {
    name: 'DualShock 4', icon: 'cc-ps4', file: 'Controller Asset Pack/DualShock 4 Controller Images/Default Theme/Theme SVG/DS4 V2 VSC SVG.svg',
    parts: { a: 'Cross', b: 'Circle', x: 'Square', y: 'Triangle', lb: 'L1', rb: 'R1', lt: 'Left Trigger', rt: 'Right Trigger', view: 'Share Button', menu: 'Option Button', ...dpad4('D-PAD ') },
    caps: { ls: 'Left Stick', rs: 'Right Stick' },
  },
  switch: {
    // Gamepad API order is by position: south is B on a Nintendo pad, east is A.
    name: 'Switch Pro', icon: 'cc-switch-pro', file: 'Controller Asset Pack/Nintendo Switch Controller Images/Switch Pro Controller/Default Theme/Theme SVG/Switch Pro Controller VSCView.svg',
    parts: { a: 'B Button', b: 'A Button', x: 'Y Button', y: 'X Button', lb: ['Bumpers', 'L'], rb: ['Bumpers', 'R'], lt: ['Digital Triggers', 'L'], rt: ['Digital Triggers', 'R'], view: 'Minus', menu: 'Plus', ...dpad('D-PAD') },
    caps: { ls: 'Left Joystick', rs: 'Right Joystick' },
  },
}

// Runs in the page: the element with this Inkscape label (groups first).
const PAGE = `
window.find = label => {
  const all = [...document.querySelectorAll('svg *')].filter(e => e.getAttribute('inkscape:label') === label)
  return all.find(e => e.tagName === 'g') || all[0]
}
window.box = e => {
  const s = document.querySelector('svg').getBoundingClientRect(), r = e.getBoundingClientRect()
  return { x: r.left - s.left, y: r.top - s.top, w: r.width, h: r.height }
}
window.only = (e, white) => {
  document.querySelector('svg').classList.add('only')
  e.classList.add('vis')
  if (white) for (const n of e.querySelectorAll('path,rect,circle,ellipse,polygon,polyline,line,text,tspan,use')) {
    const cs = getComputedStyle(n)
    if (cs.fill !== 'none') n.style.fill = '#fff'
    if (cs.stroke !== 'none') n.style.stroke = '#fff'
  }
}`

async function main() {
  fs.mkdirSync(out, { recursive: true })
  const browser = await chromium.launch()
  const page = await browser.newPage({ deviceScaleFactor: 1, viewport: { width: W + 40, height: 900 } })
  const art = {}
  for (const [id, m] of Object.entries(models)) {
    let svg = fs.readFileSync(path.join(packDir, m.file), 'utf8').replace(/^<\?xml[^>]*>/, '')
    const vb = /viewBox="([^"]+)"/.exec(svg)[1].trim().split(/[\s,]+/).map(Number)
    const H = Math.round(W * vb[3] / vb[2])
    svg = svg.replace(/<svg\b([^>]*?)\swidth="[^"]*"/, '<svg$1').replace(/<svg\b([^>]*?)\sheight="[^"]*"/, '<svg$1')
      .replace(/<svg\b/, `<svg width="${W}" height="${H}"`)
    const load = async () => {
      await page.setViewportSize({ width: W + 40, height: H + 40 })
      await page.setContent(`<!doctype html><html><head><style>html,body{margin:0;background:transparent}svg{display:block}
svg.only *{visibility:hidden}svg.only .vis,svg.only .vis *{visibility:visible}</style></head><body>${svg}</body></html>`)
      await page.addScriptTag({ content: PAGE })
    }
    const dir = path.join(out, id)
    fs.rmSync(dir, { recursive: true, force: true })
    fs.mkdirSync(dir)
    const shot = (file, c) => page.screenshot({ path: path.join(dir, file), omitBackground: true, clip: c })
    const clip = (b, pad = 2) => {
      const x = Math.max(0, Math.floor(b.x - pad)), y = Math.max(0, Math.floor(b.y - pad))
      return { x, y, width: Math.min(W, Math.ceil(b.x + b.w + pad)) - x, height: Math.min(H, Math.ceil(b.y + b.h + pad)) - y }
    }
    // base: without the stick caps
    await load()
    await page.evaluate(labels => labels.forEach(l => { const e = find(l); if (!e) throw new Error('no ' + l); e.style.display = 'none' }), Object.values(m.caps))
    await shot('base.png', { x: 0, y: 0, width: W, height: H })
    const entry = { name: m.name, icon: m.icon, w: W, h: H, parts: {}, caps: {} }
    for (const [role, spec] of Object.entries(m.parts)) {
      const [label, crop, hide] = Array.isArray(spec) ? spec : [spec]
      await load()
      const b = await page.evaluate(([label, hide]) => {
        const e = find(label)
        if (!e) return null
        for (const h of hide || []) { const x = find(h); if (x) x.style.display = 'none' }
        only(e, true)
        return box(e)
      }, [label, hide])
      if (!b) throw new Error(`${id}: no layer "${label}" for ${role}`)
      let c = clip(b)
      const arm = 0.4
      if (crop === 'L') c.width = Math.round(c.width / 2) - 1
      if (crop === 'R') { const half = Math.round(c.width / 2) + 1; c.x += half; c.width -= half }
      if (crop === 'U') c.height = Math.round(c.height * arm)
      if (crop === 'D') { const k = Math.round(c.height * arm); c.y += c.height - k; c.height = k }
      if (crop === 'W') c.width = Math.round(c.width * arm)
      if (crop === 'E') { const k = Math.round(c.width * arm); c.x += c.width - k; c.width = k }
      await shot(role + '.png', c)
      entry.parts[role] = [c.x, c.y, c.width, c.height]
    }
    for (const [role, label] of Object.entries(m.caps)) {
      for (const white of [false, true]) {
        await load()
        const b = await page.evaluate(([label, white]) => { const e = find(label); only(e, white); return box(e) }, [label, white])
        const c = clip(b)
        await shot(role + (white ? '.png' : '-cap.png'), c)
        entry.caps[role] = [c.x, c.y, c.width, c.height]
      }
    }
    art[id] = entry
    console.log(id, W + 'x' + H, Object.keys(entry.parts).length, 'parts')
  }
  // ControllerCons: one white silhouette per model for the picker
  const css = fs.readFileSync(path.join(fontDir, 'cc.css'), 'utf8')
  const font = fs.readFileSync(path.join(fontDir, 'solid.woff2')).toString('base64')
  await page.setViewportSize({ width: 200, height: 200 })
  for (const [id, m] of Object.entries(models)) {
    const code = new RegExp('\\.' + m.icon + ':before\\{content:"\\\\([0-9a-f]+)"').exec(css)
    if (!code) throw new Error('no icon ' + m.icon)
    await page.setContent(`<!doctype html><html><head><style>@font-face{font-family:cc;src:url(data:font/woff2;base64,${font}) format("woff2")}
html,body{margin:0;background:transparent}i{font:96px/1 cc;color:#fff;display:inline-block;padding:4px}</style></head><body><i>&#x${code[1]};</i></body></html>`)
    await page.evaluate(c => document.fonts.load('96px cc', String.fromCodePoint(c)), parseInt(code[1], 16))
    await page.locator('i').screenshot({ path: path.join(out, id, 'icon.png'), omitBackground: true })
    const bb = await page.locator('i').boundingBox()
    art[id].iconRatio = Math.round(bb.width / bb.height * 1000) / 1000
  }
  await browser.close()
  // positions into TogetherHome.qml
  const text = fs.readFileSync(qml, 'utf8')
  const a = text.indexOf('    // [pad-art]'), z = text.indexOf('    // [/pad-art]')
  if (a < 0 || z < 0) throw new Error('no [pad-art] marks in TogetherHome.qml')
  const line = '    readonly property var padArt: (' + JSON.stringify(art) + ')\n'
  fs.writeFileSync(qml, text.slice(0, text.indexOf('\n', a) + 1) + line + text.slice(z))
}
main().catch(e => { console.error(e); process.exit(1) })
