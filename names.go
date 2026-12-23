package regex

import "github.com/theshantanujoshi/anchor/ast"

func collectNames(node ast.Node) map[string]int {
	names := map[string]int{}
	ast.Walk(node, func(n ast.Node) {
		if x, ok := n.(*ast.Group); ok && x.Name != "" {
			if _, exists := names[x.Name]; !exists {
				names[x.Name] = x.Index
			}
		}
	})
	return names
}
