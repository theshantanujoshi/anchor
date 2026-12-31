# Anchor: follow-on roadmap

Implementation revision: 20 December 2026. M9–M16 are implemented locally within
the scoped subsets below; see [the completion audit](m9-m16-completion.md).
The original acceptance criteria remain below for traceability. Publication and
the observed remote platform checks are recorded in
[31 December verification](certification-2026-12-31.md); broader conformance,
manual integration and stable publication remain open gates.
Task details and acceptance criteria continue at Task 49 in
[the task list](../tasks/todo.md). This extends the current project rather than
replacing the original roadmap or closing its outstanding certification gates.

## Starting point

The local preview contains project/baseline parsing and hybrid matching, a Go
profile, optional Node ECMAScript execution, native PCRE2 validation, JSON AST,
explanations/lint, extraction APIs, and conservative translation. See the
[evidence matrix](compatibility.md) for exact limits. Local availability and
publication are separate: existing commits are still governed by their staged
push plan. This document does not verify the latest remote CI results.

This was the pre-M9 starting point. The implementation now adds a separate
PCRE2 10.47 execution profile, selected native specialized examples, bounded NFA
capture history, insensitive project references and native ECMAScript `v` sets.
Production DFA acceleration and universal/backend-independent history remain
deferred. Exact current claims are in the support matrix, not inferred from
this original planning table.

## Recommended sequence

| Milestone | Priority | Tasks | User benefit | Exit condition |
|---|---|---|---|---|
| M9: Dependable preview | P0 | 49–51 | Trustworthy limits, diagnostics and installation | Existing claims audited; failures reproducible; module migration rehearsed |
| M10: Executable PCRE2 | P1 | 52–54 | Match PCRE2 patterns with correct captures | Real adapter exposes spans and enforced budgets; cross-platform oracle suite passes |
| M11: Better ECMAScript runtime | P1 | 55–57 | Deliberate JS index/state support and lower startup cost | UTF-16 API, Unicode sets subset and bounded worker lifecycle certified |
| M12: Advanced capture semantics | P2 | 58–60 | Insensitive references, bounded history, selected specialized syntax | Each accepted feature has explicit profile semantics and limits |
| M13: Developer tooling | P1 | 61–63 | Explain, debug and edit patterns interactively | Lossless syntax tree, bounded traces and language-server workflow work end to end |
| M14: File and extraction workflows | P2 | 64–66 | Process files and batches with useful output | Streaming subset decided; bounded batch CLI and selected replacement formats tested |
| M15: Measured execution improvements | P2 | 67–69 | Predictable costs and faster repeated workloads | Bounded cache, equivalent optimizations and repeatable regression evidence |
| M16: Accessible product and stable release | P2 | 70–72 | Try Anchor visually and install a supported release | Playground and packaging validated; stable API and release evidence reviewed |

P0 is prerequisite work. P1 offers the strongest next user value. P2 follows
demonstrated demand and the stated dependencies. Task count is not a duration
estimate; benchmark unfamiliar integrations before assigning calendar dates.
The first implementation batch should be Tasks 49–51, followed by the PCRE2
adapter decision. No new feature should wait for an unrelated web interface.

## Dependencies and release slices

```text
49 audit -> 50 diagnostics -> 51 module migration rehearsal
49 -> 52 PCRE2 adapter proof -> 53 execution -> 54 conformance
49 -> 55 UTF-16 model -> 56 Unicode sets -> 57 bounded workers
50 -> 58 insensitive references -> 59 history -> 60 specialized gate
50 -> 61 lossless tree -> 62 execution trace -> 63 language server
49 -> 64 streaming proof -> 65 file/batch CLI -> 66 replacement dialects
49 -> 67 bounded compile cache -> 68 AST optimizations -> 69 performance gates
61 + 62 + 63 -> 70 playground
51 + 54 + 57 -> 71 installation packages
54 + 57 + 60 + 63 + 66 + 69 + 70 + 71 -> 72 stable release audit
```

Each milestone ends in tests/build/vet and support-matrix review. Release the
proven slices independently as preview versions; stable v1 waits for Task 72.
Within each milestone, stop after a failed feasibility gate and retain a
structured unsupported result. Record blocked dependents; do not mark execution
tasks complete because a document explains why they are unavailable.

## Design boundaries

- Retain the inspectable Go pipeline and whole-pattern routing. Intra-pattern
  engine partitioning requires a separate design proving capture, assertion and
  backtracking behavior; it is outside this plan.
- PCRE2 must expose native capture vectors and match/depth/heap controls. Node
  V8 limits alone do not bound WASM memory. Compare maintained bindings, an
  audited native helper, and a controlled WASM host before choosing distribution.
- Existing Go APIs keep UTF-8 byte spans. A dedicated UTF-16 model may represent
  lone surrogates and interior-pair offsets without corrupting Go-string results.
- Preserve immutable compiled patterns. Histories, traces, worker pools, caches,
  and streaming state require independent memory/work/output budgets.
- Translation expands only when target semantics and independent oracles prove
  equivalence. Better syntax coverage alone does not justify translation.
- A web playground should first run local/browser-safe engines. A public server
  executing arbitrary advanced patterns needs a separate hosting/isolation
  design. No hosted deployment is authorized by this planning request.

## Optional backlog after evidence of demand

| Candidate | Prerequisite | Reason to defer |
|---|---|---|
| POSIX BRE/ERE profiles | Separate grammar and submatch-selection contract | Go `Longest()` alone is not full POSIX conformance |
| Unicode grapheme replacement/index APIs | Pinned segmentation version and dedicated result model | Scalar, byte, code-unit and grapheme indices must stay distinct |
| DFA/SIMD acceleration | Task 69 benchmarks and an eligible semantic subset | Previous DFA prototype regressed; a new implementation needs new evidence |
| Grammar-guided pattern builder | Stable syntax tree/schema | Generated patterns need explicit profile/policy round-trip tests |
| FFI bindings or WASI distribution | Stable ABI and packaging tests | Avoid freezing a second unstable interface |
| Expanded translation targets | Tasks 54/56/61 plus cross-oracle cases | Advanced semantic equivalence is not automatic |

No fuzzy matching, normalization, machine-generated explanations, hosted service,
or universal cross-dialect compatibility is implied by this roadmap.

## Risks and decisions

| Risk | Mitigation |
|---|---|
| Remaining correctness gaps hidden by earlier completed checkboxes | Task 49 re-audits claims and preserves incomplete certification gates |
| Native dependencies complicate installation | Decide runtime/platform matrix before PCRE2 integration; pure-Go base remains explicit |
| Workers outlive cancellation or leak state | Per-request IDs, bounded queues, killed workers and lifecycle stress tests |
| Feature expansion changes profile behavior | Add explicit modes or version profiles; retain existing conformance corpus |
| Streaming changes matches at chunk boundaries | Prove a narrow eligible subset first; reject unsupported lookaround/references |
| Product work obscures limits | Display actual engine, profile, offsets and resource outcomes in tools |

Routine defaults: library plus CLI remain primary; tools work offline where their
runtime permits; exact captures take priority over speculative acceleration.
Module-path publication, optional CGO/native distribution, editor packaging,
and any public deployment require concrete implementation decisions before the
corresponding release action. They do not block this planning document.

## Publication boundary

This revision adds planning documents only. It changes no existing dated commit,
scheduled batch, implementation behavior, dependency, or push automation. Any
future implementation commits need their own publication decision; the existing
four-per-day schedule targets immutable SHAs and does not include this roadmap.
