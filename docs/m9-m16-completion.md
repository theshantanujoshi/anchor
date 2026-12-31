# M9–M16 implementation audit

Implementation date: 20 December 2026; publication and verification update:
31 December 2026. These milestones deliver the published preview with the
boundaries below. [Remote verification](certification-2026-12-31.md) records
passing platform/race/native/browser/install jobs. Stable v1 is not approved;
the task checklist preserves the remaining acceptance gates.

| Milestone | Delivered locally | Limits and evidence |
|---|---|---|
| M9 | Adversarial audit, universal-class fix, structured diagnostics, canonical module migration | preview_audit_test.go; CLI tests; external temporary-module install smoke |
| M10 | Separate native PCRE2 10.47 interpreter with real spans and match/depth/heap/cancellation limits | Required native tests and independent C span comparison pass on Windows/Linux/macOS; broader error/limit corpus open |
| M11 | UTF-16 state/lone surrogates, native v sets, opt-in bounded Node workers/cache | Independent Node24.19.0/Unicode17.0 fixtures, pool cancellation/recycling tests |
| M12 | ASCII/Go-SimpleFold project references, selected-path bounded NFA history, scoped specialized native examples | Assertion/scoped/repeated/Unicode reference contracts; native history and broad specialized certification excluded |
| M13 | Lossless editing/recovery, actual NFA traces, project/Go stdio LSP | Half-open byte/UTF-16 conversion, stale edits, cancellation and protocol tests; manual editor validation open |
| M14 | Literal-only reader streaming, bounded per-record file/stdin scan, Go/JS replacement adapters | Chunk partitions, CRLF/multibyte locations, JSONL/text, independent Go/Node substitutions |
| M15 | Explicit bounded NFA compile cache, opt-in mandatory literal prefix, reproducible benchmarks/allocation gate | Concurrent reuse/eviction and optimized/unoptimized differential tests; no universal speed claim |
| M16 | Offline loopback playground, three packaged commands, checksums/install helper, release audit | Browser E2E/axe/keyboard/mobile, six-target builds and native amd64 installs on three OSes pass |

The native execution profile is deliberately `pcre2-10.47`, separate from
`pcre2-10.49` parse-only. The Python binding is 0.7.1, hash-locked, JIT disabled,
and enables ALT_BSUX alongside UTF/UCP/LF. A standalone C oracle built from the
pinned PCRE2 sources compares vectors independently of the binding. Go and
Node reference programs/fixtures independently certify their selected adapters.

The final fresh-context review found worker wake/recycling failures, leading-zero
JS replacement behavior, invalid group-zero panic, oversized source backing
retention in the compile cache and inclusive LSP token ends. Reproductions failed
before fixes; regression tests now pass. The cache owns bounded source strings,
and queued workers pass the same age/request checks as immediately idle workers.

## Verification and release decision

Local verification includes full Go tests with optional Node/PCRE2/oracle
dependencies explicitly required, build, vet, focused regression tests, browser
E2E/accessibility, six-platform packaging and checksum-verified Windows install.
Version smoke covers regex, anchor-lsp and anchor-playground. The clean external
consumer test uses a local replacement. A separate 31 December smoke installed
all three commands from the public module at f7d6015684be with an empty module
cache and no replacement; the commands ran successfully.

The attempted local Windows race build failed at the external linker, before
test execution, because the Zig toolchain could not resolve Windows synchronization
imports. That local attempt did not execute tests. The hosted Windows/Linux/macOS
CGO race jobs now pass, as do the native/oracle jobs and amd64 install matrix;
see [the observed run links](certification-2026-12-31.md). ARM64 archives are
cross-built, not certified across a full install/runtime matrix. Automated
accessibility does not replace manual screen-reader/editor integration checks.

**Stable release decision: hold.** Remote evidence for the documented matrix is
now available. Broader specialized/independent-limit conformance, manual
integration and full ARM64 installation remain separate gates, followed by a
reviewed release decision. No tags, registry packages, hosted deployment or
signing action was performed.

## Publication

The original push chain through 22 December is preserved. All 33 M9–M16 commits
are published: four each for M9–M15 and five for M16. On 23 December the user
authorized correcting their author dates to 23–30 December; committer metadata
and source trees were preserved, and all dependent scheduled SHAs were updated.
M16's scheduled job failed; its exact overdue target was fast-forwarded to main
on 31 December at f7d6015684be156473cce8880f99e160eb99a4c1. Its author dates remain
30 December. No further date rewrite occurred. The private publication plan and
backup refs retain the exact history and receipts.

scripts/push-milestone.ps1 rejects early runs, changed script/origin, altered
commit lists and unexpected remote predecessors. Already-published batches are
idempotent. It only fast-forwards the named target to main; it does not create
features, force-push, change commit dates or publish later batches early. Local
scheduled execution requires this machine and checkout to remain available.
The completed failed M16 job is now disabled; no milestone push remains pending.
