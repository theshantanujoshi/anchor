# Syntax profiles

`parser.Parse(pattern, parser.Options{})` selects `project-v1`.
`parser.New(pattern).Parse()` retains upstream compatibility; callers needing
limits with compatibility syntax select `baseline-v1` through Options.

Both profiles currently support literals, dot, alternation, concatenation,
ordinary groups, classes, ASCII shorthand classes outside brackets, anchors,
and simple greedy repetition. Empty patterns/groups/branches are rejected.
Project groups preserve capture numbering and byte source spans. Noncapturing
`(?:...)` groups preserve structure without taking a capture number. Baseline
groups retain the upstream AST behavior. Public Search returns numbered and named capture spans.

Project syntax rejects invalid UTF-8, unknown/trailing escapes, unclosed classes,
stacked quantifiers, and malformed bounds. Escaped brackets, braces, anchors,
and hyphens are literal. Within classes, escaped backslash, brackets, caret,
and hyphen are supported, along with documented control/hex/shorthand/property
class forms. Escaped hyphens never create ranges. Advanced repetition and
references require their explicit eligible route.
Positive `(?=...)` and negative `(?!...)` lookahead parse in project syntax
and execute through the advanced backend with explicit leftmost-first policy.
Positive lookahead retains captures from its successful assertion, even when
their spans extend beyond the consumed match. Successful negative lookahead
leaves its inner capture slots unmatched. Failed assertions and abandoned
alternatives roll back captures. Assertions consume no input; their choices
follow the pinned regexp2 v1.12.0 backend. Repeated nullable bodies containing
captures remain explicitly rejected by that adapter.

Project lookbehind uses positive `(?<=...)` and negative `(?<!...)` forms.
Execution requires explicit leftmost-first policy and the advanced backend.
The body must have one structurally proven width in runes: equal-width
alternatives and exact repetition are allowed, while `a+`, `a?`, and `a|aa`
are not. Assertions within the body consume zero runes. Width analysis rejects
bodies exceeding 1,048,576 runes, the public input-byte budget. Variable-width
bodies remain parseable; inspection reports `unsupported_lookbehind_width`,
and compilation rejects them even if the backend could execute them.

Lookbehind consumes no input. Positive assertion captures may precede the
whole-match span; successful negative assertions leave inner slots unmatched.
The pinned backend evaluates lookbehind right-to-left, including captures:
`(?<=(a){2})b` on `aab` returns match `[2,3)` and capture `[0,1)`.
Numeric group order still follows source order, and spans remain UTF-8 bytes.
Nested assertions are validated too. This is the project profile contract,
not a PCRE2 or ECMAScript compatibility claim.

Project named captures use `(?<name>...)`. Names are ASCII identifiers starting
with a letter or underscore and continuing with letters, digits, or underscores.
Names must be unique. Capture numbering remains left-to-right, including unnamed
groups. External-dialect aliases such as `(?P<name>...)` are not enabled.

The default limits are 4096 pattern bytes and 128 nested groups. Zero uses the
default; negative limits are rejected. These are parser limits, not execution
timeouts. Baseline's old constructor remains unbounded for compatibility.

External profiles are versioned separately: [Go](dialects/go.md),
[ECMAScript](dialects/ecmascript.md), and parse-only [PCRE2](dialects/pcre2.md).
Each reference records the certified subset and runtime requirements.

Project syntax supports `{n}`, `{n,}`, and `{n,m}` with bounds up to 1000.
Compilation rejects expansion beyond 100000 states before allocation.
CLI commands accept `--dialect project-v1` before the pattern; the default
remains `baseline-v1`. Use `--` before patterns beginning with a dash.

The root Go package exposes `Parse` and `Analyze` with `Options`. CLI `inspect`
returns JSON describing dialect, features, capture count, NFA eligibility,
state estimate, and match policy. Analysis does not allocate the NFA or match
input. Invalid syntax returns a diagnostic; valid patterns exceeding compilation
budgets produce a report with `nfa_eligible: false` and a reason.

Project lazy forms are `*?`, `+?`, `??`, `{n}?`, `{n,}?`, and `{n,m}?`.
Use explicit leftmost-first policy; the public compiler rejects lazy expressions
under longest policy rather than silently ignoring their preference. Baseline
syntax retains upstream stacked-operator interpretation.

Outside classes, project `\b` and `\B` assert an ASCII word boundary and its
complement. Word characters are `[A-Za-z0-9_]`. Non-ASCII letters are nonword
characters for these assertions; on empty input `\b` fails and `\B` succeeds.
`\A` and `\z` are absolute start/end anchors even with `m` enabled. Without `m`,
`^` and `$` also match only absolute boundaries. With `m`, `^` additionally
matches after LF and `$` before LF, including a final LF. CR is an ordinary
character: in CRLF, `$` matches between CR and LF. Other newline conventions and
dialect-specific anchors remain deferred. Boundary escapes inside classes remain
unsupported.

## Flags

Project syntax accepts `(?i)` / `(?-i)` directives for the rest of the enclosing
group, and scoped groups such as `(?i-s:...)`. Flags are lexical; a group's end restores its
caller's settings. They also affect later alternatives in the same group.
Flags do not allocate capture slots. Empty bodies remain invalid; a standalone
flag directive is valid and matches zero characters, but cannot be quantified.

`i` folds ASCII letters only, including ranges and negated classes; `é`, `K`,
and `ſ` do not gain Unicode equivalents. `s` makes dot include LF, which is
already Anchor's default; `(?-s)` excludes LF. Combine settings before/after
one minus sign. Duplicate, conflicting, unknown, and incomplete settings return
positioned diagnostics. Baseline syntax does not enable flags. Inspection shows
flag metadata and the resolved character classes used by both engines.

`m` enables LF line boundaries for `^` and `$`; `(?-m)` restores absolute-only
behavior. For example, `(?im)^abc$` finds `ABC` in `x\nABC\ny`, while
`(?im)\Aabc\z` does not. These examples use LF characters in the input, not a
literal backslash and `n`. Unicode folding, free-spacing (`x`), ungreedy (`U`),
and ECMAScript execution flags (`g`/`y`) are not supported.

## Backreferences

Project `\1` through decimal capture indices and `\k<name>` reference a previously
closed capture. Forward/self references, octal ambiguity, and undefined slots
are errors. An unmatched group makes the reference fail; an empty participating
group references an empty string. References require First/advanced execution
with the same enforced timeout. Reference comparison is exact; an `i` reference
is explicitly ineligible until ASCII-only reference folding is available.
`(?>...)` is an atomic noncapturing group: once it succeeds, later failure cannot reconsider its internal choices. It requires First/advanced execution.
Possessive forms `*+`, `++`, `?+`, and `{n,m}+` lower to atomic repetition and require First/advanced execution. Lazy/possessive stacking is invalid; nullable capture loops retain their explicit exclusion.
Unicode properties use case-sensitive Go Unicode category, script, and property names in `\p{name}` / `\P{name}`. Analysis exposes unicode_version from the pinned Go toolchain. Matching uses scalar values with no normalization. Expanded properties may exceed the advanced lowering budget; the NFA remains available for regular patterns.
Project bracket classes accept property/shorthand unions and negation. Shorthands and word boundaries remain ASCII regardless of Unicode property use; Unicode word/space modes are not implicit.
Project control escapes n/r/t/f/v/a and scalar forms xHH, uHHHH, UHHHHHHHH, x{hex}, u{hex}, and explicit o{octal} decode to Unicode scalars; surrogate/out-of-range values fail. Class controls/hex use Go class rules. Bare numeric escapes remain backreferences; quoted literals are available in the Go profile rather than project syntax.
