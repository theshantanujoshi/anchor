# Anchor documentation outline

Status: proposed for approval under the documentation-writer skill.

## Audience, goal, and scope

Audience: Go developers who know basic regular expressions and contributors
working on the parser or execution engines.

Reader goal: build Anchor from source, inspect and execute a pattern, retrieve
captures, and choose an execution policy with an accurate understanding of the
current limitations.

Scope: implemented behavior, reproducible CLI/library examples, public API,
syntax profiles, engine selection, resource limits, and contribution workflow.
Planned external dialects and future features appear only as roadmap items.
No installation via a published Go module is promised: go.mod currently declares
`module regex`, and a canonical module-path migration is separate implementation
work. No full PCRE2/ECMAScript compatibility or hard execution deadline is claimed.

## README and navigation

Update README.md to introduce Anchor, distinguish current capabilities from the
roadmap, retain upstream attribution, and link the four documentation categories.
Include one tested CLI quick start, project status, prerequisites, and links to
the license and development checks. Retain the current `regex` CLI command name
until the executable is explicitly renamed.

## Tutorial: first pattern and capture

Proposed file: docs/tutorials/getting-started.md.

1. Clone Anchor and verify Go 1.26.2 or a compatible newer toolchain.
2. Build and run the CLI from the checkout.
3. Inspect a project-profile pattern with bounded repetition and a named group.
4. Compare full matching with substring search using expected output.
5. Run a small Go example inside the checkout using Compile, Search, and
   NamedCapture; explain group zero, unmatched slots, and byte spans.
6. Run a lookahead with explicit leftmost-first policy and inspect a deliberate
   unsupported-policy error.

## How-to guides

Proposed file: docs/how-to/choose-engine.md.

- Select syntax profile, matching policy, and engine independently.
- Preserve baseline behavior or opt into project syntax.
- Use an approximate advanced timeout and handle execution errors.
- Recognize when a pattern cannot use the requested engine.

Proposed file: docs/how-to/use-captures.md.

- Retrieve numbered and named captures from Search results.
- Distinguish unknown names, unmatched groups, and empty captures.
- Slice original UTF-8 input safely using byte spans.
- Reuse a compiled pattern without mutating result or name-map state.

## Reference

Proposed files: docs/reference/cli.md and docs/reference/api.md.

- CLI commands, positional arguments, flags, defaults, output, and exit behavior.
- Public types and methods: Options, CompileOptions, Parse, Analyze, Compile,
  Pattern, Match, Capture, GroupNames, and NamedCapture.
- Distinguish parse errors, capability reports, compilation errors, execution
  errors, and successful searches with no match.
- Record offset units, concurrency contract, supported policies, and limits.
- State which flags apply to execution and what inspect currently reports.

Maintain docs/syntax.md as the current syntax reference, with feature/profile
status and examples. Correct its stale statement that capture results are planned.

## Explanation

Proposed file: docs/explanation/hybrid-execution.md.

- Explain the lexer, AST, capability analysis, compiler, and execution pipeline.
- Explain leftmost-first versus leftmost-longest with `a|ab` on `ab`.
- Describe ordered/tagged NFA execution, advanced AST translation, and why
  dialect syntax acceptance is not execution compatibility.
- Explain approximate timeouts, nullable capture-loop restrictions, and current
  unanchored-search complexity without overstating guarantees.

Consolidate docs/execution.md and docs/semantics.md into accurate reference and
explanation links. Correct stale claims about rune offsets in the public API,
pending advanced execution, and pending capture extraction. Preserve the
backend decision record as historical evidence, clearly labeled as such.

## Verification and ongoing maintenance

Run every published CLI example and compile/run each Go example. Verify links
and compare API descriptions with current source. Keep implementation decisions
and the task roadmap separate from user-facing instructions. Update affected
reference pages and examples whenever a feature or default changes.

Full content awaits outline approval; no feature implementation is resumed by
this documentation proposal.
