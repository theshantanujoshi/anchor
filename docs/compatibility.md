# Supported matrix and evidence

| Area | Supported boundary | Evidence |
|---|---|---|
| Baseline import | Pinned upstream/history/license | docs/upstream.md; existing tests/ |
| Strict parse/diagnostics | Project byte spans, escapes, bounds, depth/UTF-8 | parser/*_test.go; lexer/*_test.go |
| Ordering/captures | First/Longest, named/numbered, failed-branch rollback | captures_test.go; names_test.go; matcher/search_test.go |
| Lazy/flags/anchors | i/m/s scopes, ASCII boundaries, absolute/line assertions | lazy_boundary_test.go; flags_test.go; multiline_test.go |
| Advanced project | Exact closed-capture references, lookaround, atomic/possessive | advanced_features_test.go; lookahead_test.go; lookbehind_test.go |
| Advanced exclusions | No i backreferences, no nullable capture loops, no history | advanced_features_test.go; compile_test.go |
| Unicode | Go-pinned properties, explicit simple folding; ASCII shorthands | unicode_test.go; escape_families_test.go |
| Go 1.26 | Standard parser/executor, both policies and byte captures | go_profile_test.go; go_conformance_test.go |
| ECMAScript 2025 | Optional Node24.19.0; d/g/i/m/s/u/y; UTF-16 conversion | ecmascript*_test.go; tests/oracles/ecmascript.cjs |
| ECMAScript exclusions | v/string sets, duplicate names, lone surrogate input, split-surrogate results | ecmascript_test.go; docs/dialects/ecmascript.md |
| PCRE2 10.49 | Actual native grammar/metadata only; optional pinned WASM | pcre2*_test.go; tests/oracles/pcre2.mjs |
| PCRE2 execution | Deferred: absent span vectors/heap controls in evaluated wrapper | docs/decisions/pcre2-backend.md |
| JSON/explain/lint | Versioned source-aware deterministic tooling | ast_json_test.go; explain/; lint/; CLI tests |
| Extraction | Context/match/output bounded iteration, replacement, split | iterator_test.go; replace_test.go; split_test.go |
| Translation | Proven project/Go regular subset only | compat/translate_test.go |
| NFA performance | Single-pass starts, capture/assertion equivalence | matcher/search_test.go; docs/search-performance.md |
| DFA | Experiment only; production deferred after slower measurements | internal/experiments/dfa_test.go; docs/decisions/dfa.md |
| Specialized features | Individual native-parse/defer decisions | internal/experiments/specialized_test.go; docs/specialized-features.md |
| Release automation | Six archives, licenses, hashes; CI configured for 3 OSes | scripts/release.ps1; .github/workflows/ |

These are preview capabilities, not a claim to implement all syntax in every
regex language. Native profiles retain their actual grammar as a Native AST node;
structural lint/explanation/translation are explicitly limited there. Production
PCRE2/specialized execution and DFA are follow-up work, not hidden defaults.
Local Windows unit/conformance, build, vet, fuzz and cross-build evidence is
recorded in tasks/progress.md. Remote platform/race results remain pending.
