# Your first pattern and capture

This lesson is for Go developers familiar with basic regex syntax. You will
inspect a pattern, search an input, and retrieve a named capture.

## Set up the checkout

Install Go 1.26.2 or a compatible newer version, then:

```powershell
git clone https://github.com/theshantanujoshi/anchor.git
cd anchor
go version
go build ./cmd/regex
```

The binary is `regex.exe` on Windows and `regex` on Unix. The following steps use
`go run` so the commands work without changing your PATH.

## Inspect the pattern

```powershell
go run ./cmd/regex inspect --dialect project-v1 '(?<word>ab){2}'
```

The JSON reports one capture group, named groups and bounded repetition among
its features, and NFA eligibility. Inspection does not run a match.

## Match and search

```powershell
go run ./cmd/regex match --dialect project-v1 '(?<word>ab){2}' abab
go run ./cmd/regex search --dialect project-v1 '(?<word>ab){2}' xxababyy
```

The first command prints `match`; the second prints `found: "abab"`.
Full matching requires the entire input. Search finds a substring.

## Read a named capture in Go

Run the checked-in tutorial program:

```powershell
go run ./examples/captures
```

It compiles `(?<word>ab){2}`, searches `xxababyy`, and prints:

```text
match=abab word=ab backend=nfa
```

Read [the complete program](../../examples/captures/main.go). It imports `regex`
from this checkout, checks errors and no-match, and uses `NamedCapture` before
slicing the original input. Group zero spans the whole match. A repeated group's
slot records its final retained capture. Unmatched slots use `-1,-1`.

## Try lookahead

```powershell
go run ./cmd/regex search --dialect project-v1 --policy leftmost-first 'foo(?=bar)' foobar
```

This prints `found: "foo"`: the assertion checks `bar` without consuming it.
Omitting `--policy leftmost-first` produces an error because the default longest
policy cannot execute this assertion. Continue with the
[engine selection guide](../how-to/choose-engine.md).
