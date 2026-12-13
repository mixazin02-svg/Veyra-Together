"""Open the guest action on an isolated verification copy, after archive creation."""
from pathlib import Path
import os,subprocess,sys
from manifest import merge
root=Path(sys.argv[1]).resolve()
main=root/'app/qml/Veyra/Main.qml'
manifest=root/'app/package-manifest.json'
source,inventory=main.read_bytes(),manifest.read_bytes()
needle=b'    readonly property var studioAction:'
assert source.count(needle)==1
probe=b'''
    Timer {
        interval: 600
        running: true
        repeat: true
        onTriggered: {
            if (!root.studioAction) return
            stop()
            console.warn("Guest probe started")
            root.studioAction.text = "join"
            root.studioAction.trigger()
            root.studioAction.text = ""
        }
    }
'''
modified=source.replace(needle,probe+needle)
runtime=root/'WebView2/msedgewebview2.exe'
assert runtime.is_file()
try:
    main.write_bytes(modified)
    manifest.write_bytes(merge(inventory,{'app/qml/Veyra/Main.qml':modified}))
    log=root/'logs/together-webview.log'
    offset=log.stat().st_size if log.exists() else 0
    env=dict(os.environ,QT_QUICK_BACKEND='software',WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS='--disable-gpu')
    proc=subprocess.run([str(root/'Veyra.exe'),'--exit-after','23000'],cwd=root,env=env,timeout=85)
    runtimeLog=log.read_bytes()[offset:].decode('utf8','replace') if log.exists() else ''
    print('Browser status:',runtimeLog,flush=True)
    for line in (root/'logs/veyra-qml.log').read_text(encoding="utf-8",errors="replace").splitlines()[-200:]:
        if any(s in line for s in ['Guest probe','Main.qml:', 'StudioEntry','StudioLocal','stage=qml','TogetherPlugin','[ERROR]']):
            print(line[:200].encode("ascii","replace").decode())
    assert proc.returncode==0,proc.returncode
    assert 'page-loaded bundled' in runtimeLog, 'Guest page did not load from the bundled runtime'
finally:
    main.write_bytes(source)
    manifest.write_bytes(inventory)
