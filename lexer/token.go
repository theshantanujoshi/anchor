package lexer

// Package-level comments: Token types and Token values used by the lexer.

import "fmt" // Importing fmt for formatting literal token values.

type TokenType int // TokenType enumerates the different kinds of tokens emitted by the lexer.

const ( // Declaring all token types. (supported by lexer)
	TokenLiteral TokenType = iota
	TokenDot
	TokenStar
	TokenPlus
	TokenQuestion
	TokenPipe
	TokenLParen
	TokenRParen
	TokenCharClass
	TokenShorthandClass
	TokenCaret
	TokenDollar
	TokenEOF
	TokenInvalid
	TokenRepeat
	TokenBoundary
	TokenBackreference
	TokenProperty
)

// Token represents a single token produced by the lexer.
type Token struct {
	Error string
	Start int // Inclusive UTF-8 byte offset in the original pattern.
	End   int // Exclusive UTF-8 byte offset in the original pattern.
	Type  TokenType
	Value rune
	Raw   string // raw body of a TokenCharClass, e.g. "a-zA-Z0-9" for "[a-zA-Z0-9]"
}

// String returns a human-readable representation of t. Useful for debugging.
func (t Token) String() string {
	switch t.Type {
	case TokenProperty:
		return fmt.Sprintf("PROPERTY(%c,%s)", t.Value, t.Raw)
	case TokenBackreference:
		return fmt.Sprintf("BACKREFERENCE(%s)", t.Raw)
	case TokenBoundary:
		return fmt.Sprintf("BOUNDARY(%c)", t.Value)
	case TokenRepeat:
		return fmt.Sprintf("REPEAT(%s)", t.Raw)
	case TokenInvalid:
		return fmt.Sprintf("INVALID(%s)", t.Error)
	case TokenLiteral:
		return fmt.Sprintf("LITERAL(%c)", t.Value)
	case TokenDot:
		return "DOT"
	case TokenStar:
		return "STAR"
	case TokenPlus:
		return "PLUS"
	case TokenQuestion:
		return "QUESTION"
	case TokenPipe:
		return "PIPE"
	case TokenLParen:
		return "LPAREN"
	case TokenRParen:
		return "RPAREN"
	case TokenCharClass:
		return fmt.Sprintf("CHARCLASS(%s)", t.Raw)
	case TokenShorthandClass:
		return fmt.Sprintf("SHORTHAND(%c)", t.Value)
	case TokenCaret:
		return "CARET"
	case TokenDollar:
		return "DOLLAR"
	case TokenEOF:
		return "EOF"
	default:
		return "UNKNOWN"
	}
}
