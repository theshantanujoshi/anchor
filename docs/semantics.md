# Observable semantics

The current public API is documented in the [API reference](reference/api.md).
For the rationale, read [hybrid execution](explanation/hybrid-execution.md).

Default search is leftmost-longest. Explicit leftmost-first preserves ordered
alternatives and greedy repetition. Both run regular patterns on the NFA;
lookaround requires first policy and the advanced backend. Full match consumes
the entire input. Dot includes newline by default; `(?-s)` excludes LF.
Shorthand digits/word characters and `i` case folding are ASCII. Anchors refer to
absolute boundaries unless `m` enables LF line boundaries for `^`/`$`.
`\A`/`\z` stay absolute. Flag scope and CRLF details are in [syntax](syntax.md).

Public Search and capture results use half-open UTF-8 byte offsets. The original
lower-level matcher.Search and SearchFirst functions use rune indices. Tokens
and diagnostics use byte offsets. Do not interchange these units.

Project patterns require valid UTF-8. Public Match/Search reject invalid UTF-8
input. Legacy baseline parsing and lower-level matcher functions retain their
replacement-rune behavior for invalid bytes. See [syntax](syntax.md) for profile
selection and [engine selection](how-to/choose-engine.md) for supported routes.
Only the final participating capture is exposed. Failed branches roll back slots; lookbehind captures follow right-to-left evaluation. Full history is unavailable: CompileOptions.CaptureHistory returns unsupported_capture_history. Analysis reports this explicitly; no unbounded history is accumulated by the public API.
Options.UnicodeFold enables Go simple Unicode folding for project i scopes. Default project folding stays ASCII. Simple folds include supplementary pairs, Kelvin sign, and long s; full multi-character folds, locale-sensitive folding, and normalization are excluded.
