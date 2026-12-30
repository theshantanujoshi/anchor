param([string]$Version = 'v0.1.0-preview', [string]$Output = '.artifacts/release')
$ErrorActionPreference = 'Stop'
if ($Version -notmatch '^[A-Za-z0-9._-]+$') { throw 'Invalid version label' }
$revision = (& git rev-parse HEAD).Trim()
if ($LASTEXITCODE -ne 0) { throw 'Cannot read revision' }
$releaseRoot = [System.IO.Path]::GetFullPath((Join-Path (Get-Location) $Output))
$archiveRoot = Join-Path $releaseRoot 'archives'
New-Item -ItemType Directory -Force $archiveRoot | Out-Null
$savedGoOS = $env:GOOS
$savedGoArch = $env:GOARCH
$savedCGO = $env:CGO_ENABLED
try {
  foreach ($target in @('windows/amd64','windows/arm64','linux/amd64','linux/arm64','darwin/amd64','darwin/arm64')) {
    $parts = $target.Split('/')
    $env:GOOS = $parts[0]; $env:GOARCH = $parts[1]; $env:CGO_ENABLED = '0'
    $name = "anchor-$Version-$($parts[0])-$($parts[1])"
    $stage = Join-Path $releaseRoot $name
    New-Item -ItemType Directory -Force $stage | Out-Null
    foreach ($command in @('regex','anchor-lsp','anchor-playground')) {
      $binaryName = $command
      if ($parts[0] -eq 'windows') { $binaryName += '.exe' }
      & go build -trimpath -ldflags "-X main.version=$Version -X main.commit=$revision" -o (Join-Path $stage $binaryName) "./cmd/$command"
      if ($LASTEXITCODE -ne 0) { throw "Build failed: $target $command" }
    }
    Copy-Item -LiteralPath LICENSE,README.md,THIRD_PARTY_LICENSES.md -Destination $stage
	Copy-Item -LiteralPath licenses -Destination $stage -Recurse -Force
    Copy-Item -LiteralPath docs/releases.md -Destination (Join-Path $stage 'INSTALL.md')
    if ($parts[0] -eq 'windows') {
      Compress-Archive -Path (Join-Path $stage '*') -DestinationPath (Join-Path $archiveRoot "$name.zip") -Force
    } else {
      & tar -czf (Join-Path $archiveRoot "$name.tar.gz") -C $stage .
      if ($LASTEXITCODE -ne 0) { throw "Archive failed: $target" }
    }
  }
  $lines = Get-ChildItem -LiteralPath $archiveRoot -File | Where-Object Name -ne 'SHA256SUMS' | Sort-Object Name | ForEach-Object {
    $digest = (Get-FileHash -LiteralPath $_.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
    "$digest  $($_.Name)"
  }
  $lines | Set-Content -LiteralPath (Join-Path $archiveRoot 'SHA256SUMS') -Encoding ascii
} finally {
  $env:GOOS = $savedGoOS; $env:GOARCH = $savedGoArch; $env:CGO_ENABLED = $savedCGO
}
