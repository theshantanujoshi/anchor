# ECMAScript 2025 profile

`ecmascript-2025` uses optional Node v24.19.0 as its actual grammar/execution
runtime. No .NET/rune engine is advertised as ECMAScript. Flags are supplied in
Options.Flags. d/g/i/m/s/u/y are accepted according to Node; v/Unicode sets and
duplicate group names remain explicitly unsupported. Each validation/execution
runs in a killed-process wall-clock budget, with JSON stdin and bounded stdout.
The common AST retains the runtime-validated source, flags, capture numbering,
names and edition as a Native node. It does not invent a project AST for a
foreign grammar. Missing or differently versioned Node is an explicit error.

Execution uses First policy and the javascript backend. Global searches begin at
lastIndex 0 for each public call; sticky y searches only at the requested start.
No mutable JS RegExp instance is shared between calls. Native UTF-16 indices map
to UTF-8 bytes; a match/capture endpoint inside a surrogate pair returns
unrepresentable_utf16_match. Go input/pattern strings must be valid UTF-8, so lone
surrogate inputs are not representable. Non-Unicode dot can therefore produce a
structured representation error; Unicode u dot consumes supplementary scalars.
Full matching uses sticky start and a true end assertion while retaining m/s.
Node process startup is included in the configurable maximum-one-second budget.
The standalone oracle generator tests/oracles/ecmascript.cjs pins Node v24.19.0 and emits fixtures with UTF-16 capture indices. TestECMAScriptConformance checks byte conversion and routing against these fixtures; regenerate fixtures explicitly rather than accepting mismatches.
