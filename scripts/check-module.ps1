$ErrorActionPreference='Stop'
$taskModule=(& go list -m).Trim()
if ($taskModule -ne 'github.com/theshantanujoshi/anchor') { throw 'Unexpected module path' }
& go test ./tests -run TestExternalModuleInstallation -count=1
if ($LASTEXITCODE -ne 0) { throw 'External module import failed' }
& go run ./cmd/regex version
if ($LASTEXITCODE -ne 0) { throw 'CLI metadata unavailable' }
