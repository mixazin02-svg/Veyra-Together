"""11.5: Qt Quick 3D for the 3D gamepads (Pad3D.qml).

Veyra 2.2.5 ships Qt 6.8.3 without Qt Quick 3D. This copies the QtQuick3D and
QtQuick3D.Helpers QML modules from a Qt 6.8.3 MSVC install, plus every Qt DLL
they need that the Veyra folder does not have yet, into stage3d/app/.
package_native.py puts stage3d/ into the portable and the update pack.

    python studio/stage_quick3d.py <Qt root> <Veyra app folder>

Needs dumpbin (MSVC developer shell) to follow the DLL imports.
"""
import re, shutil, subprocess, sys
from pathlib import Path

qt, app = Path(sys.argv[1]), Path(sys.argv[2])
out = Path('stage3d/app')
if out.parent.exists():
    shutil.rmtree(out.parent)

def debug(p):  # Qt's debug builds and symbols are not shipped
    return p.suffix in ('.pdb', '.lib', '.prl') or (p.suffix == '.dll' and p.stem.endswith('d') and (p.parent/(p.stem[:-1]+'.dll')).is_file())

files = []
src = qt/'qml'/'QtQuick3D'
for p in sorted(src.iterdir()):  # the root module: plugin, qmldir, qmltypes
    if p.is_file() and not debug(p):
        files.append(p)
for p in sorted((src/'Helpers').rglob('*')):
    if p.is_file() and not debug(p) and 'designer' not in p.relative_to(src).parts:
        files.append(p)
for p in files:
    dest = out/'qml'/p.relative_to(qt/'qml')
    dest.parent.mkdir(parents=True, exist_ok=True)
    shutil.copy2(p, dest)

def imports(dll):
    text = subprocess.run(['dumpbin', '/nologo', '/dependents', str(dll)], capture_output=True, text=True, check=True).stdout
    return set(re.findall(r'^\s+(Qt6\w+\.dll)\s*$', text, re.M | re.I))

have = {p.name.lower() for p in app.glob('*.dll')}
todo = [p for p in out.rglob('*.dll')] + [qt/'bin'/'Qt6ShaderTools.dll']
added, missing = [], set()
while todo:
    dll = todo.pop()
    if dll.parent == qt/'bin':
        if dll.name.lower() in have:
            continue
        if not dll.is_file():
            missing.add(dll.name); continue
        shutil.copy2(dll, out/dll.name)
        have.add(dll.name.lower()); added.append(dll.name)
    for name in imports(dll):
        if name.lower() not in have:
            todo.append(qt/'bin'/name)
if missing:
    sys.exit('Qt Quick 3D needs DLLs that are not in Qt: ' + ', '.join(sorted(missing)))
for need in ('Qt6Quick3D.dll', 'Qt6Quick3DRuntimeRender.dll', 'Qt6ShaderTools.dll', 'Qt6Quick3DHelpers.dll'):
    assert (out/need).is_file() or need.lower() in {p.name.lower() for p in app.glob('*.dll')}, need
assert (out/'qml/QtQuick3D/qmldir').is_file() and (out/'qml/QtQuick3D/Helpers/qmldir').is_file()
size = sum(p.stat().st_size for p in out.rglob('*') if p.is_file())
print('Qt Quick 3D: added', ', '.join(sorted(added)))
print('Qt Quick 3D: %d files, %.1f MB' % (sum(1 for p in out.rglob('*') if p.is_file()), size/1e6))
