# Local editor workflow

Build with go build -o anchor-lsp ./cmd/anchor-lsp. Configure an editor's generic
LSP client to launch anchor-lsp over stdio for standalone .regex documents.
The server advertises UTF-16 positions, incremental text synchronization,
project/Go diagnostics, token hover, group/property completions and an
explicit-preview ASCII-word expansion code action. It never executes matches
while typing. Incomplete patterns still produce a lossless editable tree.

Document count is capped at100, source at4096 bytes, message output/input at1MiB,
headers at8KiB and simultaneous requests at32. Version checks reject stale
changes/results, and $/cancelRequest cancels request contexts. Current editor
validation defaults to project-v1. Set didOpen.textDocument.languageId to
anchor-go for go-1.26, or anchor-project/regex for project-v1. The selected profile
persists across edits. Other language identifiers reject explicitly; native
profile decomposition is unavailable.
Position conversion rejects boundaries inside surrogate pairs. Close the stdio
transport to interrupt an otherwise idle reader when stopping the server.

syntax.Parse/Apply preserve every original byte and token spelling. Apply reuses
identical prefix tokens but conservatively reparses the whole pattern because
inline flags and capture numbering affect later text. Reparsed reports the true
invalidated region; no sublinear incremental performance is claimed. This is
anchor.syntax/v1, separate from the normalized anchor.ast/v1 semantic tree.

Pattern.Observe and regex trace expose actual NFA active-state priorities and
capture snapshots at byte positions with MaxEvents/MaxBytes/MaxWork budgets.
Use trace --format text to include the deterministic explanation and readable
state snapshots; the default trace output is JSON.
History contains only the chosen path. Native/internal backtracking steps are
not fabricated; those backends return unsupported_backend_observation.
