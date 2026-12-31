# ECMAScript 2025 profile

`ecmascript-2025` uses optional Node v24.19.0 as its actual grammar/execution
runtime. No .NET/rune engine is advertised as ECMAScript. Flags are supplied in
Options.Flags. d/g/i/m/s/u/v/y are accepted according to Node; duplicate group
names remain explicitly unsupported. Each validation/execution
runs in a killed-process wall-clock budget, with JSON stdin and bounded stdout.
The common AST retains the runtime-validated source, flags, capture numbering,
names and edition as a Native node. It does not invent a project AST for a
foreign grammar. Missing or differently versioned Node is an explicit error.

Execution uses First policy and the javascript backend. Global searches begin at
lastIndex 0 for each public call; sticky y searches only at the requested start.
No mutable JS RegExp instance is shared between calls. Native UTF-16 indices map
to UTF-8 bytes; a match/capture endpoint inside a surrogate pair returns
unrepresentable_utf16_match. Go input/pattern strings must be valid UTF-8, so lone
surrogate inputs use the separate ECMAScriptState API. Non-Unicode dot can produce a
structured representation error; Unicode u dot consumes supplementary scalars.
Full matching uses sticky start and a true end assertion while retaining m/s.
Node process startup is included in the configurable maximum-one-second budget.
The standalone oracle generator tests/oracles/ecmascript.cjs pins Node v24.19.0 and emits fixtures with UTF-16 capture indices. TestECMAScriptConformance checks byte conversion and routing against these fixtures; regenerate fixtures explicitly rather than accepting mismatches.

## M11 additions

ECMAScriptState.Exec accepts []uint16, preserving lone surrogates and native
lastIndex. Offsets in UTF16Match are code units. Empty Exec does not advance
lastIndex; AdvanceUTF16Index implements the explicit iteration step. Ordinary
Go-string APIs continue to reject unrepresentable endpoints. Native v sets,
intersection/subtraction and string properties are enabled under pinned
Node24.19.0/Unicode17.0; u/v conflicts remain syntax errors.

NewJavaScriptRuntime creates an explicit bounded pool (default two workers,
eight queued callers, 32 cached patterns per worker, 1000 requests/five minutes
per process). Close terminates idle processes and interrupts active requests.
CompileOptions.JavaScriptRuntime and ECMAScriptState.Runtime opt in to reuse.
Requests reset lastIndex and use independent IDs. Timeout/cancel destroys the
affected process. V8 old-space is capped at96MiB; this is not an OS total-RSS cap.
Single-machine five-call diagnostic benchmark: warm1.15ms vs cold57.8ms; no
universal throughput claim. Pool queue/cancellation/concurrent reuse tests and
hosted Windows/Linux/macOS CGO race jobs pass. Repeated Linux cold/warm samples
and job links are in [verification](../certification-2026-12-31.md).
