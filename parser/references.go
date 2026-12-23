package parser

import (
	"github.com/theshantanujoshi/anchor/ast"
	"strconv"
)

func (p *Parser) reference() (ast.Node, error) {
	t := p.current
	index := 0
	name := ""
	if t.Value == 'k' {
		name = t.Raw
		index = p.nameIndex[name]
	} else {
		index, _ = strconv.Atoi(t.Raw)
	}
	if index <= 0 || !p.closed[index] {
		return nil, p.diagnostic("invalid_backreference", "reference must identify a previously closed capture; forward/self references and octal are not enabled")
	}
	p.advance()
	return &ast.Backreference{Index: index, Name: name, IgnoreCase: p.flags.insensitive}, nil
}
