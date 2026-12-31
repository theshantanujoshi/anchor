# Anchor

Anchor is a Go regex parser and hybrid matching library with a command-line tool.
It builds on [three-thirds/regex-parser](https://github.com/three-thirds/regex-parser),
retaining its lexer, recursive-descent parser, AST, and Thompson NFA foundations.

Regular patterns run on the NFA. Project lookahead and fixed-width lookbehind run through a bounded
advanced backend with explicit leftmost-first semantics. Numbered and named
capture results use UTF-8 byte offsets.

## Quick start

Use Go 1.26.2 or a compatible newer toolchain. From the checkout:

```powershell
go run ./cmd/regex search --dialect project-v1 'a{2,4}' xaaay
```

Expected output: `found: "aaa"`.

## Documentation

- [Tutorial: first pattern and capture](docs/tutorials/getting-started.md)
- [Choose an engine and policy](docs/how-to/choose-engine.md)
- [Use captures](docs/how-to/use-captures.md)
- [CLI reference](docs/reference/cli.md)
- [Go API reference](docs/reference/api.md)
- [Syntax reference](docs/syntax.md)
- [How hybrid execution works](docs/explanation/hybrid-execution.md)

## Project status

Project/baseline matching includes captures, greedy/lazy/bounded/possessive
repetition, ASCII or explicit Unicode folding, Unicode properties, scoped flags,
lookaround, exact references, and atomic groups under the documented routes.

Profiles: `go-1.26` uses the standard Go executor; `ecmascript-2025` optionally
uses Node v24.19.0 with UTF-16 state and Unicode sets; `pcre2-10.49` remains
**parse/analyze-only**. The optional `pcre2-10.47` profile supports bounded
native search/full matching with capture vectors. See the support matrix for
its explicit runtime, flags and certification boundaries.

Tools include versioned JSON AST, deterministic explanations/lint, bounded
iteration, replacement, split, conservative translation, and single-pass NFA
search. New tools include [lossless editing and an LSP](docs/editor.md), bounded
NFA histories/traces, literal streaming, file scanning, replacement dialects,
an explicit compile cache and a [local playground](docs/playground.md).
See the [evidence/support matrix](docs/compatibility.md),
[public contract](docs/api.md), [release checks](docs/releases.md), and
[roadmap outcomes](tasks/progress.md). All M9–M16 batches are published. The
[31 December verification](docs/certification-2026-12-31.md) records passing
cross-platform race/native tests, browser checks and package installations.
No stable package release is published; remaining release gates stay explicit.

The canonical module is `github.com/theshantanujoshi/anchor`; the executable
is named `regex`.
Use the source checkout, review archives or a pinned public-module revision.
Installation of all three commands from the public module has been verified;
see [installation](docs/releases.md) for the pinned commands and optional runtimes.

## Development

```powershell
go test ./... -timeout 180s
go build ./...
go vet ./...
```

Race testing requires a working CGO-enabled toolchain. Windows/Linux/macOS CI
race checks pass; the local Windows Zig race linker remains unsuitable. Optional
native tests skip without their runtimes locally; CI requires them explicitly. Install
Node v24.19.0 and run `npm ci --ignore-scripts --prefix runtimes` for those tests.

## Attribution

MIT licensed. Preserve the upstream [LICENSE](LICENSE). See
[upstream provenance](docs/upstream.md) and the
[advanced-backend decision](docs/decisions/hybrid-backend.md).
