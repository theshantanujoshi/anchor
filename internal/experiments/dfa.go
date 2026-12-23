package experiments

import (
	"fmt"
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/matcher"
	"github.com/theshantanujoshi/anchor/nfa"
	"sort"
	"strings"
)

// BoundedDFA is an experiment for boolean full matching only. No capture,
// assertion, lazy-priority, or advanced semantics are discarded to qualify.
// It is mutable and not exposed by the production engine.
type BoundedDFA struct {
	machine    *nfa.NFA
	limit      int
	cacheBytes int
	cache      map[string][]*nfa.State
}

func NewBoundedDFA(node ast.Node, limit int) (*BoundedDFA, error) {
	if limit < 0 || limit > 4096 {
		return nil, fmt.Errorf("invalid_dfa_budget")
	}
	eligible := true
	ast.Walk(node, func(n ast.Node) {
		switch x := n.(type) {
		case *ast.Group:
			if x.Index > 0 {
				eligible = false
			}
		case *ast.Lookahead, *ast.Lookbehind, *ast.Backreference, *ast.Atomic, *ast.Possessive, *ast.Boundary, *ast.StartAnchor, *ast.EndAnchor, *ast.Native:
			eligible = false
		}
	})
	if !eligible || ast.HasLazy(node) {
		return nil, fmt.Errorf("unsupported_dfa_semantics")
	}
	m, e := nfa.Compile(node)
	if e != nil {
		return nil, e
	}
	return &BoundedDFA{machine: m, limit: limit, cache: map[string][]*nfa.State{}}, nil
}
func (d *BoundedDFA) Match(input string) (matched, fallback bool) {
	states := matcher.EpsilonClosure([]*nfa.State{d.machine.Start})
	for _, r := range input {
		ids := make([]int, len(states))
		for i, s := range states {
			ids[i] = s.ID
		}
		sort.Ints(ids)
		var b strings.Builder
		for _, id := range ids {
			fmt.Fprintf(&b, "%d,", id)
		}
		fmt.Fprintf(&b, "/%X", r)
		key := b.String()
		next, ok := d.cache[key]
		if !ok {
			if len(d.cache) >= d.limit {
				return matcher.Match(d.machine, input), true
			}
			next = matcher.EpsilonClosure(matcher.Move(states, r))
			cost := len(key) + 8*len(next)
			if d.cacheBytes+cost > 1<<20 {
				return matcher.Match(d.machine, input), true
			}
			d.cacheBytes += cost
			d.cache[key] = next
		}
		states = next
	}
	for _, s := range states {
		if s == d.machine.Accept {
			return true, false
		}
	}
	return false, false
}
