package parser

// Tests for the parser covering primary expressions, errors, and precedence.

import (
	"reflect"
	"testing"

	"github.com/theshantanujoshi/anchor/ast"
)

func TestParserPrimary(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected ast.Node
	}{
		{
			name:  "literal",
			input: "a",
			expected: &ast.Literal{
				Value: 'a',
			},
		},
		{
			name:     "dot",
			input:    ".",
			expected: &ast.Dot{},
		},
		{
			name:  "grouped literal",
			input: "(a)",
			expected: &ast.Literal{
				Value: 'a',
			},
		},
		{
			name:  "nested groups",
			input: "((a))",
			expected: &ast.Literal{
				Value: 'a',
			},
		},
		{
			name:  "escaped metacharacter",
			input: `\*`,
			expected: &ast.Literal{
				Value: '*',
			},
		},
		{
			name:  "character class",
			input: "[a-z0-9]",
			expected: &ast.CharClass{
				Ranges: []ast.CharRange{
					{Lo: 'a', Hi: 'z'},
					{Lo: '0', Hi: '9'},
				},
			},
		},
		{
			name:  "negated character class",
			input: "[^a-z]",
			expected: &ast.CharClass{
				Ranges:  []ast.CharRange{{Lo: 'a', Hi: 'z'}},
				Negated: true,
			},
		},
		{
			name:     "digit shorthand",
			input:    `\d`,
			expected: shorthandCharClass('d'),
		},
		{
			name:     "negated digit shorthand",
			input:    `\D`,
			expected: shorthandCharClass('D'),
		},
		{
			name:     "word shorthand",
			input:    `\w`,
			expected: shorthandCharClass('w'),
		},
		{
			name:     "whitespace shorthand",
			input:    `\s`,
			expected: shorthandCharClass('s'),
		},
		{
			name:     "start anchor",
			input:    "^",
			expected: &ast.StartAnchor{},
		},
		{
			name:     "end anchor",
			input:    "$",
			expected: &ast.EndAnchor{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New(tt.input)

			actual, err := p.Parse()
			if err != nil {
				t.Fatalf("unexpected parser error: %v", err)
			}

			if !reflect.DeepEqual(actual, tt.expected) {
				t.Fatalf("expected %#v, got %#v", tt.expected, actual)
			}
		})
	}
}

func TestParserErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty input", input: ""},
		{name: "empty group", input: "()"},
		{name: "missing closing parenthesis", input: "(a"},
		{name: "unexpected closing parenthesis", input: "a)"},
		{name: "invalid character range", input: "[z-a]"},
		{name: "empty character class", input: "[]"},
		{name: "empty negated character class", input: "[^]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New(tt.input)

			_, err := p.Parse()
			if err == nil {
				t.Fatal("expected parse error, got nil")
			}
		})
	}
}

func TestParsedQuantifiers(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected ast.Node
	}{
		{
			name:  "star",
			input: "a*",
			expected: &ast.Star{
				Expr: &ast.Literal{Value: 'a'},
			},
		},
		{
			name:  "plus",
			input: "a+",
			expected: &ast.Plus{
				Expr: &ast.Literal{Value: 'a'},
			},
		},
		{
			name:  "question",
			input: "a?",
			expected: &ast.Question{
				Expr: &ast.Literal{Value: 'a'},
			},
		},
		{
			name:  "grouped star",
			input: "(a)*",
			expected: &ast.Star{
				Expr: &ast.Literal{Value: 'a'},
			},
		},
		{
			name:  "dot star",
			input: ".*",
			expected: &ast.Star{
				Expr: &ast.Dot{},
			},
		},
		{
			name:     "escaped star stays literal",
			input:    `\*`,
			expected: &ast.Literal{Value: '*'},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New(tt.input)

			actual, err := p.Parse()
			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}

			if !reflect.DeepEqual(actual, tt.expected) {
				t.Fatalf("expected %#v, got %#v", tt.expected, actual)
			}
		})
	}
}

func TestParserAnchoredExpression(t *testing.T) {
	p := New("^ab$")

	actual, err := p.Parse()
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	expected := &ast.Concat{
		Left: &ast.Concat{
			Left: &ast.Concat{
				Left:  &ast.StartAnchor{},
				Right: &ast.Literal{Value: 'a'},
			},
			Right: &ast.Literal{Value: 'b'},
		},
		Right: &ast.EndAnchor{},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected %#v, got %#v", expected, actual)
	}
}

func TestParserFullExpression(t *testing.T) {
	p := New("a(b|c)*")

	actual, err := p.Parse()
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	expected := &ast.Concat{
		Left: &ast.Literal{Value: 'a'},
		Right: &ast.Star{
			Expr: &ast.Alternation{
				Left:  &ast.Literal{Value: 'b'},
				Right: &ast.Literal{Value: 'c'},
			},
		},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected %#v, got %#v", expected, actual)
	}
}

func TestParserPrecedence(t *testing.T) {
	p := New("ab|cd*")

	actual, err := p.Parse()
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	expected := &ast.Alternation{
		Left: &ast.Concat{
			Left:  &ast.Literal{Value: 'a'},
			Right: &ast.Literal{Value: 'b'},
		},
		Right: &ast.Concat{
			Left: &ast.Literal{Value: 'c'},
			Right: &ast.Star{
				Expr: &ast.Literal{Value: 'd'},
			},
		},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected %#v, got %#v", expected, actual)
	}
}
