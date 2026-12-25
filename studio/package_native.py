"""Reconcile native video components with Veyra's portable file inventory."""
from pathlib import Path
from zipfile import ZipFile, ZIP_STORED
from manifest import merge
from shutil import copyfile
root=Path("Veyra-Together")
stage=Path("stage6")
with ZipFile('studio/repair/patch.zip') as old:
    updates={n:old.read(n) for n in old.namelist() if n!='app/package-manifest.json'}
# 11.8: the inventory is the base package's own (Veyra 2.2.6), Together's files merged in
original=(root/'app/package-manifest.json').read_bytes()
for name in ['VeyraLink.dll','VTBell.exe','Native6/ffmpeg.exe','Native6/ffplay.exe','Native6/LICENSE-FFmpeg.txt','Native6/Go-licenses.txt']:
    data=(stage/name).read_bytes()
    if name.endswith(('.dll','.exe')):
        assert data[:2]==b'MZ'
    updates['app/'+name]=data
if (stage/'Native6/VTEncode.exe').is_file():
    for path in (stage/'Native6').iterdir():
        if path.suffix=='.dll' or path.name in ['VTEncode.exe','VTPlay.exe','LICENSE-shared.txt']:
            updates['app/Native6/'+path.name]=path.read_bytes()
# 9.3.2: the Qt screens come from this repository (TogetherHome.qml is inlined
# into HomePage.qml by studio/qml/sync_home.py), not from the old patch.
import subprocess, sys
subprocess.run([sys.executable,'studio/qml/sync_home.py','--check'],check=True)
subprocess.run([sys.executable,'studio/qml/check_words.py','--check'],check=True) # 13.4: English texts
for name in ['HomePage.qml','Main.qml','TopDock.qml']: # 10.5: the dock opens the Together screen
    updates['app/qml/Veyra/'+name]=Path('studio/qml/Veyra/'+name).read_bytes()
# 17.1: pictures and fonts lie outside app/qml/Veyra. Veyra reads every file of that
# folder at every start to choose the place for its compiled screens (QmlDiskCache.cpp).
for path in sorted(Path('studio/qml/Together/art').rglob('*')):
    if path.is_file():
        assert path.suffix in ('.png','.jpg','.ttf','.txt'), path
        updates['app/qml/Together/'+path.relative_to('studio/qml/Together').as_posix()]=path.read_bytes()
# 11.0: the Together screens in their own files, loaded by URL from HomePage.qml
# 12.2: the 3D gamepads and Qt Quick 3D are gone; the card shadow stays
for path in sorted(Path('studio/qml/Veyra/together').rglob('*')):
    if path.is_file():
        assert path.suffix in ('.qml','.js'), path
        updates['app/qml/Veyra/'+path.relative_to('studio/qml/Veyra').as_posix()]=path.read_bytes()
for name in ['Shell.qml','PadCheck.qml','Backdrop.qml','FriendTile.qml','words.js']:
    assert 'app/qml/Veyra/together/'+name in updates, name
for name in ['pads/series/base.png','fonts/Manrope-Medium.ttf','fonts/Manrope-SemiBold.ttf','fonts/Manrope-Bold.ttf','fonts/Manrope-ExtraBold.ttf','fonts/OFL-Manrope.txt']+['scenes/%s-%s.jpg'%(s,l) for s in ('lake','road','sea','north','sands') for l in ('dark','light','calmdark','calmlight','tile')]:
    assert 'app/qml/Together/art/'+name in updates, name
assert not any('/together/pad3d/' in k or k.endswith('/Pad3D.qml') for k in updates)
if Path('out/TogetherPlugin.dll').is_file():
    updates['app/qml/Together/TogetherPlugin.dll']=Path('out/TogetherPlugin.dll').read_bytes()
# 17.1: every screen, Veyra's own too, is compiled here and not on the first start (bytecode.py)
from bytecode import compiled
for name,data in updates.items():
    if name.startswith('app/qml/Veyra/'):
        (root/name).parent.mkdir(parents=True,exist_ok=True)
        (root/name).write_bytes(data)
ready={path.relative_to(root).as_posix():data for path,data in compiled(root/'app/qml/Veyra',root/'app/Qt6Qml.dll').items()}
assert 'app/qml/Veyra/together/Shell.qmlc' in ready and 'app/qml/Veyra/Main.qmlc' in ready and 'app/qml/Veyra/together/words.jsc' in ready
print('screens compiled:',len(ready),'files,',sum(map(len,ready.values()))//1024,'KB')
updates.update(ready)
updates['app/package-manifest.json']=merge(original,updates)
with ZipFile('native-check.zip','w',ZIP_STORED) as out:
    for name,data in updates.items():
        dest=root/name
        dest.parent.mkdir(parents=True,exist_ok=True)
        dest.write_bytes(data)
        out.writestr(name,data)
copyfile('studio/source/go.sum',root/'Together-licenses'/'Native-go.sum')
for name in ['LICENSE-Gamepad-Asset-Pack.txt','LICENSE-ControllerCons-OFL.txt']:
    copyfile('studio/pads/'+name,root/'Together-licenses'/name)
copyfile('studio/source/go.mod',root/'Together-licenses'/'Native-go.mod')

# Update pack: only the files Together adds or replaces, for people who already
# unpacked a 9.3.x build. Unzip over the old folder with replacement.
from zipfile import ZIP_DEFLATED
with ZipFile('update-pack.zip','w',ZIP_DEFLATED,compresslevel=9) as pack:
    for name in sorted(updates):
        pack.write(root/name,'Veyra-Together/'+name)
    for path in sorted(root.glob('*')):
        if path.is_file() and path.suffix in ('.txt','.md'):
            pack.write(path,'Veyra-Together/'+path.name)
    for path in sorted((root/'Together-licenses').rglob('*')):
        if path.is_file():
            pack.write(path,'Veyra-Together/'+path.relative_to(root).as_posix())
    pack.write('studio/UPDATE-RU.txt','Veyra-Together/UPDATE-RU.txt')
    # 11.8: an install on Veyra 2.2.5 also needs Veyra's own 2.2.6 files:
    # every file of the package that differs from the 2.2.5 package (Veyra.exe,
    # the player, its QML, shaders, Qt plug-ins, current-version.txt).
    import hashlib, json
    old=json.loads(Path('studio/veyra-base/2.2.5-files.json').read_text(encoding='utf8'))['files']
    packed=set(pack.namelist())
    veyra=0
    for path in sorted(root.rglob('*')):
        rel=path.relative_to(root).as_posix()
        if not path.is_file() or 'Veyra-Together/'+rel in packed or rel.startswith(('Together-licenses/','runtime_local/','logs/')):
            continue
        if old.get(rel)!=hashlib.sha256(path.read_bytes()).hexdigest():
            pack.write(path,'Veyra-Together/'+rel)
            veyra+=1
    assert 'Veyra-Together/app/veyra_qml_ui.exe' in pack.namelist() and 'Veyra-Together/current-version.txt' in pack.namelist(), 'no Veyra 2.2.6 files in the pack'
    print('update pack: Veyra files changed since 2.2.5:',veyra)
