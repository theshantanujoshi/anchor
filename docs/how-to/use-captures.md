# Retrieve capture results

Compile with project syntax, then call `Pattern.Search`. Check its error first
and its returned match for nil before reading captures. `Match` returns only a
boolean; use Search when you need capture spans.

`match.Captures[0]` is the whole match. Remaining slots are numbered by opening
parentheses, left to right. Noncapturing `(?:...)` groups do not take slots.
Named `(?<name>...)` groups also receive numeric indices.

Use `pattern.NamedCapture(match, "name")` with a result from that same pattern.
The method does not verify that a supplied result came from the correct pattern.

- False means the name is unknown, the result is nil, or its slot is absent.
- True with `Start == -1` means the declared group did not participate.
- Equal nonnegative Start and End means an empty capture.
- Otherwise, slice the original input as `input[c.Start:c.End]`.

All public capture spans are half-open UTF-8 byte offsets, including for Unicode
text. Do not reinterpret them as rune indices. The lower-level matcher package
still returns rune indices for its original search functions.

`GroupNames()` returns a copy. Mutating that map does not affect the compiled
pattern. Compiled patterns may be reused concurrently; search results belong to
each call. Do not share a mutable result slice between goroutines without your
own synchronization. Race instrumentation remains unverified in this environment.

See [the runnable example](../../examples/captures/main.go). Advanced execution
rejects nullable repetition containing captures where its semantics differ from
the NFA. Capture histories are not exposed.
