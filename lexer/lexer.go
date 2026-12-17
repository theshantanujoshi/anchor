package lexer

// Package lexer implements tokenization (lexing) of regex input.
// It converts an input string into a stream of tokens for parsing.

type Lexer struct { // Defines lexer structure, storing input regex and current position.
	input   []rune // Store input as slice of runes (unicode support!!)
	pos     int
	offsets []int
	strict  bool
}

// NewStrict creates a lexer for the project syntax profile.
func NewStrict(input string) *Lexer { l := New(input); l.strict = true; return l }

// New creates and returns a Lexer for the provided input string.
func New(input string) *Lexer {
	offsets := make([]int, 0, len(input)+1)
	for offset := range input {
		offsets = append(offsets, offset)
	}
	offsets = append(offsets, len(input))
	return &Lexer{
		offsets: offsets,
		input:   []rune(input), // Starts the lexer at first character.
		pos:     0,
	}
}

// NextToken returns the next Token from the input stream. When the
// end of input is reached it returns a Token with Type TokenEOF.
func (l *Lexer) NextToken() (token Token) {
	start := l.pos
	defer func() { token.Start = l.offsets[start]; token.End = l.offsets[l.pos] }()
	if l.pos >= len(l.input) {
		return Token{ // Return EOF if no chars left.
			Type: TokenEOF,
		}
	}

	ch := l.input[l.pos]
	l.pos++
	if l.strict && ch == '{' {
		start := l.pos
		for l.pos < len(l.input) && l.input[l.pos] != '}' {
			l.pos++
		}
		if l.pos == len(l.input) {
			return Token{Type: TokenInvalid, Error: "unterminated repetition"}
		}
		raw := string(l.input[start:l.pos])
		l.pos++
		return Token{Type: TokenRepeat, Raw: raw}
	}

	if ch == '\\' {
		return l.readEscape()
	}

	switch ch { // Match regex chars and convert them into corresponding types.
	case '.':
		return Token{Type: TokenDot}
	case '*':
		return Token{Type: TokenStar}
	case '+':
		return Token{Type: TokenPlus}
	case '?':
		return Token{Type: TokenQuestion}
	case '|':
		return Token{Type: TokenPipe}
	case '(':
		return Token{Type: TokenLParen}
	case ')':
		return Token{Type: TokenRParen}
	case '[':
		return l.readCharClass()
	case '^':
		return Token{Type: TokenCaret}
	case '$':
		return Token{Type: TokenDollar}
	default:
		if l.strict && (ch == '{' || ch == '}' || ch == ']') {
			return Token{Type: TokenInvalid, Error: "reserved or unmatched delimiter"}
		}
		return Token{
			Type:  TokenLiteral,
			Value: ch,
		}
	}
}

// readEscape handles an escape sequence starting after a backslash.
// If the backslash is the final character or the following rune is not
// escapable, it treats the backslash as a literal backslash.
func (l *Lexer) readEscape() Token {
	if l.pos >= len(l.input) {
		if l.strict {
			return Token{Type: TokenInvalid, Error: "trailing escape"}
		}
		return Token{
			Type:  TokenLiteral,
			Value: '\\',
		}
	}

	next := l.input[l.pos]
	if l.strict {
		if token, ok := l.extendedEscape(); ok {
			return token
		}
	}
	if l.strict && (next == 'p' || next == 'P') {
		l.pos++
		if l.pos >= len(l.input) || l.input[l.pos] != '{' {
			return Token{Type: TokenInvalid, Error: "expected Unicode property {name}"}
		}
		l.pos++
		start := l.pos
		for l.pos < len(l.input) && l.input[l.pos] != '}' {
			l.pos++
		}
		if start == l.pos || l.pos == len(l.input) {
			return Token{Type: TokenInvalid, Error: "unterminated/empty Unicode property"}
		}
		raw := string(l.input[start:l.pos])
		l.pos++
		return Token{Type: TokenProperty, Raw: raw, Value: next}
	}
	if l.strict && next >= '1' && next <= '9' {
		start := l.pos
		for l.pos < len(l.input) && l.input[l.pos] >= '0' && l.input[l.pos] <= '9' {
			l.pos++
		}
		return Token{Type: TokenBackreference, Raw: string(l.input[start:l.pos])}
	}
	if l.strict && next == 'k' {
		l.pos++
		if l.pos >= len(l.input) || l.input[l.pos] != '<' {
			return Token{Type: TokenInvalid, Error: "expected named reference <name>"}
		}
		l.pos++
		start := l.pos
		for l.pos < len(l.input) && l.input[l.pos] != '>' {
			l.pos++
		}
		if start == l.pos || l.pos == len(l.input) {
			return Token{Type: TokenInvalid, Error: "unterminated/empty reference"}
		}
		name := string(l.input[start:l.pos])
		l.pos++
		return Token{Type: TokenBackreference, Value: 'k', Raw: name}
	}
	if l.strict && next == 'A' {
		l.pos++
		return Token{Type: TokenCaret, Value: 'A'}
	}
	if l.strict && next == 'z' {
		l.pos++
		return Token{Type: TokenDollar, Value: 'z'}
	}
	if l.strict && (next == 'b' || next == 'B') {
		l.pos++
		return Token{Type: TokenBoundary, Value: next}
	}
	if l.strict {
		switch next {
		case '[', ']', '{', '}', '^', '$', '-':
			l.pos++
			return Token{Type: TokenLiteral, Value: next}
		}
	}

	if isShorthandClass(next) {
		l.pos++

		return Token{
			Type:  TokenShorthandClass,
			Value: next,
		}
	}

	if !isEscapable(next) {
		if l.strict {
			l.pos++
			return Token{Type: TokenInvalid, Error: "unsupported escape"}
		}
		return Token{
			Type:  TokenLiteral,
			Value: '\\',
		}
	}

	l.pos++

	return Token{
		Type:  TokenLiteral,
		Value: next,
	}
}

// readCharClass reads the body of a character class starting after the
// opening '['. If no closing ']' is found, the '[' is treated as a
// literal character, mirroring how a trailing backslash falls back to
// a literal in readEscape.
func (l *Lexer) readCharClass() Token {
	start := l.pos

	closeIndex := -1
	for i := start; i < len(l.input); i++ {
		if l.strict && l.input[i] == '\\' {
			i++
			continue
		}
		if l.input[i] == ']' {
			closeIndex = i
			break
		}
	}

	if closeIndex == -1 {
		if l.strict {
			l.pos = len(l.input)
			return Token{Type: TokenInvalid, Error: "unterminated character class"}
		}
		return Token{
			Type:  TokenLiteral,
			Value: '[',
		}
	}

	raw := string(l.input[start:closeIndex])
	l.pos = closeIndex + 1

	return Token{
		Type: TokenCharClass,
		Raw:  raw,
	}
}

// isEscapable reports whether a rune may follow a backslash to form
// a valid escape sequence in this lexer.
func isEscapable(ch rune) bool {
	switch ch {
	case '.', '*', '+', '?', '|', '(', ')', '\\':
		return true
	default:
		return false
	}
}

// isShorthandClass reports whether ch is one of the shorthand
// character class letters (d, w, s and their uppercase negations)
// that may follow a backslash.
func isShorthandClass(ch rune) bool {
	switch ch {
	case 'd', 'D', 'w', 'W', 's', 'S':
		return true
	default:
		return false
	}
}
