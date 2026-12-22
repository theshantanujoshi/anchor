# Hybrid Regex Parser: Implementation Tasks

Status: implemented to the preview support matrix; research gates have explicit defer outcomes and remote race/platform certification remains pending. See progress.md for evidence. Hybrid scope is confirmed as multiple engines plus multiple dialects. See [plan.md](plan.md) for milestones and architecture. Library plus CLI is the proposed delivery format. Paths below are proposed local paths after baseline setup. Commands are future verification steps, not claims that tests have run. Later dialect features are implemented only against pinned specifications and certified backends.

## Task 1: Establish a reproducible baseline

**Description:** Bring the pinned upstream baseline into this workspace while preserving these planning files and upstream attribution. Establish the chosen module path and supported Go toolchain. Preserve an auditable record of the original revision and any module-only changes.

**Acceptance criteria:**
- [x] Source corresponds to the inspected revision; upstream LICENSE and attribution remain present.
- [x] Module path, internal imports, and minimum Go version agree with a verified available toolchain.
- [x] Existing tests and the CLI examples run before feature changes, or baseline failures are recorded and resolved explicitly.

**Verification:** `go version`; `go test ./...`; `go build ./...`. Manually run `go run ./cmd/regex search '\d+' 'order #4821 shipped'` and confirm `4821`.

**Dependencies:** Reviewed plan and module/toolchain decisions.

**Files likely touched:** Import the upstream tree as one reproducible source snapshot; feature edits are limited to `go.mod`, `README.md`, and module import paths if renamed. This is a source-import exception to the normal five-file limit, not a feature implementation task. If import rewriting is broad, keep the original module for this task and split renaming into a separate task.

**Estimated scope:** Small setup; upstream snapshot contains existing files rather than new feature development.

## Task 2: Specify syntax and observable semantics

**Description:** Define the dialect-profile contract and first-release support matrix before changing parser behavior. Hybrid now means multiple engines plus multiple dialects; preserve both tracks throughout the roadmap.

**Acceptance criteria:**
- [x] A syntax matrix marks supported, reserved, and deferred constructs, including empty expressions, repeated quantifiers, escapes, flags, and malformed classes.
- [x] Contract specifies full match versus search, match ordering, offset units, dot/newline, shorthand classes, and invalid UTF-8 behavior with examples.
- [x] Profiles identify baseline, project extensions, Go-style, ECMAScript, and PCRE2 targets with pinned reference versions; parse/execute support, public engine modes, budgets, and staged milestones are recorded after review.

**Verification:** Review examples `a|ab` on `ab`, `a*?`, an empty pattern, `\\`, and a multibyte input against the written contract; existing `go test ./...` and `go build ./...` still pass.

**Dependencies:** Task 1; confirmed hybrid scope and reviewed implementation defaults.

**Files likely touched:** `docs/syntax.md`, `docs/semantics.md`, `tasks/plan.md`, `tasks/todo.md`.

**Estimated scope:** Medium: 4 documentation files.

## Checkpoint A: Baseline and contract

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass with the selected toolchain.
- [ ] Upstream import is attributable and reproducible.
- [ ] Human review has confirmed the combined engine/dialect architecture and first-release boundary before extension work.

## Task 3: Report source-positioned syntax errors

**Description:** Add token byte spans and typed parser diagnostics while preserving current supported AST output. Cover multibyte source text and EOF positions.

**Acceptance criteria:**
- [x] Tokens expose valid byte spans into the original pattern, including escaped tokens and classes.
- [x] Parser errors include stable error codes and spans for unmatched parentheses and invalid ranges.
- [x] Multibyte and EOF cases report correct locations without panics.

**Verification:** `go test ./lexer ./parser -run 'Test.*(Span|Diagnostic)'`; `go build ./...`. Manually inspect a diagnostic after a multibyte literal.

**Dependencies:** Task 2.

**Files likely touched:** `lexer/token.go`, `lexer/lexer.go`, `lexer/lexer_test.go`, `parser/parser.go`, `parser/diagnostics_test.go`.

**Estimated scope:** Medium: 5 files.

## Task 4: Make escape and character-class handling explicit

**Description:** Apply the agreed strict syntax rules to escapes and class boundaries, including escaped delimiters. Replace accidental literal fallback only where the reviewed contract calls for it.

**Acceptance criteria:**
- [x] Escaped class delimiters and literal metacharacters tokenize and match according to the syntax matrix.
- [x] Trailing escapes, unclosed classes, invalid ranges, and reserved unsupported constructs return positioned diagnostics as specified.
- [x] Existing shorthand classes retain their documented character sets; new Unicode properties are not implied.

**Verification:** `go test ./lexer ./parser ./tests`; `go build ./...`. Inspect valid escaped brackets alongside a malformed class.

**Dependencies:** Task 3.

**Files likely touched:** `lexer/lexer.go`, `lexer/lexer_test.go`, `parser/parser.go`, `parser/parser_test.go`, `tests/engine_test.go`.

**Estimated scope:** Medium: 5 files.

## Checkpoint B: Syntax reliability

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass.
- [ ] Malformed syntax has useful locations; supported escapes have end-to-end regression coverage.

## Task 5: Match bounded repetitions

**Description:** Add explicit repetition bounds to the AST and compile the selected `{n}`, `{n,}`, and `{n,m}` forms through the NFA. Use contextual parsing of existing literal brace/digit tokens to keep the change small.

**Acceptance criteria:**
- [x] `a{2}`, `a{2,}`, and `a{2,4}` parse and match correctly, including zero bounds.
- [x] Reversed/overflowing/excessive bounds fail before unsafe expansion; compiled-state growth has an explicit limit.
- [x] Escaped braces remain literals; ambiguous or malformed forms follow the reviewed contract.

**Verification:** `go test ./parser ./nfa ./tests -run 'Test.*(Repeat|Bound)'`; `go build ./...`. Check a valid bounded pattern and a rejected oversized bound.

**Dependencies:** Task 4.

**Files likely touched:** `ast/ast.go`, `parser/parser.go`, `nfa/compiler.go`, `ast/print.go`, `tests/repetition_test.go`.

**Estimated scope:** Medium: 5 files. If limits require broader NFA builder changes, split the limit mechanism into a prerequisite task.

## Task 6: Preserve group identity in the AST

**Description:** Preserve ordinary and noncapturing group nodes with stable capture numbering. Teach existing compilation to traverse groups without promising capture-result extraction.

**Acceptance criteria:**
- [x] Ordinary groups preserve left-to-right capture numbers; `(?:...)` creates no capture slot.
- [x] AST printing shows group identity and NFA matching still accepts previously supported grouped patterns.
- [x] Tests explicitly distinguish available group metadata from deferred captured-substring results.

**Verification:** `go test ./parser ./ast ./nfa ./tests`; `go build ./...`. Inspect nested groups and a noncapturing group.

**Dependencies:** Task 5.

**Files likely touched:** `ast/ast.go`, `ast/print.go`, `parser/parser.go`, `parser/parser_test.go`, `nfa/compiler.go`.

**Estimated scope:** Medium: 5 files.

## Checkpoint C: Foundation extensions

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass.
- [ ] Bounded repetition and preserved group metadata work through the existing CLI.
- [ ] Existing baseline output changes are intentional and documented.

## Task 7: Expose AST capability analysis through a Go API

**Description:** Add a reusable analysis entry point that reports required features and explains whether the AST is supported by a backend under the requested semantics. Keep analysis independent of execution.

**Acceptance criteria:**
- [x] A library caller can select a versioned dialect profile, parse/analyze a pattern, and inspect group/repetition features and NFA eligibility; unimplemented profiles return explicit unsupported-profile errors.
- [x] Syntax errors, reserved features, and backend incompatibility have distinct outcomes.
- [x] Analysis has pattern-size/depth limits and returns deterministic reasons rather than substring-based guesses.

**Verification:** `go test ./analysis ./... -run 'Test.*(Analysis|Capability|Limit)'`; `go build ./...`. Compare ordinary groups with an explicitly reserved advanced operator.

**Dependencies:** Tasks 4, 5, 6.

**Files likely touched:** `analysis/analysis.go`, `analysis/analysis_test.go`, `regex.go`, `regex_test.go`, `parser/parser.go`.

**Estimated scope:** Medium: 5 files. Public API names are proposed.

## Task 8: Prove the selected hybrid design

**Description:** Run one narrow feasibility experiment before committing to a second execution backend. Evaluate a maintained Go backend using positive lookahead and ambiguous/Unicode/limit cases under an explicitly named dialect profile. This is an isolated experiment, not production integration; a backend's native dialect must not be relabeled PCRE2 or ECMAScript.

**Acceptance criteria:**
- [x] Record candidate/version/license, pure-Go or CGO requirements, supported syntax, match ordering, and offset conventions.
- [x] Demonstrate `foo(?=bar)` on `foobar`, `a|ab` on `ab`, a multibyte input, and deterministic resource-limit failure; show how execution actually stops.
- [x] Record proceed/reject with evidence. If no candidate meets the contract, stop this track and propose smaller scope or separate custom-engine tasks.

**Verification:** `go test ./internal/experiments/... -v`; `go build ./...`. Review the recorded commands and observations, including the exact certified profile/subset, in the decision document.

**Dependencies:** Task 7 and dialect contract from Task 2.

**Files likely touched:** `docs/decisions/hybrid-backend.md`, `internal/experiments/backend_test.go`, `go.mod`, `go.sum`.

**Estimated scope:** Medium: up to 4 files; time-box to one focused session.

## Task 9: Expose analysis through the CLI

**Description:** Add an inspection command that calls the same library analysis API and explains capabilities, requested semantics, and engine eligibility.

**Acceptance criteria:**
- [x] `regex inspect --dialect <profile> <pattern>` reports features, profile/version, parse/execution support, and eligibility without running a match.
- [x] Invalid patterns include diagnostic locations and a nonzero exit status.
- [x] Existing tokens, parse, match, and search commands remain usable.

**Verification:** `go test ./cmd/regex`; `go build ./...`. Run `go run ./cmd/regex inspect 'a{2,4}'` and inspect one malformed pattern.

**Dependencies:** Task 7.

**Files likely touched:** `cmd/regex/main.go`, `cmd/regex/main_test.go`, `README.md`.

**Estimated scope:** Medium: 3 files.

## Checkpoint D: Foundation release and hybrid decision

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass.
- [ ] Library and CLI expose reliable parsing and capability analysis.
- [ ] Hybrid experiment is reviewed; selected backend and semantic limits are recorded before Tasks 10-12.

## Task 10: Implement the bounded advanced-engine adapter

**Description:** Wrap the successful Task 8 backend behind a small internal interface. Prove the chosen advanced feature through that adapter before exposing automatic routing.

**Acceptance criteria:**
- [x] Adapter compiles and searches the selected positive-lookahead example with explicitly declared semantics.
- [x] Compile failures, no-match, execution-limit failures, and cancellation are distinguishable; backend offsets convert correctly.
- [x] Backend handles are safe for the documented reuse/concurrency policy and execution budgets are enforced inside the backend.

**Verification:** `go test -race ./internal/engine/...`; `go build ./...`. Run the limit-exhaustion and multibyte-offset tests against the actual dependency.

**Dependencies:** Successful Task 8; Checkpoint D.

**Files likely touched:** `internal/engine/engine.go`, `internal/engine/advanced.go`, `internal/engine/advanced_test.go`, `go.mod`, `go.sum`.

**Estimated scope:** Medium: 5 files. If no backend qualifies, this task is blocked rather than replaced with an entire custom VM.

## Task 11: Route complete patterns through a common execution API

**Description:** Recognize the one approved advanced construct in the parser, analyze it, and route the complete pattern through the certified backend. Expose explicit engine modes through the library before extending the CLI.

**Acceptance criteria:**
- [x] Positive lookahead has an explicit AST node; regular patterns use the NFA and the approved advanced case uses the adapter.
- [x] Forced NFA mode rejects advanced nodes; incompatible match-order modes fail clearly instead of silently changing results.
- [x] Syntax or compile errors never trigger blind fallback; results expose dialect, backend choice, and typed execution errors; uncertified dialect/backend combinations are rejected.

**Verification:** `go test ./... -run 'Test.*(Hybrid|Lookahead|Routing)'`; `go build ./...`. Verify regular, advanced, forced-NFA, ambiguous-order, and no-match cases through the public API.

**Dependencies:** Tasks 9, 10.

**Files likely touched:** `ast/ast.go`, `parser/parser.go`, `analysis/analysis.go`, `regex.go`, `tests/hybrid_test.go`.

**Estimated scope:** Medium: 5 files. Limit this slice to one construct and search behavior. Captures, backreferences, additional assertions, and broader mode combinations require separate tasks.

## Task 12: Verify hybrid behavior and document the release

**Description:** Add CLI access to the selected hybrid mode, fuzz parser boundaries, and document the measured limitations and first-release feature matrix. Keep the release limited to behavior already proven in Task 11.

**Acceptance criteria:**
- [x] CLI can request the documented engine mode and reports unsupported modes and limit errors distinctly.
- [x] A parser fuzz target and conformance cases cover malformed patterns, multibyte input, ambiguous matches, and advanced-mode failures.
- [x] README states supported syntax, match semantics, resource limits, attribution, and deferred features; benchmarks include long unsuccessful search without unsupported speed claims.

**Verification:** `go test ./...`; `go test -race ./...`; `go vet ./...`; `go build ./...`; `go test ./parser -run '^$' -fuzz '^FuzzParse$' -fuzztime=30s`; `go test ./tests -run '^$' -bench . -benchmem`. Manually exercise CLI regular and advanced examples.

**Dependencies:** Task 11.

**Files likely touched:** `cmd/regex/main.go`, `cmd/regex/main_test.go`, `parser/parser_fuzz_test.go`, `tests/conformance_test.go`, `README.md`.

**Estimated scope:** Medium: 5 files. Benchmarks can live in the conformance test file for this initial release; split broader performance work later.

## Checkpoint E: M1 hybrid MVP acceptance

- [ ] Approved first-release criteria are met and all required verification commands pass.
- [ ] Documentation distinguishes parser support from execution support and reports offset units accurately.
- [ ] Human review sees the working baseline, chosen hybrid behavior, and remaining limitations.

## Task 13: Preserve leftmost-first priority in regular execution

**Description:** Add an ordered regular executor without changing the baseline leftmost-longest mode. Establish the priority rules needed by captures and lazy repetition.

**Acceptance criteria:**

- [x] Alternation priority for `a|ab` on `ab` follows the selected mode and profile.
- [x] Greedy search and zero-width matches follow documented priority without dropping viable paths.
- [x] Regular-only execution rejects semantics it cannot yet implement rather than switching backend silently.

**Verification:** `go test ./matcher ./internal/engine ./... -run 'Test.*(Priority|Ordered|Hybrid)'`; `go build ./...`. Manual check: Check ambiguous alternation under both ordering modes.

**Dependencies:** Task 12.

**Files likely touched:**

- `matcher/ordered.go`
- `matcher/ordered_test.go`
- `internal/engine/regular.go`
- `regex.go`

**Estimated scope:** Medium: 4 files. Split before implementation if the actual change exceeds this boundary.

## Task 14: Return numbered capture results

**Description:** Implement tagged capture tracking in the ordered executor and normalize adapter captures into the public result type.

**Acceptance criteria:**

- [x] Nested, optional, and repeated captures have tested numbering and unmatched-versus-empty behavior.
- [x] Results use documented byte spans and preserve the entire match as group zero.
- [x] Capture state does not leak between searches or concurrent calls under the documented reuse policy.

**Verification:** `go test -race ./... -run 'Test.*Capture'`; `go build ./...`. Manual check: Inspect nested and unmatched captures on multibyte input.

**Dependencies:** Task 13.

**Files likely touched:**

- `nfa/tags.go`
- `nfa/compiler.go`
- `matcher/captures.go`
- `regex.go`
- `tests/captures_test.go`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 15: Resolve named captures by dialect

**Description:** Add named-group syntax and a name-to-number map with explicit profile rules.

**Acceptance criteria:**

- [x] Each implemented profile accepts only its defined named-group syntax and validates names.
- [x] Library callers retrieve capture results by name without changing numeric numbering.
- [x] Duplicate names are rejected except in a future explicitly implemented dialect mode.

**Verification:** `go test ./parser ./tests -run 'Test.*(Named|Capture)'`; `go build ./...`. Manual check: Compare named syntax across two profiles; verify rejection is intentional.

**Dependencies:** Task 14.

**Files likely touched:**

- `ast/ast.go`
- `parser/groups.go`
- `parser/groups_test.go`
- `regex.go`
- `tests/named_captures_test.go`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Checkpoint F: Capture foundation

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass; required optional-oracle jobs pass for compatibility claims.
- [ ] Priority and numbered/named capture results agree with the declared profiles.
- [ ] Review milestone results and update the support matrix before proceeding.

## Task 16: Execute lazy quantifiers

**Description:** Represent repetition preference explicitly and implement lazy traversal on the ordered regular executor.

**Acceptance criteria:**

- [x] `*?`, `+?`, `??`, and bounded lazy forms produce the expected leftmost-first matches.
- [x] Baseline repeated-quantifier behavior remains confined to its documented compatibility profile.
- [x] Unsupported preference/order combinations return a clear error rather than pretending laziness affects leftmost-longest selection.

**Verification:** `go test ./... -run 'Test.*(Lazy|Priority|Repeat)'`; `go build ./...`. Manual check: Compare `a+` with `a+?` on `aaa` under leftmost-first semantics.

**Dependencies:** Task 13, Task 5.

**Files likely touched:**

- `ast/ast.go`
- `parser/repetition.go`
- `nfa/compiler.go`
- `matcher/ordered.go`
- `tests/lazy_test.go`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 17: Apply flags and scoped flag groups

**Description:** Implement case-insensitive, multiline, dot-all, and scoped flag behavior through the dialect contract. Keep Unicode folding refinements in Task 27.

**Acceptance criteria:**

- [x] Flags affect only the lexical scope and profiles where they are defined.
- [x] Dot/newline and start/end behavior have explicit test cases for each supported mode.
- [x] Invalid, conflicting, or unsupported flags produce positioned diagnostics; global/sticky ECMAScript execution flags remain deferred to its profile task.

**Verification:** `go test ./... -run 'Test.*Flag'`; `go build ./...`. Manual check: Inspect nested flag scopes and newline-sensitive search.

**Dependencies:** Task 16.

**Files likely touched:**

- `parser/flags.go`
- `ast/flags.go`
- `nfa/compiler.go`
- `matcher/flags.go`
- `tests/flags_test.go`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 18: Implement boundary and anchor variants

**Description:** Add word/nonword boundaries and profile-specific absolute/line anchor variants.

**Acceptance criteria:**

- [x] Word boundaries use the selected profile's documented word-character definition.
- [x] Absolute start/end and line assertions distinguish final-newline and multiline cases correctly.
- [x] Assertions compose with zero-width matches, captures, and full-string matching without off-by-one errors.

**Verification:** `go test ./... -run 'Test.*(Boundary|Anchor)'`; `go build ./...`. Manual check: Check empty input, final newlines, and non-ASCII boundary behavior.

**Dependencies:** Task 17.

**Files likely touched:**

- `ast/assertions.go`
- `parser/assertions.go`
- `nfa/assertions.go`
- `matcher/assertions.go`
- `tests/boundary_test.go`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Checkpoint G: M2 useful matching

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass; required optional-oracle jobs pass for compatibility claims.
- [ ] Lazy repetition, scoped flags, and boundary rules have certified regular execution.
- [ ] Review milestone results and update the support matrix before proceeding.

## Task 19: Support positive and negative lookahead

**Description:** Extend the proven lookahead slice to both polarities with dialect-specific capture behavior and backend certification.

**Acceptance criteria:**

- [x] Positive and negative lookahead consume no input and compose correctly with surrounding matches.
- [x] Captures inside successful and failed assertions follow the pinned profile, including rollback.
- [x] Unsupported backend/profile combinations report execution ineligibility while preserving parse analysis.

**Verification:** `go test ./... -run 'Test.*Lookahead'`; `go build ./...`. Manual check: Inspect positive and negative assertion results and captures.

**Dependencies:** Task 18, Task 10, Task 14.

**Files likely touched:**

- `ast/assertions.go`
- `parser/assertions.go`
- `analysis/capabilities.go`
- `internal/engine/advanced.go`
- `tests/lookahead_test.go`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 20: Support fixed-width lookbehind

**Description:** Add lookbehind syntax and width analysis, initially certifying only fixed-width forms supported by the selected backend.

**Acceptance criteria:**

- [x] Positive and negative fixed-width lookbehind match the profile's input-position rules.
- [x] Width analysis handles alternation/repetition and rejects unsupported variable-width execution explicitly.
- [x] Multibyte text and start-of-input boundaries are tested in the backend's actual indexing model.

**Verification:** `go test ./... -run 'Test.*(Lookbehind|Width)'`; `go build ./...`. Manual check: Verify a fixed-width assertion and an explicitly rejected variable-width case.

**Dependencies:** Task 19.

**Files likely touched:**

- `analysis/width.go`
- `analysis/width_test.go`
- `parser/assertions.go`
- `internal/engine/advanced.go`
- `tests/lookbehind_test.go`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 21: Execute numbered and named backreferences

**Description:** Resolve backreference targets using each profile's syntax and run them only on a certified advanced backend.

**Acceptance criteria:**

- [x] Numbered and named references resolve to the correct group and honor unmatched-group semantics.
- [x] Ambiguity between numeric escapes, forward references, and backreferences is resolved by the profile.
- [x] Adversarial reference patterns terminate with a typed budget/cancellation error when limits are exceeded.

**Verification:** `go test ./... -run 'Test.*(Backreference|Limit)'`; `go build ./...`. Manual check: Match a repeated word and test an invalid reference plus budget exhaustion.

**Dependencies:** Task 20, Task 15.

**Files likely touched:**

- `parser/references.go`
- `analysis/references.go`
- `internal/engine/advanced.go`
- `tests/backreference_test.go`
- `docs/syntax.md`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Checkpoint H: Advanced assertions and references

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass; required optional-oracle jobs pass for compatibility claims.
- [ ] Lookaround and references have resource-limit and capture-rollback coverage.
- [ ] Review milestone results and update the support matrix before proceeding.

## Task 22: Implement atomic groups

**Description:** Add atomic grouping for dialects that define it, preserving commitment and capture semantics on the advanced path.

**Acceptance criteria:**

- [x] Atomic groups prevent reconsidering internal choices after leaving the group.
- [x] Profiles without atomic-group syntax reject it instead of interpreting it as a normal group.
- [x] Captures and execution limits remain correct across committed and failed paths.

**Verification:** `go test ./... -run 'Test.*Atomic'`; `go build ./...`. Manual check: Compare `(?>a|ab)c` with `(a|ab)c` on `abc`.

**Dependencies:** Task 21.

**Files likely touched:**

- `ast/groups.go`
- `parser/groups.go`
- `analysis/capabilities.go`
- `internal/engine/advanced.go`
- `tests/atomic_test.go`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 23: Implement possessive quantifiers

**Description:** Add possessive repetition as an explicit semantic feature, lowering only where commitment behavior is equivalent.

**Acceptance criteria:**

- [x] Possessive simple and bounded forms never give consumed text back to later expressions.
- [x] Unsupported profiles/backends reject the feature explicitly.
- [x] Lowering to atomic grouping, if used, preserves capture and zero-width behavior on the certified subset.

**Verification:** `go test ./... -run 'Test.*Possessive'`; `go build ./...`. Manual check: Compare `a*a` with `a*+a` on `aaa`.

**Dependencies:** Task 22.

**Files likely touched:**

- `ast/repetition.go`
- `parser/repetition.go`
- `analysis/lowering.go`
- `internal/engine/advanced.go`
- `tests/possessive_test.go`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 24: Specify repeated capture and capture-history behavior

**Description:** Make the final capture contract consistent across engines; expose history only where explicitly supported.

**Acceptance criteria:**

- [x] Repeated groups, failed alternatives, and assertion captures follow the selected profile's final-capture rules.
- [x] Capability analysis distinguishes final captures from optional full capture history.
- [x] Any history API has an enforceable memory limit; otherwise it returns a structured unsupported-feature result.

**Verification:** `go test -race ./... -run 'Test.*Capture'`; `go build ./...`. Manual check: Compare capture results across eligible engines on the same corpus.

**Dependencies:** Task 23, Task 14.

**Files likely touched:**

- `regex.go`
- `internal/engine/results.go`
- `tests/capture_semantics_test.go`
- `docs/semantics.md`

**Estimated scope:** Medium: 4 files. Split before implementation if the actual change exceeds this boundary.

## Checkpoint I: M3 advanced expressions

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass; required optional-oracle jobs pass for compatibility claims.
- [ ] Atomic/possessive semantics and repeated-capture behavior are certified or explicitly unsupported.
- [ ] Review milestone results and update the support matrix before proceeding.

## Task 25: Match Unicode properties

**Description:** Add versioned category/script property lookup, aliases where defined, and negated properties.

**Acceptance criteria:**

- [x] Profiles accept only their valid `\p`/`\P` syntax and property names.
- [x] Property membership and negation are tested at BMP and supplementary code points.
- [x] The Unicode version is exposed in metadata; no implicit input normalization occurs.

**Verification:** `go test ./... -run 'Test.*(Unicode|Property)'`; `go build ./...`. Manual check: Match representative category/script characters and reject an unknown property.

**Dependencies:** Task 24.

**Files likely touched:**

- `unicode/properties.go`
- `unicode/properties_test.go`
- `parser/classes.go`
- `nfa/compiler.go`
- `tests/unicode_properties_test.go`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 26: Define Unicode character-class semantics

**Description:** Apply profile-specific shorthand, word, whitespace, and class rules on top of property lookup.

**Acceptance criteria:**

- [x] ASCII shorthand behavior stays stable for profiles that require it.
- [x] Unicode word/space modes are tested separately from property classes and boundaries.
- [x] Case-insensitive negated classes and supplementary characters follow the selected profile, or are explicitly unsupported.

**Verification:** `go test ./... -run 'Test.*(UnicodeClass|Boundary|Shorthand)'`; `go build ./...`. Manual check: Compare ASCII digits and non-ASCII decimal digits under each implemented mode.

**Dependencies:** Task 25, Task 18.

**Files likely touched:**

- `unicode/classes.go`
- `parser/classes.go`
- `matcher/assertions.go`
- `analysis/capabilities.go`
- `tests/unicode_classes_test.go`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 27: Implement profile-specific Unicode case folding

**Description:** Support the case-equivalence rules promised by each profile, including a declared policy for multi-code-point folds.

**Acceptance criteria:**

- [x] Case-insensitive Unicode matching uses the pinned data version and profile's folding rules.
- [x] Special cases and supplementary characters have reference-backed tests.
- [x] Unsupported multi-code-point folds or locale-sensitive behavior are rejected or excluded explicitly; text is not normalized automatically.

**Verification:** `go test ./... -run 'Test.*(Fold|Case)'`; `go build ./...`. Manual check: Inspect known non-ASCII folding cases against the pinned reference.

**Dependencies:** Task 26, Task 17.

**Files likely touched:**

- `unicode/fold.go`
- `unicode/fold_test.go`
- `matcher/flags.go`
- `internal/engine/advanced.go`
- `tests/unicode_fold_test.go`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Checkpoint J: Unicode semantics

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass; required optional-oracle jobs pass for compatibility claims.
- [ ] Property, class, boundary, and folding behavior use pinned Unicode data.
- [ ] Review milestone results and update the support matrix before proceeding.

## Task 28: Parse dialect-specific escape families

**Description:** Implement common control, hexadecimal, Unicode, octal, and quoted-literal escape forms according to profile.

**Acceptance criteria:**

- [x] Escape forms decode only where valid for the selected profile and mode.
- [x] Numeric escape/backreference ambiguities and class-local escape rules are tested.
- [x] Invalid scalar values, truncated escapes, and unsupported forms produce precise spans.

**Verification:** `go test ./lexer ./parser ./tests -run 'Test.*Escape'`; `go build ./...`. Manual check: Compare the same numeric escape under Go-style, ECMAScript, and PCRE2 targets.

**Dependencies:** Task 27, Task 21.

**Files likely touched:**

- `lexer/escapes.go`
- `lexer/escapes_test.go`
- `parser/escapes.go`
- `parser/escapes_test.go`
- `docs/syntax.md`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 29: Complete the declared Go/RE2-style profile

**Description:** Close the feature matrix for the pinned Go regexp syntax target while preserving baseline compatibility separately.

**Acceptance criteria:**

- [x] The matrix covers empty expressions, flags, repetition bounds, escapes, classes, named groups, and anchors against the selected Go version.
- [x] Lookaround/backreferences and other unsupported Go constructs fail validation even if another profile supports them.
- [x] NFA eligibility depends on proven leftmost-first/capture semantics; unresolved Go features remain explicitly partial.

**Verification:** `go test ./dialect ./tests -run 'Test.*GoProfile'`; `go build ./...`. Manual check: Review every syntax-matrix row with an example and expected support state.

**Dependencies:** Task 28, Task 13, Task 14.

**Files likely touched:**

- `dialect/go.go`
- `dialect/go_test.go`
- `analysis/capabilities.go`
- `docs/dialects/go.md`

**Estimated scope:** Medium: 4 files. Split before implementation if the actual change exceeds this boundary.

## Task 30: Add a Go reference conformance corpus

**Description:** Compare implemented Go-profile behavior with the selected Go standard library, using exact match-policy and offset conversions.

**Acceptance criteria:**

- [x] Corpus checks parse acceptance, full match, search, capture spans, flags, and error cases on the supported matrix.
- [x] Full-match reference uses `\A(?:pattern)\z`; search references select default or `Longest()` deliberately.
- [x] Every exclusion is recorded with a reason; mismatches fail tests rather than changing expected results automatically.

**Verification:** `go test ./tests -run 'TestGoConformance'`; `go build ./...`. Manual check: Inspect an ambiguous alternation and optional capture in reference and project results.

**Dependencies:** Task 29.

**Files likely touched:**

- `tests/go_conformance_test.go`
- `tests/testdata/go.json`
- `tests/oracle_helpers.go`
- `docs/dialects/go.md`

**Estimated scope:** Medium: 4 files. Split before implementation if the actual change exceeds this boundary.

## Checkpoint K: M4 Go profile

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass; required optional-oracle jobs pass for compatibility claims.
- [ ] Supported Go-profile behavior agrees with the pinned standard-library oracle.
- [ ] Review milestone results and update the support matrix before proceeding.

## Task 31: Parse the versioned ECMAScript profile

**Description:** Add ECMAScript grammar and flag validation without claiming execution support before UTF-16 behavior is certified.

**Acceptance criteria:**

- [x] Pinned-edition grammar covers named groups, assertions, escapes, and flag combinations, including `u`/`v` distinctions where applicable.
- [x] Unsupported Unicode set operations/string properties receive structured feature status rather than accidental acceptance.
- [x] AST metadata preserves edition and flags; parse acceptance is reported separately from execution.

**Verification:** `go test ./parser ./dialect -run 'Test.*ECMAScript'`; `go build ./...`. Manual check: Parse a Unicode-mode pattern and compare its status with non-Unicode mode.

**Dependencies:** Task 30, Task 28.

**Files likely touched:**

- `dialect/ecmascript.go`
- `parser/ecmascript.go`
- `parser/ecmascript_test.go`
- `docs/dialects/ecmascript.md`

**Estimated scope:** Medium: 4 files. Split before implementation if the actual change exceeds this boundary.

## Task 32: Certify ECMAScript execution and index mapping

**Description:** Implement or select a genuinely compatible execution path and explicitly map UTF-16 offsets to Go input boundaries.

**Acceptance criteria:**

- [x] Execution respects UTF-16 code-unit behavior in non-Unicode mode and code-point rules in Unicode modes, including supplementary characters.
- [x] Global/sticky iteration and last-index rules are specified; single-match and iteration APIs do not conflate them.
- [x] Lone surrogates and offsets inside surrogate pairs have an explicit representability policy; unrepresentable Go-string results are rejected or use a dedicated result model.

**Verification:** `go test ./... -run 'Test.*(ECMAScript|UTF16)'`; `go build ./...`. Manual check: Verify supplementary-character matching and a boundary inside a surrogate pair.

**Dependencies:** Task 31, Task 10.

**Files likely touched:**

- `internal/engine/ecmascript.go`
- `internal/textindex/utf16.go`
- `internal/textindex/utf16_test.go`
- `tests/ecmascript_execution_test.go`
- `docs/dialects/ecmascript.md`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 33: Add ECMAScript reference conformance

**Description:** Use a pinned JavaScript runtime as a test oracle for the certified subset; keep it out of production dependencies unless chosen explicitly.

**Acceptance criteria:**

- [x] Fixtures compare acceptance, matches, captures, indices, flags, and zero-length progression.
- [x] Reference runtime/version and edition coverage are reproducible.
- [x] Unsupported or unrepresentable cases are explicit expected diagnostics; no blanket ECMAScript compatibility claim is made.

**Verification:** `go test ./tests -run 'TestECMAScriptConformance'`; `go build ./...`. Manual check: Regenerate a fixture sample using the pinned runtime and check reproducibility.

**Dependencies:** Task 32.

**Files likely touched:**

- `tests/ecmascript_conformance_test.go`
- `tests/oracles/ecmascript.mjs`
- `tests/testdata/ecmascript.json`
- `docs/dialects/ecmascript.md`

**Estimated scope:** Medium: 4 files. Split before implementation if the actual change exceeds this boundary.

## Checkpoint L: ECMAScript profile

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass; required optional-oracle jobs pass for compatibility claims.
- [ ] Grammar, UTF-16/index mapping, and reference conformance have explicit support boundaries.
- [ ] Review milestone results and update the support matrix before proceeding.

## Task 34: Parse the versioned PCRE2 profile

**Description:** Implement the initial PCRE2 grammar/option surface, keeping unsupported specialized syntax visible in analysis.

**Acceptance criteria:**

- [x] Profile pins PCRE2 version, UTF/UCP options, newline conventions, and extended/ungreedy/scoped flag behavior.
- [x] Named references, lookaround, atomic groups, and possessive forms parse with PCRE2 rules.
- [x] Recursion, conditionals, branch-reset, duplicate names, control verbs, and other gated constructs are classified explicitly rather than silently translated.

**Verification:** `go test ./parser ./dialect -run 'Test.*PCRE2'`; `go build ./...`. Manual check: Inspect the support report for one ordinary and one specialized PCRE2 construct.

**Dependencies:** Task 33, Task 23, Task 28.

**Files likely touched:**

- `dialect/pcre2.go`
- `parser/pcre2.go`
- `parser/pcre2_test.go`
- `docs/dialects/pcre2.md`

**Estimated scope:** Medium: 4 files. Split before implementation if the actual change exceeds this boundary.

## Task 35: Certify a PCRE2 execution backend

**Description:** Select a verified PCRE2-compatible path for the declared subset, including the pure-Go versus optional native-backend decision.

**Acceptance criteria:**

- [x] Decision records actual compatibility evidence and whether CGO/native libraries are required; no .NET-like backend is relabeled PCRE2.
- [x] Match/depth/heap limits, cancellation, UTF policy, and byte offsets are certified on supported platforms.
- [x] If no acceptable executor exists, PCRE2 remains parse/analyze-only and the blocked execution work is explicitly replanned.

**Verification:** `go test ./internal/engine -run 'Test.*PCRE2'`; `go build ./...`. Manual check: Run resource-limit and Unicode cases on the actual selected backend.

**Dependencies:** Task 34, Task 8, Task 10.

**Files likely touched:**

- `internal/engine/pcre2.go`
- `internal/engine/pcre2_test.go`
- `docs/decisions/pcre2-backend.md`
- `go.mod`
- `go.sum`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 36: Add PCRE2 reference conformance

**Description:** Build a versioned PCRE2 oracle suite with reproducible option settings and supported-feature exclusions.

**Acceptance criteria:**

- [x] Corpus compares acceptance, full/search behavior, capture spans, and errors under pinned options.
- [x] Oracle tooling is isolated from normal library use and required explicitly in compatibility CI.
- [x] Reference differences block certification; parse-only profiles do not appear as executable.

**Verification:** `go test ./tests -run 'TestPCRE2Conformance'`; `go build ./...`. Manual check: Reproduce an atomic-group and UTF/UCP example using the pinned reference.

**Dependencies:** Task 35.

**Files likely touched:**

- `tests/pcre2_conformance_test.go`
- `tests/oracles/pcre2.md`
- `tests/testdata/pcre2.json`
- `docs/dialects/pcre2.md`

**Estimated scope:** Medium: 4 files. Split before implementation if the actual change exceeds this boundary.

## Checkpoint M: M5 multi-dialect support

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass; required optional-oracle jobs pass for compatibility claims.
- [ ] Go, ECMAScript, and PCRE2 matrices distinguish parse-only support from certified execution.
- [ ] Review milestone results and update the support matrix before proceeding.

## Task 37: Export a stable JSON AST

**Description:** Add a documented machine-readable AST representation without exposing unstable Go implementation details.

**Acceptance criteria:**

- [x] JSON includes schema version, node kind, children, source spans, dialect/version/flags, and relevant group/repetition metadata.
- [x] All implemented node kinds serialize deterministically, including assertions and dialect-specific nodes.
- [x] CLI parse supports JSON output; large output respects an explicit size policy.

**Verification:** `go test ./ast ./cmd/regex -run 'Test.*JSON'`; `go build ./...`. Manual check: Inspect JSON for a named group containing a bounded repetition.

**Dependencies:** Task 36; can move earlier after 7 if the schema is versioned for later nodes.

**Files likely touched:**

- `ast/json.go`
- `ast/json_test.go`
- `cmd/regex/main.go`
- `cmd/regex/main_test.go`
- `docs/ast-schema.md`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 38: Explain patterns and routing deterministically

**Description:** Generate readable explanations from AST semantics and capability analysis without an external language model.

**Acceptance criteria:**

- [x] Every supported node has a dialect-aware explanation; unknown nodes produce explicit fallback text.
- [x] Explanation includes engine eligibility/reason and separates parsing support from execution.
- [x] Text and structured output are deterministic and tested on representative patterns.

**Verification:** `go test ./explain ./cmd/regex`; `go build ./...`. Manual check: Explain a lookaround with a named capture and inspect its routing reason.

**Dependencies:** Task 37, Task 7.

**Files likely touched:**

- `explain/explain.go`
- `explain/explain_test.go`
- `cmd/regex/main.go`
- `cmd/regex/main_test.go`
- `docs/explanations.md`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 39: Lint patterns with positioned findings

**Description:** Add semantic lint rules and conservative complexity-risk indicators using the AST and profile.

**Acceptance criteria:**

- [x] Findings identify source spans and distinguish syntax errors, portability issues, and advisory performance risks.
- [x] Rules cover reserved syntax, ambiguous escapes, suspicious classes, and common nested-repeat risks without claiming a complete ReDoS detector.
- [x] CLI supports documented severity/exit policies; suggestions never silently rewrite patterns.

**Verification:** `go test ./lint ./cmd/regex`; `go build ./...`. Manual check: Inspect a suspicious nested repeat and a harmless pattern with similar punctuation.

**Dependencies:** Task 38.

**Files likely touched:**

- `lint/lint.go`
- `lint/lint_test.go`
- `cmd/regex/main.go`
- `cmd/regex/main_test.go`
- `docs/lint.md`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Checkpoint N: Inspection tools

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass; required optional-oracle jobs pass for compatibility claims.
- [ ] AST JSON, explanations, and lint findings are deterministic and source-positioned.
- [ ] Review milestone results and update the support matrix before proceeding.

## Task 40: Iterate matches with bounded output

**Description:** Expose FindAll/iterator APIs with match limits and correct zero-width progress for each certified profile.

**Acceptance criteria:**

- [x] Iteration produces stable captures and byte spans and terminates for zero-width patterns.
- [x] Profile rules determine progression, including ECMAScript Unicode versus code-unit semantics.
- [x] Cancellation and output/match limits stop work with typed results; concurrent iterator state is isolated.

**Verification:** `go test -race ./... -run 'Test.*(Iterat|FindAll)'`; `go build ./...`. Manual check: Enumerate zero-width and multibyte matches with a small match limit.

**Dependencies:** Task 36, Task 24, Task 32.

**Files likely touched:**

- `iterator.go`
- `iterator_test.go`
- `internal/engine/results.go`
- `cmd/regex/main.go`
- `tests/iteration_test.go`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 41: Replace matches using an explicit template dialect

**Description:** Implement replacement strings and callbacks on top of capture-aware iteration; replacement syntax is selected independently from pattern syntax.

**Acceptance criteria:**

- [x] Numbered/named substitutions, literal replacement escapes, and unmatched groups follow the selected template contract.
- [x] Replace-first/all and callback APIs honor cancellation and output-size limits.
- [x] Unsupported substitution tokens produce diagnostics instead of being interpreted using another dialect's rules.

**Verification:** `go test ./... -run 'Test.*Replace'`; `go build ./...`. Manual check: Replace named captures and literal dollar characters under an explicit template policy.

**Dependencies:** Task 40, Task 15.

**Files likely touched:**

- `replace.go`
- `replace_test.go`
- `replacement/template.go`
- `cmd/regex/main.go`
- `docs/replacement.md`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 42: Split input with defined capture behavior

**Description:** Provide split APIs and CLI support with explicit empty-field, capture-inclusion, and maximum-parts policies.

**Acceptance criteria:**

- [x] Leading/trailing/adjacent delimiters and zero-width separators follow documented profile/API rules.
- [x] Capture inclusion is explicit and does not accidentally inherit a backend default.
- [x] Maximum parts, memory/output limits, and cancellation are enforced.

**Verification:** `go test ./... -run 'Test.*Split'`; `go build ./...`. Manual check: Split around a zero-width separator and a capturing delimiter.

**Dependencies:** Task 41.

**Files likely touched:**

- `split.go`
- `split_test.go`
- `cmd/regex/main.go`
- `cmd/regex/main_test.go`
- `docs/split.md`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Checkpoint O: M6 extraction workflows

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass; required optional-oracle jobs pass for compatibility claims.
- [ ] Iteration, replacement, and split handle zero-width matches and bounded outputs.
- [ ] Review milestone results and update the support matrix before proceeding.

## Task 43: Report portability and translate a proven subset

**Description:** Compare selected dialects feature by feature and translate only constructs with demonstrated semantic equivalence.

**Acceptance criteria:**

- [x] Reports list compatible, incompatible, and uncertain constructs with source spans and reasons.
- [x] Translator preserves flags, group numbering, match policy, and escape meaning for its certified subset.
- [x] Lossy or unproven conversions are rejected; round-trip and cross-oracle tests cover successful conversions.

**Verification:** `go test ./compat ./tests -run 'Test.*(Compat|Translat)'`; `go build ./...`. Manual check: Translate a simple shared subset and reject a dialect-specific backreference ambiguity.

**Dependencies:** Task 42, Task 30, Task 33, Task 36.

**Files likely touched:**

- `compat/report.go`
- `compat/translate.go`
- `compat/translate_test.go`
- `cmd/regex/main.go`
- `docs/translation.md`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 44: Avoid restarting regular search at every position

**Description:** Optimize unanchored NFA search by carrying start-position/priority information in a single forward scan while retaining certified capture semantics.

**Acceptance criteria:**

- [x] Optimized results match pre-optimization conformance cases for ordering, assertions, captures, and zero-width matches.
- [x] Benchmarks include long failures and ambiguous patterns; complexity claims specify pattern and input parameters.
- [x] Working memory and execution limits remain bounded; regressions reject the optimization.

**Verification:** `go test ./matcher ./tests`; `go test ./matcher -run '^$' -bench Search -benchmem`; `go build ./...`. Manual check: Compare long unsuccessful searches before and after using recorded workload sizes.

**Dependencies:** Task 43, Task 13, Task 14.

**Files likely touched:**

- `matcher/search.go`
- `matcher/search_test.go`
- `matcher/search_bench_test.go`
- `tests/conformance_test.go`

**Estimated scope:** Medium: 4 files. Split before implementation if the actual change exceeds this boundary.

## Task 45: Evaluate bounded DFA acceleration

**Description:** Prototype a bounded DFA cache for a narrow eligible regular subset after the NFA correctness and search baseline is stable.

**Acceptance criteria:**

- [x] Eligibility excludes unsupported capture/priority/assertion semantics instead of dropping them.
- [x] Cache has explicit memory limits and deterministic NFA fallback without changing match results.
- [x] Adversarial state growth, cache churn, and representative benchmarks determine ship/defer; no production speed claim precedes evidence.

**Verification:** `go test ./internal/experiments`; `go test ./internal/experiments -run '^$' -bench DFA -benchmem`; `go build ./...`. Manual check: Force cache exhaustion and compare fallback results with the NFA.

**Dependencies:** Task 44.

**Files likely touched:**

- `internal/experiments/dfa.go`
- `internal/experiments/dfa_test.go`
- `internal/experiments/dfa_bench_test.go`
- `docs/decisions/dfa.md`

**Estimated scope:** Medium: 4 files. Split before implementation if the actual change exceeds this boundary.

## Checkpoint P: M7 portability and performance

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass; required optional-oracle jobs pass for compatibility claims.
- [ ] Translation is limited to proven equivalence and optimization decisions include measured evidence.
- [ ] Review milestone results and update the support matrix before proceeding.

## Task 46: Decide specialized dialect feature support

**Description:** Classify rare constructs individually, with small reference-backed experiments and explicit follow-up implementation tasks for accepted features.

**Acceptance criteria:**

- [x] Matrix covers conditionals, recursion/subroutines, branch-reset, duplicate names, control verbs/reset-start, variable-width lookbehind, grapheme clusters, and Unicode sets/string properties.
- [x] Each construct has parse/execute status, reference example, backend/version requirements, limits, and implement/defer/reject rationale.
- [x] Any accepted feature expands into separate tasks of at most five files before implementation; unsupported syntax already has useful diagnostics.

**Verification:** `go test ./internal/experiments -run 'TestSpecialized'`; `review each matrix row against its pinned oracle`; `go build ./...`. Manual check: Review a recursive PCRE2 pattern and a Unicode set-operation pattern without implying universal support.

**Dependencies:** Task 45, Task 33, Task 36.

**Files likely touched:**

- `docs/specialized-features.md`
- `internal/experiments/specialized_test.go`
- `tests/testdata/specialized.json`
- `tasks/todo.md`

**Estimated scope:** Medium: 4 files. Split before implementation if the actual change exceeds this boundary.

## Task 47: Automate cross-platform conformance and releases

**Description:** Add reproducible quality gates and artifact packaging for the supported platform/backend matrix.

**Acceptance criteria:**

- [x] CI runs unit/conformance tests, race checks where supported, fuzz smoke checks, vet, build, and declared optional-backend jobs.
- [x] Windows/Linux/macOS support and pure-Go versus native requirements are documented; unsupported combinations fail clearly.
- [x] Release artifacts include licenses, version metadata, checksums, and installation smoke checks; publication remains a separate authorized action.

**Verification:** `go test ./...`; `go test -race ./...`; `go vet ./...`; `go build ./...`; `CI matrix artifact smoke checks`; `go build ./...`. Manual check: Inspect one packaged CLI's help, version metadata, and dialect capability output.

**Dependencies:** Task 46.

**Files likely touched:**

- `.github/workflows/ci.yml`
- `.github/workflows/release.yml`
- `scripts/release.ps1`
- `docs/releases.md`
- `README.md`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Task 48: Stabilize the public API and support contract

**Description:** Audit the full roadmap against implemented evidence and define the stable release boundary.

**Acceptance criteria:**

- [x] Public APIs, error codes, JSON schema, profiles/versions, offsets, limits, and concurrency guarantees have a compatibility policy.
- [x] Examples cover parsing, analysis, matching, captures, iteration, replacement, split, explanations, and portability using supported configurations.
- [x] Release support matrix links every claimed feature to tests; deferred specialized work stays visible and prevents overclaiming completeness.

**Verification:** `go test ./...`; `go vet ./...`; `go build ./...`; `review documented examples and complete feature matrix`; `go build ./...`. Manual check: Review the support matrix and public examples as a new library/CLI user.

**Dependencies:** Task 47.

**Files likely touched:**

- `docs/api.md`
- `docs/compatibility.md`
- `examples_test.go`
- `README.md`
- `tasks/plan.md`

**Estimated scope:** Medium: 5 files. Split before implementation if the actual change exceeds this boundary.

## Checkpoint Q: M8 stable release

- [ ] `go test ./...`, `go build ./...`, and `go vet ./...` pass; required optional-oracle jobs pass for compatibility claims.
- [ ] Public compatibility policy, supported-platform artifacts, and feature evidence are reviewable.
- [ ] Review milestone results and update the support matrix before proceeding.

## Planning Verification

- [x] Existing plans were read; this revision extends the same work in place.
- [x] Upstream inspection remains pinned and attributable.
- [x] User confirmed hybrid means multiple engines plus multiple dialects.
- [x] Full feature roadmap is staged across M0-M8; specialized work has explicit feasibility gates.
- [x] All 48 tasks record criteria, verification, dependencies, expected files, and scope.
- [x] Checkpoints occur after groups of two or three tasks.
- [ ] Implementation defaults, dialect reference versions, and first-release boundary reviewed before coding.
- [ ] User has reviewed the finalized plan before implementation.





