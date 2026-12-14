# Why Anchor uses two execution paths

Anchor separates the meaning of a pattern from the machinery that runs it.
A dialect defines grammar and semantics. An engine implements some of those
semantics. Accepting a pattern's spelling does not establish compatibility with
the language that originally used that spelling.

The current pipeline is source, lexer, parser, AST, capability checks, then
compilation and execution. The baseline profile preserves upstream behavior;
the project profile adds stricter validation and new syntax. External Go/RE2,
ECMAScript, and PCRE2 profiles remain future work.

## Match order is observable

For `a|ab` on `ab`, leftmost-first search selects `a`: the first alternative wins.
Leftmost-longest selects `ab`: the longest match at the earliest position wins.
Full matching accepts `ab` under either policy because acceptance requires the
entire input. The advanced route wraps the compiled expression with absolute
anchors before matching, allowing alternatives to be reconsidered correctly.

## Regular execution

Thompson construction turns regular AST nodes into states and transitions.
Ordered execution preserves branch priority through ordered state sets. Capture
tags record group boundaries on candidate paths; final results convert rune
positions into bytes in the original Go string. Longest ties retain the first
prioritized capture path. This is not a claim of full POSIX submatch semantics.

The matcher does not use backtracking for regular patterns. However, unanchored
search currently starts matching again at successive positions. This can be
quadratic in input length for a fixed pattern; a single-pass optimization is
still on the roadmap.

## Advanced execution

Lookahead and fixed-width lookbehind require regexp2 with explicit first policy. The translator
emits backend syntax from the AST: ASCII shorthand classes become explicit ranges,
dot includes newline, and anchors remain absolute. Forwarding original source
would inherit backend defaults that disagree with project semantics.

Named groups lower as numbered captures to preserve the project's numbering.
Nullable loops containing captures are rejected on the advanced route because
observed final-capture behavior differs from the NFA. This restriction keeps an
engine switch from silently changing a result.

The advanced backend checks an approximate timeout internally and returns from
the matching call. A timed-out goroutine is not abandoned in the background.
The clock is coarse, so a small timeout may take substantially longer to return.
This is neither immediate cancellation nor a strict memory/CPU guarantee.

See [execution reference](../reference/api.md) for current limits and the
[backend experiment](../decisions/hybrid-backend.md) for historical observations.
