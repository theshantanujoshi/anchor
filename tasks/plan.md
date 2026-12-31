# Implementation Plan: Hybrid Regex Parser in Go

Status (31 December 2026): M9–M16 preview implementation and all eight batches are published. Required Windows/Linux/macOS native/race checks, browser checks and amd64 package installations have observed passing results. Remaining independent conformance/manual integration/stable-release gates stay open; DFA remains deferred. See docs/certification-2026-12-31.md and docs/compatibility.md. Original planning text below is historical context.

## Overview

Build a Go regex library using [three-thirds/regex-parser](https://github.com/three-thirds/regex-parser) as the baseline. Preserve its inspectable lexer-to-matcher pipeline and CLI, then add explicit syntax rules, useful diagnostics, and capability analysis before introducing hybrid behavior. The upstream import, implementation, reference suites, and documentation are now present; original planning findings below remain historical context.

Confirmed requirements: Go, the linked baseline, multiple execution engines, multiple dialects, and a roadmap covering the full feature set. Library plus CLI is the proposed delivery format. This is a staged roadmap, not a promise to fit every feature into the first release. Detailed tasks and checkpoints live in [todo.md](todo.md).

## Baseline Findings

Inspected upstream revision: [`7d05b04d1a74743043ec40c329b03e3f1c5a80c2`](https://github.com/three-thirds/regex-parser/tree/7d05b04d1a74743043ec40c329b03e3f1c5a80c2).

- Existing packages: `lexer`, `parser`, `ast`, `nfa`, `matcher`, `cmd/regex`, and end-to-end tests in `tests`.
- Recursive-descent parsing already implements alternation, concatenation, grouping, literals, dot, `*`, `+`, `?`, classes, ASCII shorthand classes, and input anchors.
- Thompson construction compiles the AST to an NFA. `Match` matches the entire input. `Search` returns leftmost-longest matches with rune offsets.
- Group parentheses disappear from the AST, so there is no capture identity or capture-result support.
- Tokens have no source spans. Unterminated classes and some escapes fall back to literals. Repeated quantifiers are parsed as nested operators, so `a*?` currently does not mean lazy repetition.
- The lexer and matcher use runes, but `\w` and `\d` use ASCII ranges. Unicode iteration does not imply Unicode property support.
- Search restarts the NFA at successive input positions. Worst-case search can be quadratic in input length for a fixed pattern; do not describe the complete baseline as a linear-time search engine.
- The module is named `regex` and declares Go `1.27`. At initial inspection the workspace contained no implementation and had Go `1.26.2`. Select and verify a supported toolchain before importing or changing the directive. No upstream tests were executed during this source inspection.
- Upstream is MIT licensed. Preserve its copyright and license if source is reused.

Source basis: upstream README, `go.mod`, `lexer/{lexer,token}.go`, `parser/{parser,parser_test}.go`, `ast/ast.go`, `nfa/compiler.go`, `matcher/matcher.go`, `cmd/regex/main.go`, `tests/engine_test.go`, and LICENSE at the revision above.

## Confirmed Hybrid Design

The user selected options 1 and 2 from the clarification question: **multiple execution engines plus multiple dialects**. The question's option 2 was multiple dialects, not DFA acceleration; DFA work remains a later optimization.

Two independent choices define each request:

- **Dialect:** how the pattern is parsed and what its operators mean. Proposed profiles: baseline compatibility, a documented project-extension profile for the early advanced features, Go/RE2-style, ECMAScript, and PCRE2.
- **Engine policy:** which certified executor may run that dialect and feature set. Proposed modes: automatic selection, regular-only, and advanced opt-in.

A PCRE2-looking pattern does not imply a PCRE2-compatible executor. A backend implementing .NET-like syntax, for example, is not automatically a PCRE2 implementation. Each supported dialect/feature/backend combination needs evidence. Parse-only support may precede matching support, and the API must expose that distinction.

Use whole-pattern routing first. Defer splitting a pattern across engines; capture state, assertions, and match ordering make that substantially harder.

## Proposed Architecture Decisions

- Retain the custom parser and Thompson NFA for continuity with the baseline. Do not replace the parser with Go's `regexp/syntax` without an explicit change in project goal.
- Keep parsing, semantic validation, backend capability checks, and execution distinct. A pattern can be syntactically valid while unsupported by the selected execution mode.
- Represent groups and bounded repetitions explicitly. Use byte source spans `[start,end)` so diagnostics can slice the original pattern. Keep baseline rune match offsets behind its existing API; any new byte-based result API must have explicit conversions and tests.
- Add a dialect option and versioned profiles at the foundation. Start with baseline compatibility and a project-extension profile with explicitly defined semantics; certify a Go-style profile and then ECMAScript and PCRE2. Share parser machinery, but keep dialect-specific grammar, flags, escapes, and validation explicit. The project profile must have its own stable contract rather than accepting every construct from every dialect. Do not claim external dialect compatibility from syntax acceptance alone.
- Preserve baseline leftmost-longest search in compatibility mode. A backend with leftmost-first semantics cannot be used as a transparent substitute. Agree one policy per public mode and test ambiguous cases such as `a|ab` on `ab`.
- Analyze AST features and backend capabilities structurally. Never choose an engine by searching the pattern text for special characters or by retrying after an arbitrary compile failure.
- Proposed engine modes: `auto`, `nfa`, and opt-in `advanced`. In `nfa`, unsupported features produce a diagnostic. In `auto`, route only to a backend certified for the requested syntax and semantics. Expose the chosen backend and routing reason through an analysis result.
- Evaluate a maintained Go advanced engine before considering a custom backtracking VM. A candidate must pass licensing, portability, semantic, offset, cancellation, and resource-limit checks. No dependency is selected by this plan.
- Require typed execution errors distinct from no-match. Apply pattern/depth/compiled-size limits before execution. For a backtracking backend, require enforceable execution limits; a goroutine abandoned after a timer is not cancellation.
- Proposed first advanced feature: positive lookahead, `foo(?=bar)`. Backreferences require capture semantics and must be separately scoped. Lookaround alone does not inherently require backtracking; backend choice is an implementation decision.
- Preserve original dialect syntax, flags, source text, and spans in the parsed representation; lower only when semantics are preserved. No blanket string rewriting to fit a backend. A backend may receive original source only after certification for that exact profile.
- New public results use UTF-8 byte spans into the original Go string; baseline APIs retain rune spans. ECMAScript execution needs explicit UTF-16 code-unit behavior, Unicode-mode behavior, and index conversion. A rune-only executor must reject unsupported ECMAScript execution cases rather than imitate them incorrectly.
- Match ordering is dialect-specific. Regular syntax alone does not prove the baseline NFA can implement leftmost-first captures or lazy quantifiers. Introduce ordered/tagged execution before certifying these features on the regular path.
- Pin Go syntax reference, ECMAScript edition, PCRE2 release/options, and Unicode data version in the conformance matrix. Feature status includes parse, validate, execute, explain, and translate separately.

## Proposed Release Boundaries

**Foundation release:** reproducible upstream baseline, documented syntax contract, source diagnostics, strict escape/class handling, bounded repetitions, preserved group metadata, AST capability analysis, and library/CLI inspection. Existing supported matching continues to work; capture metadata does not imply captured-substring results.

**Hybrid MVP:** one proven advanced construct executes through an explicitly bounded backend, regular patterns stay on the NFA where semantics match, and incompatible syntax or match policies return clear errors. Dialect selection already exists; the inspect command explains routing and per-profile support before matching. This milestone does not yet promise three complete dialects.

**Complete product roadmap:** the later milestones below schedule capture results, backreferences, lookaround, Unicode, flags, richer quantifiers, AST output, explanations, dialect coverage, extraction APIs, translation, and optimization. Specialized dialect features have explicit research gates instead of implied support promises.

## Dependency Graph

```text
1 Baseline -> 2 Syntax/semantic contract -> 3 Diagnostics -> 4 Escape/class rules
                                                         -> 5 Bounded repeats
                                                         -> 6 Group metadata
4 + 5 + 6 -> 7 Analysis API -> 8 Backend feasibility decision
7 -> 9 CLI analysis
8 + 9 -> 10 Bounded advanced adapter -> 11 Whole-pattern routing
11 -> 12 Hybrid conformance and release documentation
```

Tasks 10-12 depend on a successful Task 8 backend experiment. If it finds no acceptable backend, retain the foundation release and replan advanced execution rather than silently reducing guarantees. A custom VM would need its own design and task breakdown; it is not hidden inside an adapter task.

## Task List

### Phase 1: Reproducible baseline and syntax contract

- [x] Task 1: Establish a reproducible baseline.
- [x] Task 2: Specify syntax and observable semantics.
- [ ] Checkpoint A: Baseline verified; contract reviewed.

### Phase 2: Reliable syntax extensions

- [x] Task 3: Report source-positioned syntax errors.
- [x] Task 4: Make escape and character-class handling explicit.
- [ ] Checkpoint B: Diagnostics and malformed syntax verified.
- [x] Task 5: Match bounded repetitions.
- [x] Task 6: Preserve group identity in the AST.
- [ ] Checkpoint C: Foundation extensions work end to end.

### Phase 3: Explainable capabilities and feasibility

- [x] Task 7: Expose AST capability analysis through a Go API.
- [x] Task 8: Prove the selected hybrid design in a small experiment.
- [x] Task 9: Expose analysis through the CLI.
- [ ] Checkpoint D: Foundation complete; hybrid decision recorded.

### Phase 4: Hybrid execution

- [x] Task 10: Implement the bounded advanced-engine adapter.
- [x] Task 11: Route complete patterns through a common execution API.
- [x] Task 12: Verify hybrid behavior and document the release.
- [ ] Checkpoint E: Release acceptance met.

### Later Milestones

Tasks 13-48 and their checkpoints are detailed in [todo.md](todo.md). The ordered milestone table below is the roadmap index; task ranges do not override explicit task dependencies.

| Milestone | Tasks | Features delivered | Exit condition |
|-----------|-------|--------------------|----------------|
| M0: Reproducible foundation | 1-4 | Baseline import, dialect/semantic contract, positioned errors, escapes/classes | Baseline builds; malformed syntax is explicit |
| M1: Inspectable hybrid MVP | 5-12 | Bounded repetition, group AST, capability API, backend proof, inspect CLI, bounded advanced execution | One advanced construct and regular patterns route correctly under declared profiles |
| M2: Useful matching library | 13-18 | Ordered regular execution, numbered/named captures, lazy quantifiers, flags, boundaries | Captures and match priority agree with the selected dialect |
| M3: Advanced expressions | 19-24 | Lookahead, fixed-width lookbehind, backreferences, atomic groups, possessive quantifiers, capture-history policy | Each feature is certified or clearly rejected per backend/profile |
| M4: Unicode and Go profile | 25-30 | Unicode properties/case folding, common escape families, Go profile and reference suite | Versioned Go-profile matrix reports tested coverage |
| M5: ECMAScript and PCRE2 profiles | 31-36 | ECMAScript grammar/UTF-16 semantics, PCRE2 grammar/options, dialect conformance suites | Parse and execution support are reported separately; no silent semantic drift |
| M6: Inspection and extraction tools | 37-42 | JSON AST, deterministic explanations, diagnostics/linting, match iteration, replacement, split | Library and CLI provide documented, bounded workflows |
| M7: Portability and performance | 43-45 | Compatibility reports/limited translation, single-pass NFA search, bounded DFA feasibility | Semantic-preserving conversions only; performance backed by workloads |
| M8: Specialized compatibility and stable release | 46-48 | Gated rare constructs, cross-platform release automation, public API compatibility contract | Supported matrix and reproducible release checks pass |

Milestones are acceptance boundaries, not calendar commitments. Task sizes describe implementation slices; estimates in weeks require backend/toolchain choices and measured progress. M1 is the proposed first release; all milestones remain in the roadmap.

## Full Feature Coverage and Limits

- **Core syntax:** literals, dot, alternation, concatenation, empty branches where legal, character classes/ranges/negation, escaping, anchors, and exact/open/bounded repetition.
- **Groups/results:** capturing and noncapturing groups, named groups, numbering/name validation, unmatched and repeated group behavior, and explicit capture-history policy.
- **Quantifiers:** greedy and lazy matching, possessive forms and atomic groups where defined. Their existence in the AST does not certify engine support.
- **Assertions/references:** word boundaries, start/end variants, positive/negative lookahead, fixed-width lookbehind, numbered/named backreferences, and a separate gate for variable-width lookbehind.
- **Flags/text:** case-insensitive, multiline, dot-all, ungreedy/free-spacing where applicable, scoped flags, dialect escape families, Unicode properties/categories/scripts, property negation, pinned case folding, and ECMAScript UTF-16/Unicode modes. Do not normalize text implicitly.
- **Profiles:** baseline compatibility, project extensions, versioned Go/RE2-style syntax, ECMAScript syntax/modes, and PCRE2 syntax/options. POSIX BRE/ERE is a later profile candidate, not included by merely using the label RE2-style.
- **Tools/APIs:** parse, validate, compile, full match, search, find-all/iteration, captures, replacement, split, tokens, text/JSON AST, engine explanation, deterministic natural-language explanation, linting, and compatibility reports. No LLM service is required for explanations.
- **Portability:** compare dialects and translate a proven subset; reject lossy conversion unless a future explicit API defines it. Backend-specific extensions remain visible.
- **Execution quality:** limits, cancellation, concurrency policy, offset conversions, adversarial tests, fuzzing, versioned conformance corpora, compile/search benchmarks, bounded caches, and optional DFA acceleration. No universal linear-time claim applies to backreferences or backtracking execution.
- **Specialized compatibility gate:** conditionals, recursion/subroutines, branch-reset groups, duplicate names, backtracking control verbs, reset-start constructs, grapheme clusters, Unicode set operations/string properties, and variable-width lookbehind. Task 46 classifies each; supported implementation is split into new focused tasks after the feasibility decision. Unsupported constructs receive structured diagnostics.
- **Outside this roadmap:** hosted service/UI, language bindings, structured extraction grammar, approximate/fuzzy matching, and intra-pattern engine partitioning. These need separate product requirements.

## Extended Dependencies

```text
Hybrid MVP (1-12)
  -> ordered execution (13) -> capture extraction (14) -> named captures (15)
  -> lazy/flags/boundaries (16-18)
  -> assertions and references (19-21) -> atomic/possessive/history (22-24)
  -> Unicode/escapes (25-28) -> Go profile and corpus (29-30)
  -> ECMAScript grammar and UTF-16 execution (31-33)
  -> PCRE2 grammar and backend certification (34-36)
  -> AST/explanations/lint/iteration/replacement/split (37-42)
  -> compatibility translation (43), search optimization (44), DFA spike (45)
  -> specialized-feature decision (46) -> releases (47) -> stable API (48)
```

Tasks 37-39 can follow the relevant stable AST contracts earlier; Tasks 40-42 need certified capture/iteration semantics. Frontend and tooling work may overlap in future sessions after shared contracts are stable. No parallel agent work is needed to create this roadmap.

## Verification Strategy

Use focused Go tests for each feature and `go build ./...` at each implementation step. At phase checkpoints run `go test ./...` and `go vet ./...`. Add adversarial input, Unicode offset, ambiguous-match, zero-width, malformed syntax, and limit-exhaustion cases where relevant. Fuzz the parser after spans and strict parsing exist. Compare with Go's standard library only on a documented intersection of syntax and semantics; for full-string matching, anchor the reference pattern as `\A(?:pattern)\z`. For leftmost-longest search use a reference configured with `Longest()` and explicitly reconcile shorthand, dot/newline, and empty-expression differences. Never make the oracle define undocumented project behavior.

Benchmark compilation and search before making speed claims. Include long unsuccessful searches because the baseline restarts matching at every position. A benchmark measures behavior; it does not prove a complexity bound. No speed target is set until workloads and budgets are agreed.

## Risks and Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| Multiple dialects multiply semantic combinations | High | Version profiles and certify each feature/backend/mode tuple separately. |
| Engines disagree on match ordering or flags | High | Restrict shared modes to tested semantics; reject incompatible requests. |
| Advanced syntax is silently parsed as literals | High | Reserve operators and return positioned unsupported-feature errors. |
| Backtracking exhausts resources | High | Opt-in mode, enforceable backend budgets, typed failures, adversarial tests. |
| Capture support grows into a new VM | High | Preserve group metadata first; separately scope capture results and backreferences. |
| Huge repetitions expand the NFA | High | Validate bounds and enforce compiled-state limits before allocation. |
| Go directive does not match available toolchain | Medium | Choose and verify toolchain during baseline setup; never edit the directive blindly. |
| Rune and byte offsets are mixed | Medium | Document units per API and test multibyte patterns and inputs. |
| Extension tasks expand beyond one session | Medium | Cap planned file sets at five; split before implementing broader work. |

## Open Questions for Review

1. Proposed first release is M1, with the full feature set distributed across M2-M8; review release boundaries rather than choosing a single narrow feature forever.
2. Confirm library plus CLI as the delivery format before implementation; this is the proposed default.
3. Is learning engine internals a priority over reusing an advanced backend?
4. Should new modes preserve leftmost-longest matching or offer leftmost-first matching? How much baseline compatibility matters?
5. Must everything be pure Go, and what runtime/compilation budgets should advanced execution enforce?
6. What repository/module path and minimum Go version should the project use?

## Review and Implementation Boundary

The requested work is the roadmap; this revision does not begin implementation. The selected planning skill requires human review before implementation. Hybrid meaning is now resolved; remaining defaults and compatibility targets can be finalized when implementation is requested.



## Current implementation slices: Tasks 17–18

1. Add project `i`/`s` directives and scoped groups. Lower ASCII folding and
   dot/newline choices into existing AST classes; preserve flag metadata for
   inspection. Verify scope restoration, negated classes, malformed flags,
   captures, and both engines before committing locally.
2. Add `m` and line assertions to finish Tasks 17–18. Preserve absolute escapes,
   propagate LF line positions through all NFA executors, and lower equivalent
   advanced assertions. Verify empty/final-newline/CRLF/multibyte cases against
   Go's documented common subset, then run all tests/build/vet.

These slices span parser/AST, execution, and documentation separately because
this vertical feature exceeds the original five-file estimate. Existing reference
sections will be updated under the approved documentation structure. No push;
normal Git timestamps. Unicode folding and external dialect variants stay deferred.

## Current implementation slices: Tasks 19–20

1. Certify lookahead captures, rollback, nesting, and zero-width matching against
   explicit expected spans for regexp2 v1.12.0. Add advanced eligibility to
   inspection so a parseable assertion is distinguishable from executable syntax.
2. Add lookbehind AST/parser support and bounded structural width analysis in
   rune units. Allow equal-width alternatives and exact repetitions; reject
   variable-width bodies before backend compilation. Certify both polarities,
   capture direction, Unicode offsets, flags, nested assertions, and routing.

Shared AST traversal, parser, and engine changes form one vertical lookbehind
slice; its file count exceeds the initial roadmap estimate. Update the existing
syntax/execution references and task status, run tests/build/vet, and commit
locally with normal timestamps. Do not push as part of this batch.


## Final preview boundary

Tasks 1-48 now have implementation or explicit research-gate outcomes. This does
not close the remote race/platform or stable-publication checkpoints. PCRE2
execution and specialized production syntax require the follow-up adapter work
in the backend decision. DFA stays experimental after measured regression.
The authoritative supported matrix is docs/compatibility.md; unchecked
checkpoints describe remaining certification/review gates rather than hidden
feature claims. Scheduled daily batches begin 2026-12-16 at 09:00 Asia/Kolkata.


## Follow-on roadmap: Tasks 49-72

Proposed on 20 December 2026 in response to the request for additional
functionalities. See [the follow-on roadmap](../docs/roadmap-next.md) for priorities,
architecture, milestone dependencies and risks. Detailed executable acceptance
criteria are appended in todo.md; no implementation starts in this revision.
Existing certification checkpoints and historical records are retained.

| Milestone | Tasks | Scope |
|---|---|---|
| M9 | 49-51 | Reliability audit, diagnostics, canonical module rehearsal |
| M10 | 52-54 | Real PCRE2 execution adapter and cross-platform certification |
| M11 | 55-57 | Dedicated UTF-16 state, Unicode sets, bounded native workers |
| M12 | 58-60 | Insensitive references, bounded capture history, specialized gates |
| M13 | 61-63 | Lossless syntax, bounded traces, language server |
| M14 | 64-66 | Streaming feasibility, file/batch CLI, replacement adapters |
| M15 | 67-69 | Bounded compile cache, proven optimizations, performance gates |
| M16 | 70-72 | Local playground, installation channels, stable release audit |

Each task is a small or medium proposed slice (at most five initial files).
If implementation requires broader shared-contract changes, split the task
before coding. Native integration/streaming/specialized tasks have explicit
proceed/defer gates. A defer outcome leaves dependent functionality blocked,
not implemented. Recommended first batch: Tasks 49-51.

This extends the same project plan; it does not overwrite incomplete review or
certification work. Existing scheduled pushes remain pinned to their original
SHAs. New roadmap files are local planning changes and are not added to those
batches, dated commits, or release/publication actions.

### Implementation outcome — 20 December 2026

The user authorized finishing M9–M16 now. Implementation, local verification and
fresh-context review are complete within the explicitly documented subsets;
see docs/m9-m16-completion.md and tasks/todo.md for outstanding certification.
New commits are isolated on feature/m9-m16 so the original immutable scheduled
SHAs through 22 December remain valid. The eight later automations now use
exact milestone commit targets and push-only prompts on their original dates.
Stable publication remains a separate blocked release decision, not an inferred
consequence of a completed implementation plan.
