$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$true
Add-Type -AssemblyName System.Drawing
$icon=[System.Drawing.Icon]::ExtractAssociatedIcon((Resolve-Path Veyra-Together/Veyra.exe).Path)
$stream=[System.IO.File]::Create("$PWD/together.ico")
try { $icon.Save($stream) } finally { $stream.Dispose(); $icon.Dispose() }
'1 ICON "together.ico"' | Set-Content -Encoding ascii together.rc
rc.exe /nologo together.rc
# 17.1: /utf-8, the start window speaks Russian
cl.exe /nologo /utf-8 /std:c++20 /EHsc /O2 /MT /DUNICODE /D_UNICODE studio/StartTogether.cpp together.res user32.lib gdi32.lib /Fe:StartTogether.exe /link /SUBSYSTEM:WINDOWS
# 14.2: the icon near the clock (studio/source/bell.go)
rc.exe /nologo /i "$PWD" /fo VTBell.res studio/VTBell.rc
cl.exe /nologo /std:c++20 /EHsc /O2 /MT /DUNICODE /D_UNICODE studio/VTBell.cpp VTBell.res user32.lib /Fe:stage6/VTBell.exe /link /SUBSYSTEM:WINDOWS
Move-Item Veyra-Together/Veyra.exe Veyra-Together/VeyraPortable.exe
Copy-Item StartTogether.exe Veyra-Together/Veyra.exe

# Verify propagation on Windows without writing to the runner account's profile.
New-Item -ItemType Directory -Force backend-check/VeyraTogether | Out-Null
Copy-Item StartTogether.exe backend-check/Veyra.exe
cl.exe /nologo /EHsc /O2 /MT studio/CheckBackend.cpp /Fe:backend-check/VeyraPortable.exe
$prior=$env:LOCALAPPDATA
try {
    $env:LOCALAPPDATA=(Resolve-Path backend-check).Path
    foreach ($mode in @('default','d3d12','software','d3d11')) {
        if ($mode -ne 'default') {
            Set-Content -Path backend-check/VeyraTogether/ui-backend.txt -Value $mode -Encoding ascii -NoNewline
        }
        $wanted=if ($mode -eq 'default') { 'd3d11' } else { $mode }
        $child=Start-Process -FilePath "$PWD/backend-check/Veyra.exe" -ArgumentList "$wanted `"argument with spaces`"" -Wait -PassThru
        if ($child.ExitCode -ne 0) { throw "Renderer test failed for $mode" }
        Write-Host "UI backend PASS $mode"
    }
    # 16.3: a restart waits for the old Veyra, drops "--after" and does not keep its renderer
    $env:VEYRA_TOGETHER_DRAW='1'; $env:QT_QUICK_BACKEND='software'; $env:QML_DISK_CACHE_PATH='C:\old' # 17.1: nor its folder for compiled screens
    $old=Start-Process -FilePath ping.exe -ArgumentList '-n 5 127.0.0.1' -WindowStyle Hidden -PassThru
    $child=Start-Process -FilePath "$PWD/backend-check/Veyra.exe" -ArgumentList "--after $($old.Id) d3d11 `"argument with spaces`"" -Wait -PassThru
    if ($child.ExitCode -ne 0) { throw 'Restart test failed: renderer or arguments' }
    if (-not $old.HasExited) { throw 'Restart test failed: did not wait for the old process' }
    # a process that is gone already must not hold the start
    $clock=[System.Diagnostics.Stopwatch]::StartNew()
    $child=Start-Process -FilePath "$PWD/backend-check/Veyra.exe" -ArgumentList "--after $($old.Id) d3d11 `"argument with spaces`"" -Wait -PassThru
    if ($child.ExitCode -ne 0 -or $clock.Elapsed.TotalSeconds -gt 10) { throw 'Restart test failed: old process gone' }
    Write-Host 'Restart PASS'
} finally { $env:LOCALAPPDATA=$prior; $env:VEYRA_TOGETHER_DRAW=$null; $env:QT_QUICK_BACKEND=$null; $env:QML_DISK_CACHE_PATH=$null }
