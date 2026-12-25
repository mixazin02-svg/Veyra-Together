"""17.1: the screens go into the package compiled. Without this Qt compiles every
.qml and .js at the first start after an update and writes the result to the disk
file by file, each one waited for: seconds on a PC with an antivirus or a slow disk.
Qt takes "X.qmlc" next to "X.qml" when it was made by exactly the same Qt. A file
made by qmlcachegen carries no time of its source, so it is used even when the
source has changed: whoever changes a .qml in a package has to delete its .qmlc."""
import os, shutil, struct, subprocess
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

def generator():
    root=os.environ.get('QT_ROOT_DIR')
    for p in ([Path(root)/'bin/qmlcachegen.exe',Path(root)/'libexec/qmlcachegen'] if root else []):
        if p.is_file(): return str(p)
    found=shutil.which('qmlcachegen')
    assert found,'qmlcachegen (Qt 6.8.3) is not here'
    return found

def compiled(what,qml):
    """{path: bytes} for one screen or every screen of a folder; qml is the Qt6Qml.dll that will read them"""
    gen=generator(); library=Path(qml).read_bytes(); what=Path(what)
    sources=[p for p in sorted(what.rglob('*')) if p.suffix in ('.qml','.js')] if what.is_dir() else [what]
    def one(p):
        out=p.with_name(p.name+'c')
        r=subprocess.run([gen,'--only-bytecode','-o',str(out),str(p)],capture_output=True,text=True,errors='replace')
        out.with_name(out.name+'.aotstats').unlink(missing_ok=True)
        assert r.returncode==0 and out.is_file(),(p,r.returncode,r.stderr[-600:])
        data=out.read_bytes()
        magic,structure,version,stamp,build=struct.unpack('<8sIIq',data[:24])+(data[28:68],)
        assert magic==b'qv4cdata' and stamp==0,(p,magic,stamp)
        # the reader refuses a file of another build of Qt, silently
        assert build in library,(p,build,'the package has another Qt')
        return out,data
    with ThreadPoolExecutor(4) as pool: return dict(pool.map(one,sources))
