# Specialized feature decisions

Reference: pcre2-wasm 10.49.3 native validator under Node v24.19.0; ECMAScript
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
