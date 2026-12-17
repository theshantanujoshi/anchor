package lexer

import (
	"strconv"
	"unicode/utf8"
)

// extendedEscape starts at the character after a backslash. Numeric references
// are recognized separately; project octal requires an explicit \o{...} form.
func (l *Lexer) extendedEscape() (Token, bool) {
	c := l.input[l.pos]
	controls := map[rune]rune{'n': '\n', 'r': '\r', 't': '\t', 'f': '\f', 'v': '\v', 'a': '\a'}
	if value, ok := controls[c]; ok {
		l.pos++
		return Token{Type: TokenLiteral, Value: value}, true
	}
	count, base := 0, 16
	switch c {
	case 'x':
		count = 2
	case 'u':
		count = 4
	case 'U':
		count = 8
	case 'o':
		base = 8
	default:
		return Token{}, false
	}
	l.pos++
	start := l.pos
	braced := l.pos < len(l.input) && l.input[l.pos] == '{'
	if braced {
		l.pos++
		start = l.pos
		for l.pos < len(l.input) && l.input[l.pos] != '}' {
			l.pos++
		}
	} else if c == 'o' {
		return Token{Type: TokenInvalid, Error: "octal requires braces"}, true
	} else {
		l.pos = min(l.pos+count, len(l.input))
	}
	raw := string(l.input[start:l.pos])
	if braced {
		if l.pos == len(l.input) {
			return Token{Type: TokenInvalid, Error: "unterminated scalar escape"}, true
		}
		l.pos++
	}
	value, err := strconv.ParseUint(raw, base, 32)
	if err != nil || (!braced && len(raw) != count) || !utf8.ValidRune(rune(value)) {
		return Token{Type: TokenInvalid, Error: "invalid scalar escape"}, true
	}
	return Token{Type: TokenLiteral, Value: rune(value)}, true
}
