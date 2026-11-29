<#
Signs the Windows app with an Authenticode code-signing certificate, the
Windows counterpart of scripts/release-mac.sh, and packs it as
  build/bin/TableF-windows-amd64.zip

The exe comes from one of:
  - a local build (default; needs Go, pnpm and wails on this PC), or
  - -Tag vX.Y.Z: the unsigned zip that .github/workflows/release.yml attached
    to that GitHub release (needs only the gh CLI, signed in). The signed zip
    then replaces the unsigned one on the release.

Needs, on this PC:
  - a code-signing certificate in the Windows certificate store
    (Cert:\CurrentUser\My), with its private key or a cloud/token provider
    such as Certum SimplySign or a USB token that exposes it there
  - signtool.exe from the Windows SDK

Usage: scripts/release-windows.ps1 [-Tag vX.Y.Z] [-SkipBuild]
Env:   TABLEF_SIGN_THUMBPRINT (default: the first valid code-signing
       certificate in Cert:\CurrentUser\My)
       TABLEF_TIMESTAMP_URL (default: http://timestamp.digicert.com)
#>
param(
	[string]$Tag,
	[switch]$SkipBuild
)
$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')

$Exe = 'build/bin/TableF.exe'
$Zip = 'build/bin/TableF-windows-amd64.zip'
$TimestampUrl = if ($env:TABLEF_TIMESTAMP_URL) { $env:TABLEF_TIMESTAMP_URL } else { 'http://timestamp.digicert.com' }

# The certificate, like the Developer ID identity in the macOS keychain.
$certs = Get-ChildItem Cert:\CurrentUser\My -CodeSigningCert |
	Where-Object { $_.NotAfter -gt (Get-Date) -and $_.HasPrivateKey }
if ($env:TABLEF_SIGN_THUMBPRINT) {
	$certs = $certs | Where-Object Thumbprint -eq $env:TABLEF_SIGN_THUMBPRINT
}
$cert = $certs | Sort-Object NotAfter -Descending | Select-Object -First 1
if (-not $cert) {
	Write-Error 'No valid code-signing certificate in Cert:\CurrentUser\My.'
}

$signtool = (Get-Command signtool.exe -ErrorAction SilentlyContinue).Source
if (-not $signtool) {
	$signtool = Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin\*\x64\signtool.exe" -ErrorAction SilentlyContinue |
		Sort-Object FullName -Descending | Select-Object -First 1 -ExpandProperty FullName
}
if (-not $signtool) {
	Write-Error 'signtool.exe not found; install the Windows SDK.'
}

New-Item -ItemType Directory -Force build/bin | Out-Null
if ($Tag) {
	Write-Host "==> Downloading the unsigned build from release $Tag"
	$tmp = Join-Path ([IO.Path]::GetTempPath()) "tablef-$([guid]::NewGuid())"
	New-Item -ItemType Directory $tmp | Out-Null
	gh release download $Tag --pattern 'TableF-windows-amd64.zip' --dir $tmp
	if ($LASTEXITCODE) { throw "gh release download failed" }
	Expand-Archive (Join-Path $tmp 'TableF-windows-amd64.zip') -DestinationPath $tmp -Force
	Copy-Item (Join-Path $tmp 'TableF.exe') $Exe -Force
	Remove-Item $tmp -Recurse -Force
} elseif (-not $SkipBuild) {
	Write-Host '==> Building'
	wails build -clean -platform windows/amd64 -trimpath -ldflags '-s -w'
	if ($LASTEXITCODE) { throw 'wails build failed' }
}
if (-not (Test-Path $Exe)) { Write-Error "$Exe not found." }

Write-Host "==> Signing as $($cert.Subject)"
& $signtool sign /sha1 $cert.Thumbprint /fd sha256 /tr $TimestampUrl /td sha256 /d TableF $Exe
if ($LASTEXITCODE) { throw 'signtool sign failed' }
& $signtool verify /pa /v $Exe | Out-Null
if ($LASTEXITCODE) { throw 'signtool verify failed' }
$sig = Get-AuthenticodeSignature $Exe
if ($sig.Status -ne 'Valid') { throw "Signature is not valid: $($sig.Status) $($sig.StatusMessage)" }

Write-Host '==> Packing'
Remove-Item $Zip -ErrorAction SilentlyContinue
Compress-Archive -Path $Exe -DestinationPath $Zip

if ($Tag) {
	Write-Host "==> Replacing the unsigned zip on release $Tag"
	gh release upload $Tag $Zip --clobber
	if ($LASTEXITCODE) { throw 'gh release upload failed' }
}
Write-Host "==> Done: $Zip"
