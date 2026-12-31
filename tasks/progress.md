# Current verified preview status (15 December 2026)

The full roadmap has implementation or explicit research-gate outcomes in the
support matrix. PCRE2 execution, specialized production execution and DFA routing
remain explicit deferrals; remote platform/race checks and stable publication
are pending. Local tests/vet/build, parser fuzzing, six-platform cross-build
archives and Windows artifact smoke checks passed. The publication schedule is
four commits per day, 16-22 December at 09:00 Asia/Kolkata. Older entries below
are a chronological development record and may describe earlier repository state.

# Implementation progress

Implementation authorized by the user's instruction to start work.

Completed baseline import at upstream commit
`7d05b04d1a74743043ec40c329b03e3f1c5a80c2`, preserving history and LICENSE.
Retained module `regex`; Go 1.26.2 compatibility verified after adjusting the
upstream 1.27 directive.

Implemented token byte spans and typed parser diagnostics for unexpected
tokens, unmatched parentheses, empty classes, and invalid ranges. Tests cover
multibyte patterns, EOF, and invalid UTF-8 token spans. Existing lexer tests
continue to verify token semantics; dedicated tests verify the added spans.

Verification passed: `go test ./...`, `go build ./...`, `go vet ./...`.
CLI baseline search returns `4821` for the documented order-number example.

Added `parser.Parse` with explicit `baseline-v1` and default `project-v1`
profiles. Unsupported profiles return typed errors. Project syntax has strict
escape/class rules, escaped class delimiters and hyphens, UTF-8 validation,
and configurable pattern-byte/group-depth limits. Baseline compatibility
remains available and the original constructor retains its behavior.

Added syntax/semantic contracts in docs/syntax.md and docs/semantics.md.
New end-to-end tests exercise strict classes through the NFA matcher, malformed
syntax, profile selection, limits, and compatibility. All tests, build, and vet
pass after these changes.

Tasks 2-4 have concrete foundation implementations. Task 2's external reference
version selection remains pending each dialect's conformance work; no external
profile is advertised as supported.

CLI profile selection and bounded repetition are now implemented. Tests cover
exact, ranged, open-ended, zero, nested, malformed, and overflowing bounds.
Bounds are capped at 1000; compilation preflights a 100000-state budget.
All tests, build, vet, and CLI match/AST examples pass.

Project ASTs now preserve numbered groups and noncapturing groups with byte
spans. Group traversal is supported by the compiler, state estimator, and AST
printer. Baseline AST behavior remains covered by regression tests.

Added structural capability analysis, root-package Parse/Analyze APIs, and CLI
inspect JSON. Reports distinguish capture metadata from unsupported capture
results and distinguish syntax errors from valid patterns exceeding execution
budgets. Analysis estimates states without constructing an NFA.

Verified all tests, build, vet, and an inspect example reporting two capture
groups and ten NFA states for `((a)(?:b)){2}`. Next is the advanced-backend
feasibility experiment.

Evaluated regexp2 v1.12.0 and implemented a restricted internal adapter with
mandatory approximate timeout, input/pattern limits, typed errors, UTF-8
validation, and rune-to-byte result conversion. Semantic differences and
certification limits are recorded in docs/decisions/hybrid-backend.md.
All tests/build/vet pass; race checks remain unavailable with CGO disabled.
Added positive/negative lookahead ASTs, backend AST lowering, and public Compile,
Search, and Match APIs. Routing requires explicit match policy and rejects
incompatible combinations. Full-match wrappers are compiled before execution
so alternatives can be reconsidered correctly. CLI match/search expose engine,
policy, and timeout options. New library and subprocess CLI tests cover routing,
Unicode spans, semantic differences, full matching, and rejected combinations.

Ordered NFA execution now supports leftmost-first regular search. Automatic
routing keeps regular patterns on the NFA under either policy and uses the
advanced backend for lookahead under first policy. Forced NFA rejects advanced
constructs. Priority and greedy/nullable repetition semantics were compared
against Go regexp on thousands of short input cases. All tests/build/vet pass.

Immediate context cancellation, capture extraction, single-pass search, and
full external dialect compatibility remain outstanding. See docs/execution.md
for the current public contract. Tagged capture execution is the next task.

Numbered capture extraction now works through tagged NFA execution and the
advanced adapter. Search returns byte spans with group zero and explicit
unmatched slots. Tests cover repeated/nested/empty/optional groups, Unicode,
zero-count repetitions, reference comparisons, and concurrent reuse. Nullable
capture loops are explicitly rejected on the advanced route due to observed
backend semantic differences. All tests/build/vet pass.

Named captures are complete for project syntax `(?<name>...)`, with ASCII name
validation, duplicate rejection, stable numeric order, AST printing, analysis,
GroupNames copies, and NamedCapture lookup. Tests verify both engines, optional
unmatched groups, multibyte offsets, invalid names, baseline rejection, and map
isolation. Final milestone verification: go test ./... -timeout 30s, go build
./..., go vet ./..., and a named-group CLI inspect example all passed.

Paused at the user's request after finishing this milestone. Next roadmap task:
lazy quantifiers (Task 16), followed by flags and boundaries. The broader roadmap
is unfinished. Changes are committed locally; no code has been pushed and no release or PR was published.

Repository: https://github.com/theshantanujoshi/anchor (public, empty remotely).
Implementation was organized into ten feature/documentation commits plus this
handoff record. New author and committer timestamps are 13 December 2026,
12:00-12:10 at +05:30. Upstream history and attribution were preserved. GitHub
push times are server-generated and cannot be assigned. The no-push instruction
remains in effect, and implementation remains paused.

Approved Diataxis documentation is now implemented: Anchor README, getting-started
tutorial, engine/capture how-to guides, CLI/API reference, and hybrid-execution
explanation. Added a runnable Go capture example. Verified local documentation
links, all CLI example outcomes, expected error behavior, Go example output,
full tests, build, and vet. Feature development remains paused.

Resumed at the user's request, with an explicit no-push constraint. Implemented
Task 16 lazy repetition across AST/parser, ordered/tagged NFA, backend lowering,
inspection, and printing. Longest-policy lazy requests are rejected explicitly.
Implemented the ASCII boundary/absolute-anchor slice of Task 18: \b, \B, \A,
and \z. Multiline flags and other dialect-specific variants remain outstanding.
Conformance tests compare both engines' search captures and full matching with
Go regexp across lazy quantifiers, Unicode-adjacent boundaries, empty inputs,
and absolute anchors. No changes from this work have been pushed.

Task 17 first slice: project i/s directives and scoped groups resolve to shared
ASCII character-class semantics before engine selection. Flags retain inspection
metadata, preserve numeric capture order, and restore lexical scope. Unicode
folding stays deferred; m and line anchors are the next slice. No push requested.

Tasks 17 and 18 are now complete for the implemented project profile: i/m/s
lexical directives and scopes, ASCII case folding, dot-all enable/disable,
LF multiline anchors, absolute anchors, and ASCII word boundaries. External
profiles and Unicode folding remain later tasks. Shared assertion evaluation
keeps full matching, longest search, ordered search, and capture search aligned.
Reference tests cover scoped flags, zero-width results, final LF, CRLF,
multibyte captures, and both engines. CLI regression cases cover matching,
inspection, and malformed flags. The next roadmap task is Task 19: finish
lookahead capture/rollback certification. No changes have been pushed.
Verification passed: go test ./... -timeout 30s, go build ./..., go vet ./..., git diff --check, and a nested scoped-flag CLI parse inspection.

Task 19: lookahead capture and rollback certification now covers both polarities,
nesting, lazy preference, zero-width captures, multibyte offsets, and full match.
Inspection reports advanced eligibility and rejection reasons separately from
NFA eligibility. Focused Lookahead/Analysis tests passed with regexp2 v1.12.0.

Task 20: fixed-width positive/negative lookbehind is supported in project syntax
and the advanced first-policy route. Structural width checking uses runes,
allows equal-width alternatives/exact repeats, and rejects variable or excessive
width before backend compilation. Shared AST visitors preserve names, lazy
preference, capture metadata, printing, and backend eligibility. Tests certify
right-to-left capture order, rollback, full matching, nested assertions, flags,
multibyte offsets, and an independent suffix oracle across generated inputs.
CLI tests cover successful search and parseable-but-ineligible width reports.
Next roadmap task: numbered/named backreferences (Task 21). No push in this batch.
Final verification: go test ./... -timeout 30s, go build ./..., go vet ./..., git diff --check, and named-lookbehind CLI inspection passed.

Task 21: Numbered/named closed-group references resolve in parser; exact comparison, unmatched groups, Unicode offsets, and adversarial timeout tests pass. ASCII-insensitive reference execution is explicitly excluded.

Task 22: Atomic groups preserve commitment and named captures on the bounded advanced route; tests distinguish ordinary/atomic alternatives and backend/profile rejection.

Task 23: Possessive simple and bounded repetition lowers to atomic commitment, with capture-aware visitors and explicit NFA exclusion. Full tests pass.

Task 24: Final-capture policy and explicit bounded-history exclusion are public metadata. CaptureHistory compile requests fail structurally. Shared capture corpus passes; local race testing unavailable because CGO is disabled, assigned to CI.

Task 25: Unicode category/script/property lookup and negation use Go-pinned Unicode data; BMP and supplementary membership tests and metadata pass.

Task 26: Unicode property/class unions and negation coexist with fixed ASCII shorthands/boundaries; supplementary, non-ASCII digits, and class conformance tests pass.

Task 27: Explicit UnicodeFold option uses Go Unicode SimpleFold before negation; Kelvin/long-s/accented/supplementary and full-fold exclusion tests pass for both engines.

Task 28: Common control, fixed/braced scalar, and explicit-octal escapes are tested with precise token spans. Class-local Go control/hex rules and numeric-reference ambiguity are explicit; profile-specific quoting is provided by the Go profile.

Task 29: Pinned Go 1.26 grammar is converted to common AST; certified execution uses standard regexp with explicit policy. Empty, flags, Unicode, escapes, classes, and exclusions tested; alternate profile engines rejected.

Task 30: Version-pinned standard-library corpus compares acceptance, full/search, both policies, captures and flags over generated Unicode/newline inputs; exclusions documented.

Task 31: Versioned ECMAScript grammar uses pinned native Node validation, retained flags/source/capture metadata, and structured v/duplicate-name exclusions. Grammar tests pass with Node v24.19.0.

Task 32: Optional Node execution preserves real UTF-16 semantics with explicit inside-surrogate rejection, per-call g/y state, true full-match bounds, and process-killed timeout tests.

Task 33: Standalone pinned JavaScript oracle and committed fixtures certify syntax/flags/search/captures/UTF-16 mapping, with explicit Unicode-set and unrepresentable exclusions.

Task 34: PCRE2 10.49 grammar/flags validate through pinned actual WASM PCRE2; UTF/UCP/LF/C exclusions, specialized native acceptance, and parse-only reporting are tested.

Task 35: Backend research gate closed as defer: actual PCRE2 wrapper validated for parsing, but capture span/heap controls are absent. Production execution explicitly blocked and follow-up requirements recorded; no compatibility relabeling.

Task 36: Pinned PCRE2 reference corpus verifies native acceptance/counts and explicit unsupported execution. Full/search span certification is blocked by the Task 35 gate; this parse-only boundary remains visible in the support contract.

Task 37: Versioned deterministic JSON AST carries original source, dialect/flags, group/repeat/assertion metadata and precise project byte spans. Go/native unknown child provenance is null; CLI and 1 MiB output budget included.

Task 38: Deterministic structured/text explanations cover all common nodes, native-profile fallback, resolved attributes and independent routing eligibility. Explanation and CLI tests pass.

Task 39: Positioned syntax, nested-repeat risk, suspicious A-z class, and ASCII portability findings are deterministic; severity/exit policies and native-profile lint limits documented and tested.

Task 40: Bounded lazy iterator/FindAll preserves captures, original assertions and profile zero-width rules; cancellation, byte/match limits, advanced lookbehind context and Go-reference cases pass.

Task 41: Explicit braced/literal template dialects and replace-first/all/callback APIs use bounded capture iteration; unknown tokens, unmatched groups, cancellation and output caps tested.

Task 42: Split has explicit empty-field/zero-width/capture and total-parts policies, bounded output/cancellation through shared iterator, and CLI support; split regression tests pass.

Task 43: Source-positioned portability reports and strict project/Go regular translation preserve captures, flags, offsets and First policy; cross-profile corpus passes; native/advanced conversions rejected.

Task 44: Single-pass ordered starts replace repeated restarts across public/lower search routes. Generated old/new capture conformance passes; state/capture-cell caps and measured long-failure benchmark recorded.

Task 45: Bounded boolean DFA experiment preserves fallback under cache churn and rejects capture/assertion/priority semantics. Benchmarks show regression, so production integration is deferred with measured evidence.

Task 46: Specialized-feature gate records individual parse/execute/defer decisions against pinned actual PCRE2/Node references. Native parse examples and Unicode-set exclusion tests pass; no unsupported execution is implied.

Task 47: Cross-platform CI/review packaging configured with mandatory native conformance, CGO race, fuzz and smoke jobs; local full suite and 100879 parser fuzz executions pass. Local race blocked by disabled CGO; remote job outcomes remain pending scheduled pushes.

Task 48: Preview public API/schema/profile/error/offset/limit/concurrency contract and evidence matrix published; runnable examples and CLI workflows pass. Stable-release certification remains gated on remote race/platform jobs, canonical module decision, and explicit publication. Scheduled pushes use immutable SHA batches and reject divergent main without force.

## Whole-roadmap outcome

All roadmap implementation slices and feasibility decisions have been addressed
within the documented preview matrix. PCRE2 execution, specialized production
execution, and DFA routing are explicit gate deferrals. ECMAScript v/string sets
and unrepresentable UTF-16 matches are explicit exclusions. Stable publication,
remote race/platform CI outcomes, and canonical module migration are not claimed.
No existing published commit is rewritten. Pending local commits will be dated
and scheduled in batches of up to four at 09:00 Asia/Kolkata, starting 2026-12-16.

M9 local verification: universal-class regression was observed failing then fixed;
full suite passes with canonical imports and an external consumer module smoke.
Structured CLI/API diagnostics preserve errors.As/Is. Existing remote platform /
race certification remains pending and is not inferred from local success.

## M9–M16 implementation outcome — 20 December 2026

All eight local implementation slices now exist on feature/m9-m16. The current
support contract is docs/compatibility.md and the full review is
docs/m9-m16-completion.md; those supersede the earlier M0–M8 exclusions above.
Tasks 49–72 retain their original acceptance criteria with local outcomes and
unchecked external release gates.

Delivered: canonical imports and structured diagnostics; distinct bounded native
PCRE2 10.47 search/full matching; JS UTF-16 state, Unicode sets and bounded
workers; project insensitive references and NFA histories; lossless edits,
actual traces and project/Go LSP; literal reader streaming, file scans and Go/JS
replacement adapters; explicit compile cache/prefix filtering/performance gates;
offline loopback playground and three-command/six-target review packages.

Full Go tests passed with Node, native PCRE2 and the standalone C oracle required
rather than skipped. Build/vet, independent Node fixtures, native capture-vector
comparison, browser cancellation/Unicode/limit/keyboard/axe/mobile tests and a
checksum-verified clean Windows archive installation passed. Final review found
and fixed pool wake/recycling, replacement numeric/panic, cache backing-storage
and LSP endpoint bugs, each with regression tests. The local race build could
not link Windows synchronization imports; no race pass is claimed.

Stable release remains HOLD pending real remote platform/race/native/install
results and explicit release review. ARM64 is cross-built, not runtime-certified.
Native history, arbitrary streaming, duplicate names, broader specialized
certification and manual editor/screen-reader checks remain visible boundaries.
No stable tag, registry upload or hosted deployment was performed.

Original scheduled SHAs through 22 December remain unchanged. New work has
ordinary commit timestamps. The 23–30 December 09:00 Asia/Kolkata jobs publish
the immutable local milestone batches, rather than implementing them again.
Each has four meaningful commits; M16 has five including the final audit.

## Publication and certification — 31 December 2026

All 33 M9–M16 commits are now on main. M9–M15 were already published; M16's
failed scheduled push was retried through its unchanged pinned guard script and
fast-forwarded the five overdue commits to f7d6015684be. The requested author
dates remain 23–30 December, with original committer dates. No history or dates
were rewritten during this continuation. The failed/completed job is disabled.

Observed remote quality (tests/vet/build/race/fuzz/version), playground browser,
benchmark and six-target package/native-amd64 installation workflows pass.
The final native C oracle initially failed to link on macOS with Zig. The
279955d correction uses Xcode's SDK-aware Clang there and lets other matrix
jobs continue independently; all three native/oracle jobs then passed. Go
runtime source and playground assets are unchanged by that CI correction.

A clean public-module installation of all three commands at f7d6015684be passes
without a local replacement. Exact heads, job IDs, run links and scope are in
docs/certification-2026-12-31.md and docs/evidence/2026-12-31.json. These observed
results supersede earlier pending-CI statements for the listed checks.

Stable release remains HOLD for the broader independent PCRE2 error/limit corpus,
manual editor/screen-reader checks, full ARM64 install/runtime matrix and separate
release approval. No stable tag, registry upload or hosted deployment occurred.
