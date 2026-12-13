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
    env=dict(os.environ,QT_QUICK_BACKEND='software',WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS='--disable-gpu --remote-debugging-port=41927')
    proc=subprocess.Popen([str(root/'Veyra.exe'),'--exit-after','34000'],cwd=root,env=env)
    try:
        # The installed Evergreen copy cannot satisfy this full-path assertion.
        verify=r"""
        $ErrorActionPreference='Stop'
        $expected=(Resolve-Path 'WebView2/msedgewebview2.exe').Path
        for ($i=0;$i -lt 50;$i++){
            $found=Get-Process -Name msedgewebview2 -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $expected }
            if ($found) {
                try {
                    $pages=Invoke-RestMethod -Uri 'http://127.0.0.1:41927/json/list' -TimeoutSec 2
                    if ($pages | Where-Object { $_.title -eq 'Veyra Together' -and $_.url.StartsWith('http://127.0.0.1:') }) {
                        Write-Host "Guest page loaded with $expected"
                        exit 0
                    }
                } catch {}
            }
            Start-Sleep -Milliseconds 500
        }
        Get-Process -Name msedgewebview2,veyra_qml_ui -ErrorAction SilentlyContinue | Select-Object Name,Path
        Get-Content logs/veyra-qml.log -Tail 100 | Select-String 'Guest probe|Main.qml:|stage=qml|StudioLocal|StudioEntry' | ForEach-Object {$_.Line.Substring(0,[Math]::Min(195,$_.Line.Length))}
        throw 'No guest page from packaged WebView2'
        """
        subprocess.run(['pwsh','-NoProfile','-Command',verify],cwd=root,check=True,timeout=45)
    finally:
        code=proc.wait(timeout=80)
    assert code==0,code
finally:
    main.write_bytes(source)
    manifest.write_bytes(inventory)
