# regex-parser

<!-- README: This project is fueled by curiosity and snacks. -->
An implementation of a regex parser and engine in Go ^_^

This project implements a regex engine from scratch: a lexer, a recursive-descent parser, an AST, a Thompson-construction NFA compiler, and an NFA-based matcher — plus a CLI for exercising every stage.

## Current Features

- Literal characters
- Wildcard: `.`
- Quantifiers: `*`, `+`, `?`
- Grouping with `()`
- Alternation with `|`
- Implicit concatenation
- Escaped regex metacharacters
- Character classes: `[abc]`, `[a-z0-9]`
- Negated character classes: `[^abc]`
- Shorthand classes: `\d`, `\D`, `\w`, `\W`, `\s`, `\S`
- Anchors: `^` (start of input), `$` (end of input)
- AST pretty printing
- Thompson-construction NFA compiler
- Full-string matching (`match`) and leftmost-longest substring search (`search`)
- CLI for tokens, AST, full-match, and search

## Architecture

```
Regex -> Lexer -> Tokens -> Parser -> AST -> NFA Compiler -> NFA -> Matcher
```

Every stage above is implemented: the lexer, the parser, the AST (with a printer), the Thompson NFA compiler, and the matcher, which exposes `Match` (does the whole input match?) and `Search` (does the pattern match anywhere in the input?).

## CLI

```
regex tokens <pattern>
regex parse <pattern>
regex match <pattern> <input>
regex search <pattern> <input>
regex help
```

### Examples

View lexer tokens:

```
go run ./cmd/regex tokens 'a(b|c)*'
```
```
LITERAL(a)
LPAREN
LITERAL(b)
PIPE
LITERAL(c)
RPAREN
STAR
EOF
```

Parse a regex into its AST:

```
go run ./cmd/regex parse 'a(b|c)*'
```
```
Concat
  Literal(a)
  Star
    Alternation
      Literal(b)
      Literal(c)
```

Check whether a pattern matches an entire string:

```
go run ./cmd/regex match '\d+' '12345'
```
```
match
```

Search for a pattern anywhere within a string:

```
go run ./cmd/regex search '\d+' 'order #4821 shipped'
```
```
found: "4821"
```

## Pattern syntax

| Syntax | Meaning |
|---|---|
| `a` | literal character |
| `.` | any character |
| `a*`, `a+`, `a?` | zero-or-more, one-or-more, zero-or-one |
| `a\|b` | alternation |
| `(ab)` | grouping |
| `[abc]`, `[a-z]` | character class / range |
| `[^abc]` | negated character class |
| `\d` `\D` `\w` `\W` `\s` `\S` | shorthand classes |
| `^`, `$` | start / end of input anchors |
| `\*`, `\.`, etc. | escaped metacharacter |

## Development

```
go fmt ./...
go build ./...
go test ./...
```

Made with <3 by Three Thirds!
