"""variant.py FOLDER part... : Together with parts changed, for startup.py.
shell - without its screens, bytecode - with every screen compiled in advance,
async - the screens come after the window, tour - opens every page and says how long it took."""
import subprocess, sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from manifest import merge
root, parts = Path(sys.argv[1]), sys.argv[2:]
files = {}
home = root / 'app/qml/Veyra/HomePage.qml'; text = home.read_text('utf8')
def swap(a, b):
    global text
    assert text.count(a) == 1, a
    text = text.replace(a, b)
LOAD = 'source: Qt.resolvedUrl("together/Shell.qml")'
if 'shell' in parts: swap(LOAD, 'source: ""')
if 'async' in parts: swap(LOAD, 'asynchronous: true\n            ' + LOAD)
if 'tour' in parts:
    swap(LOAD, LOAD + """
            FrameAnimation { id: tick; property double last: 0; property double worst: 0; property int n: 0; running: true
                onTriggered: { const now = Date.now(); if (last) worst = Math.max(worst, now - last); last = now; n++ } }
            Timer {
                property var list: ["", "friends", "pad", "devices", "video", "net", "diag", "settings", "updates", "home", "friends", "pad", "settings", "updates", "home"]
                property int i: 0; property string was: ""; property double took: 0
                interval: i < 2 ? 1500 : 700; repeat: true; running: togetherShell.status === Loader.Ready && i <= list.length
                onTriggered: {
                    if (i) console.warn("Together lab lab-page " + (was || "rest") + " change " + took + " ms, longest frame " + tick.worst + " ms, frames " + tick.n)
                    if (i === list.length) { i++; return }
                    was = list[i++]; tick.worst = 0; tick.n = 0; tick.last = Date.now(); const t = Date.now()
                    if (was) togetherShell.item.section = was
                    took = Date.now() - t
                }
            }""")
if text != home.read_text('utf8'): home.write_text(text, 'utf8', newline='\n'); files['app/qml/Veyra/HomePage.qml'] = home.read_bytes()
if 'bytecode' in parts:
    import PySide6
    gen = Path(PySide6.__file__).parent / 'qmlcachegen.exe'
    src = [p for p in (root / 'app/qml/Veyra').rglob('*') if p.suffix in ('.qml', '.js')]
    def one(p):
        out = p.with_name(p.name + 'c'); r = subprocess.run([str(gen), '--only-bytecode', '-o', str(out), str(p)], capture_output=True, text=True)
        out.with_name(out.name + '.aotstats').unlink(missing_ok=True)
        return p, out, r
    with ThreadPoolExecutor(4) as ex:
        for p, out, r in ex.map(one, src):
            if r.returncode or not out.exists(): print('not compiled', p.name, r.returncode, r.stderr[-300:]); continue
            files[out.relative_to(root).as_posix()] = out.read_bytes()
    print('compiled', sum(n.endswith('c') for n in files), 'of', len(src))
m = root / 'app/package-manifest.json'; m.write_bytes(merge(m.read_bytes(), files))
