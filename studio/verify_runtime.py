"""10.5: Together without WebView2. Start the packed Veyra with a probe that
asks VeyraLink for the guest and owner states through the Qt bridge and opens
the Together screen from the dock action; nothing may create a browser."""
from pathlib import Path
import os,re,subprocess,sys
from manifest import merge
from bytecode import compiled
root=Path(sys.argv[1]).resolve()
main=root/'app/qml/Veyra/Main.qml'
manifest=root/'app/package-manifest.json'
plugin=(root/'app/qml/Together/TogetherPlugin.dll').read_bytes()
assert b'WebView2' not in plugin and b'CreateCoreWebView2' not in plugin, 'TogetherPlugin.dll still uses WebView2'
assert not (root/'WebView2').exists(), 'WebView2 must not be bundled'
source,inventory=main.read_bytes(),manifest.read_bytes()
ready=main.with_name('Main.qmlc') # 17.1: what Veyra runs is the compiled screen
shipped=ready.read_bytes()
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
            ["home","chooseHost","chooseGuest","checkPill","addFriend"], ["play","chooseHost"],
            ["owner","ownStart","?ownSlot","ownQuality"], ["guest","guestConnect","guestCode"],
            ["friends","friendsCard"], ["devices","devPads"], ["pad","padCheckCard"],
            ["video","videoOwner","videoGuest"], ["net","netRoute","backupServer"],
            ["diag","diagNone","diagReport"], ["updates","updInfo"], ["settings","setLook","setLang","setAccent","setRenderer","setVeyra"]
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
                    // "?": shown only during a stream, here it only has to exist
                    if (name[0] === "?") {
                        if (findItem(shell, name.slice(1))) continue
                        console.warn("Together probe pending " + name)
                        return
                    }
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
            // 15.0: the fonts come with the package: what Windows really draws with
            for (const f of [[shell.face, Font.Medium], [shell.face, Font.DemiBold], [shell.face, Font.Bold], [shell.faceDots, Font.Bold]]) {
                const t = Qt.createQmlObject("import QtQuick; Text { text: 'Ag' }", shell)
                t.font.family = f[0]
                t.font.weight = f[1]
                console.warn("Together probe font " + f[0] + " " + f[1] + ": " + t.fontInfo.family + ", " + t.fontInfo.styleName + ", " + t.fontInfo.weight)
                t.destroy()
            }
            // 18.0: the dots are a part of the plugin (Dots.cpp): it is there and measures a word
            const dots = Qt.createQmlObject("import QtQuick; import Together 1.0; DotWord { text: 'Ag'; family: 'Rubik'; size: 60 }", shell)
            console.warn("Together probe dots " + Math.round(dots.implicitWidth) + " x " + Math.round(dots.implicitHeight))
            dots.destroy()
            console.warn("Together probe done")
        }
    }
'''
modified=source.replace(needle,probe+needle)
try:
    main.write_bytes(modified)
    probed=compiled(main,root/'app/Qt6Qml.dll')[ready]
    manifest.write_bytes(merge(inventory,{'app/qml/Veyra/Main.qml':modified,'app/qml/Veyra/Main.qmlc':probed}))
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
    assert 'Together probe backend d3d11' in text
    assert 'Together probe done' in text
    for face,weight in (('Onest','500'),('Onest','600'),('Onest','700'),('Rubik','700')):
        assert any('Together probe font '+face+' '+weight+': '+face in line and line.rstrip().endswith(', '+weight) for line in text.splitlines()), 'font not used: '+face+' '+weight
    assert re.search(r'Together probe dots [4-9]\d x [2-9]\d', text), 'the dots are not drawn'
    # 11.0: the screen is together/Shell.qml and one file per part, loaded by URL
    assert 'Together shell failed' not in text, 'together/Shell.qml did not load'
    assert not [l for l in text.splitlines() if 'together/' in l and '.qml:' in l], 'a together/ QML file reported an error'
    # 10.6: the gamepad check (padview.go) and its pictures next to HomePage.qml
    assert 'Together probe pads {"focus":' in text, 'pad-view missing'
    assert 'Together probe remote {"ageMs":-1' in text, 'owner-pad missing'
    for model in ['series','one','x360','ps5','ps4','switch']:
        for name in ['base','a','lt','up','ls-cap','icon']:
            assert (root/'app/qml/Together/art/pads'/model/(name+'.png')).is_file(), (model,name)
    assert 'pads/' not in text, 'a gamepad picture failed to load'
    # 12.2: the 3D gamepads are gone, with Qt Quick 3D
    assert not (root/'app/qml/Veyra/together/pad3d').exists() and not (root/'app/qml/Veyra/together/Pad3D.qml').exists(), '3D gamepads still packed'
    assert not (root/'app/Qt6Quick3D.dll').exists(), 'Qt Quick 3D still packed'
    assert not (root/'logs/together-webview.log').exists(), 'a WebView2 panel was started'
    print('Together runs without WebView2: guest and owner states over the Qt bridge',flush=True)
finally:
    main.write_bytes(source)
    ready.write_bytes(shipped)
    manifest.write_bytes(inventory)
