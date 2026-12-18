# Go 1.26 profile

Select `go-1.26`. Go 1.26.2 regexp/syntax is the grammar reference, and the
Go standard regexp executor is the certified production route (`go-standard`).
Auto selects it for this profile; forcing NFA/advanced is rejected. Parsing
produces the common AST for inspection; transformed Go AST nodes have unknown
source locations rather than invented offsets.

Empty patterns/groups/branches, i/m/s/U scopes, exact/open/bounded repetition,
quoted/control/hex/octal escapes, POSIX and Unicode classes, both named-group
spellings, absolute/line/word assertions, and Unicode simple folding use Go's
rules. Dot excludes LF by default. Lookaround, references, atomic groups, and
possessive quantifiers are Go syntax errors. Inputs still require valid UTF-8;
public captures remain byte offsets. First uses Go default selection; Longest
calls Longest(). Full matching anchors the complete pattern before execution.

The common AST remains subject to Anchor's pattern/depth/output budgets. This is
Go regexp syntax, not POSIX BRE/ERE or a claim about every RE2 implementation.
TestGoConformance compares both policies, full matching, zero-width results, nested/repeated/unmatched captures, Unicode classes, flags, and escapes over 341 generated inputs per pattern. Exact target: go1.26.2; no invalid-UTF-8 compatibility is claimed.
