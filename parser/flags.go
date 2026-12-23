package parser

import (
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/lexer"
)

type flags struct{ insensitive, noDotAll, multiline bool }

// flagHeader consumes the header following (? and leaves the body current.
func (p *Parser) flagHeader() (spec string, scoped bool, err error) {
	seen := map[rune]bool{}
	disable, afterMinus := false, false
	for {
		t := p.current
		if t.Type == lexer.TokenRParen || (t.Type == lexer.TokenLiteral && t.Value == ':') {
			if len(seen) == 0 || (disable && !afterMinus) {
				return "", false, p.diagnostic("invalid_flags", "expected flags")
			}
			p.advance()
			return spec, t.Type != lexer.TokenRParen, nil
		}
		if t.Type != lexer.TokenLiteral || t.End-t.Start != 1 {
			return "", false, p.diagnostic("invalid_flags", "expected an unescaped flag or group delimiter")
		}
		if t.Value == '-' && !disable {
			disable = true
		} else {
			if t.Value != 'i' && t.Value != 's' && t.Value != 'm' {
				return "", false, p.diagnostic("unsupported_flag", "supported flags are i, m, and s")
			}
			if seen[t.Value] {
				return "", false, p.diagnostic("invalid_flags", "duplicate or conflicting flag")
			}
			seen[t.Value] = true
			afterMinus = disable
			switch t.Value {
			case 'i':
				p.flags.insensitive = !disable
			case 'm':
				p.flags.multiline = !disable
			case 's':
				p.flags.noDotAll = disable
			}
		}
		spec += string(t.Value)
		p.advance()
	}
}

// Fold only ASCII letters, before applying class negation. Copy the ranges:
// shorthand tables are shared by subsequent parses.
func (p *Parser) foldClass(c *ast.CharClass) *ast.CharClass {
	if !p.flags.insensitive {
		return c
	}
	if p.unicodeFold {
		return unicodeFold(c)
	}
	ranges := append([]ast.CharRange(nil), c.Ranges...)
	for _, r := range c.Ranges {
		for _, base := range []rune{'A', 'a'} {
			lo, hi := max(r.Lo, base), min(r.Hi, base+25)
			if lo <= hi {
				delta := rune(32)
				if base == 'a' {
					delta = -32
				}
				ranges = append(ranges, ast.CharRange{Lo: lo + delta, Hi: hi + delta})
			}
		}
	}
	return &ast.CharClass{Ranges: ranges, Negated: c.Negated}
}
