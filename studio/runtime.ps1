$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$true
$url='https://msedge.sf.dl.delivery.mp.microsoft.com/filestreamingservice/files/23187849-6448-4ddb-a795-f73e2e5381e5/Microsoft.WebView2.FixedVersionRuntime.159.0.4402.55.x64.cab'
curl.exe -fsSL --retry 3 $url -o runtime.cab
$hash=(Get-FileHash runtime.cab).Hash.ToLowerInvariant()
Write-Host "Fixed Version x64 CAB SHA256 $hash"
if ($hash -ne '959cd7b6a485455e48c4434c8a91d41d35d2f46412ab4c9a75def82320be3fe4') { throw 'Unexpected Microsoft CAB' }
New-Item -ItemType Directory fixed | Out-Null
expand.exe runtime.cab -F:* fixed | Out-Null
$bin=@(Get-ChildItem fixed -Recurse -Filter msedgewebview2.exe)
if ($bin.Count -ne 1) {throw 'Expected one WebView2 executable'}
$signature=Get-AuthenticodeSignature $bin[0].FullName
if ($signature.Status -ne 'Valid' -or $signature.SignerCertificate.Subject -notmatch 'CN=Microsoft Corporation,') {throw "Invalid WebView2 signature $($signature.Status)"}
Write-Host "Microsoft signed WebView2 $($bin[0].VersionInfo.ProductVersion)"
$folder=$bin[0].Directory.FullName
foreach ($file in 'msedge.dll','icudtl.dat','locales/en-US.pak') {
    if (!(Test-Path "$folder/$file")) { throw "Missing $file" }
}
Move-Item $folder WebView2
