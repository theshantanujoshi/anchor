# M9–M16 implementation audit

Implementation date: 20 December 2026. These milestones deliver a local preview,
with the boundaries below. They do not approve stable v1 or claim remote jobs
have passed. The task checklist preserves outstanding acceptance gates.

| Milestone | Delivered locally | Limits and evidence |
|---|---|---|
| M9 | Adversarial audit, universal-class fix, structured diagnostics, canonical module migration | preview_audit_test.go; CLI tests; external temporary-module install smoke |
| M10 | Separate native PCRE2 10.47 interpreter with real spans and match/depth/heap/cancellation limits | Adapter/contract tests and independent C comparison pass on Windows; platform certification open |
| M11 | UTF-16 state/lone surrogates, native v sets, opt-in bounded Node workers/cache | Independent Node24.19.0/Unicode17.0 fixtures, pool cancellation/recycling tests |
| M12 | ASCII/Go-SimpleFold project references, selected-path bounded NFA history, scoped specialized native examples | Assertion/scoped/repeated/Unicode reference contracts; native history and broad specialized certification excluded |
| M13 | Lossless editing/recovery, actual NFA traces, project/Go stdio LSP | Half-open byte/UTF-16 conversion, stale edits, cancellation and protocol tests; manual editor validation open |
| M14 | Literal-only reader streaming, bounded per-record file/stdin scan, Go/JS replacement adapters | Chunk partitions, CRLF/multibyte locations, JSONL/text, independent Go/Node substitutions |
| M15 | Explicit bounded NFA compile cache, opt-in mandatory literal prefix, reproducible benchmarks/allocation gate | Concurrent reuse/eviction and optimized/unoptimized differential tests; no universal speed claim |
| M16 | Offline loopback playground, three packaged commands, checksums/install helper, release audit | Chrome E2E/axe/keyboard/390px layout, six-target builds, clean Windows archive install |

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
module consumer uses the canonical import with a local replacement; public proxy
availability is not inferred from it.

The attempted local Windows race build failed at the external linker, before
test execution, because the Zig toolchain could not resolve Windows synchronization
imports. This is an unverified gate, not a passing race run. Windows/Linux/macOS
race/native/oracle/install workflows are configured but have no observed remote
results for this unpublished implementation. ARM64 targets are cross-built,
not claimed runtime-tested. Automated accessibility does not replace manual
screen-reader/editor integration validation.

**Stable release decision: hold.** Await passing remote platform/race/native/
install evidence, the remaining specialized/limit certification scope and a
separate reviewed publication decision. No tags, registry packages, hosted
deployment or signing credentials are created by milestone completion.

## Publication

The original immutable push chain through 22 December is preserved. M9–M16
are local commits on feature/m9-m16; their scheduled publication uses four
commits per milestone, with a fifth final audit commit for M16. Existing
23–30 December jobs are changed from implementation to push-only execution at
09:00 Asia/Kolkata. Exact predecessor/target SHAs and ordered commits live in
the private `.git/anchor-m9-m16/publication.json` plan.

scripts/push-milestone.ps1 rejects early runs, changed script/origin, altered
commit lists and unexpected remote predecessors. Already-published batches are
idempotent. It only fast-forwards the named target to main; it does not create
features, force-push, change commit dates or publish later batches early. Local
scheduled execution requires this machine and checkout to remain available.
