"""variant.py FOLDER shell|dll : Together with a part switched off, for startup.py."""
import sys
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from manifest import merge
root, what = Path(sys.argv[1]), sys.argv[2]
files = {}
if what == 'shell':
    p = root / 'app/qml/Veyra/HomePage.qml'; b = p.read_bytes(); a = b'source: Qt.resolvedUrl("together/Shell.qml")'
    assert b.count(a) == 1
    files['app/qml/Veyra/HomePage.qml'] = b.replace(a, b'source: ""')
if what == 'dll':
    files['app/VeyraLink.dll'] = b'not here'
m = root / 'app/package-manifest.json'; m.write_bytes(merge(m.read_bytes(), files))
for n, b in files.items(): (root / n).write_bytes(b)
