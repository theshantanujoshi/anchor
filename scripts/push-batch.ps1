param(
  [Parameter(Mandatory=$true)][int]$Batch,
  [string]$Repository = 'D:\regex',
  [switch]$DryRun
)
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $Repository
$planPath = (& git rev-parse --git-path anchor-push-plan.json).Trim()
if ($LASTEXITCODE -ne 0) { throw 'Cannot locate repository plan' }
$plan = Get-Content -LiteralPath $planPath -Raw | ConvertFrom-Json
$entry = @($plan.batches | Where-Object { $_.batch -eq $Batch })
if ($entry.Count -ne 1) { throw 'Unknown or duplicate batch' }
$entry = $entry[0]
$due = [DateTimeOffset]::Parse($entry.runAt)
if ([DateTimeOffset]::Now -lt $due) { throw 'Batch is not due yet' }
if ($entry.target -notmatch '^[0-9a-f]{40}$' -or $entry.previous -notmatch '^[0-9a-f]{40}$') { throw 'Invalid commit plan' }
$remoteUrl = (& git remote get-url origin).Trim()
if ($remoteUrl -ne 'https://github.com/theshantanujoshi/anchor.git') { throw 'Origin changed; stop for review' }
& git cat-file -e "$($entry.target)^{commit}"
if ($LASTEXITCODE -ne 0) { throw 'Scheduled target is unavailable' }
& git fetch --no-tags origin main
if ($LASTEXITCODE -ne 0) { throw 'Fetch failed' }
$remoteHead = (& git rev-parse refs/remotes/origin/main).Trim()
& git merge-base --is-ancestor $entry.target $remoteHead
if ($LASTEXITCODE -eq 0) { Write-Output 'Batch already published; no push needed'; exit 0 }
if ($remoteHead -ne $entry.previous) { throw 'Remote main differs from expected predecessor; stop without force pushing' }
if ($DryRun) { Write-Output "Would push $($entry.target) to origin/main"; exit 0 }
& git push origin "$($entry.target):refs/heads/main"
if ($LASTEXITCODE -ne 0) { throw 'Push failed; no history rewrite attempted' }
Write-Output "Published batch $Batch ending at $($entry.target)"
