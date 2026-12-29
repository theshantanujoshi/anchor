param([int]$Count=5,[string]$Output='.artifacts/benchmarks.txt')
$ErrorActionPreference='Stop'
if ($Count -lt 1 -or $Count -gt 20) { throw 'Invalid sample count' }
New-Item -ItemType Directory -Force (Split-Path $Output) | Out-Null
& go version | Set-Content -LiteralPath $Output
& go env GOOS GOARCH | Add-Content -LiteralPath $Output
& go test ./benchmarks -run '^$' -bench . -benchmem -count $Count | Tee-Object -FilePath $Output -Append
if ($LASTEXITCODE -ne 0) { throw 'Workload benchmarks failed' }
& go test ./internal/native -run '^$' -bench Pool -benchmem -count $Count | Tee-Object -FilePath $Output -Append
if ($LASTEXITCODE -ne 0) { throw 'Native benchmarks failed' }
