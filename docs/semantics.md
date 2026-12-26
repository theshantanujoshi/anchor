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

## M12 execution contract

Project insensitive backreferences use a separate native PCRE2 comparator route
under Auto/First. Generated groups preserve source slot mapping; a bounded native
callout compares captured scalars with ASCII folding or a Go SimpleFold mapping
provided per input. Other forced engines retain explicit exclusion. This route
requires the optional PCRE2 10.47 runtime and is subject to its budgets. Literal
and class flags still resolve before execution. Nullable capture loops retain
the existing project exclusion. Standard PCRE2 10.47 adapter options include
ALT_BSUX (the binding's documented Unicode escape option); the independent C
oracle must use that flag too. This is not the PCRE2 10.49 default profile.

Pattern.Observe provides capture history only for the regular NFA. History is
chronological on the selected path, with abandoned-path events discarded.
MaxEvents/MaxBytes/MaxWork cap retained events and exploratory work. Default
matching collects no history. Native/Go-standard/regexp2 observation is explicitly
unsupported, including lookbehind history; final captures remain available.
Native specialized examples have bounded execution tests, but cross-platform and
independent-oracle certification remains pending. Full PCRE2 matching anchors
consumption; reset-start may report a narrower span after input was consumed.
