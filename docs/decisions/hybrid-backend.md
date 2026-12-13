# Advanced backend experiment

Candidate: github.com/dlclark/regexp2 v1.12.0, MIT, pure Go. Version is pinned
in go.mod/go.sum. This is a .NET-oriented backend, not certified PCRE2 or
ECMAScript execution. No automatic routing is enabled yet.

Executed `go test ./internal/experiments -v -timeout 15s`:

- `foo(?=bar)` on `foobar` returns `foo`.
- `a|ab` on `ab` returns `a`: leftmost-first, unlike baseline longest.
- `界(?=x)` on `é界x` returns rune index 1. Adapter converts to byte span [2,5).
- Dot on a supplementary character consumes the whole rune, not a UTF-16 unit.
- Native shorthand digits include Arabic decimal digits; dot excludes newline;
  dollar accepts a position before a final newline. Project semantics differ.
- `^(a+)+$` on 10000 a characters plus an exclamation mark returns an internal
  timeout synchronously, then successfully reuses the runner for a short match.
  A 10 ms timeout returned after approximately 201 ms with the default clock.

Source inspection: runner.go checks the timeout within execution and returns
an error; fastclock.go uses a coarse shared clock. No abandoned matching
goroutine is needed. There is no per-call context cancellation or deterministic
instruction/heap budget. Timeouts are approximate, not hard deadlines.

Decision: proceed with a restricted internal adapter and explicit leftmost-first
mode, subject to AST-to-backend lowering and differential tests. Do not send
project syntax verbatim or silently switch baseline semantics. Immediate context
cancellation is not certified; a future API must reject that capability or use
an executor that supports it. Native PCRE2/ECMAScript compatibility remains open.

Adapter limits: 4096 compiled-pattern bytes, 1 MiB input, mandatory timeout
greater than zero and at most one second, valid UTF-8. These constrain inputs
and elapsed matching time approximately; they do not establish a strict heap
bound. Timeout errors are normalized to a typed execution_limit error so the
backend's error does not disclose the complete input text.

All tests, build, and vet pass. Concurrent searches are exercised by tests.
Race verification was attempted but unavailable: `go: -race requires cgo;
enable cgo by setting CGO_ENABLED=1`. Race certification remains outstanding.
