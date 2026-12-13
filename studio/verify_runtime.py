"""Open the guest action on an isolated verification copy, after archive creation."""
from pathlib import Path
import os,subprocess,sys,json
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
    env=dict(os.environ,QT_QUICK_BACKEND='software',WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS='--disable-gpu',WEBVIEW2_BROWSER_EXECUTABLE_FOLDER=str(root/'absent'))
    proc=subprocess.Popen([str(root/'Veyra.exe'),'--exit-after','22000'],cwd=root,env=env)
    try:
        # The installed Evergreen copy cannot satisfy this full-path assertion.
        verify=r"""
        $ErrorActionPreference='Stop'
        $expected=(Resolve-Path 'WebView2/msedgewebview2.exe').Path
        for ($i=0;$i -lt 28;$i++){
            $found=Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'" |
                Where-Object { $_.ExecutablePath -eq $expected -and $_.CommandLine.Contains('--type=renderer') }
            if ($found) {Write-Host "Guest renderer verified in $expected"; exit 0}
            Start-Sleep -Milliseconds 500
        }
        throw 'No renderer from packaged WebView2'
        """
        subprocess.run(['pwsh','-NoProfile','-Command',verify],cwd=root,check=True,timeout=45)
    finally:
        code=proc.wait(timeout=80)
    assert code==0,code
finally:
    main.write_bytes(source)
    manifest.write_bytes(inventory)
