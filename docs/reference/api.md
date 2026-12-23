# Go API reference

The canonical module/import path is `github.com/theshantanujoshi/anchor`.
The Go package name remains `regex`; callers may alias it as `anchor`.
A stable versioned release is not published yet.

## Entry points

| API | Result |
|---|---|
| `Parse(string, Options)` | AST and error |
| `Analyze(string, Options)` | Report and error; no NFA allocation or execution |
| `Compile(string, CompileOptions)` | Reusable `*Pattern` and error |
| `Pattern.Search(string)` | `*Match`, error; nil/nil means no match |
| `Pattern.Match(string)` | Full-string acceptance, error |
| `Pattern.Backend()` | Selected `EngineMode` |
| `Pattern.Policy()` | Selected `MatchPolicy` |
| `Pattern.GroupNames()` | Copy of name-to-index map |
| `Pattern.NamedCapture(*Match, string)` | Capture and slot-existence boolean |

Only use a Pattern returned by successful Compile; its zero value is not a
compiled pattern. Supply NamedCapture with a result from that Pattern.

## Options

`Options` aliases parser.Options: Dialect, MaxPatternBytes, MaxDepth. Empty
Dialect selects Project (`project-v1`); Baseline is `baseline-v1`. Zero limits
select defaults; negative limits fail. The legacy parser.New entry point keeps
baseline syntax and does not impose the new parser limits.

`CompileOptions` contains Parse (Options), Engine, Policy, and Timeout.
Empty Engine selects Auto; empty Policy selects Longest. Constants are Auto,
NFA, Advanced, Longest, and First. Timeout is examined only on the advanced route;
zero selects the default. Unsupported profile names fail before execution.

## Results and diagnostics

Match contains Start, End, and Captures. Capture contains Start and End. All
public spans are half-open UTF-8 byte offsets. Captures[0] is the whole match;
unmatched slots are -1,-1. Match returns no capture data, only acceptance.

Report fields describe dialect, sorted features, capture group count,
capture-result availability, NFA eligibility, estimated states, match policy,
and a reason. AdvancedEligible and AdvancedReason describe the supported
advanced adapter under First policy, including lowering and pattern-size limits.
A syntactically valid but ineligible pattern yields a report, not a parse error.
Eligibility does not promise completion within the input/time budgets and does
not certify an external dialect.

Lookaround captures can lie outside the whole-match span. Lookbehind uses the
right-to-left capture behavior described in [syntax](../syntax.md).
`unsupported_lookbehind_width` rejects variable or over-budget lookbehind bodies;
their AST and analysis remain available without execution.

Diagnostic supports `errors.As` and contains Code, Start, End, and Message.
ExecutionError supports `errors.As` and contains Code, including input_limit,
invalid_utf8, execution_limit, incompatible_policy, and unsupported_feature.
Other compiler/backend errors may be ordinary errors: always handle the returned
error, rather than assuming all failures share one concrete type. Backend timeout
messages are sanitized so they do not echo complete input text.

## Limits

| Constraint | Current value |
|---|---|
| Default parser pattern size | 4096 bytes; adjustable in Options |
| Default group nesting | 128; adjustable in Options |
| Repetition bound | 1000 |
| NFA state expansion | 100000 states, checked before allocation |
| Compiler recursion guard | Depth greater than 4096 rejected |
| Public match/search input | Valid UTF-8, at most 1 MiB |
| Advanced emitted pattern | 4096 bytes, including full-match wrapper |
| Advanced timeout | Default 100 ms; positive and at most one second |

Translation may expand a short source pattern. Limits constrain specific stages;
they are not a total heap bound. Advanced timeout uses a coarse internal clock
and may overshoot. Context-aware APIs check NFA input positions and kill Node processes; regexp2
cancellation remains bounded by its coarse configured timeout. Go standard
matching checks context before/after its bounded call. NFA search carries starts
in one pass. See iteration.md and search-performance.md for the precise limits.

Compiled patterns can be reused concurrently without mutation. Each search
returns independent capture results. Concurrency tests pass; race-instrumented
verification requires CGO and remains outstanding in the current environment.


## Additional APIs

Options also contains UnicodeFold and external-profile Flags. CompileOptions
contains CaptureHistory (currently rejected explicitly). GoStandard and
JavaScript identify certified external execution routes; PCRE2 remains parse-only.
SearchContext and MatchContext accept context.Context. Iterator / FindAll use
IterationOptions; Replace / ReplaceFunc use ReplaceOptions and an explicit
TemplateDialect; Split uses SplitOptions. See the dedicated iteration,
replacement, and split references for limits and zero-width rules.
parser.ParseDocument returns schema-versioned JSON AST. explain.Describe,
lint.Check, compat.Check and compat.Translate are deterministic tooling APIs.
The complete preview compatibility/error policy is in ../api.md.
