param(
  [Parameter(Mandatory=$true)][ValidateSet('M9','M10','M11','M12','M13','M14','M15','M16')][string]$Milestone,
  [string]$Repository = 'D:\regex',
  [switch]$DryRun
)
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $Repository
$planPath = (& git rev-parse --git-path anchor-m9-m16/publication.json).Trim()
if ($LASTEXITCODE -ne 0) { throw 'Cannot locate publication plan' }
$plan = Get-Content -LiteralPath $planPath -Raw | ConvertFrom-Json
$entries = @($plan.batches | Where-Object milestone -eq $Milestone)
if ($entries.Count -ne 1) { throw 'Unknown or duplicate milestone' }
$entry = $entries[0]
if ([DateTimeOffset]::Now -lt [DateTimeOffset]::Parse($entry.runAt)) { throw 'Milestone is not due yet' }
if ($entry.target -notmatch '^[0-9a-f]{40}$' -or $entry.previous -notmatch '^[0-9a-f]{40}$') { throw 'Invalid immutable commit plan' }
$scriptBlob = (& git hash-object --path scripts/push-milestone.ps1 scripts/push-milestone.ps1).Trim()
if ($LASTEXITCODE -ne 0 -or $scriptBlob -ne $plan.scriptBlob) { throw 'Publication script changed; stop for review' }
$remoteUrl = (& git remote get-url origin).Trim()
if ($LASTEXITCODE -ne 0 -or $remoteUrl -ne 'https://github.com/theshantanujoshi/anchor.git') { throw 'Origin changed; stop for review' }
& git cat-file -e "$($entry.target)^{commit}"
if ($LASTEXITCODE -ne 0) { throw 'Scheduled target is unavailable' }
$commits = @(& git rev-list --reverse "$($entry.previous)..$($entry.target)")
if ($LASTEXITCODE -ne 0 -or $commits.Count -lt 4 -or $commits.Count -gt 5 -or ($commits -join ',') -ne ($entry.commits -join ',')) { throw 'Commit batch differs from approved plan' }
& git merge-base --is-ancestor $entry.previous $entry.target
if ($LASTEXITCODE -ne 0) { throw 'Scheduled commits are not a fast-forward chain' }
& git fetch --no-tags origin main
if ($LASTEXITCODE -ne 0) { throw 'Fetch failed' }
$remoteHead = (& git rev-parse refs/remotes/origin/main).Trim()
& git merge-base --is-ancestor $entry.target $remoteHead
if ($LASTEXITCODE -eq 0) { Write-Output 'Milestone already published; no push needed'; exit 0 }
if ($remoteHead -ne $entry.previous) { throw 'Remote main differs from expected predecessor; stop without force pushing' }
if ($DryRun) { Write-Output "Would push $($entry.target) to origin/main"; exit 0 }
& git push origin "$($entry.target):refs/heads/main"
if ($LASTEXITCODE -ne 0) { throw 'Push failed; no history rewrite attempted' }
Write-Output "Published $Milestone ending at $($entry.target)"
