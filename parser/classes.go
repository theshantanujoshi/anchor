package parser

import (
	"fmt"
	"github.com/theshantanujoshi/anchor/ast"
	"strings"
)

// Class atoms retain escapedness so an escaped hyphen cannot become a range.
func parseStrictClass(raw string) ([]ast.CharRange, error) {
	for _, escape := range []string{`\n`, `\r`, `\t`, `\f`, `\v`, `\a`, `\x`} {
		if strings.Contains(raw, escape) {
			return expandedClass(raw)
		}
	}
	if strings.ContainsAny(raw, "\\") && (strings.Contains(raw, `\p`) || strings.Contains(raw, `\P`) || strings.Contains(raw, `\d`) || strings.Contains(raw, `\D`) || strings.Contains(raw, `\w`) || strings.Contains(raw, `\W`) || strings.Contains(raw, `\s`) || strings.Contains(raw, `\S`)) {
		return expandedClass(raw)
	}
	type atom struct {
		value   rune
		escaped bool
	}
	var atoms []atom
	runes := []rune(raw)
	for i := 0; i < len(runes); i++ {
		a := atom{value: runes[i]}
		if a.value == '\\' {
			i++
			if i == len(runes) {
				return nil, fmt.Errorf("trailing class escape")
			}
			a = atom{value: runes[i], escaped: true}
			if !strings.ContainsRune(`\[]^-`, a.value) {
				return nil, fmt.Errorf("unsupported class escape: %c", a.value)
			}
		}
		atoms = append(atoms, a)
	}
	var ranges []ast.CharRange
	for i := 0; i < len(atoms); i++ {
		lo, hi := atoms[i].value, atoms[i].value
		if i+2 < len(atoms) && atoms[i+1].value == '-' && !atoms[i+1].escaped {
			hi = atoms[i+2].value
			if lo > hi {
				return nil, fmt.Errorf("reversed class range")
			}
			i += 2
		}
		ranges = append(ranges, ast.CharRange{Lo: lo, Hi: hi})
	}
	return ranges, nil
}
