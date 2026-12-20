# Explanations

explain.Describe produces a deterministic structured explanation from the versioned
AST and capability report. Text() renders it in source order. No external model
or API is used. Node descriptions include resolved attributes, source spans where
known, and independent engine eligibility. Unknown nodes get explicit fallback
text; they never claim execution support. CLI: regex explain [--json] --dialect
project-v1 PATTERN. Native external grammar is explained as a native source node,
not decomposed using project syntax rules.
