# Pattern lint

lint.Check returns stable severity/code/message findings with byte spans where
known. Syntax diagnostics are errors; nested repetition and A-z punctuation ranges
are advisory warnings; ASCII shorthand portability is informational. Native ASTs
report structural-lint unavailability explicitly. No pattern is rewritten.
CLI regex lint --fail-on error|warning --dialect project-v1 PATTERN emits JSON.
Default error fails only on syntax errors. This is a conservative aid, not a
complete ReDoS detector; execution budgets are required independently.
