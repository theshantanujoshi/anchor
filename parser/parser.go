package parser

// Package parser converts a stream of tokens into an abstract syntax
// tree (AST) representing the regular expression.

import ( // importing fmt, ast and lexer
	"fmt"
	"strings"

	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/lexer"
)

// Parser holds the lexer and the current token during parsing.
type Parser struct {
	positions       map[ast.Node]ast.Span
	previousEnd     int
	unicodeFold     bool
	lexer           *lexer.Lexer
	current         lexer.Token
	strict          bool
	depth, maxDepth int
	groups          int
	names           map[string]bool
	nameIndex       map[string]int
	closed          map[int]bool
	flags           flags
}

// New creates a Parser for the provided input string.
func New(input string) *Parser {
	l := lexer.New(input)

	p := &Parser{
		lexer: l,
	}

	p.advance() // consume data and go to next one

	return p
}

// advance consumes the next token from the lexer and stores it
// as the parser's current token.
func (p *Parser) advance() {
	p.previousEnd = p.current.End
	p.current = p.lexer.NextToken()
}

// Parse parses the input and returns the root AST node or an error.
func (p *Parser) Parse() (ast.Node, error) {
	node, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if p.current.Type != lexer.TokenEOF {
		if p.current.Type == lexer.TokenInvalid {
			return nil, p.diagnostic("invalid_syntax", p.current.Error)
		}
		return nil, p.diagnostic("unexpected_token", fmt.Sprintf(
			"unexpected token after expression: %v",
			p.current,
		))
	}

	return node, nil
}

func (p *Parser) parseExpression() (ast.Node, error) { // as of now expression -> primary so this is useless but in the future experession -> alternation -> ... -> primary, then ts will be useful
	return p.parseAlternation()
}

func (p *Parser) parseAlternation() (node ast.Node, err error) {
	positionStart := p.current.Start
	defer func() {
		if err == nil && node != nil && p.positions != nil {
			p.positions[node] = ast.Span{Start: positionStart, End: p.previousEnd}
		}
	}()
	left, err := p.parseConcatenation()
	if err != nil {
		return nil, err
	}

	for p.current.Type == lexer.TokenPipe {
		p.advance()

		right, err := p.parseConcatenation()
		if err != nil {
			return nil, err
		}

		left = &ast.Alternation{
			Left:  left,
			Right: right,
		}
		if p.positions != nil {
			p.positions[left] = ast.Span{Start: positionStart, End: p.previousEnd}
		}
	}

	return left, nil
}

func (p *Parser) parseConcatenation() (node ast.Node, err error) {
	positionStart := p.current.Start
	defer func() {
		if err == nil && node != nil && p.positions != nil {
			p.positions[node] = ast.Span{Start: positionStart, End: p.previousEnd}
		}
	}()
	left, err := p.parseRepetition()
	if err != nil {
		return nil, err
	}

	for canStartPrimary(p.current.Type) {
		right, err := p.parseRepetition()
		if err != nil {
			return nil, err
		}

		left = &ast.Concat{
			Left:  left,
			Right: right,
		}
		if p.positions != nil {
			p.positions[left] = ast.Span{Start: positionStart, End: p.previousEnd}
		}
	}
	return left, nil
}

func (p *Parser) parseRepetition() (node ast.Node, err error) {
	positionStart := p.current.Start
	defer func() {
		if err == nil && node != nil && p.positions != nil {
			p.positions[node] = ast.Span{Start: positionStart, End: p.previousEnd}
		}
	}()
	node, err = p.parsePrimary()
	if err != nil {
		return nil, err
	}

	repeated := false
	for {
		isRepeat := p.current.Type == lexer.TokenStar || p.current.Type == lexer.TokenPlus || p.current.Type == lexer.TokenQuestion || p.current.Type == lexer.TokenRepeat
		if _, directive := node.(*ast.FlagDirective); directive && isRepeat {
			return nil, p.diagnostic("invalid_flags", "a flag directive cannot be quantified")
		}
		if p.strict && repeated && isRepeat {
			return nil, p.diagnostic("unsupported_quantifier", "stacked and possessive quantifiers are not supported")
		}
		if isRepeat {
			repeated = true
		}
		switch p.current.Type {
		case lexer.TokenRepeat:
			min, max, err := repetitionBounds(p.current.Raw)
			if err != nil {
				return nil, p.diagnostic("invalid_repeat", err.Error())
			}
			p.advance()
			node = &ast.Repeat{Expr: node, Min: min, Max: max}
		case lexer.TokenStar:
			p.advance()

			node = &ast.Star{
				Expr: node,
			}

		case lexer.TokenPlus:
			p.advance()

			node = &ast.Plus{
				Expr: node,
			}
		case lexer.TokenQuestion:
			p.advance()

			node = &ast.Question{
				Expr: node,
			}

		default:
			return node, nil
		}
		if p.strict && p.current.Type == lexer.TokenPlus {
			node = &ast.Possessive{Expr: node}
			p.advance()
		} else if p.strict && p.current.Type == lexer.TokenQuestion {
			switch n := node.(type) {
			case *ast.Star:
				n.Lazy = true
			case *ast.Plus:
				n.Lazy = true
			case *ast.Question:
				n.Lazy = true
			case *ast.Repeat:
				n.Lazy = true
			}
			p.advance()
		}
	}
}

func (p *Parser) parsePrimary() (node ast.Node, err error) {
	positionStart := p.current.Start
	defer func() {
		if err == nil && node != nil && p.positions != nil {
			p.positions[node] = ast.Span{Start: positionStart, End: p.previousEnd}
		}
	}()
	switch p.current.Type {
	case lexer.TokenProperty:
		c, err := propertyClass(p.current.Raw, p.current.Value == 'P')
		if err != nil {
			return nil, p.diagnostic("unknown_property", err.Error())
		}
		p.advance()
		return p.foldClass(c), nil
	case lexer.TokenBackreference:
		return p.reference()
	case lexer.TokenInvalid:
		return nil, p.diagnostic("invalid_syntax", p.current.Error)
	case lexer.TokenBoundary:
		negative := p.current.Value == 'B'
		p.advance()
		return &ast.Boundary{Negative: negative}, nil
	case lexer.TokenLiteral:
		value := p.current.Value
		p.advance()

		if p.flags.insensitive && (p.unicodeFold || (value >= 'A' && value <= 'Z') || (value >= 'a' && value <= 'z')) {
			return p.foldClass(&ast.CharClass{Ranges: []ast.CharRange{{Lo: value, Hi: value}}}), nil
		}
		return &ast.Literal{Value: value}, nil

	case lexer.TokenDot:
		p.advance()

		if p.flags.noDotAll {
			return &ast.CharClass{Ranges: []ast.CharRange{{Lo: '\n', Hi: '\n'}}, Negated: true}, nil
		}
		return &ast.Dot{}, nil

	case lexer.TokenCharClass:
		raw := p.current.Raw

		negated := false
		if strings.HasPrefix(raw, "^") {
			negated = true
			raw = raw[1:]
		}

		if raw == "" {
			if negated {
				return nil, p.diagnostic("empty_class", "empty character class: [^]")
			}

			return nil, p.diagnostic("empty_class", "empty character class: []")
		}

		ranges, err := parseCharClassBody(raw)
		if p.strict {
			ranges, err = parseStrictClass(raw)
		}
		if err != nil {
			return nil, p.diagnostic("invalid_range", err.Error())
		}
		p.advance()

		return p.foldClass(&ast.CharClass{Ranges: ranges, Negated: negated}), nil

	case lexer.TokenShorthandClass:
		letter := p.current.Value
		p.advance()

		return p.foldClass(shorthandCharClass(letter)), nil

	case lexer.TokenCaret:
		multiline := p.flags.multiline && p.current.Value != 'A'
		p.advance()
		return &ast.StartAnchor{Multiline: multiline}, nil

	case lexer.TokenDollar:
		multiline := p.flags.multiline && p.current.Value != 'z'
		p.advance()
		return &ast.EndAnchor{Multiline: multiline}, nil

	case lexer.TokenLParen:
		savedFlags := p.flags
		restoreFlags := true
		defer func() {
			if restoreFlags {
				p.flags = savedFlags
			}
		}()
		flagSpec := ""
		atomic := false
		start := p.current.Start
		index := 0
		name := ""
		assertion, negative, behind := false, false, false
		p.depth++
		defer func() { p.depth-- }()
		if p.maxDepth > 0 && p.depth > p.maxDepth {
			return nil, p.diagnostic("depth_limit", "group nesting exceeds limit")
		}
		p.advance()
		if p.strict {
			if p.current.Type == lexer.TokenQuestion {
				p.advance()
				if p.current.Type == lexer.TokenLiteral && p.current.Value == '<' {
					p.advance()
					if p.current.Type == lexer.TokenLiteral && (p.current.Value == '=' || p.current.Value == '!') {
						assertion, behind = true, true
						negative = p.current.Value == '!'
						p.advance()
					} else {
						var err error
						name, err = p.groupName()
						if err != nil {
							return nil, err
						}
						p.groups++
						index = p.groups
						if p.nameIndex == nil {
							p.nameIndex = map[string]int{}
						}
						p.nameIndex[name] = index
					}
				} else if p.current.Type == lexer.TokenLiteral && p.current.Value == '>' {
					atomic = true
					p.advance()
				} else if p.current.Type == lexer.TokenLiteral && ((p.current.Value >= 'a' && p.current.Value <= 'z') || p.current.Value == '-') {
					var scoped bool
					var err error
					flagSpec, scoped, err = p.flagHeader()
					if err != nil {
						return nil, err
					}
					if !scoped {
						restoreFlags = false
						return &ast.FlagDirective{Spec: flagSpec}, nil
					}
				} else {
					if p.current.Type != lexer.TokenLiteral || (p.current.Value != ':' && p.current.Value != '=' && p.current.Value != '!') {
						return nil, p.diagnostic("unsupported_group", "only ordinary and noncapturing groups are supported")
					}
					assertion = p.current.Value != ':'
					negative = p.current.Value == '!'
					p.advance()
				}
			} else {
				p.groups++
				index = p.groups
			}
		}

		node, err := p.parseExpression()

		if err != nil {
			return nil, err
		}

		if p.current.Type != lexer.TokenRParen {
			return nil, p.diagnostic("unexpected_token", fmt.Sprintf(
				"expected ')', got %v",
				p.current,
			))
		}

		if index > 0 {
			if p.closed == nil {
				p.closed = map[int]bool{}
			}
			p.closed[index] = true
		}
		end := p.current.End
		p.advance()
		if p.strict {
			if atomic {
				return &ast.Atomic{Expr: node}, nil
			}
			if assertion {
				if behind {
					return &ast.Lookbehind{Expr: node, Negative: negative}, nil
				}
				return &ast.Lookahead{Expr: node, Negative: negative}, nil
			}
			return &ast.Group{Expr: node, Index: index, Name: name, Start: start, End: end, Flags: flagSpec}, nil
		}
		return node, nil

	default:
		return nil, p.diagnostic("unexpected_token", fmt.Sprintf(
			"unexpected token: %v",
			p.current,
		))
	}
}

func canStartPrimary(tokenType lexer.TokenType) bool {
	switch tokenType {
	case lexer.TokenLiteral,
		lexer.TokenBoundary,
		lexer.TokenBackreference,
		lexer.TokenProperty,
		lexer.TokenDot,
		lexer.TokenLParen,
		lexer.TokenCharClass,
		lexer.TokenShorthandClass,
		lexer.TokenCaret,
		lexer.TokenDollar:
		return true
	default:
		return false
	}
}

// parseCharClassBody interprets the raw text between '[' and ']' as a
// list of character ranges. A '-' between two runes denotes an
// inclusive range; any other rune (including a leading/trailing '-')
// denotes a single-character range.
func parseCharClassBody(raw string) ([]ast.CharRange, error) {
	runes := []rune(raw)
	ranges := make([]ast.CharRange, 0, len(runes))

	for i := 0; i < len(runes); i++ {
		lo := runes[i]

		if i+2 < len(runes) && runes[i+1] == '-' {
			hi := runes[i+2]

			if hi < lo {
				return nil, fmt.Errorf(
					"invalid character range: %c-%c",
					lo,
					hi,
				)
			}

			ranges = append(ranges, ast.CharRange{Lo: lo, Hi: hi})
			i += 2
			continue
		}

		ranges = append(ranges, ast.CharRange{Lo: lo, Hi: lo})
	}

	return ranges, nil
}

// Predefined ranges backing the shorthand character classes.
var (
	digitRanges = []ast.CharRange{
		{Lo: '0', Hi: '9'},
	}

	wordRanges = []ast.CharRange{
		{Lo: 'A', Hi: 'Z'},
		{Lo: 'a', Hi: 'z'},
		{Lo: '0', Hi: '9'},
		{Lo: '_', Hi: '_'},
	}

	spaceRanges = []ast.CharRange{
		{Lo: ' ', Hi: ' '},
		{Lo: '\t', Hi: '\t'},
		{Lo: '\n', Hi: '\n'},
		{Lo: '\r', Hi: '\r'},
		{Lo: '\f', Hi: '\f'},
		{Lo: '\v', Hi: '\v'},
	}
)

// shorthandCharClass expands a shorthand class letter (d, w, s and
// their uppercase negations) into the equivalent character class.
func shorthandCharClass(letter rune) *ast.CharClass {
	switch letter {
	case 'd':
		return &ast.CharClass{Ranges: digitRanges}
	case 'D':
		return &ast.CharClass{Ranges: digitRanges, Negated: true}
	case 'w':
		return &ast.CharClass{Ranges: wordRanges}
	case 'W':
		return &ast.CharClass{Ranges: wordRanges, Negated: true}
	case 's':
		return &ast.CharClass{Ranges: spaceRanges}
	default: // 'S'
		return &ast.CharClass{Ranges: spaceRanges, Negated: true}
	}
}
