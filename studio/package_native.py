"""Reconcile native video components with Veyra's portable file inventory."""
from pathlib import Path
from zipfile import ZipFile, ZIP_STORED
from manifest import merge
from shutil import copyfile
root=Path("Veyra-Together")
stage=Path("stage6")
with ZipFile('studio/repair/patch.zip') as old:
    updates={n:old.read(n) for n in old.namelist() if n!='app/package-manifest.json'}
    original=old.read('app/package-manifest.json')
for name in ['VeyraLink.dll','Native6/ffmpeg.exe','Native6/ffplay.exe','Native6/LICENSE-FFmpeg.txt','Native6/Go-licenses.txt']:
    data=(stage/name).read_bytes()
    if name.endswith(('.dll','.exe')):
        assert data[:2]==b'MZ'
    updates['app/'+name]=data
if (stage/'Native6/VTEncode.exe').is_file():
    for path in (stage/'Native6').iterdir():
        if path.suffix=='.dll' or path.name in ['VTEncode.exe','VTPlay.exe','LICENSE-shared.txt']:
            updates['app/Native6/'+path.name]=path.read_bytes()
if Path('out/TogetherPlugin.dll').is_file():
    updates['app/qml/Together/TogetherPlugin.dll']=Path('out/TogetherPlugin.dll').read_bytes()
updates['app/package-manifest.json']=merge(original,updates)
with ZipFile('native-check.zip','w',ZIP_STORED) as out:
    for name,data in updates.items():
        dest=root/name
        dest.parent.mkdir(parents=True,exist_ok=True)
        dest.write_bytes(data)
        out.writestr(name,data)
copyfile('studio/source/go.sum',root/'Together-licenses'/'Native-go.sum')
copyfile('studio/source/go.mod',root/'Together-licenses'/'Native-go.mod')
