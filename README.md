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
uses Node v24.19.0 with explicit UTF-16 mapping; `pcre2-10.49` is native
**parse/analyze-only**. PCRE2 execution and production DFA integration were
research-gate deferrals, not shipped capabilities.

Tools include versioned JSON AST, deterministic explanations/lint, bounded
iteration, replacement, split, conservative translation, and single-pass NFA
search. See the [evidence/support matrix](docs/compatibility.md),
[public contract](docs/api.md), [release checks](docs/releases.md), and
[roadmap outcomes](tasks/progress.md). No stable package release is published;
remote race/platform jobs remain pending scheduled pushes.

The canonical module is `github.com/theshantanujoshi/anchor`; the executable
is named `regex`.
Use the source checkout for now. No canonical published module installation is
promised until the module path is migrated.

## Development

```powershell
go test ./... -timeout 30s
go build ./...
go vet ./...
```

Race testing requires a working CGO-enabled toolchain. It has not been certified
in the current development environment. CI is configured for CGO race checks and all supported platforms. Optional native
tests skip without their runtimes locally; CI requires them explicitly. Install
Node v24.19.0 and run `npm ci --ignore-scripts --prefix runtimes` for those tests.

## Attribution

MIT licensed. Preserve the upstream [LICENSE](LICENSE). See
[upstream provenance](docs/upstream.md) and the
[advanced-backend decision](docs/decisions/hybrid-backend.md).
