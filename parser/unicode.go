package parser

import (
	"fmt"
	"github.com/theshantanujoshi/anchor/ast"
	"regexp/syntax"
	"unicode"
)

const UnicodeVersion = unicode.Version

func propertyClass(name string, negative bool) (*ast.CharClass, error) {
	table := unicode.Categories[name]
	if table == nil {
		table = unicode.Scripts[name]
	}
	if table == nil {
		table = unicode.Properties[name]
	}
	if table == nil {
		return nil, fmt.Errorf("unknown Unicode property %q", name)
	}
	ranges := []ast.CharRange{}
	add := func(lo, hi, stride rune) {
		if stride == 1 {
			ranges = append(ranges, ast.CharRange{Lo: lo, Hi: hi})
		} else {
			for r := lo; r <= hi; r += stride {
				ranges = append(ranges, ast.CharRange{Lo: r, Hi: r})
			}
		}
	}
	for _, r := range table.R16 {
		add(rune(r.Lo), rune(r.Hi), rune(r.Stride))
	}
	for _, r := range table.R32 {
		add(rune(r.Lo), rune(r.Hi), rune(r.Stride))
	}
	return &ast.CharClass{Ranges: ranges, Negated: negative, Property: name}, nil
}

func expandedClass(raw string) ([]ast.CharRange, error) {
	re, e := syntax.Parse("["+raw+"]", syntax.Perl)
	if e != nil {
		return nil, e
	}
	if re.Op == syntax.OpLiteral {
		return []ast.CharRange{{Lo: re.Rune[0], Hi: re.Rune[0]}}, nil
	}
	if re.Op == syntax.OpAnyChar {
		return []ast.CharRange{{Lo: 0, Hi: unicode.MaxRune}}, nil
	}
	if re.Op == syntax.OpAnyCharNotNL {
		return []ast.CharRange{{Lo: 0, Hi: '\n' - 1}, {Lo: '\n' + 1, Hi: unicode.MaxRune}}, nil
	}
	if re.Op == syntax.OpNoMatch {
		return []ast.CharRange{}, nil
	}
	if re.Op != syntax.OpCharClass {
		return nil, fmt.Errorf("unsupported class")
	}
	rs := []ast.CharRange{}
	for i := 0; i < len(re.Rune); i += 2 {
		rs = append(rs, ast.CharRange{Lo: re.Rune[i], Hi: re.Rune[i+1]})
	}
	return rs, nil
}

func unicodeFold(c *ast.CharClass) *ast.CharClass {
	bits := make([]bool, unicode.MaxRune+1)
	for _, r := range c.Ranges {
		for x := r.Lo; x <= r.Hi; x++ {
			bits[x] = true
		}
	}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if bits[r] {
			for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
				bits[f] = true
			}
		}
	}
	ranges := []ast.CharRange{}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if bits[r] {
			lo := r
			for r < unicode.MaxRune && bits[r+1] {
				r++
			}
			ranges = append(ranges, ast.CharRange{Lo: lo, Hi: r})
		}
	}
	return &ast.CharClass{Ranges: ranges, Negated: c.Negated, Property: c.Property}
}
