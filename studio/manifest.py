"""Reconcile Together files with the portable launcher's package inventory."""
import hashlib, json, sys
from pathlib import Path
from zipfile import ZipFile, ZIP_DEFLATED

def merge(raw, files):
    m=json.loads(raw)
    if m['version'] not in ('2.2.5','2.2.6') or m['gpuPackage']!='NVIDIA': raise ValueError('Unsupported base')
    entries={r['path'].lower():r for r in m['files']}
    for path,b in files.items():
        assert path.startswith('app/') and '..' not in path.split('/')
        name=path[4:]
        entries[name.lower()]={'path':name,'size':len(b),'sha256':hashlib.sha256(b).hexdigest()}
    m.update(files=list(entries.values()),worktreeDirty=True,localOnly=True,releaseReady=False)
    return (json.dumps(m,indent=2,ensure_ascii=False)+'\n').encode()

if __name__=='__main__':
    app=Path(sys.argv[1])
    stage=Path(sys.argv[2])
    output=Path(sys.argv[3])
    files={'app/'+p.relative_to(stage).as_posix():p.read_bytes() for p in sorted(stage.rglob('*')) if p.is_file() and p.name!='check_plugin.exe' and 'licenses' not in p.relative_to(stage).parts}
    manifest=app/'package-manifest.json'
    data=merge(manifest.read_bytes(),files)
    for n,b in files.items():
        assert (app.parent/n).read_bytes()==b,n
    manifest.write_bytes(data)
    with ZipFile(output,'w',ZIP_DEFLATED) as z:
        z.writestr('app/package-manifest.json',data)
        for n,b in files.items(): z.writestr(n,b)
