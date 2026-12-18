# ECMAScript 2025 profile

`ecmascript-2025` uses optional Node v24.19.0 as its actual grammar/execution
runtime. No .NET/rune engine is advertised as ECMAScript. Flags are supplied in
Options.Flags. d/g/i/m/s/u/y are accepted according to Node; v/Unicode sets and
duplicate group names remain explicitly unsupported. Each validation/execution
runs in a killed-process wall-clock budget, with JSON stdin and bounded stdout.
The common AST retains the runtime-validated source, flags, capture numbering,
names and edition as a Native node. It does not invent a project AST for a
foreign grammar. Missing or differently versioned Node is an explicit error.
