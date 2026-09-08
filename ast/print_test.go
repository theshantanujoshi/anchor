package ast

// Tests for the Print function: verify the textual AST representation.

import "testing"

func TestPrint(t *testing.T) {
	node := &Concat{
		Left: &Literal{
			Value: 'a',
		},
		Right: &Star{
			Expr: &Alternation{
				Left: &Literal{
					Value: 'b',
				},
				Right: &Literal{
					Value: 'c',
				},
			},
		},
	}

	expected := "Concat\n" +
		"  Literal(a)\n" +
		"  Star\n" +
		"    Alternation\n" +
		"      Literal(b)\n" +
		"      Literal(c)\n"

	actual := Print(node)

	if actual != expected {
		t.Fatalf(
			"expected:\n%q\ngot:\n%q",
			expected,
			actual,
		)
	}
}

func TestPrintCharClass(t *testing.T) {
	node := &CharClass{
		Ranges: []CharRange{
			{Lo: 'a', Hi: 'z'},
			{Lo: '0', Hi: '9'},
		},
	}

	expected := "CharClass(a-z,0-9)\n"

	actual := Print(node)

	if actual != expected {
		t.Fatalf(
			"expected:\n%q\ngot:\n%q",
			expected,
			actual,
		)
	}
}

func TestPrintNegatedCharClass(t *testing.T) {
	node := &CharClass{
		Ranges:  []CharRange{{Lo: 'a', Hi: 'z'}},
		Negated: true,
	}

	expected := "CharClass(^a-z)\n"

	actual := Print(node)

	if actual != expected {
		t.Fatalf(
			"expected:\n%q\ngot:\n%q",
			expected,
			actual,
		)
	}
}

func TestPrintAnchors(t *testing.T) {
	node := &Concat{
		Left:  &StartAnchor{},
		Right: &EndAnchor{},
	}

	expected := "Concat\n" +
		"  StartAnchor\n" +
		"  EndAnchor\n"

	actual := Print(node)

	if actual != expected {
		t.Fatalf(
			"expected:\n%q\ngot:\n%q",
			expected,
			actual,
		)
	}
}
