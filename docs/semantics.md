# Observable semantics

Current NFA execution matches Unicode runes. Dot includes newlines; shorthand
digit and word classes are ASCII. Anchors refer to absolute input boundaries.
Full match consumes the entire input; search selects the leftmost-longest match.
For example `a|ab` searched in `ab` selects `ab`. Search offsets remain rune
indices. Tokens and parser diagnostics use half-open UTF-8 byte offsets.

Invalid UTF-8 patterns are rejected in project syntax. Baseline converts invalid
bytes to replacement runes, as does the existing matcher for input strings.
The future public matching API must specify its own input validity policy.

Dialect selection governs syntax and semantics; future engine selection must
preserve them. An unsupported construct or profile must return an error instead
of selecting an engine with different behavior. Library and CLI are the chosen
working defaults. Advanced matching remains pending backend certification.
