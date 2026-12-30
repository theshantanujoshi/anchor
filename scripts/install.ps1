param(
 [Parameter(Mandatory=$true)][string]$Archive,
 [Parameter(Mandatory=$true)][string]$Checksums,
 [Parameter(Mandatory=$true)][string]$Destination
)
$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.IO.Compression.FileSystem
$archivePath=(Resolve-Path -LiteralPath $Archive).Path
$archiveName=[IO.Path]::GetFileName($archivePath)
$line=@(Get-Content -LiteralPath $Checksums | Where-Object { $_ -match ('^[0-9a-fA-F]{64}  '+[regex]::Escape($archiveName)+'$') })
if ($line.Count -ne 1) { throw 'Missing or duplicate checksum' }
$expected=$line[0].Substring(0,64)
if ((Get-FileHash -LiteralPath $archivePath -Algorithm SHA256).Hash -ne $expected) { throw 'Checksum mismatch' }
$target=[IO.Path]::GetFullPath($Destination)
$prefix=$target.TrimEnd([IO.Path]::DirectorySeparatorChar)+[IO.Path]::DirectorySeparatorChar
$zip=[IO.Compression.ZipFile]::OpenRead($archivePath)
try {
 foreach ($entry in $zip.Entries) {
  $resolved=[IO.Path]::GetFullPath((Join-Path $target $entry.FullName))
  if (-not $resolved.StartsWith($prefix,[StringComparison]::OrdinalIgnoreCase)) { throw 'Archive escapes destination' }
 }
} finally { $zip.Dispose() }
New-Item -ItemType Directory -Force $target | Out-Null
Expand-Archive -LiteralPath $archivePath -DestinationPath $target -Force
Write-Output "Installed verified archive to $target"
