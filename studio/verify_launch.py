from pathlib import Path
import re,subprocess,hashlib,zipfile,sys,json
root=Path(sys.argv[1]).resolve()
with zipfile.ZipFile(sys.argv[2]) as z: expected={n:z.read(n) for n in z.namelist()}
inventory=json.loads(expected['app/package-manifest.json'])
entries={x['path'].lower():x for x in inventory['files']}
for n,b in expected.items():
    if n=='app/package-manifest.json':continue
    e=entries[n[4:].lower()]
    assert e['size']==len(b) and e['sha256']==hashlib.sha256(b).hexdigest(),n
def check():
    for n,b in expected.items():assert (root/n).read_bytes()==b,n
check()
# 17.1: Qt takes the compiled screens of the package (bytecode.py). It writes the ones
# it had to compile itself into Veyra's cache: there must be next to none.
import os,shutil
cache=Path(os.environ['LOCALAPPDATA'])/'Veyra'/'Veyra'/'cache'
for old in cache.glob('qmlcache-*'): shutil.rmtree(old,ignore_errors=True)
fail=[]
for i in [1,2]:
    sentinel=root/'app'/f'build-test-{i}.tmp'
    sentinel.write_text('unlisted temporary file for cleanup verification')
    log=root/'logs'/'veyra-qml.log'
    offset=log.stat().st_size if log.exists() else 0
    p=subprocess.run([str(root/'Veyra.exe'),'--exit-after','1800'],cwd=root,timeout=85)
    text=log.read_bytes()[offset:].decode('utf-8','replace') if log.exists() else ''
    print('Launch',i,'exit',p.returncode,'cleanup active',not sentinel.exists(),flush=True)
    for line in text.splitlines():
        if '[ERROR]' in line or 'StudioEntry' in line or 'StudioLocal' in line or 'stage=' in line:print(line[:320])
    check()
    print('All Together files unchanged on launch',i,flush=True)
    # 11.8: Veyra 2.2.6 no longer deletes unlisted files in app/ (PortableCleanup.h:
    # "Do not walk app/"), so the sentinel stays; 2.2.5 removed it.
    stale=sentinel.exists() and json.loads(expected['app/package-manifest.json'])['version']=='2.2.5'
    sentinel.unlink(missing_ok=True)
    made=[p for p in cache.glob('qmlcache-*/*')]
    shown=re.search(r'stage=qml-window-ready elapsedMs=([\d.]+)',text)
    print('Launch',i,'window after',shown and shown[1],'ms, screens Qt compiled itself',len(made),flush=True)
    assert len(made)<=4,('Qt does not take the compiled screens',len(made))
    if p.returncode or stale or 'stage=qml-load-start' not in text or any(v in text for v in ['StudioEntry.qml:', 'StudioLocal.qml:', 'no root object','TogetherHome is not a type']):fail.append(i)
assert not fail,fail
