# Preview support and evidence

This matrix describes the published M9–M16 preview. The
[completion audit](m9-m16-completion.md) describes implementation boundaries;
[31 December verification](certification-2026-12-31.md) links passing remote
Windows/Linux/macOS race/native jobs, browser checks and package installation.
Other architectures and broader compatibility claims are not inferred from them.

| Area | Supported boundary | Focused evidence |
|---|---|---|
| Project parser | Strict byte diagnostics, Unicode classes, depth/size bounds | parser/, lexer/, preview_audit_test.go |
| Regular matching | NFA First/Longest, captures, flags, rollback | matcher/, captures_test.go, flags_test.go |
| Project advanced | First; lookaround, atomic/possessive, exact references | advanced_features_test.go, lookbehind_test.go |
| Insensitive references | Auto/First, optional PCRE2 comparator; ASCII or explicit Go SimpleFold | reference_fold_test.go; semantics.md |
| Unicode | Go-pinned properties/simple folds; ASCII shorthands | unicode_test.go; escape_families_test.go |
| Go 1.26 | Standard grammar/executor, both policies, byte spans | go_profile_test.go; go_conformance_test.go |
| ECMAScript 2025 | Optional Node24.19.0; d/g/i/m/s/u/v/y; native set/string properties | ecmascript_state_test.go; ecmascript_conformance_test.go |
| JS state | Dedicated UTF-16 units, lone surrogates, lastIndex, explicit empty progression | ecmascript_state_test.go |
| JS representation limits | Go-string endpoints inside surrogate pairs reject; duplicate names excluded | ecmascript_test.go; dialects/ecmascript.md |
| JS workers | Opt-in bounded pool/queue/cache, kill/recycle, isolated state | internal/native/pool_test.go |
| PCRE2 10.49 | Native WASM grammar/metadata only | pcre2_conformance_test.go; tests/oracles/pcre2.mjs |
| PCRE2 10.47 | Optional python-pcre2 0.7.1 interpreter, UTF/UCP/LF/ALT_BSUX, JIT off; First search/full | pcre2_native_test.go; pcre2_oracle_test.go |
| PCRE2 limits | Match/depth/heap/wall time; no iteration, duplicate names or backslash-C | internal/experiments/pcre2_adapter_test.go; dialects/pcre2.md |
| Selected specialized forms | Bounded native examples; individually scoped preview support | specialized_execution_test.go; specialized-features.md |
| Capture history/trace | Actual regular NFA paths/states only; independent work/event/byte caps | capture_history_test.go; trace_test.go; matcher/observe.go |
| Editing | Lossless project/Go tokens, incomplete recovery; whole-pattern revalidation | syntax/tree_test.go; editor.md |
| Language server | Local stdio project/Go documents, UTF-16 positions, diagnostics/hover/completion/preview edits | internal/lsp/server_test.go |
| Extraction | Bounded iteration/replacement/split; PCRE2 iteration excluded | iterator_test.go; replace_test.go; split_test.go |
| Replacement dialects | Braced/literal plus explicit Go and ECMAScript adapters | replacement_dialect_test.go; replacement/dialect_test.go |
| Streaming | Nonempty literal-only KMP, bounded state; other constructs reject | stream_test.go; decisions/streaming.md |
| Files | Bounded per-line scan, byte offsets/scalar columns, JSONL/text; explicit files/stdin | batch_test.go; cmd/regex/main_test.go |
| Performance | Explicit charged NFA compile cache; opt-in proven literal prefix | cache_test.go; optimization_test.go; benchmarks/ |
| Playground | Offline loopback, regular engines, capped requests/results, cancellation | internal/playground/server_test.go; playground/workflows.test.cjs |
| Packaging | Three commands, six OS/architecture archives, licenses/checksums | scripts/release.ps1; scripts/install.ps1 |
| Release | Published preview with observed remote checks; stable publication awaits remaining acceptance/review | releases.md; certification-2026-12-31.md |

Native AST nodes preserve the foreign grammar rather than inventing structural
project semantics. Lint, translation, explanations and editing decompose only
their explicitly supported subsets. Versions are distinct profiles; validation
by one version does not certify execution by another.

DFA/SIMD, arbitrary streaming regexes, native capture histories, public hosted
advanced execution, duplicate-name result contracts and universal cross-dialect
translation remain deferred. None is silently substituted by another engine.
