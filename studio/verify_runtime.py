"""10.5: Together without WebView2. Start the packed Veyra with a probe that
asks VeyraLink for the guest and owner states through the Qt bridge and opens
the Together screen from the dock action; nothing may create a browser."""
from pathlib import Path
import os,subprocess,sys
from manifest import merge
root=Path(sys.argv[1]).resolve()
main=root/'app/qml/Veyra/Main.qml'
manifest=root/'app/package-manifest.json'
plugin=(root/'app/qml/Together/TogetherPlugin.dll').read_bytes()
assert b'WebView2' not in plugin and b'CreateCoreWebView2' not in plugin, 'TogetherPlugin.dll still uses WebView2'
assert not (root/'WebView2').exists(), 'WebView2 must not be bundled'
source,inventory=main.read_bytes(),manifest.read_bytes()
needle=b'    readonly property var studioAction:'
assert source.count(needle)==1
probe=b'''
    Timer {
        interval: 600
        running: true
        repeat: true
        onTriggered: {
            if (!root.studioAction || !root.studioView) return
            stop()
            console.warn("Together probe guest " + root.studioView.guest(JSON.stringify({ op: "state" })).slice(0, 60))
            console.warn("Together probe owner " + root.studioView.guest(JSON.stringify({ op: "owner-state" })).slice(0, 60))
            console.warn("Together probe pads " + root.studioView.guest(JSON.stringify({ op: "pad-view" })).slice(0, 40))
            console.warn("Together probe remote " + root.studioView.guest(JSON.stringify({ op: "owner-pad" })).slice(0, 40))
            var c3 = Qt.createComponent(Qt.resolvedUrl("together/pad3d/Pad_ps5.qml"))
            console.warn("Together probe 3d " + c3.status + " " + (c3.status === Component.Error ? c3.errorString() : "ok"))
            var viewer = Qt.createComponent(Qt.resolvedUrl("together/Pad3D.qml"))
            console.warn("Together probe viewer " + viewer.status + " " + (viewer.status === Component.Error ? viewer.errorString() : "ok"))
            settingsProbe.start()
        }
    }
    // Both Veyra and Together define SettingsPage. Exercise the packaged UI,
    // where a wrong import used to leave only the section title visible.
    Timer {
        id: settingsProbe
        interval: 230
        property int step: -1
        readonly property var checks: [
            ["home","chooseHost","chooseGuest"], ["play","chooseHost"],
            ["owner","ownStart","readiness"], ["guest","guestConnect","guestCode"],
            ["friends","friendsCard"], ["devices","devPads"], ["pad","padCheckCard"],
            ["video","videoOwner","videoGuest"], ["net","netRoute","backupServer"],
            ["diag","diagNone"], ["updates","updInfo"], ["settings","setLook","setLang","setRenderer","setVeyra"]
        ]
        repeat: true
        function findItem(item, name) {
            if (item.objectName === name) return item
            const kids = item.children
            for (let i = 0; i < kids.length; i++) {
                const child = findItem(kids[i], name)
                if (child) return child
            }
            return null
        }
        onTriggered: {
            const shell = findItem(homePage, "togetherShell")
            if (!shell) return
            if (step >= 0) {
                for (const name of checks[step].slice(1)) {
                    const control = findItem(shell, name)
                    if (!control || !control.visible || control.width <= 0 || control.height <= 0) {
                        console.warn("Together probe pending " + name)
                        return
                    }
                }
                console.warn("Together probe " + checks[step][0] + " ready")
            }
            if (step === -1) {
                const mode = root.studioView.uiBackend()
                if (["d3d11","d3d12","software"].indexOf(mode) < 0) return
                console.warn("Together probe backend " + mode)
            }
            step++
            if (step < checks.length) {
                const k = checks[step][0]
                if (k === "owner") shell.startOwner()
                else if (k === "guest") shell.startGuest()
                else {
                    shell.guesting = false
                    shell.owning = false
                    shell.choosing = true
                    shell.go(k)
                }
                return
            }
            stop()
            shell.go("home")
            root.studioAction.trigger()
            console.warn("Together probe done")
        }
    }
'''
modified=source.replace(needle,probe+needle)
try:
    main.write_bytes(modified)
    manifest.write_bytes(merge(inventory,{'app/qml/Veyra/Main.qml':modified}))
    qml=root/'logs/veyra-qml.log'
    offset=qml.stat().st_size if qml.exists() else 0
    env=dict(os.environ,QT_QUICK_BACKEND='software')
    proc=subprocess.run([str(root/'Veyra.exe'),'--exit-after','18000'],cwd=root,env=env,timeout=85)
    text=qml.read_bytes()[offset:].decode('utf8','replace') if qml.exists() else ''
    for line in text.splitlines():
        if any(s in line for s in ['Together probe','Main.qml:','StudioEntry','StudioLocal','TogetherHome','TopDock','together/','[ERROR]']):
            print(line[:220].encode("ascii","replace").decode())
    assert proc.returncode==0,proc.returncode
    assert 'Together probe guest {"phase":"idle"' in text, 'guest state missing'
    assert 'Together probe owner {"phase":"idle"' in text, 'owner state missing'
    for tab in 'home play owner guest friends devices pad video net diag updates settings'.split():
        assert 'Together probe '+tab+' ready' in text, 'Empty or invisible screen: '+tab
    assert 'Together probe viewer 1 ok' in text, 'Pad3D viewer cannot load'
    assert 'Together probe backend d3d11' in text
    assert 'Together probe done' in text
    # 11.0: the screen is together/Shell.qml and one file per part, loaded by URL
    assert 'Together shell failed' not in text, 'together/Shell.qml did not load'
    assert not [l for l in text.splitlines() if 'together/' in l and '.qml:' in l], 'a together/ QML file reported an error'
    # 10.6: the gamepad check (padview.go) and its pictures next to HomePage.qml
    assert 'Together probe pads {"focus":' in text, 'pad-view missing'
    assert 'Together probe remote {"ageMs":-1' in text, 'owner-pad missing'
    for model in ['series','one','x360','ps5','ps4','switch']:
        for name in ['base','a','lt','up','ls-cap','icon']:
            assert (root/'app/qml/Veyra/pads'/model/(name+'.png')).is_file(), (model,name)
    assert 'pads/' not in text, 'a gamepad picture failed to load'
    # 11.5: Qt Quick 3D is in the package and the generated gamepad meshes compile
    assert 'Together probe 3d 1 ok' in text, 'Qt Quick 3D or together/pad3d did not load'
    # 11.10: every 3D model is packed, the DualShock 3 included
    for model in ['series','one','x360','ps5','ps4','ps3','switch']:
        for name in ['Pad_%s.qml' % model, model + '.js']:
            assert (root/'app/qml/Veyra/together/pad3d'/name).is_file(), ('pad3d', name)
    for name in ['Qt6Quick3D.dll','Qt6Quick3DRuntimeRender.dll','Qt6ShaderTools.dll','qml/QtQuick3D/qmldir','qml/QtQuick3D/Helpers/qmldir']:
        assert (root/'app'/name).is_file(), name
    assert not (root/'logs/together-webview.log').exists(), 'a WebView2 panel was started'
    print('Together runs without WebView2: guest and owner states over the Qt bridge',flush=True)
finally:
    main.write_bytes(source)
    manifest.write_bytes(inventory)
