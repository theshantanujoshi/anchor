package parser

import (
	"context"
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/internal/native"
	"strings"
	"time"
)

func ecmaAST(pattern, flags string) (ast.Node, error) {
	_, err := native.Run(context.Background(), native.Request{Op: "parse", Pattern: pattern, Flags: flags}, time.Second)
	if err != nil {
		return nil, &Diagnostic{Code: err.Error(), End: len(pattern), Message: "ECMAScript 2025 / Node v24.19.0 validation failed"}
	}
	// Native validation owns grammar. This scan records capture source order;
	// duplicate names are excluded to keep the numeric mapping unambiguous.
	count := 0
	names := map[string]int{}
	classDepth := 0
	depth, maxDepth := 0, 0
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		if c == '\\' {
			i++
			continue
		}
		if c == '[' {
			classDepth++
		}
		if c == ']' {
			if classDepth > 0 {
				classDepth--
			}
		}
		if classDepth > 0 {
			continue
		}
		if c == ')' {
			depth--
		}
		if c != '(' {
			continue
		}
		depth++
		if depth > maxDepth {
			maxDepth = depth
		}
		if i+1 >= len(pattern) || pattern[i+1] != '?' {
			count++
			continue
		}
		if i+3 < len(pattern) && pattern[i+2] == '<' && pattern[i+3] != '=' && pattern[i+3] != '!' {
			end := strings.IndexByte(pattern[i+3:], '>')
			if end < 0 {
				continue
			}
			name := pattern[i+3 : i+3+end]
			if strings.Contains(name, `\`) {
				return nil, &Diagnostic{Code: "unsupported_group_name_escape", Start: i, End: i + 3 + end}
			}
			if _, ok := names[name]; ok {
				return nil, &Diagnostic{Code: "duplicate_group_name", Start: i, End: i + 3 + end}
			}
			count++
			names[name] = count
		}
	}
	return &ast.Native{Pattern: pattern, Flags: flags, Profile: string(ECMAScript), Captures: count, Names: names, Depth: maxDepth}, nil
}
