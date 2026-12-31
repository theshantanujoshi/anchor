# Preview public support contract

This source checkout uses module github.com/theshantanujoshi/anchor and schema anchor.ast/v1. It is a preview,
not a published stable v1 library. Changes to exported signatures, error meaning,
profile semantics, offset units, or AST schema require a versioned migration and
compatibility tests. Additive report attributes may appear; consumers ignore
unknown keys. No root module-path migration or release tag is implied.

All public pattern/input strings must be valid UTF-8. Capture/match/source spans
are half-open UTF-8 bytes; -1,-1 means unmatched, null AST spans mean unavailable
provenance. Pattern is immutable after Compile and reusable concurrently;
Iterator and ECMAScriptState are per-caller mutable state. Observe provides
bounded NFA history/traces; CompileOptions.CaptureHistory retains its explicit
unsupported result. NewJavaScriptRuntime and NewCompileCache create opt-in,
bounded, concurrency-safe services; close runtimes when finished.
Full matching anchors before execution. First and Longest are distinct policies;
project lazy/advanced execution needs First. Go profile uses its native standard
executor; ECMAScriptState accepts UTF-16 units, including lone surrogates, and
returns code-unit spans. Ordinary string APIs retain UTF-8 byte spans. Optional
pcre2-10.47 supports First search/full matching; pcre2-10.49 remains parse-only.
See compatibility.md for each profile and test evidence.

Stable codes include invalid_utf8, input_limit, pattern_limit, depth_limit,
invalid_options, incompatible_policy, unsupported_feature, unsupported_profile,
unsupported_profile_engine, unsupported_capture_history, invalid_backreference,
unsupported_reference_folding, unsupported_lookbehind_width,
unsupported_pcre2_execution, unsupported_unicode_sets, execution_limit,
match_limit, output_limit, invalid_iteration_limit, invalid_split_limit,
invalid_output_limit, unsupported_template_dialect, invalid_replacement_template,
unknown_replacement_capture, invalid_context, invalid_offset,
unrepresentable_utf16_match, unrepresentable_utf16_progress,
unsupported_node_version, unsupported_pcre2_version, node_unavailable,
pcre2_unavailable, invalid_ecmascript_syntax, invalid_pcre2_syntax, and
unsupported_translation. Syntax Diagnostic has code/message/span. Runtime errors
have typed codes where documented; standard/context/compiler errors can also be
returned and must always be handled. No input text is echoed by timeout errors.

Budgets: input 1 MiB; source default 4096 bytes; project nesting default128;
repeat bound1000; compiled NFA100000 states and 4 Mi capture-state cells;
extraction output4 MiB and AST JSON1 MiB; max10000 matches/fields. Caps bound stages,
not a universal total-heap guarantee. Node processes have a 96 MiB V8 old-space
setting and wall-clock termination; WASM heap certification is still blocked.
Callbacks must cooperate with cancellation. See iteration.md for per-engine
cancellation and zero-width details. The Go-profile nesting cap applies to the
converted AST; PCRE2 uses a conservative source nesting check plus native limits.

examples_test.go exercises parse/analysis/search/captures/iteration/replacement/
split/explanations/translation. Profile oracle suites and CLI subprocess tests
form the release evidence. The observed Windows/Linux/macOS race/native checks,
browser suite and package installs are linked in
[31 December verification](certification-2026-12-31.md). Broader independent
limit conformance, manual integration and full ARM64 execution remain open.
A stable release requires the remaining acceptance gates and a separate reviewed
publication action. No compatibility claim overrides a
recorded research defer or structured unsupported result.
