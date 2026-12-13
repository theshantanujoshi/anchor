# Observable semantics

The current public API is documented in the [API reference](reference/api.md).
For the rationale, read [hybrid execution](explanation/hybrid-execution.md).

Default search is leftmost-longest. Explicit leftmost-first preserves ordered
alternatives and greedy repetition. Both run regular patterns on the NFA;
lookahead requires first policy and the advanced backend. Full match consumes
the entire input. Dot includes newline; shorthand digits/word characters are
ASCII; anchors refer to absolute boundaries.

Public Search and capture results use half-open UTF-8 byte offsets. The original
lower-level matcher.Search and SearchFirst functions use rune indices. Tokens
and diagnostics use byte offsets. Do not interchange these units.

Project patterns require valid UTF-8. Public Match/Search reject invalid UTF-8
input. Legacy baseline parsing and lower-level matcher functions retain their
replacement-rune behavior for invalid bytes. See [syntax](syntax.md) for profile
selection and [engine selection](how-to/choose-engine.md) for supported routes.
