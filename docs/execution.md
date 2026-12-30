# Compiling and executing patterns

The root package exposes `Compile(pattern, CompileOptions)` returning a reusable
Pattern. `Search` returns a match's half-open UTF-8 byte span, or nil for no
match; `Match` checks the entire input. Both return execution errors separately
from no-match. `Backend()` and `Policy()` identify the selected executor and
semantics. Input must be valid UTF-8 and at most 1 MiB.

`Pattern.GroupNames()` returns a copy of the name-to-index map.
`Pattern.NamedCapture(match, name)` retrieves a slot from that pattern's Search
result. An unknown name or nil result returns false. An unmatched declared group
returns the capture `{-1,-1}` and true. Named groups lower as numbered groups so
backend-native named-group numbering cannot change the project numbering.

Default policy is leftmost-longest, executed by the Thompson NFA. Explicit
leftmost-first uses an ordered Thompson NFA for regular patterns and the
advanced backend for lookahead and fixed-width lookbehind. Explicit advanced mode can also run regular
patterns with first policy. Advanced plus longest is rejected; forced NFA
rejects advanced constructs. Syntax errors and NFA compilation failures never cause
automatic fallback. Lookaround requires explicit first policy. Lookbehind widths
are measured in runes and validated before backend compilation; see
[syntax](syntax.md) for supported widths and capture direction.

Ordered NFA execution preserves alternative order and greedy quantifiers using
priority-ordered state sets. It does not backtrack. Search carries ordered starts in a single pass; complexity includes states,
transitions and capture copying. See [measurements](search-performance.md). Search returns numbered capture spans, including group zero. Unmatched groups use -1,-1; empty groups have equal nonnegative offsets. Longest ties retain the first prioritized capture path.

Advanced compilation translates the AST: shorthand classes become explicit
ranges. Scoped flags resolve to shared ASCII classes and explicit LF assertions;
dot includes newline by default and absolute escapes never become line anchors. Source is
never passed unchecked to regexp2. Groups preserve numbering through lowering. Nullable loops containing captures
are rejected on the advanced route because its final-capture behavior differs
from the project semantics. The NFA supports these loops.

Advanced matching uses a mandatory approximate timeout (default 100 ms, maximum
1 second). This is not a hard deadline or context cancellation. Compiled backend
source is limited to 4096 bytes, including full-match wrappers. Translation can
expand input, so some valid project patterns exceed that limit. Such failures
are explicit. ECMAScript uses optional Node with a killed-process budget; PCRE2 is
parse/analyze-only in pcre2-10.49; the separate optional pcre2-10.47 profile uses
an isolated native interpreter with match/depth/heap limits. Go profile uses
go-standard. See the dialect references.

CLI examples:

```powershell
go run ./cmd/regex search --dialect project-v1 --policy leftmost-first 'foo(?=bar)' foobar
go run ./cmd/regex match --dialect project-v1 --policy leftmost-first 'a|ab' ab
go run ./cmd/regex search --dialect project-v1 --engine nfa 'a{2,4}' xaaay
```

CLI defaults to baseline syntax; the new library API defaults to project syntax.
The inspect command describes AST features and NFA eligibility; it currently
reports project advanced eligibility and independent execution/backend support.
Compile still validates the requested policy, engine, and budgets.

Lazy repetition is supported by both engines under first policy. Longest policy
rejects lazy patterns with incompatible_policy. Word-boundary assertions remain
on the NFA under auto routing; advanced translation uses explicit ASCII checks
so backend Unicode defaults cannot change boundary behavior.
