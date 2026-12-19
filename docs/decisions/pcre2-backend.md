# PCRE2 backend decision

Evaluated pcre2-wasm 10.49.3, MIT wrapper with bundled PCRE2 BSD-3-Clause WITH
PCRE2-exception, under Node v24.19.0. It is optional and requires no CGO.
The package compiles real PCRE2 to WebAssembly. npm lock records integrity.

Proceed for parse/analyze. Defer production execution. The public match object
contains match text, index, and capture strings but no capture span vectors.
Repeated identical substrings and assertion captures cannot be reconstructed
safely from strings. MatchOptions exposes matchLimit/depthLimit, but not a heap
limit. A killed process bounds elapsed work, and Node's old-space flag constrains
its JS heap, not total WebAssembly memory. These are insufficient to certify the
full result/memory contract. Do not access undocumented private WASM internals
or infer capture offsets from substring searches.

Follow-up before execution: select/build an audited wrapper exposing ovector,
match/depth/heap controls and explicit UTF error behavior, then certify Windows,
Linux, and macOS. Current Compile always returns unsupported_pcre2_execution.
Reference matching is used only to inspect semantics; no project backend is
renamed PCRE2. This is the roadmap's explicit parse-only gate outcome.
