# CLI reference

Run regex COMMAND [flags] PATTERN [INPUT] [TEMPLATE]. Flags precede positional
arguments; quote patterns and templates for the shell, and use -- before a
pattern beginning with a dash. Go run may wrap exit codes; use the binary when
exact codes matter.

| Command | Output |
|---|---|
| version / help | Build metadata / usage |
| tokens | Baseline/project token stream only |
| parse [--json] | Text or anchor.ast/v1 JSON AST |
| inspect | Parse/features and independent backend eligibility JSON |
| explain [--json] | Deterministic semantics and routing |
| lint [--fail-on error\|warning] | Findings JSON; threshold controls exit 1 |
| match / search | Full-match boolean / first selected substring |
| find-all | Bounded match/capture JSON |
| scan [--format jsonl\|text] | Bounded stdin/file record matches and locations |
| trace [--format text] | Actual NFA states/capture history as JSON, or explanation with byte-position trace |
| replace | Replaced text; requires input and template |
| split | Field JSON with explicit capture policy |
| compat / translate | Portability report / certified translation JSON |

Profiles: --dialect baseline-v1 (CLI default), project-v1, go-1.26,
ecmascript-2025, pcre2-10.49 (parse/analyze-only), pcre2-10.47 (native execution).
--flags supplies native
ECMAScript or PCRE2 flags, not project inline flags. Tokens rejects external
profiles explicitly rather than lexing with the wrong grammar.

Matching flags: --engine auto|nfa|advanced|go-standard|javascript|pcre2-native;
--policy leftmost-longest (default)|leftmost-first; --timeout 100ms (positive,
maximum 1s for bounded backends; Node startup counts against its budget).
Use explicit first policy for project advanced expressions or ECMAScript.
For Node calls, --timeout 1s allows more process-startup headroom.

Output flags: --json for parse/explain; --max-matches 1000 (maximum 10000);
--max-parts 1000; --include-captures for split;
--template-dialect anchor-braced-v1|literal-v1|go-expand-v1|ecmascript-replace-v1;
--target go-1.26|project-v1.
Extraction limits and zero-width behavior are documented in the corresponding
iteration/replacement/split references. Extra positional arguments are ignored.

Success and no-match return 0; errors return 1; flag parsing returns 2. Lint
warnings fail only with --fail-on warning. Match/search print human-readable
results; find-all emits captured byte spans. Native grammar validation may need
optional runtimes even when not matching. See ../compatibility.md for requirements.

Use `--error-format json` to emit structured stderr diagnostics with code,
message and nullable byte span. Flag syntax errors return 2; operation errors
return 1. Public DescribeError retains the original error for errors.As/Is.

scan takes a pattern followed by explicit regular file names; omit names or use
`-` for stdin. No directory traversal/symlinks, at most 128 files, concurrency1.
Records exclude LF/CRLF terminators; offsets refer to the original file bytes,
and line/column are one-based Unicode-scalar locations. JSONL includes captures;
text prints a quoted file name, line, column and byte span. Global result/output
limits apply; the first read/match/limit error exits1 after any earlier output.
See ../decisions/streaming.md for the separate literal reader API.
