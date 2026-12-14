package regex

import (
	"regex/ast"
	"regex/internal/engine"
	"regex/matcher"
	"regex/nfa"
	"time"
	"unicode/utf8"
)

type EngineMode string
type MatchPolicy string

const (
	Auto     EngineMode  = "auto"
	NFA      EngineMode  = "nfa"
	Advanced EngineMode  = "advanced"
	Longest  MatchPolicy = "leftmost-longest"
	First    MatchPolicy = "leftmost-first"
)

type CompileOptions struct {
	Parse   Options
	Engine  EngineMode
	Policy  MatchPolicy
	Timeout time.Duration
}
type ExecutionError = engine.Error
type Match = engine.Match
type Capture = engine.Capture
type Pattern struct {
	machine  *nfa.NFA
	advanced *engine.Advanced
	full     *engine.Advanced
	backend  EngineMode
	policy   MatchPolicy
	names    map[string]int
}

// GroupNames returns a copy so callers cannot mutate a compiled pattern.
func (p *Pattern) GroupNames() map[string]int {
	result := map[string]int{}
	for name, index := range p.names {
		result[name] = index
	}
	return result
}

// NamedCapture returns a named slot from this pattern's result. A declared but
// unmatched group returns (-1,-1), true; an unknown name returns false.
func (p *Pattern) NamedCapture(match *Match, name string) (Capture, bool) {
	index, ok := p.names[name]
	if !ok || match == nil || index >= len(match.Captures) {
		return Capture{}, false
	}
	return match.Captures[index], true
}

func (p *Pattern) Backend() EngineMode { return p.backend }
func (p *Pattern) Policy() MatchPolicy { return p.policy }

func Compile(source string, options CompileOptions) (*Pattern, error) {
	if options.Engine == "" {
		options.Engine = Auto
	}
	if options.Policy == "" {
		options.Policy = Longest
	}
	if options.Engine != Auto && options.Engine != NFA && options.Engine != Advanced {
		return nil, &ExecutionError{Code: "invalid_engine"}
	}
	if options.Policy != First && options.Policy != Longest {
		return nil, &ExecutionError{Code: "invalid_policy"}
	}
	node, err := Parse(source, options.Parse)
	if err != nil {
		return nil, err
	}
	p := &Pattern{policy: options.Policy}
	if options.Policy == Longest && ast.HasLazy(node) {
		return nil, &ExecutionError{Code: "incompatible_policy"}
	}
	p.names = collectNames(node)
	if options.Policy == Longest {
		if options.Engine == Advanced {
			return nil, &ExecutionError{Code: "incompatible_policy"}
		}
		p.machine, err = nfa.Compile(node)
		if err != nil {
			return nil, err
		}
		p.backend = NFA
		return p, nil
	}
	if options.Engine != Advanced && !requiresAdvanced(node) {
		p.machine, err = nfa.Compile(node)
		if err != nil {
			return nil, err
		}
		p.backend = NFA
		return p, nil
	}
	if options.Engine == NFA {
		return nil, &ExecutionError{Code: "unsupported_feature"}
	}
	lowered, err := engine.Lower(node)
	if err != nil {
		return nil, err
	}
	if options.Timeout == 0 {
		options.Timeout = 100 * time.Millisecond
	}
	p.advanced, err = engine.CompileAdvanced(lowered, options.Timeout)
	if err != nil {
		return nil, err
	}
	p.full, err = engine.CompileAdvanced(`\A(?:`+lowered+`)\z`, options.Timeout)
	if err != nil {
		return nil, err
	}
	p.backend = Advanced
	return p, nil
}

// Match reports full-string acceptance. Anchoring before execution lets the
// advanced engine reconsider alternatives, unlike checking a search result.
func (p *Pattern) Match(input string) (bool, error) {
	if len(input) > 1<<20 {
		return false, &ExecutionError{Code: "input_limit"}
	}
	if !utf8.ValidString(input) {
		return false, &ExecutionError{Code: "invalid_utf8"}
	}
	if p.full != nil {
		m, err := p.full.Search(input)
		return m != nil, err
	}
	return matcher.Match(p.machine, input), nil
}

// Search returns UTF-8 byte spans. A nil match and nil error means no match.
func (p *Pattern) Search(input string) (*Match, error) {
	if len(input) > 1<<20 {
		return nil, &ExecutionError{Code: "input_limit"}
	}
	if !utf8.ValidString(input) {
		return nil, &ExecutionError{Code: "invalid_utf8"}
	}
	if p.advanced != nil {
		return p.advanced.Search(input)
	}
	slots := matcher.SearchCaptures(p.machine, input, p.policy == Longest)
	if slots == nil {
		return nil, nil
	}
	offsets := make([]int, 0, utf8.RuneCountInString(input)+1)
	for offset := range input {
		offsets = append(offsets, offset)
	}
	offsets = append(offsets, len(input))
	result := &Match{Start: offsets[slots[0]], End: offsets[slots[1]]}
	for i := 0; i < len(slots); i += 2 {
		c := Capture{Start: -1, End: -1}
		if slots[i] >= 0 && slots[i+1] >= 0 {
			c.Start = offsets[slots[i]]
			c.End = offsets[slots[i+1]]
		}
		result.Captures = append(result.Captures, c)
	}
	return result, nil
}

func requiresAdvanced(node ast.Node) bool {
	stack := []ast.Node{node}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		switch x := n.(type) {
		case *ast.Lookahead, *ast.Lookbehind:
			return true
		case *ast.Group:
			stack = append(stack, x.Expr)
		case *ast.Repeat:
			stack = append(stack, x.Expr)
		case *ast.Star:
			stack = append(stack, x.Expr)
		case *ast.Plus:
			stack = append(stack, x.Expr)
		case *ast.Question:
			stack = append(stack, x.Expr)
		case *ast.Concat:
			stack = append(stack, x.Left, x.Right)
		case *ast.Alternation:
			stack = append(stack, x.Left, x.Right)
		}
	}
	return false
}
