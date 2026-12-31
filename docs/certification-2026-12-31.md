# Preview verification — 31 December 2026

M9–M16 are published on `main`. The overdue M16 batch was pushed on 31 December
at `f7d6015684be156473cce8880f99e160eb99a4c1`; its five author dates remain
30 December as requested. The other seven batches were already published.
No commit dates or published history were rewritten during this continuation.

This record replaces the earlier pending-CI statements for the specific checks
below. It certifies the documented preview subset, not every feature of Go,
ECMAScript or PCRE2. [Machine-readable evidence](evidence/2026-12-31.json) records
the exact heads, job IDs, outcomes and toolchain versions.

| Check | Observed result | GitHub evidence |
|---|---|---|
| Quality | Windows/Linux/macOS tests, vet, build, CGO race, parser fuzz smoke and command/version smoke passed | [quality](https://github.com/theshantanujoshi/anchor/actions/runs/52935139172) |
| Native PCRE2 | Required Node/Python runtime tests and standalone C span oracle passed on Windows/Linux/macOS | [native PCRE2](https://github.com/theshantanujoshi/anchor/actions/runs/52935139211) |
| Playground | Linux Chromium E2E, Unicode captures, trace/errors/limits/cancel, keyboard/mobile layout and axe checks passed | [playground](https://github.com/theshantanujoshi/anchor/actions/runs/52935139240) |
| Packages | Six OS/architecture archives built with checksums/licenses; native amd64 installs and all three commands passed on Windows/Linux/macOS | [review packages](https://github.com/theshantanujoshi/anchor/actions/runs/52934828808) |
| Measurements | Allocation gate and five-sample workload/native cold/warm benchmarks passed; raw results archived | [measurements](https://github.com/theshantanujoshi/anchor/actions/runs/52934833242) |

The package/measurement runs use `f7d6015`. The quality/browser/native runs use
`279955d`, which only changes the oracle build script and CI matrix. The Go
library, commands, runtime bridges and embedded playground assets are identical
between these heads. Go 1.26.2, Node 24.19.0 and native PCRE2 10.47 through
python-pcre2 0.7.1 are pinned; Node's Unicode version is 17.0.

The first final-head native run failed at the macOS oracle link step: Zig could
not resolve SDK C-library symbols. The correction uses `xcrun --sdk macosx
clang` on macOS and retains Zig elsewhere. The matrix no longer cancels other
platforms after one failure. All three corrected jobs passed. This is a test
toolchain fix; no matching behavior changed.

## Installation evidence

The package workflow stores `anchor-review-packages`, containing six archives
and SHA256SUMS, as a GitHub Actions artifact. These are review packages, not a
GitHub Release or signed distribution. Jobs verify every archive checksum and
run the installed CLI, LSP and playground version commands on native amd64
Windows/Linux/macOS runners. ARM64 archives are cross-built; this does not prove
every ARM64 runtime/optional dependency combination.

A separate Windows smoke used an empty module cache and installed all three
commands from the public canonical module at `f7d6015684be`, without a local
`replace`. The CLI matched successfully and both companion commands ran. The
resolved pseudo-version was `v0.0.0-20261220173600-f7d6015684be`; its timestamp
comes from the preserved committer date, independently of contribution author
dates. This proves that revision is retrievable, not a stable version promise.

```powershell
go install github.com/theshantanujoshi/anchor/cmd/regex@f7d6015684be
go install github.com/theshantanujoshi/anchor/cmd/anchor-lsp@f7d6015684be
go install github.com/theshantanujoshi/anchor/cmd/anchor-playground@f7d6015684be
```

Optional Node/Python runtimes remain separate installations as described in
[installation](releases.md). The base commands do not silently download them.

## Remaining gates

The previous absence of remote race/platform/install evidence is resolved for
the jobs above. The local Windows Zig race linker failure remains historical;
the real Windows CGO race job passed with its hosted toolchain.

The broader independent PCRE2 error/limit corpus, manual editor/screen-reader
validation and execution of the full ARM64 package matrix remain open. NFA-only
history/trace, literal-only streaming, explicit native-profile exclusions and
deferred specialized features retain their documented boundaries. Automated
accessibility and selected examples do not certify those broader claims.

Stable release stays **HOLD** pending those scoped acceptance items and a
separate release decision. No stable tag, registry upload, hosted deployment or
signing action was performed. Review artifact creation is the only packaging
publication covered by this verification.
