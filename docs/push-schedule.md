# Authorized staged publication

The remaining work is 28 meaningful commits, ordered by roadmap tasks 21-48.
Author and committer dates are both assigned in the local commit objects at
08:56, 08:57, 08:58 and 08:59 Asia/Kolkata on each batch date. This explicitly
changes the metadata of these unpublished commits only; existing origin/main
history is retained. GitHub push timestamps are assigned by GitHub when a push
actually reaches the server, not by local Git metadata.

| Batch | Date | Commits | Push time (Asia/Kolkata) |
|---|---|---|---|
| 1 | 16 December 2026 | Tasks21-24 | 09:00 |
| 2 | 17 December 2026 | Tasks25-28 | 09:00 |
| 3 | 18 December 2026 | Tasks29-32 | 09:00 |
| 4 | 19 December 2026 | Tasks33-36 | 09:00 |
| 5 | 20 December 2026 | Tasks37-40 | 09:00 |
| 6 | 21 December 2026 | Tasks41-44 | 09:00 |
| 7 | 22 December 2026 | Tasks45-48 | 09:00 |

The local private plan .git/anchor-push-plan.json records immutable SHA endpoints,
expected predecessors and original/new mappings. Scheduled tasks execute
scripts/push-batch.ps1 for the corresponding batch. The script refuses early
runs, changed origins, missing targets, or a divergent remote main. Already
published targets are idempotent no-ops. It never force-pushes, resets branches,
or publishes later local commits accidentally. If an earlier batch fails, later
ones stop on the unexpected predecessor and require review instead of rewriting
history. T3 and this environment, repository, and GitHub credentials must be
available for execution; successful registration is not a guarantee of future
network/host availability. Task registration receipts are kept locally with the
private plan. No new commits are pushed during implementation.
