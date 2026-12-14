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

Implemented: strict project and baseline syntax profiles, bounded repetitions,
noncapturing and named groups, lazy quantifiers, ASCII word boundaries,
positive/negative lookahead, fixed-width lookbehind, diagnostics, AST
printing, capability inspection, full matching, and substring search.

Project syntax supports `i` (ASCII folding), `m` (LF line anchors), and `s`
(dot-all) directives and scoped groups. See [syntax](docs/syntax.md) for defaults.
External Go/RE2, ECMAScript, and PCRE2 profiles remain planned. Variable-width
lookbehind, backreferences, replacement, and split are not implemented.
The [roadmap](tasks/plan.md) describes future work; it is not a support claim.

The module still declares `regex`; the executable is still named `regex`.
Use the source checkout for now. No canonical published module installation is
promised until the module path is migrated.

## Development

```powershell
go test ./... -timeout 30s
go build ./...
go vet ./...
```

Race testing requires a working CGO-enabled toolchain. It has not been certified
in the current development environment. Feature development has resumed locally. See the roadmap and progress log for
implemented work and current limitations.

## Attribution

MIT licensed. Preserve the upstream [LICENSE](LICENSE). See
[upstream provenance](docs/upstream.md) and the
[advanced-backend decision](docs/decisions/hybrid-backend.md).
