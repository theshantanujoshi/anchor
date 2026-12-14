# Choose an engine and match policy

Choose syntax first. CLI commands default to `baseline-v1`; the root Go API
uses `project-v1` when its parse options are zero. Select project syntax for
bounded repetition, captures, lookahead, and fixed-width lookbehind.

For regular expressions, use `auto`. Longest search chooses `ab` for `a|ab`
on `ab`; first search chooses `a`. Both policies use the NFA for regular syntax.

```powershell
go run ./cmd/regex search --dialect project-v1 --policy leftmost-longest 'a|ab' ab
go run ./cmd/regex search --dialect project-v1 --policy leftmost-first 'a|ab' ab
```

For lookahead or fixed-width lookbehind, select first policy:

```powershell
go run ./cmd/regex search --dialect project-v1 --policy leftmost-first --timeout 100ms 'foo(?=bar)' foobar
```

To require regular execution, pass `--engine nfa`. Unsupported constructs return
an error. To exercise advanced execution explicitly, use `--engine advanced`
with first policy. Advanced execution cannot implement longest policy.

In Go, set `CompileOptions.Engine`, `.Policy`, and `.Timeout`. Check compilation
errors before using the returned Pattern; inspect `Backend()` and `Policy()` to
see the selected route. Search errors are distinct from a nil no-match result.

Timeout applies only to advanced execution. Zero selects 100 ms; positive values
up to one second are accepted. Checks are approximate and can overshoot; this
is not immediate cancellation or a hard deadline. The NFA currently has no
per-call time budget. See [limits](../reference/api.md#limits).

To prefer the shortest repetition at the earliest match, use a lazy quantifier:

```powershell
go run ./cmd/regex search --dialect project-v1 --policy leftmost-first 'a+?' aaa
```

Expected output: `found: "a"`. Project lazy patterns require first policy.
