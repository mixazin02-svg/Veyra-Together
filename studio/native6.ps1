$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$true
curl.exe -fsSL --retry 2 https://github.com/GyanD/codexffmpeg/releases/download/9.1/ffmpeg-9.1-essentials_build.zip -o ff.zip
if((Get-FileHash ff.zip).Hash -ne 'b9bbbb3acece000cbeec994f856649354e52c773807841e78908374b24d658fd'){throw 'checksum'}
7z x -bso0 ff.zip -off -y
$env:VT6_TEST=(Get-ChildItem ff -Filter ffmpeg.exe -Recurse)[0].Directory.FullName
New-Item -ItemType Directory -Force stage6/Native6 | Out-Null
Copy-Item "$env:VT6_TEST/ffmpeg.exe","$env:VT6_TEST/ffplay.exe" stage6/Native6
Copy-Item "$env:VT6_TEST/../LICENSE" stage6/Native6/LICENSE-FFmpeg.txt
Push-Location studio/source
$env:GOFLAGS='-mod=mod'
$env:CGO_ENABLED='1'
go mod tidy
go mod verify
go test -v -run TestNative6 -timeout 65s .
go build -trimpath -buildmode=c-shared -ldflags="-s -w" -o ../../stage6/VeyraLink.dll .
go list -m -f '{{if not .Main}}{{.Path}} {{.Version}}|{{.Dir}}{{end}}' all | ForEach-Object {
  $fields = $_ -split '\|'
  if ($fields.Length -eq 2 -and $fields[1]) {
    $license=Get-ChildItem -LiteralPath $fields[1] -Filter 'LICENSE*' -File | Select-Object -First 1
    if ($license) {
      Add-Content ../../stage6/Native6/Go-licenses.txt $fields[0]
      Get-Content $license.FullName | Add-Content ../../stage6/Native6/Go-licenses.txt
    }
  }
}
Pop-Location
