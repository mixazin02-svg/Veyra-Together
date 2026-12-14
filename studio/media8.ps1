$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$true
curl.exe -fsSL --retry 3 https://github.com/GyanD/codexffmpeg/releases/download/9.1/ffmpeg-9.1-full_build-shared.zip -o shared.zip
if ((Get-FileHash shared.zip).Hash -ne 'd010a19b78d5eae62dca8d4c7f195acd56dae8ed6fb85f72821edd9437da2898'){throw 'FFmpeg shared checksum'}
7z x -bso0 shared.zip -oshared -y
$dir=(Get-ChildItem shared -Filter ffmpeg.exe -Recurse)[0].Directory.Parent.FullName
$stage='stage6/Native6'
New-Item -ItemType Directory -Force $stage | Out-Null
Copy-Item "$dir/bin/*.dll" $stage
# 9.3.1: ffmpeg.exe and ffplay.exe from the same shared build use these DLLs instead of
# carrying a second, static copy of FFmpeg (about 75 MB less in the ZIP).
Copy-Item "$dir/bin/ffmpeg.exe","$dir/bin/ffplay.exe" $stage -Force
Copy-Item "$dir/LICENSE" "$stage/LICENSE-shared.txt"
gcc -std=gnu11 -O2 "-I$dir/include" studio/media8/encode.c "-L$dir/lib" -lavfilter -lavcodec -lavutil -lwinmm -o "$stage/VTEncode.exe"
gcc -std=gnu11 -O2 "-I$dir/include" studio/media8/player.c "-L$dir/lib" -lavformat -lavcodec -lswscale -lavutil -lgdi32 -luser32 -ld3d11 -ldxgi -luuid -o "$stage/VTPlay.exe"
python studio/check8.py $stage "$dir/bin/ffmpeg.exe"
# The packed ffmpeg.exe/ffplay.exe must pass the same native loopback test as the static ones did.
$env:VT6_TEST=(Resolve-Path $stage).Path
Push-Location studio/source
$env:GOFLAGS='-mod=mod'
$env:CGO_ENABLED='1'
go test -count=1 -v -run TestNative6 -timeout 65s .
Pop-Location
