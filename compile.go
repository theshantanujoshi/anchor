package regex

import (
	"context"
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/internal/engine"
	"github.com/theshantanujoshi/anchor/matcher"
	"github.com/theshantanujoshi/anchor/nfa"
	"regexp"
	"time"
	"unicode/utf8"
)

type EngineMode string
type MatchPolicy string

const (
	Auto             EngineMode  = "auto"
	NFA              EngineMode  = "nfa"
	Advanced         EngineMode  = "advanced"
	GoStandard       EngineMode  = "go-standard"
	JavaScript       EngineMode  = "javascript"
	PCRE2Interpreter EngineMode  = "pcre2-native"
	Longest          MatchPolicy = "leftmost-longest"
	First            MatchPolicy = "leftmost-first"
)

type CompileOptions struct {
	JavaScriptRuntime *JavaScriptRuntime
	PCRE2Limits       PCRE2Limits
	CaptureHistory    bool
	Parse             Options
	Engine            EngineMode
	Policy            MatchPolicy
	Timeout           time.Duration
}
type ExecutionError = engine.Error
type Match = engine.Match
type Capture = engine.Capture
type Pattern struct {
	source                              string
	parseOptions                        Options
	projectReferences, referenceUnicode bool
	javascriptRuntime                   *JavaScriptRuntime
	isPCRE2                             bool
	pcreLimits                          map[string]uint32
	captureCount                        int
	nativePattern, nativeFlags          string
	nativeTimeout                       time.Duration
	isNative                            bool
	goRE, goFull                        *regexp.Regexp
	machine                             *nfa.NFA
	advanced                            *engine.Advanced
	full                                *engine.Advanced
	backend                             EngineMode
	policy                              MatchPolicy
	names                               map[string]int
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
	if options.CaptureHistory {
		return nil, &ExecutionError{Code: "unsupported_capture_history"}
	}
	if options.Engine == "" {
		options.Engine = Auto
	}
	if options.Policy == "" {
		options.Policy = Longest
	}
	if options.Engine != Auto && options.Engine != NFA && options.Engine != Advanced && options.Engine != GoStandard && options.Engine != JavaScript && options.Engine != PCRE2Interpreter {
		return nil, &ExecutionError{Code: "invalid_engine"}
	}
	if options.Policy != First && options.Policy != Longest {
		return nil, &ExecutionError{Code: "invalid_policy"}
	}
	node, err := Parse(source, options.Parse)
	if err != nil {
		return nil, err
	}
	p := &Pattern{policy: options.Policy, javascriptRuntime: options.JavaScriptRuntime, source: source, parseOptions: options.Parse}
	if options.Parse.Dialect == PCRE2Native {
		return compilePCRE2(source, options, p, node)
	}
	if options.Engine == PCRE2Interpreter {
		return nil, &ExecutionError{Code: "unsupported_profile_engine"}
	}
	ast.Walk(node, func(n ast.Node) {
		if g, ok := n.(*ast.Group); ok && g.Index > p.captureCount {
			p.captureCount = g.Index
		}
		if x, ok := n.(*ast.Native); ok {
			p.captureCount = x.Captures
		}
	})
	if options.Parse.Dialect == PCRE2 {
		return nil, &ExecutionError{Code: "unsupported_pcre2_execution"}
	}
	if options.Parse.Dialect == ECMAScript {
		if options.Policy != First {
			return nil, &ExecutionError{Code: "incompatible_policy"}
		}
		if options.Engine != Auto && options.Engine != JavaScript {
			return nil, &ExecutionError{Code: "unsupported_profile_engine"}
		}
		p.nativeTimeout = nativeBudget(options.Timeout)
		if p.nativeTimeout <= 0 || p.nativeTimeout > time.Second {
			return nil, &ExecutionError{Code: "invalid_timeout"}
		}
		p.nativePattern, p.nativeFlags, p.isNative = source, options.Parse.Flags, true
		p.backend = JavaScript
		p.names = node.(*ast.Native).Names
		return p, nil
	}
	if options.Engine == JavaScript {
		return nil, &ExecutionError{Code: "unsupported_profile_engine"}
	}
	if options.Parse.Dialect == Go {
		if options.Engine != Auto && options.Engine != GoStandard {
			return nil, &ExecutionError{Code: "unsupported_profile_engine"}
		}
		p.goRE, err = regexp.Compile(source)
		if err != nil {
			return nil, err
		}
		p.goFull, err = regexp.Compile(`\A(?:` + source + `)\z`)
		if err != nil {
			return nil, err
		}
		if options.Policy == Longest {
			p.goRE.Longest()
		}
		p.names = collectNames(node)
		p.backend = GoStandard
		return p, nil
	}
	if options.Engine == GoStandard {
		return nil, &ExecutionError{Code: "unsupported_profile_engine"}
	}
	if options.Policy == Longest && ast.HasLazy(node) {
		return nil, &ExecutionError{Code: "incompatible_policy"}
	}
	p.names = collectNames(node)
	foldReference := false
	ast.Walk(node, func(n ast.Node) {
		if r, ok := n.(*ast.Backreference); ok && r.IgnoreCase {
			foldReference = true
		}
	})
	if foldReference && options.Policy == First && options.Engine == Auto {
		lowered, e := engine.LowerPCREReferences(node)
		if e != nil {
			return nil, e
		}
		p.nativePattern = lowered
		p.nativeFlags = ""
		p.nativeTimeout = nativeBudget(options.Timeout)
		if p.nativeTimeout <= 0 || p.nativeTimeout > time.Second {
			return nil, &ExecutionError{Code: "invalid_timeout"}
		}
		p.isPCRE2 = true
		p.isNative = true
		p.projectReferences = true
		p.referenceUnicode = options.Parse.UnicodeFold
		p.backend = PCRE2Interpreter
		return p, nil
	}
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
	if p.isNative {
		m, e := p.nativeSearch(context.Background(), input, 0, true)
		return m != nil, e
	}
	if p.full != nil {
		m, err := p.full.Search(input)
		return m != nil, err
	}
	if p.goFull != nil {
		return p.goFull.MatchString(input), nil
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
	if p.isNative {
		return p.nativeSearch(context.Background(), input, 0, false)
	}
	if p.advanced != nil {
		return p.advanced.Search(input)
	}
	if p.goRE != nil {
		return indexMatch(p.goRE.FindStringSubmatchIndex(input)), nil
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

func indexMatch(indices []int) *Match {
	if indices == nil {
		return nil
	}
	m := &Match{Start: indices[0], End: indices[1]}
	for i := 0; i < len(indices); i += 2 {
		m.Captures = append(m.Captures, Capture{Start: indices[i], End: indices[i+1]})
	}
	return m
}

func requiresAdvanced(node ast.Node) bool {
	required := false
	ast.Walk(node, func(n ast.Node) {
		switch n.(type) {
		case *ast.Lookahead, *ast.Lookbehind, *ast.Backreference, *ast.Atomic, *ast.Possessive:
			required = true
		}
	})
	return required
}
