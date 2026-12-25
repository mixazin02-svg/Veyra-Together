// Draws the pictures of the package: node studio/scenes/draw.cjs <folder for PNG>
// then: VT_SCENES="<that folder> studio/qml/Veyra/together/scenes" go test -mod=mod -run TestBakeScenes .   (in studio/source)
const { chromium } = require('playwright'), fs = require('fs'), path = require('path')
;(async () => {
  const to = process.argv[2], only = process.argv.slice(3)
  if (!to) throw new Error('where to?')
  fs.mkdirSync(to, { recursive: true })
  const b = await chromium.launch(), p = await b.newPage()
  p.on('pageerror', e => { console.error(e.message); process.exitCode = 1 })
  await p.setContent('<canvas></canvas>')
  await p.addScriptTag({ path: path.join(__dirname, 'scenes.js') })
  for (const n of await p.evaluate(() => Object.keys(scenes))) {
    if (only.length && !only.includes(n)) continue
    const url = await p.evaluate(n => { const c = document.querySelector('canvas'); draw(c, n, 1920, 1080); return c.toDataURL('image/png') }, n)
    fs.writeFileSync(path.join(to, n + '.png'), Buffer.from(url.split(',')[1], 'base64'))
  }
  await b.close()
})()
