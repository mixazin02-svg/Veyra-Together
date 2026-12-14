$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$true
curl.exe -fsSL --retry 3 https://github.com/GyanD/codexffmpeg/releases/download/9.1/ffmpeg-9.1-full_build-shared.zip -o shared.zip
if ((Get-FileHash shared.zip).Hash -ne 'd010a19b78d5eae62dca8d4c7f195acd56dae8ed6fb85f72821edd9437da2898'){throw 'FFmpeg shared checksum'}
7z x -bso0 shared.zip -oshared -y
$dir=(Get-ChildItem shared -Filter ffmpeg.exe -Recurse)[0].Directory.Parent.FullName
$stage='stage6/Native6'
New-Item -ItemType Directory -Force $stage | Out-Null
Copy-Item "$dir/bin/*.dll" $stage
Copy-Item "$dir/LICENSE" "$stage/LICENSE-shared.txt"
gcc -std=gnu11 -O2 "-I$dir/include" studio/media8/encode.c "-L$dir/lib" -lavfilter -lavcodec -lavutil -lwinmm -o "$stage/VTEncode.exe"
gcc -std=gnu11 -O2 "-I$dir/include" studio/media8/player.c "-L$dir/lib" -lavformat -lavcodec -lswscale -lavutil -lgdi32 -luser32 -ld3d11 -ldxgi -luuid -o "$stage/VTPlay.exe"
python studio/check8.py $stage "$dir/bin/ffmpeg.exe"
