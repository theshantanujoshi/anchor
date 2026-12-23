package parser

import "github.com/theshantanujoshi/anchor/lexer"

// groupName starts at the first name character, after the opening <.
func (p *Parser) groupName() (string, error) {
	name := ""
	for p.current.Type == lexer.TokenLiteral && p.current.Value != '>' {
		ch := p.current.Value
		letter := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
		if !letter && !(len(name) > 0 && ch >= '0' && ch <= '9') {
			return "", p.diagnostic("invalid_group_name", "expected ASCII identifier")
		}
		// Escaped characters must not masquerade as identifier characters.
		if p.current.End-p.current.Start != 1 {
			return "", p.diagnostic("invalid_group_name", "escapes are not allowed in group names")
		}
		name += string(ch)
		p.advance()
	}
	if name == "" || p.current.Type != lexer.TokenLiteral || p.current.Value != '>' {
		return "", p.diagnostic("invalid_group_name", "expected nonempty name followed by >")
	}
	if p.names == nil {
		p.names = map[string]bool{}
	}
	if p.names[name] {
		return "", p.diagnostic("duplicate_group_name", "group name already declared: "+name)
	}
	p.names[name] = true
	p.advance()
	return name, nil
}
