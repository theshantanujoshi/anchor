# JSON AST v1

parser.ParseDocument returns a document with schema anchor.ast/v1, dialect,
flags, original source, and a root. Nodes contain kind, half-open byte span,
attributes and source-order children. Maps serialize in stable key order.
Project/baseline parsing records original spans; Go's optimized parser AST has
null child spans when provenance cannot be recovered. Native external profiles
retain source/edition/flags and whole-pattern span rather than inventing a
project AST. null means unknown, never byte zero. JSON output is capped at 1 MiB
and nesting at 4096. CLI: regex parse --json --dialect project-v1 PATTERN.
Schema additions are versioned; clients must ignore unknown attribute keys.
