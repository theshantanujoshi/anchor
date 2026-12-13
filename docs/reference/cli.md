# CLI reference

Run `go run ./cmd/regex <command> [flags] <pattern> [input]` from the checkout.
Flags must precede positional arguments. Use `--` before a pattern starting with
`-`. Quote patterns to prevent shell expansion. The executable name is `regex`.

| Command | Arguments | Output |
|---|---|---|
| `help` | None | Usage |
| `tokens` | Pattern | Token names, ending in EOF |
| `parse` | Pattern | Text AST |
| `inspect` | Pattern | JSON feature and NFA capability report |
| `match` | Pattern, input | `match` or `no match` |
| `search` | Pattern, input | `found: "..."` or `no match` |

| Flag | Default | Values and applicability |
|---|---|---|
| `--dialect` | `baseline-v1` | `baseline-v1`, `project-v1`; all pattern commands |
| `--engine` | `auto` | `auto`, `nfa`, `advanced`; match/search |
| `--policy` | `leftmost-longest` | `leftmost-longest`, `leftmost-first`; match/search |
| `--timeout` | `100ms` | Go duration; advanced match/search only |

Execution flags are parsed but ignored by tokens, parse, and inspect. Inspect
reports current NFA eligibility and its longest-policy description; it does not
certify an advanced route. Tokens only lexes and does not enforce all parser
validation or parser resource limits. Parse emits text, not JSON AST.

Successful commands and no-match return exit code 0. Application errors return
1; flag parsing errors return 2. A `go run` wrapper can itself return 1 for a
child's nonzero exit, so use the built binary when exact exit codes matter.
Diagnostics are not yet uniform across streams: parse errors and usage may be
written to stdout, while compilation/execution errors use stderr. Extra positional
arguments are currently ignored; callers should supply exactly those listed.

There is no CLI capture-result or JSON-match output yet. Use the Go API for
numbered/named capture spans. See the [syntax reference](../syntax.md).
