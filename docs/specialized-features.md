# Specialized feature decisions

The table below records the historical M8 parse-only decision. M12 supersedes
selected rows in the current table at the end of this page.

Original reference: pcre2-wasm 10.49.3 native validator under Node v24.19.0; ECMAScript
2025 Node v24.19.0. All PCRE2 rows are parse/analyze-only: the execution adapter
is blocked on capture spans and memory controls (see decisions/pcre2-backend.md).

| Construct | Reference example | Parse | Execute | Decision and reason |
|---|---|---|---|---|
| Conditionals | (a)?(?(1)b|c) | PCRE2 native | no | Defer until audited PCRE2 adapter |
| Recursion/subroutines | (?R) | PCRE2 native | no | Defer; needs depth/memory/termination contract |
| Branch reset | (?|(a)|(b)) | PCRE2 native | no | Defer; numbering must come from native metadata |
| Duplicate names | (?J)(?<x>a)\|(?<x>b) | PCRE2 native | no | Defer; ambiguous lookup needs a new result contract |
| Control verbs | a(*SKIP)(*FAIL)\|b | PCRE2 native | no | Defer; match iteration semantics must be certified |
| Reset start | a\Kb | PCRE2 native | no | Defer; assertions may change reported start |
| Variable lookbehind | (?<=a{1,2})b | PCRE2 native | no | Defer; project deliberately requires fixed width |
| Graphemes | \X | PCRE2 native | no | Defer; pin segmentation data before execution |
| Unicode set operations | [\p{ASCII}&&\p{Letter}] with v | structured unsupported | no | Defer; requires distinct set/string AST semantics |
| String properties | \p{RGI_Emoji} with v | structured unsupported | no | Defer with Unicode sets; no scalar-class imitation |

TestSpecialized checks native parse acceptance and the explicit v exclusion.
Native acceptance is not certification of execution. No specialized feature is
accepted for production in this decision, so no hidden implementation scope is
created. A future acceptance requires a separate small task, pinned oracle,
result model, and enforceable limits before code enters production.

## M12 scoped preview decisions

All native PCRE2 execution below uses the separate pcre2-10.47 profile, First
policy and interpreter match/depth/heap/wall-time caps. It exposes final numeric
capture slots, not repeated native history. The 10.49 profile stays parse-only.
specialized_execution_test.go exercises each accepted example; the independent
C oracle covers representative conditional/branch-reset/grapheme/lookbehind/
reset-start vectors. General recursion/control-flow equivalence is not claimed.

| Construct | Current decision | Result and remaining boundary |
|---|---|---|
| Conditional | Native preview search/full | Actual participating native slots |
| Named subroutine recursion | Native bounded preview | Native depth/heap caps; no unbounded recursion claim |
| Branch reset | Native preview | Numeric slots come from compiled native metadata |
| Reset start | Native preview | Search start can move; full match anchors consumption, not reported span |
| Bounded variable lookbehind | Native preview | Native 10.47 rules; project retains fixed-width restriction |
| Grapheme cluster | Native preview | Uses the pinned PCRE2 release's segmentation data; no shared grapheme index API |
| Duplicate names | Reject execution | One-name-to-one-slot public model is ambiguous otherwise |
| Control verbs with iteration | Defer certification | PCRE2 extraction/empty-match retry contract remains unsupported |
| v set operations/string properties | Native ECMAScript preview | Node24.19.0/Unicode17.0; retained Native AST, real UTF-16 results |

Cross-platform native certification remains open. Native parse acceptance alone
does not expand these claims; other specialized constructs stay experimental.
